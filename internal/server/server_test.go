package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	croniclego "cronicle-go"
	"cronicle-go/internal/auth"
	"cronicle-go/internal/config"
	"cronicle-go/internal/model"
	"cronicle-go/internal/scheduler"
	"cronicle-go/internal/server"
	"cronicle-go/internal/storage"
)

func TestEndToEndHTTPFlow(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DefaultConfig(dir)
	cfg.DBPath = filepath.Join(dir, "test.db")
	cfg.LogDir = filepath.Join(dir, "logs")
	cfg.QueueDir = filepath.Join(dir, "queue")

	store, initPass, err := storage.Open(cfg.DBPath, cfg.LogDir, cfg.JobDataExpireDays)
	if err != nil {
		t.Fatalf("storage.Open failed: %v", err)
	}
	defer store.Close()

	authMgr := auth.NewManager(store, cfg)
	wsHub := server.NewWSHub(authMgr)
	engine := scheduler.NewEngine(cfg, store, wsHub)
	if err := engine.Start(); err != nil {
		t.Fatalf("engine.Start failed: %v", err)
	}
	defer engine.Shutdown(t.Context())

	frontendFS, err := croniclego.FrontendFS()
	if err != nil {
		t.Fatalf("FrontendFS failed: %v", err)
	}
	srv := server.New(cfg, store, authMgr, engine, wsHub, frontendFS)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. 验证内嵌前端 index.html 可访问
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET / failed: %v", err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(bodyBytes), "<div id=\"app\">") {
		t.Fatalf("unexpected SPA response: status=%d body=%s", resp.StatusCode, string(bodyBytes))
	}

	// 2. 登录获取 session_id
	loginBody, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": initPass,
	})
	resp, err = http.Post(ts.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	var loginResp struct {
		Code      int    `json:"code"`
		SessionID string `json:"session_id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&loginResp)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || loginResp.SessionID == "" {
		t.Fatalf("login failed: status=%d resp=%+v", resp.StatusCode, loginResp)
	}

	// 3. 创建测试事件 (使用内置 testplug, duration=0)
	evBody, _ := json.Marshal(map[string]any{
		"title":    "E2E Test Event",
		"enabled":  true,
		"category": "general",
		"plugin":   "testplug",
		"timezone": "Asia/Shanghai",
		"params": map[string]any{
			"duration": "0",
			"progress": 1,
			"action":   "Success",
		},
	})
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/events", bytes.NewReader(evBody))
	req.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("create event failed: %v", err)
	}
	var evResp struct {
		Code int    `json:"code"`
		ID   string `json:"id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&evResp)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || evResp.ID == "" {
		t.Fatalf("create event failed: status=%d resp=%+v", resp.StatusCode, evResp)
	}

	// 4. 手动触发执行并轮询等待完成
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/events/"+evResp.ID+"/run", bytes.NewReader([]byte("{}")))
	req.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("run event failed: %v", err)
	}
	var runResp struct {
		Code int      `json:"code"`
		IDs  []string `json:"ids"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&runResp)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(runResp.IDs) == 0 {
		t.Fatalf("run event unexpected response: status=%d resp=%+v", resp.StatusCode, runResp)
	}
	jobID := runResp.IDs[0]

	var completed bool
	for i := 0; i < 30; i++ {
		jReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/jobs/"+jobID, nil)
		jReq.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
		jResp, err := http.DefaultClient.Do(jReq)
		if err == nil {
			var detail struct {
				Job struct {
					Complete bool `json:"complete"`
					Code     int  `json:"code"`
				} `json:"job"`
			}
			_ = json.NewDecoder(jResp.Body).Decode(&detail)
			jResp.Body.Close()
			if detail.Job.Complete && detail.Job.Code == 0 {
				completed = true
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !completed {
		t.Fatalf("job %s did not complete successfully in time", jobID)
	}

	// 5. 验证保留默认 admin@localhost 邮箱更新个人资料
	acctBody, _ := json.Marshal(map[string]string{
		"old_password": initPass,
		"full_name":    "Admin Renamed",
		"email":        "admin@localhost",
	})
	req, _ = http.NewRequest(http.MethodPut, ts.URL+"/api/v1/account", bytes.NewReader(acctBody))
	req.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("update account failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 updating account with admin@localhost, got %d", resp.StatusCode)
	}

	// 6. 验证定时事件改为每分钟({})及按需执行(null)
	updEveryMin, _ := json.Marshal(map[string]any{"timing": map[string]any{}})
	req, _ = http.NewRequest(http.MethodPut, ts.URL+"/api/v1/events/"+evResp.ID, bytes.NewReader(updEveryMin))
	req.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("update timing to every minute failed: %v", err)
	}
	var updResp struct {
		Event struct {
			Timing any `json:"timing"`
		} `json:"event"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&updResp)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || updResp.Event.Timing == nil {
		t.Fatalf("expected non-nil timing for every minute, got %+v", updResp)
	}

	updDemand, _ := json.Marshal(map[string]any{"timing": nil})
	req, _ = http.NewRequest(http.MethodPut, ts.URL+"/api/v1/events/"+evResp.ID, bytes.NewReader(updDemand))
	req.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("update timing to null failed: %v", err)
	}
	var demandResp struct {
		Event struct {
			Timing any `json:"timing"`
		} `json:"event"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&demandResp)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || demandResp.Event.Timing != nil {
		t.Fatalf("expected nil timing after setting null, got %+v", demandResp)
	}

	// 7. 验证带延迟重试 (retries=1, retry_delay=1) 的失败作业最终能够正常归档而非 404
	failEvBody, _ := json.Marshal(map[string]any{
		"title":       "E2E Retry Fail Event",
		"enabled":     true,
		"category":    "general",
		"plugin":      "testplug",
		"timezone":    "Asia/Shanghai",
		"retries":     1,
		"retry_delay": 1,
		"params": map[string]any{
			"duration": "0",
			"progress": 0,
			"action":   "Failure",
		},
	})
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/events", bytes.NewReader(failEvBody))
	req.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("create retry fail event failed: %v", err)
	}
	var failEvResp struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&failEvResp)
	resp.Body.Close()

	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/events/"+failEvResp.ID+"/run", bytes.NewReader([]byte("{}")))
	req.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("run retry fail event failed: %v", err)
	}
	var failRunResp struct {
		IDs []string `json:"ids"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&failRunResp)
	resp.Body.Close()
	if len(failRunResp.IDs) == 0 {
		t.Fatalf("expected job ID for retry fail event")
	}
	failJobID := failRunResp.IDs[0]

	var failedArchived bool
	for i := 0; i < 40; i++ {
		jReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/jobs/"+failJobID, nil)
		jReq.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
		jResp, err := http.DefaultClient.Do(jReq)
		if err == nil {
			var detail struct {
				Job struct {
					Complete bool `json:"complete"`
					Code     int  `json:"code"`
				} `json:"job"`
			}
			_ = json.NewDecoder(jResp.Body).Decode(&detail)
			jResp.Body.Close()
			if jResp.StatusCode == http.StatusOK && detail.Job.Complete && detail.Job.Code == 1 {
				failedArchived = true
				break
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	if !failedArchived {
		t.Fatalf("retry fail job %s did not archive with code=1 in time", failJobID)
	}

	// 8. 临时覆盖参数立即运行但不保存事件本身，并忽略受保护字段 title 覆盖
	adhocPayload := `{
		"title": "Should Not Override Title",
		"params": {"action": "Success", "duration": 0, "burn": false, "progress": false},
		"timeout": 123,
		"retries": 0,
		"notes": "unsaved adhoc run"
	}`
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/events/"+failEvResp.ID+"/run", bytes.NewReader([]byte(adhocPayload)))
	req.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("adhoc run event failed: %v", err)
	}
	var adhocRunResp struct {
		IDs []string `json:"ids"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&adhocRunResp)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(adhocRunResp.IDs) == 0 {
		t.Fatalf("expected adhoc run job id, status=%d", resp.StatusCode)
	}
	adhocJobID := adhocRunResp.IDs[0]

	var adhocDone bool
	for i := 0; i < 40; i++ {
		jReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/jobs/"+adhocJobID, nil)
		jReq.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
		jResp, err := http.DefaultClient.Do(jReq)
		if err == nil {
			var detail struct {
				Job struct {
					Complete   bool   `json:"complete"`
					Code       int    `json:"code"`
					EventTitle string `json:"event_title"`
					Timeout    int    `json:"timeout"`
					Retries    int    `json:"retries"`
					Notes      string `json:"notes"`
				} `json:"job"`
			}
			_ = json.NewDecoder(jResp.Body).Decode(&detail)
			jResp.Body.Close()
			if jResp.StatusCode == http.StatusOK && detail.Job.Complete {
				if detail.Job.Code != 0 || detail.Job.Timeout != 123 || detail.Job.Retries != 0 || detail.Job.Notes != "unsaved adhoc run" {
					t.Fatalf("expected adhoc overrides on job, got %+v", detail.Job)
				}
				if detail.Job.EventTitle != "E2E Retry Fail Event" {
					t.Fatalf("protected field event_title should not be overridden, got %q", detail.Job.EventTitle)
				}
				adhocDone = true
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !adhocDone {
		t.Fatalf("adhoc job %s did not complete in time", adhocJobID)
	}

	// 确认事件本身在数据库中保持原样未被修改
	evGetReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/events/"+failEvResp.ID, nil)
	evGetReq.Header.Set("Authorization", "Bearer "+loginResp.SessionID)
	evGetHTTPResp, err := http.DefaultClient.Do(evGetReq)
	if err != nil {
		t.Fatalf("get event after adhoc run failed: %v", err)
	}
	var evAfter struct {
		Event struct {
			Retries int            `json:"retries"`
			Notes   string         `json:"notes"`
			Params  map[string]any `json:"params"`
		} `json:"event"`
	}
	_ = json.NewDecoder(evGetHTTPResp.Body).Decode(&evAfter)
	evGetHTTPResp.Body.Close()
	if evAfter.Event.Retries != 1 || evAfter.Event.Notes != "" || evAfter.Event.Params["action"] != "Failure" {
		t.Fatalf("expected saved event settings unchanged after adhoc run, got %+v", evAfter.Event)
	}
}

func TestRenameAdminUsernameFlow(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DefaultConfig(dir)
	cfg.DBPath = filepath.Join(dir, "rename.db")
	cfg.LogDir = filepath.Join(dir, "logs")
	cfg.QueueDir = filepath.Join(dir, "queue")

	store, initPass, err := storage.Open(cfg.DBPath, cfg.LogDir, cfg.JobDataExpireDays)
	if err != nil {
		t.Fatalf("storage.Open failed: %v", err)
	}
	defer store.Close()

	authMgr := auth.NewManager(store, cfg)
	wsHub := server.NewWSHub(authMgr)
	engine := scheduler.NewEngine(cfg, store, wsHub)
	if err := engine.Start(); err != nil {
		t.Fatalf("engine.Start failed: %v", err)
	}
	defer engine.Shutdown(t.Context())

	frontendFS, err := croniclego.FrontendFS()
	if err != nil {
		t.Fatalf("FrontendFS failed: %v", err)
	}
	srv := server.New(cfg, store, authMgr, engine, wsHub, frontendFS)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	doJSON := func(method, path, token string, body any) (int, []byte) {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, r)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s failed: %v", method, path, err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, out
	}

	// 1. admin 登录并创建一个普通用户 alice 与一个事件
	code, raw := doJSON(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin",
		"password": initPass,
	})
	if code != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", code, raw)
	}
	var loginResp struct {
		SessionID string `json:"session_id"`
	}
	_ = json.Unmarshal(raw, &loginResp)

	code, raw = doJSON(http.MethodPost, "/api/v1/users", loginResp.SessionID, map[string]any{
		"username":  "alice",
		"password":  "secret123",
		"full_name": "Alice",
		"email":     "alice@example.com",
	})
	if code != http.StatusOK {
		t.Fatalf("create user alice failed: %d %s", code, raw)
	}

	code, raw = doJSON(http.MethodPost, "/api/v1/events", loginResp.SessionID, map[string]any{
		"title":    "Admin Owned Event",
		"enabled":  false,
		"category": "general",
		"plugin":   "testplug",
	})
	if code != http.StatusOK {
		t.Fatalf("create event failed: %d %s", code, raw)
	}

	// 2. 非法用户名校验(400) 与 重名冲突校验(409)
	code, _ = doJSON(http.MethodPut, "/api/v1/account", loginResp.SessionID, map[string]string{
		"username":     "bad name!",
		"old_password": initPass,
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid username, got %d", code)
	}
	code, _ = doJSON(http.MethodPut, "/api/v1/account", loginResp.SessionID, map[string]string{
		"username":     "alice",
		"old_password": initPass,
	})
	if code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate username, got %d", code)
	}

	// 3. 将 admin 改名为 Boss-01（自动转小写为 boss-01）
	code, raw = doJSON(http.MethodPut, "/api/v1/account", loginResp.SessionID, map[string]string{
		"username":     "Boss-01",
		"old_password": initPass,
		"full_name":    "阿福",
	})
	if code != http.StatusOK {
		t.Fatalf("rename account failed: %d %s", code, raw)
	}
	var acctResp struct {
		User struct {
			Username string `json:"username"`
			FullName string `json:"full_name"`
		} `json:"user"`
	}
	_ = json.Unmarshal(raw, &acctResp)
	if acctResp.User.Username != "boss-01" || acctResp.User.FullName != "阿福" {
		t.Fatalf("unexpected updated user: %+v", acctResp.User)
	}

	// 4. 验证原 Session 仍有效且返回新用户名
	code, raw = doJSON(http.MethodGet, "/api/v1/auth/me", loginResp.SessionID, nil)
	if code != http.StatusOK {
		t.Fatalf("expected existing session to remain valid after rename, got %d %s", code, raw)
	}
	var meResp struct {
		User struct {
			Username string `json:"username"`
		} `json:"user"`
	}
	_ = json.Unmarshal(raw, &meResp)
	if meResp.User.Username != "boss-01" {
		t.Fatalf("expected /auth/me username=boss-01, got %q", meResp.User.Username)
	}

	// 5. 验证旧用户名无法登录，新用户名可正常登录
	code, _ = doJSON(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin",
		"password": initPass,
	})
	if code != http.StatusUnauthorized {
		t.Fatalf("expected old username login to fail with 401, got %d", code)
	}
	code, _ = doJSON(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "boss-01",
		"password": initPass,
	})
	if code != http.StatusOK {
		t.Fatalf("expected new username login to succeed, got %d", code)
	}

	// 6. 验证分类和事件所有者已级联更新为 boss-01
	cats, err := store.ListCategories()
	if err != nil || len(cats) == 0 || cats[0].Username != "boss-01" {
		t.Fatalf("expected category username cascaded to boss-01, got %+v err=%v", cats, err)
	}
	evs, err := store.ListEvents()
	if err != nil || len(evs) == 0 || evs[0].Username != "boss-01" {
		t.Fatalf("expected event username cascaded to boss-01, got %+v err=%v", evs, err)
	}

	// 7. 管理员通过 /api/v1/users/{username} 修改其他用户用户名
	code, raw = doJSON(http.MethodPut, "/api/v1/users/alice", loginResp.SessionID, map[string]any{
		"username": "alice2",
	})
	if code != http.StatusOK {
		t.Fatalf("admin rename user failed: %d %s", code, raw)
	}
	if _, err := store.GetUser("alice2"); err != nil {
		t.Fatalf("expected alice2 to exist after admin rename, err=%v", err)
	}

	// 8. 重启打开同一数据库不会重新创建 admin
	reopened, secondPass, err := storage.Open(cfg.DBPath, cfg.LogDir, cfg.JobDataExpireDays)
	if err != nil {
		t.Fatalf("reopen store failed: %v", err)
	}
	defer reopened.Close()
	if secondPass != "" {
		t.Fatalf("did not expect initial admin password on reopen")
	}
	if _, err := reopened.GetUser("admin"); err == nil {
		t.Fatalf("did not expect admin user to be recreated on reopen")
	}
}

func TestBuiltinPluginUpdateRestrictions(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DefaultConfig(dir)
	cfg.DBPath = filepath.Join(dir, "plugins.db")
	cfg.LogDir = filepath.Join(dir, "logs")
	cfg.QueueDir = filepath.Join(dir, "queue")

	store, initPass, err := storage.Open(cfg.DBPath, cfg.LogDir, cfg.JobDataExpireDays)
	if err != nil {
		t.Fatalf("storage.Open failed: %v", err)
	}
	defer store.Close()

	authMgr := auth.NewManager(store, cfg)
	wsHub := server.NewWSHub(authMgr)
	engine := scheduler.NewEngine(cfg, store, wsHub)
	if err := engine.Start(); err != nil {
		t.Fatalf("engine.Start failed: %v", err)
	}
	defer engine.Shutdown(t.Context())

	frontendFS, err := croniclego.FrontendFS()
	if err != nil {
		t.Fatalf("FrontendFS failed: %v", err)
	}
	srv := server.New(cfg, store, authMgr, engine, wsHub, frontendFS)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	doJSON := func(method, path, token string, body any) (int, []byte) {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, r)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s failed: %v", method, path, err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, out
	}

	code, raw := doJSON(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin",
		"password": initPass,
	})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d %s", code, raw)
	}
	var loginResp struct {
		SessionID string `json:"session_id"`
	}
	_ = json.Unmarshal(raw, &loginResp)

	origShell, err := store.GetPlugin("shellplug")
	if err != nil {
		t.Fatalf("GetPlugin shellplug failed: %v", err)
	}

	// 1. 不允许删除内置插件
	code, _ = doJSON(http.MethodDelete, "/api/v1/plugins/shellplug", loginResp.SessionID, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 deleting builtin plugin, got %d", code)
	}

	// 2. 内置插件为只读，任何更新请求（标题/状态/目录/命令/参数）均返回 400 且数据保持不变
	for _, payload := range []map[string]any{
		{"title": "Shell 脚本"},
		{"enabled": false},
		{"cwd": "/opt/scripts"},
		{"command": "rm -rf /"},
		{"params": origShell.Params[:len(origShell.Params)-1]},
		{"params": []model.PluginParam{{ID: "script", Type: "textarea", Title: "Script", Value: "echo hi"}}},
	} {
		code, raw = doJSON(http.MethodPut, "/api/v1/plugins/shellplug", loginResp.SessionID, payload)
		if code != http.StatusBadRequest {
			t.Fatalf("expected 400 updating readonly builtin plugin with %v, got %d %s", payload, code, raw)
		}
	}

	after, err := store.GetPlugin("shellplug")
	if err != nil {
		t.Fatalf("GetPlugin after rejected updates failed: %v", err)
	}
	if after.Title != origShell.Title || !after.Enabled || after.Cwd != origShell.Cwd || after.Command != "builtin:shell" || len(after.Params) != len(origShell.Params) {
		t.Fatalf("builtin plugin should remain unchanged: got %+v", after)
	}

	// 3. 通过创建接口传入 builtin=true 时，也应强制创建为普通非内置插件
	code, raw = doJSON(http.MethodPost, "/api/v1/plugins", loginResp.SessionID, map[string]any{
		"title":   "Custom Script",
		"command": "/bin/true",
		"builtin": true,
	})
	if code != http.StatusOK {
		t.Fatalf("create custom plugin failed: %d %s", code, raw)
	}
	var createResp struct {
		Plugin struct {
			Builtin bool `json:"builtin"`
		} `json:"plugin"`
	}
	_ = json.Unmarshal(raw, &createResp)
	if createResp.Plugin.Builtin {
		t.Fatalf("did not expect newly created plugin to be marked builtin")
	}
}

func TestSingleAdminAndPrivilegeRules(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DefaultConfig(dir)
	cfg.DBPath = filepath.Join(dir, "rbac.db")
	cfg.LogDir = filepath.Join(dir, "logs")
	cfg.QueueDir = filepath.Join(dir, "queue")

	store, initPass, err := storage.Open(cfg.DBPath, cfg.LogDir, cfg.JobDataExpireDays)
	if err != nil {
		t.Fatalf("storage.Open failed: %v", err)
	}
	defer store.Close()

	authMgr := auth.NewManager(store, cfg)
	wsHub := server.NewWSHub(authMgr)
	engine := scheduler.NewEngine(cfg, store, wsHub)
	if err := engine.Start(); err != nil {
		t.Fatalf("engine.Start failed: %v", err)
	}
	defer engine.Shutdown(t.Context())

	frontendFS, err := croniclego.FrontendFS()
	if err != nil {
		t.Fatalf("FrontendFS failed: %v", err)
	}
	srv := server.New(cfg, store, authMgr, engine, wsHub, frontendFS)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	doJSON := func(method, path, token string, body any) (int, []byte) {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, r)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s failed: %v", method, path, err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, out
	}

	// 1. 管理员登录
	code, raw := doJSON(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin",
		"password": initPass,
	})
	if code != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", code, raw)
	}
	var adminLogin struct {
		SessionID string `json:"session_id"`
	}
	_ = json.Unmarshal(raw, &adminLogin)

	// 2. 不允许创建第二个管理员
	code, raw = doJSON(http.MethodPost, "/api/v1/users", adminLogin.SessionID, map[string]any{
		"username":   "admin2",
		"password":   "secret123",
		"full_name":  "Second Admin",
		"email":      "admin2@example.com",
		"privileges": map[string]int{"admin": 1},
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 creating second admin, got %d %s", code, raw)
	}

	// 3. 创建仅勾选 create_events 的普通用户 bob
	code, raw = doJSON(http.MethodPost, "/api/v1/users", adminLogin.SessionID, map[string]any{
		"username":   "bob",
		"password":   "secret123",
		"full_name":  "Bob",
		"email":      "bob@example.com",
		"privileges": map[string]int{"create_events": 1},
	})
	if code != http.StatusOK {
		t.Fatalf("create user bob failed: %d %s", code, raw)
	}

	// 4. 不允许将 bob 提权为第二个管理员
	code, raw = doJSON(http.MethodPut, "/api/v1/users/bob", adminLogin.SessionID, map[string]any{
		"privileges": map[string]int{"admin": 1, "create_events": 1},
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 promoting bob to second admin, got %d %s", code, raw)
	}

	// 5. 不允许取消唯一管理员身份、停用唯一管理员或注销唯一管理员
	code, _ = doJSON(http.MethodPut, "/api/v1/users/admin", adminLogin.SessionID, map[string]any{
		"privileges": map[string]int{"admin": 0, "create_events": 1},
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 demoting sole admin, got %d", code)
	}
	code, _ = doJSON(http.MethodPut, "/api/v1/users/admin", adminLogin.SessionID, map[string]any{
		"active": false,
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 disabling sole admin, got %d", code)
	}
	code, _ = doJSON(http.MethodDelete, "/api/v1/account", adminLogin.SessionID, map[string]any{
		"password": initPass,
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 deleting sole admin account, got %d", code)
	}

	// 6. 验证普通用户 bob 只能使用已勾选的权限，无法管理用户和站点设置
	code, raw = doJSON(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "bob",
		"password": "secret123",
	})
	if code != http.StatusOK {
		t.Fatalf("bob login failed: %d %s", code, raw)
	}
	var bobLogin struct {
		SessionID string `json:"session_id"`
	}
	_ = json.Unmarshal(raw, &bobLogin)

	code, _ = doJSON(http.MethodGet, "/api/v1/users", bobLogin.SessionID, nil)
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 for bob listing users, got %d", code)
	}
	code, _ = doJSON(http.MethodPost, "/api/v1/categories", bobLogin.SessionID, map[string]any{
		"title": "Blocked Cat",
	})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 for bob creating category, got %d", code)
	}
	code, _ = doJSON(http.MethodPost, "/api/v1/events", bobLogin.SessionID, map[string]any{
		"title":    "Bob Event",
		"enabled":  false,
		"category": "general",
		"plugin":   "testplug",
	})
	if code != http.StatusOK {
		t.Fatalf("expected 200 for bob creating event with create_events=1, got %d", code)
	}
	code, _ = doJSON(http.MethodPut, "/api/v1/system/state", bobLogin.SessionID, map[string]any{
		"enabled": false,
	})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 for bob toggling scheduler without state_update, got %d", code)
	}

	// 7. 不允许通过接口创建或修改带 admin 权限的 API 密钥
	code, raw = doJSON(http.MethodPost, "/api/v1/api-keys", adminLogin.SessionID, map[string]any{
		"title":      "Bad Admin Key",
		"key":        "bad_admin_key_secret_123456",
		"active":     true,
		"privileges": map[string]int{"admin": 1, "run_events": 1},
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 creating API key with admin privilege, got %d %s", code, raw)
	}

	// 8. 即使历史数据中的 API 密钥带有 admin=1，也不能调用任何管理员专属接口或绕过未勾选权限
	legacyKey := &model.APIKey{
		Key:        "legacy_admin_key_secret_123456",
		Title:      "Legacy Key",
		Active:     true,
		Username:   "admin",
		Privileges: map[string]int{"admin": 1, "run_events": 1},
	}
	if err := store.CreateAPIKey(legacyKey); err != nil {
		t.Fatalf("CreateAPIKey failed: %v", err)
	}

	doAPIKey := func(method, path string, body any) int {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, r)
		req.Header.Set("X-API-Key", legacyKey.Key)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s failed: %v", method, path, err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	if status := doAPIKey(http.MethodGet, "/api/v1/users", nil); status != http.StatusForbidden {
		t.Fatalf("expected 403 for API key accessing /users, got %d", status)
	}
	if status := doAPIKey(http.MethodPost, "/api/v1/categories", map[string]any{"title": "From Key"}); status != http.StatusForbidden {
		t.Fatalf("expected 403 for API key creating category, got %d", status)
	}
	if status := doAPIKey(http.MethodPut, "/api/v1/system/state", map[string]any{"enabled": false}); status != http.StatusForbidden {
		t.Fatalf("expected 403 for API key toggling scheduler without state_update, got %d", status)
	}
	if status := doAPIKey(http.MethodGet, "/api/v1/events", nil); status != http.StatusOK {
		t.Fatalf("expected 200 for API key listing events, got %d", status)
	}
	if status := doAPIKey(http.MethodGet, "/api/v1/api-keys", nil); status != http.StatusForbidden {
		t.Fatalf("expected 403 calling /api/v1/api-keys with API key itself, got %d", status)
	}

	// 9. 普通用户 bob 只能创建/管理自己的 API 密钥，且只能分配自己拥有的权限 (create_events)
	code, raw = doJSON(http.MethodPost, "/api/v1/api-keys", bobLogin.SessionID, map[string]any{
		"title":      "Bob Forbidden Key",
		"key":        "bob_forbidden_key_123456",
		"active":     true,
		"privileges": map[string]int{"create_events": 1, "run_events": 1},
	})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 when bob assigns unheld run_events privilege to API key, got %d %s", code, raw)
	}

	code, raw = doJSON(http.MethodPost, "/api/v1/api-keys", bobLogin.SessionID, map[string]any{
		"title":      "Bob Allowed Key",
		"key":        "bob_allowed_key_123456",
		"active":     true,
		"privileges": map[string]int{"create_events": 1},
	})
	if code != http.StatusOK {
		t.Fatalf("expected 200 when bob creates API key within own privileges, got %d %s", code, raw)
	}
	var bobKeyResp struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &bobKeyResp)

	// bob 只能看到自己的密钥，看不到管理员的 legacyKey
	code, raw = doJSON(http.MethodGet, "/api/v1/api-keys", bobLogin.SessionID, nil)
	if code != http.StatusOK {
		t.Fatalf("expected 200 listing bob own API keys, got %d %s", code, raw)
	}
	var bobKeysList struct {
		Rows []model.APIKey `json:"rows"`
	}
	_ = json.Unmarshal(raw, &bobKeysList)
	if len(bobKeysList.Rows) != 1 || bobKeysList.Rows[0].ID != bobKeyResp.ID {
		t.Fatalf("expected bob to see only his own API key, got %+v", bobKeysList.Rows)
	}

	// bob 不能修改或删除管理员的密钥，也不能在更新时给自己密钥提权
	code, _ = doJSON(http.MethodPut, "/api/v1/api-keys/"+legacyKey.ID, bobLogin.SessionID, map[string]any{"title": "Hacked"})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 when bob edits admin API key, got %d", code)
	}
	code, _ = doJSON(http.MethodDelete, "/api/v1/api-keys/"+legacyKey.ID, bobLogin.SessionID, nil)
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 when bob deletes admin API key, got %d", code)
	}
	code, _ = doJSON(http.MethodPut, "/api/v1/api-keys/"+bobKeyResp.ID, bobLogin.SessionID, map[string]any{
		"privileges": map[string]int{"state_update": 1},
	})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 when bob promotes his API key with state_update, got %d", code)
	}

	// 验证管理员收回 bob 的 create_events 权限后，bob 的密钥也随之立即失去 create_events 权限
	doBobKey := func(method, path string, body any) int {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, r)
		req.Header.Set("X-API-Key", "bob_allowed_key_123456")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s failed: %v", method, path, err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if status := doBobKey(http.MethodPost, "/api/v1/events", map[string]any{
		"title": "From Bob Key", "enabled": false, "category": "general", "plugin": "testplug",
	}); status != http.StatusOK {
		t.Fatalf("expected 200 creating event with bob API key, got %d", status)
	}

	code, _ = doJSON(http.MethodPut, "/api/v1/users/bob", adminLogin.SessionID, map[string]any{
		"privileges": map[string]int{},
	})
	if code != http.StatusOK {
		t.Fatalf("expected 200 revoking bob privileges, got %d", code)
	}
	if status := doBobKey(http.MethodPost, "/api/v1/events", map[string]any{
		"title": "Should Fail", "enabled": false, "category": "general", "plugin": "testplug",
	}); status != http.StatusForbidden {
		t.Fatalf("expected 403 after owner privilege revoked, got %d", status)
	}

	// 停用 bob 账号后，bob 的 API 密钥应直接认证失败 (401)
	code, _ = doJSON(http.MethodPut, "/api/v1/users/bob", adminLogin.SessionID, map[string]any{
		"active": false,
	})
	if code != http.StatusOK {
		t.Fatalf("expected 200 disabling bob, got %d", code)
	}
	if status := doBobKey(http.MethodGet, "/api/v1/events", nil); status != http.StatusUnauthorized {
		t.Fatalf("expected 401 for disabled owner API key, got %d", status)
	}
}
