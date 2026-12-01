package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strings"
	"time"

	"cronicle-go/internal/auth"
	"cronicle-go/internal/config"
	"cronicle-go/internal/model"
	"cronicle-go/internal/scheduler"
	"cronicle-go/internal/storage"
)

// AppVersion 可在发布构建时通过 -ldflags "-X cronicle-go/internal/server.AppVersion=..." 注入
var AppVersion = "1.0.0-go"

// Server 封装 HTTP/HTTPS 服务端、REST API 路由、WebSocket 与内嵌前端静态资源托管
type Server struct {
	cfg        *config.Config
	store      *storage.Store
	authMgr    *auth.Manager
	engine     *scheduler.Engine
	wsHub      *WSHub
	frontendFS fs.FS
	httpServer *http.Server
}

func New(cfg *config.Config, store *storage.Store, authMgr *auth.Manager, engine *scheduler.Engine, wsHub *WSHub, frontendFS fs.FS) *Server {
	s := &Server{
		cfg:        cfg,
		store:      store,
		authMgr:    authMgr,
		engine:     engine,
		wsHub:      wsHub,
		frontendFS: frontendFS,
	}

	mux := http.NewServeMux()
	s.registerRoutes(mux)

	s.httpServer = &http.Server{
		Handler:           s.corsMiddleware(s.securityHeadersMiddleware(mux)),
		ReadHeaderTimeout: 15 * time.Second,
	}
	return s
}

func (s *Server) ListenAndServe(ln net.Listener) error {
	if s.cfg.TLSEnabled {
		return s.httpServer.ServeTLS(ln, s.cfg.TLSCertFile, s.cfg.TLSKeyFile)
	}
	return s.httpServer.Serve(ln)
}

func (s *Server) Handler() http.Handler {
	return s.httpServer.Handler
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) registerRoutes(mux *http.ServeMux) {
	// 健康检查与公共配置
	mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/app/config", s.handleAppConfig)

	// 认证与会话
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/v1/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/v1/auth/me", s.requireAuth(s.handleMe))

	// 个人账号
	mux.HandleFunc("PUT /api/v1/account", s.requireAuth(s.handleUpdateAccount))
	mux.HandleFunc("DELETE /api/v1/account", s.requireAuth(s.handleDeleteAccount))

	// 用户管理
	mux.HandleFunc("GET /api/v1/users/exists", s.handleUserExists)
	mux.HandleFunc("GET /api/v1/users", s.requireAdmin(s.handleListUsers))
	mux.HandleFunc("POST /api/v1/users", s.requireAdmin(s.handleCreateUser))
	mux.HandleFunc("PUT /api/v1/users/{username}", s.requireAdmin(s.handleUpdateUser))
	mux.HandleFunc("DELETE /api/v1/users/{username}", s.requireAdmin(s.handleDeleteUser))

	// API Keys（允许已登录用户管理自己的密钥，禁止通过 API 密钥自身管理）
	mux.HandleFunc("GET /api/v1/api-keys", s.requireAuth(s.handleListAPIKeys))
	mux.HandleFunc("POST /api/v1/api-keys", s.requireAuth(s.handleCreateAPIKey))
	mux.HandleFunc("PUT /api/v1/api-keys/{id}", s.requireAuth(s.handleUpdateAPIKey))
	mux.HandleFunc("DELETE /api/v1/api-keys/{id}", s.requireAuth(s.handleDeleteAPIKey))

	// 分类管理
	mux.HandleFunc("GET /api/v1/categories", s.requireAuth(s.handleListCategories))
	mux.HandleFunc("POST /api/v1/categories", s.requireAdmin(s.handleCreateCategory))
	mux.HandleFunc("PUT /api/v1/categories/{id}", s.requireAdmin(s.handleUpdateCategory))
	mux.HandleFunc("DELETE /api/v1/categories/{id}", s.requireAdmin(s.handleDeleteCategory))

	// 插件管理
	mux.HandleFunc("GET /api/v1/plugins", s.requireAuth(s.handleListPlugins))
	mux.HandleFunc("POST /api/v1/plugins", s.requireAdmin(s.handleCreatePlugin))
	mux.HandleFunc("PUT /api/v1/plugins/{id}", s.requireAdmin(s.handleUpdatePlugin))
	mux.HandleFunc("DELETE /api/v1/plugins/{id}", s.requireAdmin(s.handleDeletePlugin))

	// 事件与调度
	mux.HandleFunc("GET /api/v1/events", s.requireAuth(s.handleListEvents))
	mux.HandleFunc("POST /api/v1/events", s.requireAuth(s.handleCreateEvent))
	mux.HandleFunc("GET /api/v1/events/{id}", s.requireAuth(s.handleGetEvent))
	mux.HandleFunc("PUT /api/v1/events/{id}", s.requireAuth(s.handleUpdateEvent))
	mux.HandleFunc("DELETE /api/v1/events/{id}", s.requireAuth(s.handleDeleteEvent))
	mux.HandleFunc("POST /api/v1/events/{id}/run", s.requireAuth(s.handleRunEvent))
	mux.HandleFunc("POST /api/v1/events/{id}/flush-queue", s.requireAuth(s.handleFlushEventQueue))
	mux.HandleFunc("GET /api/v1/events/{id}/history", s.requireAuth(s.handleEventHistory))
	mux.HandleFunc("POST /api/v1/crontab/parse", s.requireAuth(s.handleParseCrontab))

	// 作业与日志
	mux.HandleFunc("GET /api/v1/jobs/active", s.requireAuth(s.handleListActiveJobs))
	mux.HandleFunc("GET /api/v1/jobs/history", s.requireAuth(s.handleListJobHistory))
	mux.HandleFunc("GET /api/v1/jobs/{id}", s.requireAuth(s.handleGetJob))
	mux.HandleFunc("PUT /api/v1/jobs/{id}", s.requireAuth(s.handleUpdateJob))
	mux.HandleFunc("POST /api/v1/jobs/{id}/abort", s.requireAuth(s.handleAbortJob))
	mux.HandleFunc("DELETE /api/v1/jobs/{id}", s.requireAdmin(s.handleDeleteJob))
	mux.HandleFunc("GET /api/v1/jobs/{id}/log", s.handleGetJobLog)

	// 系统与活动日志
	mux.HandleFunc("GET /api/v1/system/state", s.requireAuth(s.handleGetState))
	mux.HandleFunc("PUT /api/v1/system/state", s.requireAuth(s.handleUpdateState))
	mux.HandleFunc("GET /api/v1/system/activity", s.requireAdmin(s.handleListActivity))
	mux.HandleFunc("GET /api/v1/system/status", s.requireAuth(s.handleSystemStatus))

	// 原生 WebSocket
	mux.HandleFunc("GET /ws", s.wsHub.HandleWS)

	// 内嵌前端 SPA 静态资源托管
	mux.HandleFunc("/", s.handleSPA)
}

