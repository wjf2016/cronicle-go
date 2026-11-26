package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"cronicle-go/internal/config"
)

var placeholderRe = regexp.MustCompile(`\[([\w\-\.\/]+)\]`)

// SubstitutePlaceholders 替换文本中的 [key] 占位符
func SubstitutePlaceholders(tpl string, vars map[string]any) string {
	return placeholderRe.ReplaceAllStringFunc(tpl, func(match string) string {
		key := strings.TrimPrefix(strings.TrimSuffix(match, "]"), "[")
		key = strings.TrimPrefix(key, "/")
		if val, ok := vars[key]; ok && val != nil {
			return fmt.Sprintf("%v", val)
		}
		return match
	})
}

// FireWebhook 发送作业生命周期 Webhook（同时兼容 event 专属和全局 universal_web_hook）
func FireWebhook(cfg *config.Config, action string, targetURL string, payload map[string]any) error {
	urls := []string{}
	if strings.TrimSpace(targetURL) != "" {
		urls = append(urls, strings.TrimSpace(targetURL))
	}
	if strings.TrimSpace(cfg.UniversalWebHook) != "" && cfg.UniversalWebHook != targetURL {
		urls = append(urls, strings.TrimSpace(cfg.UniversalWebHook))
	}
	if len(urls) == 0 {
		return nil
	}

	data := map[string]any{}
	for k, v := range payload {
		data[k] = v
	}
	data["action"] = action
	data["base_app_url"] = cfg.BaseAppURL
	if id, ok := data["id"].(string); ok && id != "" {
		data["job_details_url"] = cfg.BaseAppURL + "/#/jobs/" + id
	}
	if evID, ok := data["event"].(string); ok && evID != "" {
		data["edit_event_url"] = cfg.BaseAppURL + "/#/schedule?edit=" + evID
	}

	if tpl, ok := cfg.WebHookTextTemplates[action]; ok && tpl != "" {
		text := SubstitutePlaceholders(tpl, data)
		data["text"] = text
		data["content"] = text
		data["message"] = text
	}
	for k, v := range cfg.WebHookCustomData {
		data[k] = v
	}

	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 15 * time.Second}
	var lastErr error
	for _, u := range urls {
		req, err := http.NewRequest(http.MethodPost, u, bytes.NewReader(body))
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Cronicle-Go/1.0")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode >= 400 {
			lastErr = fmt.Errorf("webhook %s returned HTTP %d", u, resp.StatusCode)
		}
	}
	return lastErr
}
