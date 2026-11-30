package server

import (
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"cronicle-go/internal/auth"
	"cronicle-go/internal/model"
	"cronicle-go/internal/storage"
)

var (
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9\.\-]+$`)
)

func isValidEmail(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	for _, r := range trimmed {
		if unicode.IsSpace(r) {
			return false
		}
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return false
	}
	at := strings.IndexByte(trimmed, '@')
	if at <= 0 || at >= len(trimmed)-1 {
		return false
	}
	return true
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"code":     0,
		"version":  AppVersion,
		"hostname": s.engine.Hostname(),
	})
}

func (s *Server) handleAppConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"code":     0,
		"version":  AppVersion,
		"hostname": s.engine.Hostname(),
		"config": map[string]any{
			"name":                    "Cronicle",
			"free_accounts":           s.cfg.FreeAccounts,
			"allow_password_recovery": s.cfg.AllowPasswordRecovery,
			"job_memory_max":          s.cfg.JobMemoryMax,
			"default_privileges":      s.cfg.DefaultPrivileges,
			"privilege_list": []map[string]string{
				{"id": "admin", "title": "Administrator"},
				{"id": "create_events", "title": "Create Events"},
				{"id": "edit_events", "title": "Edit Events"},
				{"id": "delete_events", "title": "Delete Events"},
				{"id": "run_events", "title": "Run Events"},
				{"id": "abort_events", "title": "Abort Events"},
				{"id": "state_update", "title": "Toggle Scheduler"},
			},
		},
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, 400, "请输入用户名和密码")
		return
	}

	sess, user, err := s.authMgr.Login(req.Username, req.Password, clientIP(r), r.UserAgent())
	if err != nil {
		writeError(w, http.StatusUnauthorized, 401, err.Error())
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    sess.ID,
		Path:     "/",
		Expires:  time.Unix(sess.ExpiresAt, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	p := &model.Principal{
		Username:   user.Username,
		FullName:   user.FullName,
		Email:      user.Email,
		Privileges: user.Privileges,
	}
	s.recordActivity("user_login", "User logged in: "+user.Username, p, r, map[string]any{
		"user": map[string]any{"username": user.Username, "full_name": user.FullName},
	})

	snapshot := s.buildBootstrapSnapshot(p)
	writeJSON(w, http.StatusOK, map[string]any{
		"code":       0,
		"session_id": sess.ID,
		"user":       user,
		"bootstrap":  snapshot,
	})
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.FreeAccounts {
		writeError(w, http.StatusForbidden, 403, "当前系统未开放自助注册")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
		Email    string `json:"email"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	if !usernameRe.MatchString(req.Username) {
		writeError(w, http.StatusBadRequest, 400, "用户名仅支持字母、数字、点号与连字符")
		return
	}
	if len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, 400, "密码长度至少需要 6 位")
		return
	}
	if !isValidEmail(req.Email) {
		writeError(w, http.StatusBadRequest, 400, "邮箱格式不正确")
		return
	}
	if strings.TrimSpace(req.FullName) == "" {
		req.FullName = req.Username
	}
	if _, err := s.store.GetUser(req.Username); err == nil {
		writeError(w, http.StatusConflict, 409, "用户名已存在")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, "密码加密失败")
		return
	}
	privs := map[string]int{}
	for k, v := range s.cfg.DefaultPrivileges {
		if k == "admin" {
			continue
		}
		privs[k] = v
	}
	privs["admin"] = 0
	user := &model.User{
		Username:   req.Username,
		Password:   hash,
		FullName:   strings.TrimSpace(req.FullName),
		Email:      strings.TrimSpace(req.Email),
		Active:     true,
		Privileges: privs,
	}
	if err := s.store.CreateUser(user); err != nil {
		writeError(w, http.StatusInternalServerError, 500, "创建用户失败: "+err.Error())
		return
	}
	s.recordActivity("user_create", "New user registered: "+user.Username, nil, r, map[string]any{
		"user": map[string]any{"username": user.Username, "full_name": user.FullName},
	})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "user": user})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	_, sess, err := s.authMgr.AuthenticateRequest(r)
	if err == nil && sess != nil {
		_ = s.store.DeleteSession(sess.ID)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

func (s *Server) handleMe(w http.ResponseWriter, _ *http.Request, p *model.Principal, sess *model.Session) {
	var user *model.User
	if !p.IsAPIKey {
		user, _ = s.store.GetUser(p.Username)
	}
	sessionID := ""
	if sess != nil {
		sessionID = sess.ID
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"code":       0,
		"session_id": sessionID,
		"user":       user,
		"bootstrap":  s.buildBootstrapSnapshot(p),
	})
}