func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/ws" {
		writeError(w, http.StatusNotFound, 404, "API endpoint not found")
		return
	}
	if s.frontendFS == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"code":    0,
			"message": "Cronicle Go API is running (frontend assets not embedded yet)",
		})
		return
	}

	reqPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if reqPath == "" {
		reqPath = "index.html"
	}

	// 若路径对应真实静态资源存在，则直接返回；否则回退 index.html 支撑前端路由
	if info, err := fs.Stat(s.frontendFS, reqPath); err == nil && !info.IsDir() {
		http.FileServer(http.FS(s.frontendFS)).ServeHTTP(w, r)
		return
	}

	indexBytes, err := fs.ReadFile(s.frontendFS, "index.html")
	if err != nil {
		http.Error(w, "Frontend index.html not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(indexBytes)
}

// --- 中间件与响应辅助 ---

type authedHandler func(w http.ResponseWriter, r *http.Request, p *model.Principal, sess *model.Session)

func (s *Server) requireAuth(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, sess, err := s.authMgr.AuthenticateRequest(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, 401, err.Error())
			return
		}
		next(w, r, p, sess)
	}
}

func (s *Server) requireAdmin(next authedHandler) http.HandlerFunc {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request, p *model.Principal, sess *model.Session) {
		if p.IsAPIKey {
			writeError(w, http.StatusForbidden, 403, "管理员操作仅支持管理员登录会话，不支持 API 密钥")
			return
		}
		if !auth.IsAdmin(p) {
			writeError(w, http.StatusForbidden, 403, "需要管理员权限")
			return
		}
		next(w, r, p, sess)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Session-ID, X-API-Key")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, httpStatus int, code int, msg string) {
	writeJSON(w, httpStatus, map[string]any{
		"code":        code,
		"message":     msg,
		"description": msg,
	})
}

func decodeJSONBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func (s *Server) recordActivity(action, desc string, p *model.Principal, r *http.Request, data map[string]any) {
	act := &model.Activity{
		Action:      action,
		Epoch:       time.Now().Unix(),
		IP:          clientIP(r),
		Description: desc,
		Data:        data,
	}
	if p != nil {
		if p.IsAPIKey {
			act.APIKey = p.APIKey
			act.APITitle = p.APIKeyName
		} else {
			act.Username = p.Username
		}
	}
	_ = s.store.AddActivity(act)
}
