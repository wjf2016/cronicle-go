package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"cronicle-go/internal/config"
	"cronicle-go/internal/model"
	"cronicle-go/internal/storage"
)

const SessionCookieName = "cronicle_session"

var (
	ErrUnauthorized   = errors.New("未登录或会话已过期")
	ErrForbidden      = errors.New("权限不足")
	ErrTooManyRetries = errors.New("登录失败次数过多，请稍后再试")
)

// Manager 负责用户密码校验、Session/APIKey 鉴权、RBAC 与防爆破限流
type Manager struct {
	store *storage.Store
	cfg   *config.Config

	mu          sync.Mutex
	failedLogin map[string][]int64 // key: ip或username -> 最近1小时失败时间戳
}

func NewManager(store *storage.Store, cfg *config.Config) *Manager {
	return &Manager{
		store:       store,
		cfg:         cfg,
		failedLogin: map[string]int64Slice{},
	}
}

type int64Slice = []int64

// HashPassword 使用 bcrypt 对明文密码进行安全哈希
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// VerifyPassword 校验明文密码是否匹配哈希
func VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// GenerateToken 生成随机 32 字节十六进制会话令牌
func GenerateToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(b)
}

// SignJobLogToken 生成用于下载/查看作业日志的短期 HMAC 签名（不直接暴露 secret_key）
func (m *Manager) SignJobLogToken(jobID string) string {
	mac := hmac.New(sha256.New, []byte(m.cfg.SecretKey))
	_, _ = mac.Write([]byte("joblog:" + jobID))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyJobLogToken 校验日志访问令牌
func (m *Manager) VerifyJobLogToken(jobID, token string) bool {
	expected := m.SignJobLogToken(jobID)
	return hmac.Equal([]byte(expected), []byte(token))
}

// CheckLoginRateLimit 检查某来源在最近 1 小时内是否触发登录失败次数限制
func (m *Manager) CheckLoginRateLimit(key string) error {
	limit := m.cfg.MaxFailedLoginsPerHr
	if limit <= 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := time.Now().Unix() - 3600
	recent := filterAfter(m.failedLogin[key], cutoff)
	m.failedLogin[key] = recent
	if len(recent) >= limit {
		return ErrTooManyRetries
	}
	return nil
}

func (m *Manager) RecordLoginFailure(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().Unix()
	cutoff := now - 3600
	recent := filterAfter(m.failedLogin[key], cutoff)
	m.failedLogin[key] = append(recent, now)
}

func (m *Manager) ClearLoginFailures(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.failedLogin, key)
}

func filterAfter(items []int64, cutoff int64) []int64 {
	var out []int64
	for _, ts := range items {
		if ts >= cutoff {
			out = append(out, ts)
		}
	}
	return out
}

// Login 验证账号密码并创建持久化 Session
func (m *Manager) Login(username, password, ip, ua string) (*model.Session, *model.User, error) {
	norm := strings.ToLower(strings.TrimSpace(username))
	rateKey := ip + ":" + norm
	if err := m.CheckLoginRateLimit(rateKey); err != nil {
		return nil, nil, err
	}

	user, err := m.store.GetUser(norm)
	if err != nil || !user.Active || !VerifyPassword(user.Password, password) {
		m.RecordLoginFailure(rateKey)
		return nil, nil, errors.New("用户名或密码错误，或账号已停用")
	}

	m.ClearLoginFailures(rateKey)

	now := time.Now().Unix()
	sess := &model.Session{
		ID:        GenerateToken(),
		Username:  user.Username,
		Created:   now,
		ExpiresAt: now + int64(m.cfg.SessionExpireDays)*86400,
		IP:        ip,
		UserAgent: ua,
	}
	if err := m.store.CreateSession(sess); err != nil {
		return nil, nil, err
	}
	return sess, user, nil
}

