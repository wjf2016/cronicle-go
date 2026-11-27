package notify

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"cronicle-go/internal/config"
	"cronicle-go/internal/model"
)

func TestFireWebhookCronicleParity(t *testing.T) {
	var mu sync.Mutex
	var received []map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode webhook payload failed: %v", err)
		}
		mu.Lock()
		received = append(received, body)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := config.DefaultConfig(t.TempDir())
	cfg.BaseAppURL = "http://localhost:5173/"
	cfg.UniversalWebHook = srv.URL
	cfg.WebHookConfigKeys = []string{"http_port"}
	cfg.WebHookCustomData = map[string]any{"custom_tag": "prod"}
	cfg.WebHookTextTemplates = map[string]string{
		"job_failure": "FAIL [category_title]/[plugin_title]: [event_title] ([code]) [job_details_url]",
	}

	job := &model.Job{
		ID:            "jmwypqq180h",
		Event:         "emwyppopj0g",
		EventTitle:    "前端升级",
		Category:      "general",
		CategoryTitle: "General",
		Plugin:        "pmwyi2wp804",
		PluginTitle:   "运行腾讯云CNB流水线",
		Hostname:      "afu-pc",
		Code:          1,
		Description:   "不允许运行构建",
		Elapsed:       9.61,
	}

	// job_start 未配置模板时不应发送
	if err := FireWebhook(cfg, "job_start", "", StructToMap(job)); err != nil {
		t.Fatalf("job_start FireWebhook failed: %v", err)
	}

	// 成功完成 (code=0) 且未配置 job_complete 模板时不应发送
	okJob := *job
	okJob.Code = 0
	if err := FireWebhook(cfg, "job_complete", "", StructToMap(&okJob)); err != nil {
		t.Fatalf("job_complete success FireWebhook failed: %v", err)
	}

	// 失败完成 (code=1)：action 应保持 "job_complete"，但文本按 job_failure 模板渲染并带完整 job 字段
	if err := FireWebhook(cfg, "job_complete", "", StructToMap(job)); err != nil {
		t.Fatalf("job_complete failure FireWebhook failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(received) != 1 {
		t.Fatalf("expected 1 webhook call, got %d", len(received))
	}
	got := received[0]
	if got["action"] != "job_complete" {
		t.Fatalf("expected action=job_complete, got %v", got["action"])
	}
	wantText := "FAIL General/运行腾讯云CNB流水线: 前端升级 (1) http://localhost:5173/#/jobs/jmwypqq180h"
	if got["text"] != wantText || got["content"] != wantText || got["message"] != wantText {
		t.Fatalf("unexpected rendered text fields: text=%v content=%v message=%v", got["text"], got["content"], got["message"])
	}
	if got["category_title"] != "General" || got["plugin_title"] != "运行腾讯云CNB流水线" {
		t.Fatalf("expected full job fields, got category_title=%v plugin_title=%v", got["category_title"], got["plugin_title"])
	}
	if got["custom_tag"] != "prod" {
		t.Fatalf("expected web_hook_custom_data merged, got %v", got["custom_tag"])
	}
	if got["http_port"] != float64(cfg.HTTPPort) {
		t.Fatalf("expected web_hook_config_keys merged, got %v", got["http_port"])
	}
}

func TestFireWebhookJobLaunchFailureURL(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode payload failed: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := config.DefaultConfig(t.TempDir())
	cfg.BaseAppURL = "http://localhost:5173/"
	cfg.UniversalWebHook = srv.URL

	payload := StructToMap(&model.Event{
		ID:    "emwyppopj0g",
		Title: "前端升级",
	})
	payload["event"] = "emwyppopj0g"
	payload["event_title"] = "前端升级"
	payload["code"] = 1
	payload["description"] = "queue full"

	if err := FireWebhook(cfg, "job_launch_failure", "", payload); err != nil {
		t.Fatalf("job_launch_failure FireWebhook failed: %v", err)
	}
	wantURL := "http://localhost:5173/#/schedule/emwyppopj0g/edit"
	if body["edit_event_url"] != wantURL {
		t.Fatalf("expected edit_event_url=%q, got %v", wantURL, body["edit_event_url"])
	}
	if body["action"] != "job_launch_failure" {
		t.Fatalf("expected action=job_launch_failure, got %v", body["action"])
	}
}
