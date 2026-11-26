package plugin

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"cronicle-go/internal/model"
	"cronicle-go/internal/notify"
)

func runBuiltinURL(ctx context.Context, job *model.Job, lw *LogWriter, cb RunCallbacks) (int, string) {
	method := strings.ToUpper(strings.TrimSpace(ParamString(job.Params, "method", "GET")))
	if method == "" {
		method = "GET"
	}
	rawURL := strings.TrimSpace(ParamString(job.Params, "url", ""))
	if !strings.HasPrefix(strings.ToLower(rawURL), "http://") && !strings.HasPrefix(strings.ToLower(rawURL), "https://") {
		return 1, "Malformed URL: " + rawURL
	}

	vars := map[string]any{
		"id":                job.ID,
		"event":             job.Event,
		"event_title":       job.EventTitle,
		"hostname":          job.Hostname,
		"now":               job.Now,
		"chain_code":        job.ChainCode,
		"chain_description": job.ChainDesc,
	}
	for k, v := range job.ChainData {
		vars["chain_data/"+k] = v
	}

	targetURL := notify.SubstitutePlaceholders(rawURL, vars)
	lw.WriteString(fmt.Sprintf("Sending HTTP %s to URL:\n%s\n", method, targetURL))

	timeoutSec := ParamInt(job.Params, "timeout", 30)
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
	connectSec := ParamInt(job.Params, "connect_timeout", 10)
	if connectSec <= 0 {
		connectSec = 10
	}
	follow := ParamBool(job.Params, "follow")
	sslBypass := ParamBool(job.Params, "ssl_cert_bypass")

	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: time.Duration(connectSec) * time.Second,
		}).DialContext,
		TLSClientConfig: &tls.Config{InsecureSkipVerify: sslBypass},
	}
	client := &http.Client{
		Timeout:   time.Duration(timeoutSec) * time.Second,
		Transport: transport,
	}
	if !follow {
		client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	var bodyReader io.Reader
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
		postData := notify.SubstitutePlaceholders(ParamString(job.Params, "data", ""), vars)
		if postData != "" {
			lw.WriteString("\nRequest Body:\n" + strings.TrimSpace(postData) + "\n")
		}
		bodyReader = strings.NewReader(postData)
	}

	req, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		return 1, fmt.Sprintf("Failed to create HTTP request: %v", err)
	}
	req.Header.Set("User-Agent", "Cronicle-Go/1.0")

	headersText := notify.SubstitutePlaceholders(ParamString(job.Params, "headers", ""), vars)
	if strings.TrimSpace(headersText) != "" {
		lw.WriteString("\nRequest Headers:\n" + strings.TrimSpace(headersText) + "\n")
		for _, line := range strings.Split(strings.ReplaceAll(headersText, "\r\n", "\n"), "\n") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				req.Header.Set(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
			}
		}
	}

	start := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(start).Seconds()
	if err != nil {
		lw.WriteString(fmt.Sprintf("\nHTTP Request Error: %v\n", err))
		return 1, err.Error()
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	respText := string(respBytes)

	lw.WriteString(fmt.Sprintf("\nResponse Status: HTTP %d %s (%.3fs)\n", resp.StatusCode, resp.Status, elapsed))
	if len(respText) > 0 {
		preview := respText
		if len(preview) > 8192 {
			preview = preview[:8192] + "\n... (truncated)"
		}
		lw.WriteString("\nResponse Body:\n" + preview + "\n")
	}

	if cb.OnUpdate != nil {
		cb.OnUpdate(UpdateMessage{
			Perf: map[string]any{
				"total": elapsed,
			},
		})
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return resp.StatusCode, fmt.Sprintf("HTTP %d %s", resp.StatusCode, resp.Status)
	}

	if errMatch := ParamString(job.Params, "error_match", ""); errMatch != "" {
		re, rerr := regexp.Compile(errMatch)
		if rerr != nil {
			return 1, fmt.Sprintf("Invalid error_match regex: %v", rerr)
		}
		if re.MatchString(respText) {
			return 1, fmt.Sprintf("HTTP %d: Response contains error match: %s", resp.StatusCode, errMatch)
		}
	}

	if okMatch := ParamString(job.Params, "success_match", ""); okMatch != "" {
		re, rerr := regexp.Compile(okMatch)
		if rerr != nil {
			return 1, fmt.Sprintf("Invalid success_match regex: %v", rerr)
		}
		if !re.MatchString(respText) {
			return 1, fmt.Sprintf("HTTP %d: Response missing success match: %s", resp.StatusCode, okMatch)
		}
	}

	return 0, fmt.Sprintf("Success (HTTP %d)", resp.StatusCode)
}
