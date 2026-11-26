package model

// User 表示系统用户账号
type User struct {
	Username   string         `json:"username"`
	Password   string         `json:"-"`
	FullName   string         `json:"full_name"`
	Email      string         `json:"email"`
	Active     bool           `json:"active"`
	Privileges map[string]int `json:"privileges"`
	Created    int64          `json:"created"`
	Modified   int64          `json:"modified"`
}

// Session 表示已登录用户的会话
type Session struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Created   int64  `json:"created"`
	ExpiresAt int64  `json:"expires_at"`
	IP        string `json:"ip,omitempty"`
	UserAgent string `json:"user_agent,omitempty"`
}

// APIKey 表示非交互式接口访问密钥
type APIKey struct {
	ID          string         `json:"id"`
	Key         string         `json:"key"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Active      bool           `json:"active"`
	Privileges  map[string]int `json:"privileges"`
	Username    string         `json:"username"`
	Created     int64          `json:"created"`
	Modified    int64          `json:"modified"`
}

// Principal 统一表示经过鉴权的用户或 APIKey 主体
type Principal struct {
	IsAPIKey   bool
	Username   string
	FullName   string
	Email      string
	APIKeyID   string
	APIKey     string
	APIKeyName string
	Privileges map[string]int
}

// Category 表示事件分类及默认资源与通知策略
type Category struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Enabled       bool   `json:"enabled"`
	MaxChildren   int    `json:"max_children"`
	NotifySuccess string `json:"notify_success"`
	NotifyFail    string `json:"notify_fail"`
	WebHook       string `json:"web_hook"`
	CPULimit      int    `json:"cpu_limit"`
	CPUSustain    int    `json:"cpu_sustain"`
	MemoryLimit   int64  `json:"memory_limit"`
	MemorySustain int    `json:"memory_sustain"`
	LogMaxSize    int64  `json:"log_max_size"`
	Color         string `json:"color"`
	Username      string `json:"username,omitempty"`
	APIKey        string `json:"api_key,omitempty"`
	Created       int64  `json:"created"`
	Modified      int64  `json:"modified"`
}

// PluginParam 表示插件的可视化参数字段定义
type PluginParam struct {
	ID    string   `json:"id"`
	Type  string   `json:"type"` // text | textarea | checkbox | hidden | select
	Title string   `json:"title"`
	Value any      `json:"value"`
	Size  int      `json:"size,omitempty"`
	Rows  int      `json:"rows,omitempty"`
	Items []string `json:"items,omitempty"`
}

// Plugin 表示作业执行插件定义
type Plugin struct {
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Enabled  bool          `json:"enabled"`
	Command  string        `json:"command"`
	Builtin  bool          `json:"builtin"`
	Params   []PluginParam `json:"params"`
	Cwd      string        `json:"cwd,omitempty"`
	UID      string        `json:"uid,omitempty"`
	GID      string        `json:"gid,omitempty"`
	Username string        `json:"username,omitempty"`
	APIKey   string        `json:"api_key,omitempty"`
	Created  int64         `json:"created"`
	Modified int64         `json:"modified"`
}

// Timing 表示分钟级日历定时规则（空切片代表不限制该维度）
type Timing struct {
	Years    []int `json:"years,omitempty"`
	Months   []int `json:"months,omitempty"`   // 1-12
	Days     []int `json:"days,omitempty"`     // 1-31
	Weekdays []int `json:"weekdays,omitempty"` // 0-6 (0=Sunday)
	Hours    []int `json:"hours,omitempty"`    // 0-23
	Minutes  []int `json:"minutes,omitempty"`  // 0-59
}

// Event 表示可调度的定时事件模板（单机版已移除 Target 与负载均衡 Algorithm）
type Event struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Enabled       bool           `json:"enabled"`
	Category      string         `json:"category"`
	Plugin        string         `json:"plugin"`
	Timezone      string         `json:"timezone"`
	Timing        *Timing        `json:"timing"`
	Params        map[string]any `json:"params"`
	MaxChildren   int            `json:"max_children"`
	Timeout       int            `json:"timeout"`
	Retries       int            `json:"retries"`
	RetryDelay    int            `json:"retry_delay"`
	CatchUp       bool           `json:"catch_up"`
	Detached      bool           `json:"detached"`
	Queue         bool           `json:"queue"`
	QueueMax      int            `json:"queue_max"`
	Chain         string         `json:"chain"`
	ChainError    string         `json:"chain_error"`
	NotifySuccess string         `json:"notify_success"`
	NotifyFail    string         `json:"notify_fail"`
	WebHook       string         `json:"web_hook"`
	CPULimit      int            `json:"cpu_limit"`
	CPUSustain    int            `json:"cpu_sustain"`
	MemoryLimit   int64          `json:"memory_limit"`
	MemorySustain int            `json:"memory_sustain"`
	LogMaxSize    int64          `json:"log_max_size"`
	Notes         string         `json:"notes"`
	Username      string         `json:"username,omitempty"`
	APIKey        string         `json:"api_key,omitempty"`
	Created       int64          `json:"created"`
	Modified      int64          `json:"modified"`
}

// ResourceMetric 记录 CPU 或内存的实时及聚合统计
type ResourceMetric struct {
	Current float64 `json:"current"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Total   float64 `json:"total"`
	Count   int64   `json:"count"`
}

