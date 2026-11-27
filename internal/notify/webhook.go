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

// StructToMap 将结构体序列化后的 JSON 字段转换为 map，用于对齐原版 Webhook 携带完整对象的行为
func StructToMap(v any) map[string]any {
	out := map[string]any{}
	if v == nil {
		return out
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	return out
}

func isNonZeroCode(v any) bool {
	switch c := v.(type) {
	case int:
		return c != 0
	case int64:
		return c != 0
	case float64:
		return c != 0
	case string:
		s := strings.TrimSpace(c)
		return s != "" && s != "0"
	default:
		return false
	}
}

// FireWebhook 发送作业生命周期 Webhook（同时兼容 event 专属和全局 universal_web_hook）
func FireWebhook(cfg *config.Config, action string, targetURL string, payload map[string]any) error {
	targetURL = strings.TrimSpace(targetURL)
	universalURL := strings.TrimSpace(cfg.UniversalWebHook)

	urls := []string{}
	if targetURL != "" {
		urls = append(urls, targetURL)
	}
	if universalURL != "" && universalURL != targetURL {
		urls = append(urls, universalURL)
	}
	if len(urls) == 0 {
		return nil
	}

	data := map[string]any{}
	for k, v := range payload {
		data[k] = v
	}
	data["action"] = action

	// 原版 Cronicle 行为：作业失败时请求体里的 action 仍保持 "job_complete"，
	// 仅在挑选 web_hook_text_templates 时切换为 "job_failure"；若对应模板为空则不发送。
	templateAction := action
	if action == "job_complete" && isNonZeroCode(data["code"]) {
		templateAction = "job_failure"
	}
	tpl, ok := cfg.WebHookTextTemplates[templateAction]
	if !ok || strings.TrimSpace(tpl) == "" {
		return nil
	}

	baseAppURL := strings.TrimRight(strings.TrimSpace(cfg.BaseAppURL), "/")
	data["base_app_url"] = baseAppURL
	if id, ok := data["id"].(string); ok && id != "" {
		data["job_details_url"] = baseAppURL + "/#/jobs/" + id
	}
	if evID, ok := data["event"].(string); ok && evID != "" {
		data["edit_event_url"] = baseAppURL + "/#/schedule/" + evID + "/edit"
	}

	text := SubstitutePlaceholders(tpl, data)
	data["text"] = text
	data["content"] = text
	data["message"] = text

	if len(cfg.WebHookConfigKeys) > 0 {
		cfgMap := StructToMap(cfg)
		for _, key := range cfg.WebHookConfigKeys {
			if val, exists := cfgMap[key]; exists {
				data[key] = val
			}
		}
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