func (s *Server) buildBootstrapSnapshot(p *model.Principal) map[string]any {
	cats, _ := s.store.ListCategories()
	plugs, _ := s.store.ListPlugins()
	allEvents, _ := s.store.ListEvents()
	allowedCats := auth.AllowedCategories(p)

	var visibleEvents []model.Event
	for _, ev := range allEvents {
		if allowedCats == nil || allowedCats[ev.Category] {
			visibleEvents = append(visibleEvents, ev)
		}
	}
	if visibleEvents == nil {
		visibleEvents = []model.Event{}
	}

	activeJobs := map[string]*model.Job{}
	for id, j := range s.engine.GetActiveJobs() {
		if allowedCats == nil || allowedCats[j.Category] {
			activeJobs[id] = j
		}
	}

	return map[string]any{
		"epoch":       time.Now().Unix(),
		"hostname":    s.engine.Hostname(),
		"state":       s.engine.GetState(),
		"categories":  nonNilSlice(cats),
		"plugins":     nonNilSlice(plugs),
		"schedule":    visibleEvents,
		"active_jobs": activeJobs,
		"event_queue": s.engine.GetQueueCounts(),
	}
}

func (s *Server) resolveUpdatedUsername(oldUsername, rawNew string) (string, int, string) {
	newName := strings.ToLower(strings.TrimSpace(rawNew))
	if !usernameRe.MatchString(newName) {
		return "", http.StatusBadRequest, "用户名仅支持字母、数字、点号与连字符"
	}
	if newName != oldUsername {
		if _, err := s.store.GetUser(newName); err == nil {
			return "", http.StatusConflict, "用户名已存在"
		}
	}
	return newName, 0, ""
}

