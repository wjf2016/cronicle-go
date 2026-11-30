package server

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"cronicle-go/internal/auth"
	"cronicle-go/internal/model"
)

var idSanitizeRe = regexp.MustCompile(`[^a-zA-Z0-9_]+`)

// --- API Keys ---

func sanitizeAPIKeyPrivileges(p *model.Principal, raw map[string]int) (map[string]int, int, string) {
	if raw == nil {
		return map[string]int{}, 0, ""
	}
	if raw["admin"] == 1 {
		return nil, http.StatusBadRequest, "API 密钥不允许授予管理员权限"
	}
	isAdmin := auth.IsAdmin(p)
	out := map[string]int{}
	for k, v := range raw {
		if k == "admin" || v != 1 {
			continue
		}
		if !isAdmin && !auth.HasPrivilege(p, k) {
			return nil, http.StatusForbidden, "无法为 API 密钥分配当前账号未拥有的权限: " + k
		}
		out[k] = 1
	}
	return out, 0, ""
}

func (s *Server) handleListAPIKeys(w http.ResponseWriter, _ *http.Request, p *model.Principal, _ *model.Session) {
	if p.IsAPIKey {
		writeError(w, http.StatusForbidden, 403, "API 密钥管理仅支持登录会话，不支持使用 API 密钥调用")
		return
	}
	var (
		items []model.APIKey
		err   error
	)
	if auth.IsAdmin(p) {
		items, err = s.store.ListAPIKeys()
	} else {
		items, err = s.store.ListAPIKeysByUsername(p.Username)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "rows": nonNilSlice(items)})
}

func (s *Server) handleCreateAPIKey(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if p.IsAPIKey {
		writeError(w, http.StatusForbidden, 403, "API 密钥管理仅支持登录会话，不支持使用 API 密钥调用")
		return
	}
	var req model.APIKey
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Key) == "" {
		writeError(w, http.StatusBadRequest, 400, "请提供应用标题与 API Key")
		return
	}
	if strings.ContainsAny(req.Title, "<>") || strings.ContainsAny(req.Description, "<>") {
		writeError(w, http.StatusBadRequest, 400, "标题或描述不能包含 HTML 元字符")
		return
	}
	if _, err := s.store.GetAPIKeyBySecret(req.Key); err == nil {
		writeError(w, http.StatusConflict, 409, "该 API Key 已存在")
		return
	}
	privs, status, msg := sanitizeAPIKeyPrivileges(p, req.Privileges)
	if status != 0 {
		writeError(w, status, status, msg)
		return
	}
	req.Privileges = privs
	req.Username = p.Username
	if err := s.store.CreateAPIKey(&req); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("apikey_create", "Created API key: "+req.Title, p, r, map[string]any{"id": req.ID, "title": req.Title})
	s.engine.BroadcastDataChange("api_keys", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "id": req.ID, "api_key": req})
}