// JobHTMLReport 表示作业自定义 HTML 报告
type JobHTMLReport struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Caption string `json:"caption,omitempty"`
}

// JobTableReport 表示作业结构化表格报告
type JobTableReport struct {
	Title   string   `json:"title"`
	Header  []string `json:"header"`
	Rows    [][]any  `json:"rows"`
	Caption string   `json:"caption,omitempty"`
}

// Job 表示 Event 的单次运行实例
type Job struct {
	ID            string         `json:"id"`
	Event         string         `json:"event"`
	EventTitle    string         `json:"event_title"`
	Category      string         `json:"category"`
	CategoryTitle string         `json:"category_title"`
	Plugin        string         `json:"plugin"`
	PluginTitle   string         `json:"plugin_title"`
	Command       string         `json:"command"`
	Builtin       bool           `json:"builtin"`
	Cwd           string         `json:"cwd,omitempty"`
	Timezone      string         `json:"timezone"`
	Params        map[string]any `json:"params"`
	Timing        *Timing        `json:"timing,omitempty"`
	Source        string         `json:"source"`
	SourceEvent   string         `json:"source_event,omitempty"`
	SourceJob     string         `json:"source_job,omitempty"`
	Username      string         `json:"username,omitempty"`
	APIKey        string         `json:"api_key,omitempty"`
	Hostname      string         `json:"hostname"`
	PID           int            `json:"pid"`
	Detached      bool           `json:"detached"`
	Now           int64          `json:"now"`
	TimeStart     float64        `json:"time_start"`
	TimeEnd       float64        `json:"time_end"`
	Elapsed       float64        `json:"elapsed"`
	Progress      float64        `json:"progress"`
	Complete      bool           `json:"complete"`
	Code          int            `json:"code"`
	Description   string         `json:"description"`
	AbortReason   string         `json:"abort_reason,omitempty"`
	LogFile       string         `json:"log_file"`
	LogFileSize   int64          `json:"log_file_size"`
	Perf          any            `json:"perf,omitempty"`
	Table         *JobTableReport `json:"table,omitempty"`
	HTML          *JobHTMLReport  `json:"html,omitempty"`
	CPU           ResourceMetric `json:"cpu"`
	Mem           ResourceMetric `json:"mem"`
	Chain         string         `json:"chain,omitempty"`
	ChainError    string         `json:"chain_error,omitempty"`
	ChainData     map[string]any `json:"chain_data,omitempty"`
	ChainParams   map[string]any `json:"chain_params,omitempty"`
	ChainCode     int            `json:"chain_code,omitempty"`
	ChainDesc     string         `json:"chain_description,omitempty"`
	NotifySuccess string         `json:"notify_success,omitempty"`
	NotifyFail    string         `json:"notify_fail,omitempty"`
	WebHook       string         `json:"web_hook,omitempty"`
	Timeout       int            `json:"timeout"`
	Retries       int            `json:"retries"`
	RetryDelay    int            `json:"retry_delay"`
	CPULimit      int            `json:"cpu_limit"`
	CPUSustain    int            `json:"cpu_sustain"`
	MemoryLimit   int64          `json:"memory_limit"`
	MemorySustain int            `json:"memory_sustain"`
	LogMaxSize    int64          `json:"log_max_size"`
	Label         string         `json:"label,omitempty"`
	Notes         string         `json:"notes,omitempty"`
	Pending       bool           `json:"pending,omitempty"`
	When          int64          `json:"when,omitempty"`
	ExpiresAt     int64          `json:"expires_at,omitempty"`
}