// AuthenticateRequest 从 HTTP 请求中提取 Session 或 X-API-Key 并返回主体
func (m *Manager) AuthenticateRequest(r *http.Request) (*model.Principal, *model.Session, error) {
	// 1. 优先检查 X-API-Key Header 或 query param api_key
	apiKeyVal := strings.TrimSpace(r.Header.Get("X-API-Key"))
	if apiKeyVal == "" {
		apiKeyVal = strings.TrimSpace(r.URL.Query().Get("api_key"))
	}
	if apiKeyVal != "" {
		ak, err := m.store.GetAPIKeyBySecret(apiKeyVal)
		if err != nil || !ak.Active {
			return nil, nil, ErrUnauthorized
		}
		effectivePrivs := map[string]int{}
		if ak.Username != "" {
			owner, err := m.store.GetUser(ak.Username)
			if err != nil || !owner.Active {
				return nil, nil, ErrUnauthorized
			}
			ownerIsAdmin := owner.Privileges != nil && owner.Privileges["admin"] == 1
			for k, v := range ak.Privileges {
				if k == "admin" || v != 1 {
					continue
				}
				if ownerIsAdmin || (owner.Privileges != nil && owner.Privileges[k] == 1) {
					effectivePrivs[k] = 1
				}
			}
		} else {
			for k, v := range ak.Privileges {
				if k != "admin" && v == 1 {
					effectivePrivs[k] = 1
				}
			}
		}
		return &model.Principal{
			IsAPIKey:   true,
			Username:   ak.Username,
			APIKeyID:   ak.ID,
			APIKey:     ak.Key,
			APIKeyName: ak.Title,
			Privileges: effectivePrivs,
		}, nil, nil
	}

	// 2. 提取 Session Token（Authorization Bearer -> X-Session-ID -> Cookie -> query session_id）
	var token string
	if authHdr := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(authHdr), "bearer ") {
		token = strings.TrimSpace(authHdr[7:])
	}
	if token == "" {
		token = strings.TrimSpace(r.Header.Get("X-Session-ID"))
	}
	if token == "" {
		if c, err := r.Cookie(SessionCookieName); err == nil {
			token = strings.TrimSpace(c.Value)
		}
	}
	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("session_id"))
	}
	if token == "" {
		return nil, nil, ErrUnauthorized
	}

	return m.AuthenticateSessionToken(token)
}

// AuthenticateSessionToken 根据 Session Token 验证并返回主体
func (m *Manager) AuthenticateSessionToken(token string) (*model.Principal, *model.Session, error) {
	sess, err := m.store.GetSession(token)
	if err != nil {
		return nil, nil, ErrUnauthorized
	}
	if sess.ExpiresAt < time.Now().Unix() {
		_ = m.store.DeleteSession(sess.ID)
		return nil, nil, ErrUnauthorized
	}
	user, err := m.store.GetUser(sess.Username)
	if err != nil || !user.Active {
		return nil, nil, ErrUnauthorized
	}
	return &model.Principal{
		IsAPIKey:   false,
		Username:   user.Username,
		FullName:   user.FullName,
		Email:      user.Email,
		Privileges: user.Privileges,
	}, sess, nil
}

// HasPrivilege 检查主体是否具备某项功能权限（仅非 API 密钥的管理员默认拥有全部权限）
func HasPrivilege(p *model.Principal, priv string) bool {
	if p == nil || p.Privileges == nil {
		return false
	}
	if IsAdmin(p) {
		return true
	}
	return p.Privileges[priv] == 1
}

// IsAdmin 检查主体是否为管理员（API 密钥不可担任管理员）
func IsAdmin(p *model.Principal) bool {
	return p != nil && !p.IsAPIKey && p.Privileges != nil && p.Privileges["admin"] == 1
}

// HasCategoryPrivilege 检查主体是否有权访问指定分类（若开启 cat_limit 则校验 cat_<id>）
func HasCategoryPrivilege(p *model.Principal, categoryID string) bool {
	if p == nil || p.Privileges == nil {
		return false
	}
	if IsAdmin(p) {
		return true
	}
	if p.Privileges["cat_limit"] != 1 {
		return true
	}
	return p.Privileges["cat_"+categoryID] == 1
}

// AllowedCategories 返回主体允许访问的分类集合；返回 nil 表示不限制（管理员或未启用 cat_limit）
func AllowedCategories(p *model.Principal) map[string]bool {
	if p == nil || p.Privileges == nil {
		return map[string]bool{}
	}
	if IsAdmin(p) || p.Privileges["cat_limit"] != 1 {
		return nil
	}
	allowed := map[string]bool{}
	for k, v := range p.Privileges {
		if v == 1 && strings.HasPrefix(k, "cat_") && k != "cat_limit" {
			allowed[strings.TrimPrefix(k, "cat_")] = true
		}
	}
	return allowed
}
