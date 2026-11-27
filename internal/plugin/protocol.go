package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"

	"cronicle-go/internal/model"
)

// UpdateMessage 表示插件执行过程中向调度器上报的 JSON 消息
type UpdateMessage struct {
	Progress     *float64              `json:"progress,omitempty"`
	Complete     any                   `json:"complete,omitempty"` // 1 or true
	Code         *int                  `json:"code,omitempty"`
	Description  *string               `json:"description,omitempty"`
	Perf         any                   `json:"perf,omitempty"`
	Table        *model.JobTableReport `json:"table,omitempty"`
	HTML         *model.JobHTMLReport  `json:"html,omitempty"`
	Chain        string                `json:"chain,omitempty"`
	ChainError   string                `json:"chain_error,omitempty"`
	ChainData    map[string]any        `json:"chain_data,omitempty"`
	ChainParams  map[string]any        `json:"chain_params,omitempty"`
	NotifySuccess string               `json:"notify_success,omitempty"`
	NotifyFail   string                `json:"notify_fail,omitempty"`
	Label        string                `json:"label,omitempty"`
}

// RunCallbacks 定义插件执行器与引擎间的回调契约
type RunCallbacks struct {
	OnPID    func(pid int)
	OnUpdate func(msg UpdateMessage)
	OnLog    func(chunk string)
}

// LogWriter 线程安全地将文本写入作业日志文件，并自动处理 UTF-8 / GBK 容错转码
type LogWriter struct {
	mu   sync.Mutex
	file *os.File
	cb   func(string)
}

func NewLogWriter(logPath string, cb func(string)) (*LogWriter, error) {
	if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &LogWriter{file: f, cb: cb}, nil
}

func (w *LogWriter) WriteRaw(raw []byte) {
	if len(raw) == 0 {
		return
	}
	text := DecodeToUTF8(raw)
	w.WriteString(text)
}

func (w *LogWriter) WriteString(s string) {
	s = StripANSI(s)
	if s == "" {
		return
	}
	w.mu.Lock()
	if w.file != nil {
		_, _ = w.file.WriteString(s)
	}
	w.mu.Unlock()
	if w.cb != nil {
		w.cb(s)
	}
}

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[@-Z\\-_]|\x1b`)

// StripANSI 剥离终端 ANSI 颜色/光标控制序列，避免在网页日志查看器中显示为方框乱码
func StripANSI(s string) string {
	if !strings.ContainsRune(s, '\x1b') {
		return s
	}
	return ansiEscapeRe.ReplaceAllString(s, "")
}

func (w *LogWriter) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
}

// DecodeToUTF8 检测字节是否为合法 UTF-8，否则按 GB18030 转码为 UTF-8 防止 Windows 控制台中文乱码
func DecodeToUTF8(raw []byte) string {
	if utf8.Valid(raw) {
		return string(raw)
	}
	decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(raw)
	if err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}
	return strings.ToValidUTF8(string(raw), "?")
}

var progressLineRe = regexp.MustCompile(`^\s*(\d+)%\s*$`)

// ParseProgressLine 判断一行输出是否为纯百分比进度（如 "50%"）
func ParseProgressLine(line string) (float64, bool) {
	m := progressLineRe.FindStringSubmatch(line)
	if len(m) != 2 {
		return 0, false
	}
	pct, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return float64(pct) / 100.0, true
}

// BuildJobEnv 生成注入给插件子进程的 CRONICLE_* 环境变量
func BuildJobEnv(job *model.Job, extra map[string]string) []string {
	env := os.Environ()
	for k, v := range extra {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}
	env = append(env,
		"CRONICLE=1.0",
		"JOB_ID="+job.ID,
		"JOB_NOW="+strconv.FormatInt(job.Now, 10),
		"JOB_LOG_FILE="+job.LogFile,
		"EVENT_ID="+job.Event,
		"EVENT_TITLE="+job.EventTitle,
	)
	for k, v := range job.Params {
		key := "JOB_PARAM_" + strings.ToUpper(strings.ReplaceAll(k, " ", "_"))
		env = append(env, fmt.Sprintf("%s=%v", key, v))
	}
	return env
}

// ParamString 读取插件参数为字符串
func ParamString(params map[string]any, key, def string) string {
	if params == nil {
		return def
	}
	v, ok := params[key]
	if !ok || v == nil {
		return def
	}
	return fmt.Sprintf("%v", v)
}

// ParamBool 读取插件参数为布尔值
func ParamBool(params map[string]any, key string) bool {
	if params == nil {
		return false
	}
	v, ok := params[key]
	if !ok || v == nil {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	case int:
		return t != 0
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		return s == "1" || s == "true" || s == "yes" || s == "on"
	default:
		return false
	}
}

// ParamInt 读取插件参数为整数
func ParamInt(params map[string]any, key string, def int) int {
	if params == nil {
		return def
	}
	v, ok := params[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(t))
		if err == nil {
			return n
		}
	}
	return def
}

// ExecuteJob 分发执行内置或外部插件
func ExecuteJob(ctx context.Context, job *model.Job, extraEnv map[string]string, lw *LogWriter, cb RunCallbacks) (int, string) {
	switch job.Command {
	case "builtin:shell":
		return runBuiltinShell(ctx, job, extraEnv, lw, cb)
	case "builtin:url":
		return runBuiltinURL(ctx, job, lw, cb)
	case "builtin:test":
		return runBuiltinTest(ctx, job, lw, cb)
	default:
		return runExternalPlugin(ctx, job, extraEnv, lw, cb)
	}
}

func makeErrorHTMLReport(stderrText string) *model.JobHTMLReport {
	trimmed := strings.TrimSpace(stderrText)
	if trimmed == "" {
		return nil
	}
	return &model.JobHTMLReport{
		Title:   "Error Output",
		Content: "<pre>" + html.EscapeString(trimmed) + "</pre>",
	}
}

func formatLogLineWithTimestamp(line string) string {
	return fmt.Sprintf("[%s] %s", time.Now().Format("2006-01-02 15:04:05"), line)
}

func tryParseJSONLine(line string) (UpdateMessage, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
		return UpdateMessage{}, false
	}
	var msg UpdateMessage
	if err := json.Unmarshal(bytes.TrimSpace([]byte(trimmed)), &msg); err != nil {
		return UpdateMessage{}, false
	}
	return msg, true
}
