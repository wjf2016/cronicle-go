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
}