func (s *Server) handleUpdateAccount(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if p.IsAPIKey {
		writeError(w, http.StatusBadRequest, 400, "API Key 无法修改个人账户")
		return
	}
	var req struct {
		Username    string `json:"username"`
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
		FullName    string `json:"full_name"`
		Email       string `json:"email"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	user, err := s.store.GetUser(p.Username)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "用户不存在")
		return
	}
	if !auth.VerifyPassword(user.Password, req.OldPassword) {
		writeError(w, http.StatusForbidden, 403, "当前密码不正确")
		return
	}
	oldUsername := user.Username
	if strings.TrimSpace(req.Username) != "" {
		newUsername, status, msg := s.resolveUpdatedUsername(oldUsername, req.Username)
		if status != 0 {
			writeError(w, status, status, msg)
			return
		}
		user.Username = newUsername
	}
	if strings.TrimSpace(req.FullName) != "" {
		user.FullName = strings.TrimSpace(req.FullName)
	}
	if strings.TrimSpace(req.Email) != "" {
		if !isValidEmail(req.Email) {
			writeError(w, http.StatusBadRequest, 400, "邮箱格式无效")
			return
		}
		user.Email = strings.TrimSpace(req.Email)
	}
	if req.NewPassword != "" {
		if len(req.NewPassword) < 6 {
			writeError(w, http.StatusBadRequest, 400, "新密码至少需要 6 位")
			return
		}
		hash, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			writeError(w, http.StatusInternalServerError, 500, "密码加密失败")
			return
		}
		user.Password = hash
	}
	if err := s.store.UpdateUserWithRename(oldUsername, user); err != nil {
		if errors.Is(err, storage.ErrConflict) {
			writeError(w, http.StatusConflict, 409, "用户名已存在")
			return
		}
		writeError(w, http.StatusInternalServerError, 500, "更新账户失败")
		return
	}
	p.Username = user.Username
	desc := "Account updated: " + user.Username
	if oldUsername != user.Username {
		desc = "Account updated: " + oldUsername + " -> " + user.Username
	}
	s.recordActivity("user_update", desc, p, r, nil)
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "user": user})
}

func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if p.IsAPIKey {
		writeError(w, http.StatusBadRequest, 400, "API Key 无法注销账户")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	_ = decodeJSONBody(r, &req)
	user, err := s.store.GetUser(p.Username)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "用户不存在")
		return
	}
	if user.Privileges["admin"] == 1 {
		writeError(w, http.StatusBadRequest, 400, "系统唯一管理员账号不允许注销")
		return
	}
	if req.Password != "" && !auth.VerifyPassword(user.Password, req.Password) {
		writeError(w, http.StatusForbidden, 403, "密码不正确")
		return
	}
	if err := s.store.DeleteUser(user.Username); err != nil {
		writeError(w, http.StatusInternalServerError, 500, "注销失败")
		return
	}
	s.recordActivity("user_delete", "User deleted own account: "+user.Username, p, r, nil)
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

// --- Users Admin ---

func (s *Server) handleUserExists(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.FreeAccounts {
		if _, _, err := s.authMgr.AuthenticateRequest(r); err != nil {
			writeError(w, http.StatusUnauthorized, 401, "Unauthorized")
			return
		}
	}
	uname := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("username")))
	if uname == "" {
		writeError(w, http.StatusBadRequest, 400, "缺少 username 参数")
		return
	}
	_, err := s.store.GetUser(uname)
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "exists": err == nil})
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request, _ *model.Principal, _ *model.Session) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	users, total, err := s.store.ListUsers(offset, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "rows": nonNilSlice(users), "total": total})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	var req struct {
		Username   string         `json:"username"`
		Password   string         `json:"password"`
		FullName   string         `json:"full_name"`
		Email      string         `json:"email"`
		Active     *bool          `json:"active"`
		Privileges map[string]int `json:"privileges"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	if !usernameRe.MatchString(req.Username) {
		writeError(w, http.StatusBadRequest, 400, "用户名格式不正确")
		return
	}
	if len(req.Password) < 4 {
		writeError(w, http.StatusBadRequest, 400, "密码不能为空且不少于 4 位")
		return
	}
	if !isValidEmail(req.Email) {
		writeError(w, http.StatusBadRequest, 400, "邮箱格式无效")
		return
	}
	if _, err := s.store.GetUser(req.Username); err == nil {
		writeError(w, http.StatusConflict, 409, "用户名已存在")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, "密码加密失败")
		return
	}
	privs := map[string]int{}
	for k, v := range req.Privileges {
		privs[k] = v
	}
	if privs["admin"] == 1 {
		hasAdmin, err := s.store.HasOtherAdmin("")
		if err != nil {
			writeError(w, http.StatusInternalServerError, 500, "校验管理员状态失败")
			return
		}
		if hasAdmin {
			writeError(w, http.StatusBadRequest, 400, "系统仅允许存在一个管理员账号")
			return
		}
	} else {
		privs["admin"] = 0
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	u := &model.User{
		Username:   req.Username,
		Password:   hash,
		FullName:   strings.TrimSpace(req.FullName),
		Email:      strings.TrimSpace(req.Email),
		Active:     active,
		Privileges: privs,
	}
	if u.FullName == "" {
		u.FullName = u.Username
	}
	if err := s.store.CreateUser(u); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("user_create", "User created: "+u.Username, p, r, map[string]any{"username": u.Username, "full_name": u.FullName})
	s.engine.BroadcastDataChange("users", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "user": u})
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	target := strings.ToLower(strings.TrimSpace(r.PathValue("username")))
	u, err := s.store.GetUser(target)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "用户不存在")
		return
	}
	var req struct {
		Username   *string        `json:"username"`
		Password   string         `json:"password"`
		FullName   *string        `json:"full_name"`
		Email      *string        `json:"email"`
		Active     *bool          `json:"active"`
		Privileges map[string]int `json:"privileges"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if req.Username != nil {
		if strings.TrimSpace(*req.Username) == "" {
			writeError(w, http.StatusBadRequest, 400, "用户名不能为空")
			return
		}
		newUsername, status, msg := s.resolveUpdatedUsername(target, *req.Username)
		if status != 0 {
			writeError(w, status, status, msg)
			return
		}
		u.Username = newUsername
	}
	if req.FullName != nil {
		u.FullName = strings.TrimSpace(*req.FullName)
	}
	if req.Email != nil {
		if !isValidEmail(*req.Email) {
			writeError(w, http.StatusBadRequest, 400, "邮箱格式无效")
			return
		}
		u.Email = strings.TrimSpace(*req.Email)
	}
	wasAdmin := u.Privileges["admin"] == 1
	if req.Active != nil {
		if wasAdmin && !*req.Active {
			writeError(w, http.StatusBadRequest, 400, "系统唯一管理员账号不允许停用")
			return
		}
		u.Active = *req.Active
	}
	if req.Privileges != nil {
		nextPrivs := map[string]int{}
		for k, v := range req.Privileges {
			nextPrivs[k] = v
		}
		willAdmin := nextPrivs["admin"] == 1
		if wasAdmin && !willAdmin {
			writeError(w, http.StatusBadRequest, 400, "系统唯一管理员不可取消管理员身份")
			return
		}
		if !wasAdmin && willAdmin {
			hasAdmin, err := s.store.HasOtherAdmin(target)
			if err != nil {
				writeError(w, http.StatusInternalServerError, 500, "校验管理员状态失败")
				return
			}
			if hasAdmin {
				writeError(w, http.StatusBadRequest, 400, "系统仅允许存在一个管理员账号")
				return
			}
		}
		if wasAdmin {
			nextPrivs["admin"] = 1
		} else {
			nextPrivs["admin"] = 0
		}
		u.Privileges = nextPrivs
	}
	if req.Password != "" {
		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, 500, "密码加密失败")
			return
		}
		u.Password = hash
	}
	if err := s.store.UpdateUserWithRename(target, u); err != nil {
		if errors.Is(err, storage.ErrConflict) {
			writeError(w, http.StatusConflict, 409, "用户名已存在")
			return
		}
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	if !p.IsAPIKey && p.Username == target {
		p.Username = u.Username
	}
	desc := "User updated: " + u.Username
	if target != u.Username {
		desc = "User updated: " + target + " -> " + u.Username
	}
	s.recordActivity("user_update", desc, p, r, map[string]any{"username": u.Username, "full_name": u.FullName})
	s.engine.BroadcastDataChange("users", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "user": u})
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	target := strings.ToLower(strings.TrimSpace(r.PathValue("username")))
	if !p.IsAPIKey && p.Username == target {
		writeError(w, http.StatusBadRequest, 400, "无法在管理员界面删除当前登录账号自身")
		return
	}
	targetUser, err := s.store.GetUser(target)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "用户不存在")
		return
	}
	if targetUser.Privileges["admin"] == 1 {
		writeError(w, http.StatusBadRequest, 400, "系统唯一管理员账号不允许删除")
		return
	}
	if err := s.store.DeleteUser(target); err != nil {
		writeError(w, http.StatusNotFound, 404, "用户不存在")
		return
	}
	s.recordActivity("user_delete", "User deleted: "+target, p, r, map[string]any{"username": target})
	s.engine.BroadcastDataChange("users", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

func nonNilSlice[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}