func (s *Server) handleUpdateAPIKey(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if p.IsAPIKey {
		writeError(w, http.StatusForbidden, 403, "API 密钥管理仅支持登录会话，不支持使用 API 密钥调用")
		return
	}
	id := r.PathValue("id")
	existing, err := s.store.GetAPIKeyByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "未找到指定 API Key")
		return
	}
	if !auth.IsAdmin(p) && existing.Username != p.Username {
		writeError(w, http.StatusForbidden, 403, "无权修改他人的 API 密钥")
		return
	}
	var req struct {
		Key         *string        `json:"key"`
		Title       *string        `json:"title"`
		Description *string        `json:"description"`
		Active      *bool          `json:"active"`
		Privileges  map[string]int `json:"privileges"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if req.Key != nil {
		trimmedKey := strings.TrimSpace(*req.Key)
		if trimmedKey == "" {
			writeError(w, http.StatusBadRequest, 400, "API Key 不能为空")
			return
		}
		if trimmedKey != existing.Key {
			if _, err := s.store.GetAPIKeyBySecret(trimmedKey); err == nil {
				writeError(w, http.StatusConflict, 409, "该 API Key 已存在")
				return
			}
		}
		existing.Key = trimmedKey
	}
	if req.Title != nil {
		if strings.ContainsAny(*req.Title, "<>") {
			writeError(w, http.StatusBadRequest, 400, "标题不能包含 HTML 元字符")
			return
		}
		existing.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Active != nil {
		existing.Active = *req.Active
	}
	if req.Privileges != nil {
		privs, status, msg := sanitizeAPIKeyPrivileges(p, req.Privileges)
		if status != 0 {
			writeError(w, status, status, msg)
			return
		}
		existing.Privileges = privs
	}
	if err := s.store.UpdateAPIKey(existing); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("apikey_update", "Updated API key: "+existing.Title, p, r, map[string]any{"id": existing.ID, "title": existing.Title})
	s.engine.BroadcastDataChange("api_keys", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "api_key": existing})
}

func (s *Server) handleDeleteAPIKey(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	if p.IsAPIKey {
		writeError(w, http.StatusForbidden, 403, "API 密钥管理仅支持登录会话，不支持使用 API 密钥调用")
		return
	}
	id := r.PathValue("id")
	existing, err := s.store.GetAPIKeyByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "未找到指定 API Key")
		return
	}
	if !auth.IsAdmin(p) && existing.Username != p.Username {
		writeError(w, http.StatusForbidden, 403, "无权删除他人的 API 密钥")
		return
	}
	if err := s.store.DeleteAPIKey(id); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("apikey_delete", "Deleted API key: "+existing.Title, p, r, map[string]any{"id": existing.ID, "title": existing.Title})
	s.engine.BroadcastDataChange("api_keys", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

// --- Categories ---

func (s *Server) handleListCategories(w http.ResponseWriter, _ *http.Request, _ *model.Principal, _ *model.Session) {
	items, err := s.store.ListCategories()
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "rows": nonNilSlice(items)})
}

func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	var cat model.Category
	if err := decodeJSONBody(r, &cat); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if strings.TrimSpace(cat.Title) == "" {
		writeError(w, http.StatusBadRequest, 400, "分类标题不能为空")
		return
	}
	if strings.ContainsAny(cat.Title, "<>") || strings.ContainsAny(cat.Description, "<>") {
		writeError(w, http.StatusBadRequest, 400, "标题或描述不能包含 HTML 元字符")
		return
	}
	if cat.ID != "" {
		cat.ID = strings.ToLower(idSanitizeRe.ReplaceAllString(cat.ID, ""))
	}
	if p.IsAPIKey {
		cat.APIKey = p.APIKey
	} else {
		cat.Username = p.Username
	}
	if err := s.store.CreateCategory(&cat); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("cat_create", "Created category: "+cat.Title, p, r, map[string]any{"id": cat.ID, "title": cat.Title})
	cats, _ := s.store.ListCategories()
	s.engine.BroadcastDataChange("categories", nonNilSlice(cats))
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "id": cat.ID, "category": cat})
}

func (s *Server) handleUpdateCategory(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	id := r.PathValue("id")
	cat, err := s.store.GetCategory(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "分类不存在")
		return
	}
	var req struct {
		Title         *string `json:"title"`
		Description   *string `json:"description"`
		Enabled       *bool   `json:"enabled"`
		MaxChildren   *int    `json:"max_children"`
		NotifySuccess *string `json:"notify_success"`
		NotifyFail    *string `json:"notify_fail"`
		WebHook       *string `json:"web_hook"`
		CPULimit      *int    `json:"cpu_limit"`
		CPUSustain    *int    `json:"cpu_sustain"`
		MemoryLimit   *int64  `json:"memory_limit"`
		MemorySustain *int    `json:"memory_sustain"`
		LogMaxSize    *int64  `json:"log_max_size"`
		Color         *string `json:"color"`
		AbortJobs     bool    `json:"abort_jobs"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	wasDisabled := !cat.Enabled
	if req.Title != nil {
		cat.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		cat.Description = *req.Description
	}
	if req.Enabled != nil {
		cat.Enabled = *req.Enabled
	}
	if req.MaxChildren != nil {
		cat.MaxChildren = *req.MaxChildren
	}
	if req.NotifySuccess != nil {
		cat.NotifySuccess = *req.NotifySuccess
	}
	if req.NotifyFail != nil {
		cat.NotifyFail = *req.NotifyFail
	}
	if req.WebHook != nil {
		cat.WebHook = *req.WebHook
	}
	if req.CPULimit != nil {
		cat.CPULimit = *req.CPULimit
	}
	if req.CPUSustain != nil {
		cat.CPUSustain = *req.CPUSustain
	}
	if req.MemoryLimit != nil {
		cat.MemoryLimit = *req.MemoryLimit
	}
	if req.MemorySustain != nil {
		cat.MemorySustain = *req.MemorySustain
	}
	if req.LogMaxSize != nil {
		cat.LogMaxSize = *req.LogMaxSize
	}
	if req.Color != nil {
		cat.Color = *req.Color
	}

	if err := s.store.UpdateCategory(cat); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("cat_update", "Updated category: "+cat.Title, p, r, map[string]any{"id": cat.ID, "title": cat.Title})
	cats, _ := s.store.ListCategories()
	s.engine.BroadcastDataChange("categories", nonNilSlice(cats))

	if !cat.Enabled && req.AbortJobs {
		for jobID, job := range s.engine.GetActiveJobs() {
			if job.Category == cat.ID && !job.Detached {
				s.engine.AbortJob(jobID, "Category '"+cat.Title+"' has been disabled.", false)
			}
		}
	}
	if wasDisabled && cat.Enabled {
		go s.engine.SchedulerMinuteTick(time.Now().Truncate(time.Minute), true)
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "category": cat})
}

