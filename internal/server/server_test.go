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