// JobSummary 表示历史记录列表中使用的轻量作业摘要
type JobSummary struct {
	ID            string         `json:"id"`
	Code          int            `json:"code"`
	Event         string         `json:"event"`
	EventTitle    string         `json:"event_title"`
	Category      string         `json:"category"`
	CategoryTitle string         `json:"category_title"`
	Plugin        string         `json:"plugin"`
	PluginTitle   string         `json:"plugin_title"`
	Hostname      string         `json:"hostname"`
	TimeStart     float64        `json:"time_start"`
	Elapsed       float64        `json:"elapsed"`
	Perf          any            `json:"perf,omitempty"`
	CPU           ResourceMetric `json:"cpu"`
	Mem           ResourceMetric `json:"mem"`
	LogFileSize   int64          `json:"log_file_size"`
	Description   string         `json:"description,omitempty"`
	Label         string         `json:"label,omitempty"`
	Action        string         `json:"action"`
	Epoch         int64          `json:"epoch"`
}

// Activity 表示审计日志条目
type Activity struct {
	ID          int64          `json:"id"`
	Action      string         `json:"action"`
	Epoch       int64          `json:"epoch"`
	Username    string         `json:"username,omitempty"`
	APIKey      string         `json:"api_key,omitempty"`
	APITitle    string         `json:"api_title,omitempty"`
	IP          string         `json:"ip,omitempty"`
	Description string         `json:"description,omitempty"`
	Data        map[string]any `json:"data,omitempty"`
}

// DailyStats 记录当日运行汇总指标
type DailyStats struct {
	JobsCompleted int64   `json:"jobs_completed"`
	JobsFailed    int64   `json:"jobs_failed"`
	EmailsSent    int64   `json:"emails_sent"`
	TotalElapsed  float64 `json:"total_elapsed"`
	TotalLogSize  int64   `json:"total_log_size"`
	StatsDay      string  `json:"stats_day"`
}

// FlaggedJob 记录资源超限持续检测起始时间
type FlaggedJob struct {
	MemExceededSince int64 `json:"mem_exceeded_since,omitempty"`
	CPUExceededSince int64 `json:"cpu_exceeded_since,omitempty"`
}

// SchedulerState 表示持久化的调度器运行状态
type SchedulerState struct {
	Enabled     bool                  `json:"enabled"`
	Cursors     map[string]int64      `json:"cursors"`
	Stats       DailyStats            `json:"stats"`
	JobCodes    map[string]int        `json:"job_codes"`
	FlaggedJobs map[string]FlaggedJob `json:"flagged_jobs,omitempty"`
}

// QueuedEvent 表示事件排队条目
type QueuedEvent struct {
	ID        int64          `json:"id"`
	EventID   string         `json:"event_id"`
	Payload   map[string]any `json:"payload"`
	CreatedAt int64          `json:"created_at"`
}

// SystemMetrics 表示当前单机服务器实时资源概览
type SystemMetrics struct {
	Hostname   string  `json:"hostname"`
	OS         string  `json:"os"`
	Arch       string  `json:"arch"`
	GoVersion  string  `json:"go_version"`
	PID        int     `json:"pid"`
	StartedAt  int64   `json:"started_at"`
	Uptime     int64   `json:"uptime"`
	CPUPercent float64 `json:"cpu_percent"`
	MemBytes   uint64  `json:"mem_bytes"`
}