func (s *Server) handleDeleteCategory(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	id := r.PathValue("id")
	cat, err := s.store.GetCategory(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "分类不存在")
		return
	}
	if err := s.store.DeleteCategory(id); err != nil {
		writeError(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	s.recordActivity("cat_delete", "Deleted category: "+cat.Title, p, r, map[string]any{"id": cat.ID, "title": cat.Title})
	cats, _ := s.store.ListCategories()
	s.engine.BroadcastDataChange("categories", nonNilSlice(cats))
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}

// --- Plugins ---

func (s *Server) handleListPlugins(w http.ResponseWriter, _ *http.Request, _ *model.Principal, _ *model.Session) {
	items, err := s.store.ListPlugins()
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "rows": nonNilSlice(items)})
}

func (s *Server) handleCreatePlugin(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	var plug model.Plugin
	if err := decodeJSONBody(r, &plug); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if strings.TrimSpace(plug.Title) == "" || strings.TrimSpace(plug.Command) == "" {
		writeError(w, http.StatusBadRequest, 400, "插件名称与执行命令不能为空")
		return
	}
	if strings.ContainsAny(plug.Title, "<>") {
		writeError(w, http.StatusBadRequest, 400, "插件名称不能包含 HTML 元字符")
		return
	}
	plug.Builtin = false
	if plug.ID != "" {
		plug.ID = strings.ToLower(idSanitizeRe.ReplaceAllString(plug.ID, ""))
	}
	if p.IsAPIKey {
		plug.APIKey = p.APIKey
	} else {
		plug.Username = p.Username
	}
	if err := s.store.CreatePlugin(&plug); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("plugin_create", "Created plugin: "+plug.Title, p, r, map[string]any{"id": plug.ID, "title": plug.Title})
	plugs, _ := s.store.ListPlugins()
	s.engine.BroadcastDataChange("plugins", nonNilSlice(plugs))
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "id": plug.ID, "plugin": plug})
}

func (s *Server) handleUpdatePlugin(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	id := r.PathValue("id")
	plug, err := s.store.GetPlugin(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "插件不存在")
		return
	}
	if plug.Builtin {
		writeError(w, http.StatusBadRequest, 400, "内置插件为只读，不允许修改")
		return
	}
	var req struct {
		Title     *string             `json:"title"`
		Enabled   *bool               `json:"enabled"`
		Command   *string             `json:"command"`
		Params    []model.PluginParam `json:"params"`
		Cwd       *string             `json:"cwd"`
		UID       *string             `json:"uid"`
		GID       *string             `json:"gid"`
		AbortJobs bool                `json:"abort_jobs"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "请求 JSON 无效")
		return
	}
	if req.Title != nil {
		trimmedTitle := strings.TrimSpace(*req.Title)
		if trimmedTitle == "" {
			writeError(w, http.StatusBadRequest, 400, "插件名称不能为空")
			return
		}
		if strings.ContainsAny(trimmedTitle, "<>") {
			writeError(w, http.StatusBadRequest, 400, "插件名称不能包含 HTML 元字符")
			return
		}
		plug.Title = trimmedTitle
	}
	if req.Enabled != nil {
		plug.Enabled = *req.Enabled
	}
	if req.Command != nil {
		plug.Command = strings.TrimSpace(*req.Command)
	}
	if req.Params != nil {
		plug.Params = req.Params
	}
	if req.Cwd != nil {
		plug.Cwd = *req.Cwd
	}
	if req.UID != nil {
		plug.UID = *req.UID
	}
	if req.GID != nil {
		plug.GID = *req.GID
	}

	if err := s.store.UpdatePlugin(plug); err != nil {
		writeError(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	s.recordActivity("plugin_update", "Updated plugin: "+plug.Title, p, r, map[string]any{"id": plug.ID, "title": plug.Title})
	plugs, _ := s.store.ListPlugins()
	s.engine.BroadcastDataChange("plugins", nonNilSlice(plugs))

	if !plug.Enabled && req.AbortJobs {
		for jobID, job := range s.engine.GetActiveJobs() {
			if job.Plugin == plug.ID && !job.Detached {
				s.engine.AbortJob(jobID, "Plugin '"+plug.Title+"' has been disabled.", false)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "plugin": plug})
}

func (s *Server) handleDeletePlugin(w http.ResponseWriter, r *http.Request, p *model.Principal, _ *model.Session) {
	id := r.PathValue("id")
	plug, err := s.store.GetPlugin(id)
	if err != nil {
		writeError(w, http.StatusNotFound, 404, "插件不存在")
		return
	}
	if plug.Builtin {
		writeError(w, http.StatusBadRequest, 400, "内置插件为只读，不允许删除")
		return
	}
	if err := s.store.DeletePlugin(id); err != nil {
		writeError(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	s.recordActivity("plugin_delete", "Deleted plugin: "+plug.Title, p, r, map[string]any{"id": plug.ID, "title": plug.Title})
	plugs, _ := s.store.ListPlugins()
	s.engine.BroadcastDataChange("plugins", nonNilSlice(plugs))
	writeJSON(w, http.StatusOK, map[string]any{"code": 0})
}
