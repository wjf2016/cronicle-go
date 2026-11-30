package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 定义 Cronicle Go 单机版的全部运行配置
type Config struct {
	ListenAddr     string `yaml:"listen_addr" json:"listen_addr"`
	HTTPPort       int    `yaml:"http_port" json:"http_port"`
	BaseAppURL     string `yaml:"base_app_url" json:"base_app_url"`
	OpenBrowser    *bool  `yaml:"open_browser,omitempty" json:"open_browser"`
	NoOpen         bool   `yaml:"-" json:"-"`
	DataDir        string `yaml:"data_dir" json:"data_dir"`
	DBPath         string `yaml:"db_path" json:"db_path"`
	LogDir         string `yaml:"log_dir" json:"log_dir"`
	QueueDir       string `yaml:"queue_dir" json:"queue_dir"`
	SecretKey      string `yaml:"secret_key" json:"secret_key"`
	ConfigFilePath string `yaml:"-" json:"-"`

	// TLS / HTTPS
	TLSEnabled  bool   `yaml:"tls_enabled" json:"tls_enabled"`
	TLSCertFile string `yaml:"tls_cert_file" json:"tls_cert_file"`
	TLSKeyFile  string `yaml:"tls_key_file" json:"tls_key_file"`

	// 调度与作业控制
	SchedulerStartupGrace int               `yaml:"scheduler_startup_grace" json:"scheduler_startup_grace"`
	MaintenanceTime       string            `yaml:"maintenance_time" json:"maintenance_time"`
	ListRowMax            int               `yaml:"list_row_max" json:"list_row_max"`
	JobDataExpireDays     int               `yaml:"job_data_expire_days" json:"job_data_expire_days"`
	ChildKillTimeout      int               `yaml:"child_kill_timeout" json:"child_kill_timeout"`
	MaxJobs               int               `yaml:"max_jobs" json:"max_jobs"`
	TrackManualJobs       bool              `yaml:"track_manual_jobs" json:"track_manual_jobs"`
	JobMemoryMax          int64             `yaml:"job_memory_max" json:"job_memory_max"`
	JobMemorySustain      int               `yaml:"job_memory_sustain" json:"job_memory_sustain"`
	JobCPUMax             int               `yaml:"job_cpu_max" json:"job_cpu_max"`
	JobCPUSustain         int               `yaml:"job_cpu_sustain" json:"job_cpu_sustain"`
	JobLogMaxSize         int64             `yaml:"job_log_max_size" json:"job_log_max_size"`
	JobEnv                map[string]string `yaml:"job_env" json:"job_env"`
	DebugLevel            int               `yaml:"debug_level" json:"debug_level"`

	// 认证与账号策略
	SessionExpireDays     int            `yaml:"session_expire_days" json:"session_expire_days"`
	MaxFailedLoginsPerHr  int            `yaml:"max_failed_logins_per_hour" json:"max_failed_logins_per_hour"`
	FreeAccounts          bool           `yaml:"free_accounts" json:"free_accounts"`
	AllowPasswordRecovery bool           `yaml:"allow_password_recovery" json:"allow_password_recovery"`
	DefaultPrivileges     map[string]int `yaml:"default_privileges" json:"default_privileges"`

	// 通知策略 (Webhook & SMTP)
	UniversalWebHook     string            `yaml:"universal_web_hook" json:"universal_web_hook"`
	WebHookTextTemplates map[string]string `yaml:"web_hook_text_templates" json:"web_hook_text_templates"`
	WebHookCustomData    map[string]any    `yaml:"web_hook_custom_data" json:"web_hook_custom_data"`
	WebHookConfigKeys    []string          `yaml:"web_hook_config_keys" json:"web_hook_config_keys"`
	EmailOnManualAbort   bool              `yaml:"email_on_manual_abort" json:"email_on_manual_abort"`
	SMTP                 SMTPConfig        `yaml:"smtp" json:"smtp"`
}

// SMTPConfig 定义现代 SMTP 邮件通知配置
type SMTPConfig struct {
	Enabled         bool   `yaml:"enabled" json:"enabled"`
	Hostname        string `yaml:"hostname" json:"hostname"`
	Port            int    `yaml:"port" json:"port"`
	Username        string `yaml:"username" json:"username"`
	Password        string `yaml:"password" json:"password"`
	From            string `yaml:"from" json:"from"`
	TLSMode         string `yaml:"tls_mode" json:"tls_mode"` // none | starttls | tls
	SkipCertVerify  bool   `yaml:"skip_cert_verify" json:"skip_cert_verify"`
	MaxEmailsPerDay int    `yaml:"max_emails_per_day" json:"max_emails_per_day"`
}

// CLIOverrides 表示命令行显式传入的覆盖选项
type CLIOverrides struct {
	ConfigPath  string
	ListenAddr  string
	Port        int
	DataDir     string
	BaseAppURL  string
	TLSCertFile string
	TLSKeyFile  string
	NoOpen      bool
	Debug       bool
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "cronicle_fallback_secret_key_change_me"
	}
	return hex.EncodeToString(b)
}

func defaultWebHookTextTemplates() map[string]string {
	return map[string]string{
		"job_start":          "Job started on [hostname]: [event_title] [job_details_url]",
		"job_complete":       "Job completed successfully on [hostname]: [event_title] [job_details_url]",
		"job_failure":        "Job failed on [hostname]: [event_title]: Error [code]: [description] [job_details_url]",
		"job_launch_failure": "Failed to launch scheduled event: [event_title]: [description] [edit_event_url]",
	}
}

func boolPtr(v bool) *bool {
	return &v
}

// DefaultConfig 生成带合理默认值的配置对象
func DefaultConfig(baseDir string) *Config {
	return &Config{
		ListenAddr:            "127.0.0.1",
		HTTPPort:              3012,
		BaseAppURL:            "",
		OpenBrowser:           nil,
		DataDir:               filepath.Join(baseDir, "data"),
		DBPath:                "",
		LogDir:                filepath.Join(baseDir, "logs"),
		QueueDir:              filepath.Join(baseDir, "queue"),
		SecretKey:             randomHex(32),
		SchedulerStartupGrace: 3,
		MaintenanceTime:       "04:00",
		ListRowMax:            10000,
		JobDataExpireDays:     180,
		ChildKillTimeout:      10,
		MaxJobs:               0,
		TrackManualJobs:       false,
		JobMemoryMax:          1073741824, // 1 GB
		JobMemorySustain:      0,
		JobCPUMax:             0,
		JobCPUSustain:         0,
		JobLogMaxSize:         0,
		JobEnv:                map[string]string{},
		DebugLevel:            5,
		SessionExpireDays:     30,
		MaxFailedLoginsPerHr:  10,
		FreeAccounts:          false,
		AllowPasswordRecovery: false,
		DefaultPrivileges: map[string]int{
			"admin":         0,
			"create_events": 1,
			"edit_events":   1,
			"delete_events": 1,
			"run_events":    0,
			"abort_events":  0,
			"state_update":  0,
		},
		WebHookTextTemplates: defaultWebHookTextTemplates(),
		WebHookCustomData:    map[string]any{},
		WebHookConfigKeys:    []string{},
		SMTP: SMTPConfig{
			Enabled:  false,
			Hostname: "localhost",
			Port:     25,
			From:     "admin@localhost",
			TLSMode:  "starttls",
		},
	}
}

// LoadOrInit 加载或初始化配置文件，并应用 CLI 覆盖与严格校验
func LoadOrInit(overrides CLIOverrides) (*Config, bool, error) {
	if overrides.ListenAddr != "" && overrides.ListenAddr != "127.0.0.1" && overrides.ListenAddr != "0.0.0.0" {
		return nil, false, fmt.Errorf("非法的监听网卡地址 %q：仅允许 127.0.0.1（仅本机访问）或 0.0.0.0（监听所有网卡）", overrides.ListenAddr)
	}
	if overrides.Port != 0 && (overrides.Port < 1 || overrides.Port > 65535) {
		return nil, false, fmt.Errorf("非法的监听端口 %d：必须在 1..65535 之间", overrides.Port)
	}

	baseDir := BaseExecutableDir()
	cfg := DefaultConfig(baseDir)

	configPath := strings.TrimSpace(overrides.ConfigPath)
	created := false

	if configPath == "" {
		yamlPath := filepath.Join(baseDir, "cronicle.yaml")
		ymlPath := filepath.Join(baseDir, "cronicle.yml")
		jsonPath := filepath.Join(baseDir, "config.json")
		switch {
		case fileExists(yamlPath):
			configPath = yamlPath
		case fileExists(ymlPath):
			configPath = ymlPath
		case fileExists(jsonPath):
			configPath = jsonPath
		default:
			configPath = yamlPath
			if err := writeDefaultYAML(configPath, cfg); err != nil {
				return nil, false, fmt.Errorf("自动生成默认配置文件失败 (%s): %w", configPath, err)
			}
			created = true
		}
	} else if !fileExists(configPath) {
		return nil, false, fmt.Errorf("指定的配置文件不存在: %s", configPath)
	}

	cfg.ConfigFilePath = configPath

	if !created {
		raw, err := os.ReadFile(configPath)
		if err != nil {
			return nil, false, fmt.Errorf("读取配置文件失败 (%s): %w", configPath, err)
		}
		// 若配置文件定义了 web_hook_text_templates，按原版整表替换而非与默认模板合并
		cfg.WebHookTextTemplates = nil
		ext := strings.ToLower(filepath.Ext(configPath))
		if ext == ".json" {
			if err := json.Unmarshal(raw, cfg); err != nil {
				return nil, false, fmt.Errorf("解析 JSON 配置文件失败: %w", err)
			}
		} else {
			if err := yaml.Unmarshal(raw, cfg); err != nil {
				return nil, false, fmt.Errorf("解析 YAML 配置文件失败: %w", err)
			}
		}
	}

	// 应用 CLI 覆盖
	if overrides.ListenAddr != "" {
		cfg.ListenAddr = strings.TrimSpace(overrides.ListenAddr)
	}
	if overrides.Port > 0 {
		cfg.HTTPPort = overrides.Port
	}
	if overrides.DataDir != "" {
		cfg.DataDir = strings.TrimSpace(overrides.DataDir)
	}
	if overrides.BaseAppURL != "" {
		cfg.BaseAppURL = strings.TrimRight(strings.TrimSpace(overrides.BaseAppURL), "/")
	}
	if overrides.TLSCertFile != "" || overrides.TLSKeyFile != "" {
		cfg.TLSCertFile = overrides.TLSCertFile
		cfg.TLSKeyFile = overrides.TLSKeyFile
		if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
			cfg.TLSEnabled = true
		}
	}
	if overrides.NoOpen {
		cfg.NoOpen = true
		cfg.OpenBrowser = boolPtr(false)
	}
	if overrides.Debug {
		cfg.DebugLevel = 9
	}

	// 补全与规范化相对路径（相对于基准目录）
	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(baseDir, "data")
	} else if !filepath.IsAbs(cfg.DataDir) {
		cfg.DataDir = filepath.Join(baseDir, cfg.DataDir)
	}
	if cfg.DBPath == "" {
		cfg.DBPath = filepath.Join(cfg.DataDir, "cronicle.db")
	} else if !filepath.IsAbs(cfg.DBPath) {
		cfg.DBPath = filepath.Join(baseDir, cfg.DBPath)
	}
	if cfg.LogDir == "" {
		cfg.LogDir = filepath.Join(baseDir, "logs")
	} else if !filepath.IsAbs(cfg.LogDir) {
		cfg.LogDir = filepath.Join(baseDir, cfg.LogDir)
	}
	if cfg.QueueDir == "" {
		cfg.QueueDir = filepath.Join(baseDir, "queue")
	} else if !filepath.IsAbs(cfg.QueueDir) {
		cfg.QueueDir = filepath.Join(baseDir, cfg.QueueDir)
	}
	if cfg.TLSCertFile != "" && !filepath.IsAbs(cfg.TLSCertFile) {
		cfg.TLSCertFile = filepath.Join(baseDir, cfg.TLSCertFile)
	}
	if cfg.TLSKeyFile != "" && !filepath.IsAbs(cfg.TLSKeyFile) {
		cfg.TLSKeyFile = filepath.Join(baseDir, cfg.TLSKeyFile)
	}

	if cfg.SecretKey == "" || cfg.SecretKey == "CHANGE_ME" {
		cfg.SecretKey = randomHex(32)
	}
	if cfg.ChildKillTimeout <= 0 {
		cfg.ChildKillTimeout = 10
	}
	if cfg.SessionExpireDays <= 0 {
		cfg.SessionExpireDays = 30
	}
	if cfg.JobDataExpireDays <= 0 {
		cfg.JobDataExpireDays = 180
	}
	if cfg.DefaultPrivileges == nil {
		cfg.DefaultPrivileges = DefaultConfig(baseDir).DefaultPrivileges
	}
	if len(cfg.WebHookTextTemplates) == 0 {
		cfg.WebHookTextTemplates = defaultWebHookTextTemplates()
	}
	if cfg.JobEnv == nil {
		cfg.JobEnv = map[string]string{}
	}

	if err := cfg.Validate(); err != nil {
		return nil, created, err
	}

	if cfg.BaseAppURL == "" {
		scheme := "http"
		if cfg.TLSEnabled {
			scheme = "https"
		}
		cfg.BaseAppURL = fmt.Sprintf("%s://127.0.0.1:%d", scheme, cfg.HTTPPort)
	}

	return cfg, created, nil
}

// Validate 严格校验监听地址、端口与 TLS 配置
func (c *Config) Validate() error {
	if c.ListenAddr != "127.0.0.1" && c.ListenAddr != "0.0.0.0" {
		return fmt.Errorf("非法的监听网卡地址 %q：仅允许 127.0.0.1（仅本机访问）或 0.0.0.0（监听所有网卡）", c.ListenAddr)
	}
	if c.HTTPPort < 1 || c.HTTPPort > 65535 {
		return fmt.Errorf("非法的监听端口 %d：必须在 1..65535 之间", c.HTTPPort)
	}
	if c.TLSEnabled {
		if c.TLSCertFile == "" || c.TLSKeyFile == "" {
			return errors.New("已启用 TLS，但未提供 tls_cert_file 或 tls_key_file")
		}
		if !fileExists(c.TLSCertFile) {
			return fmt.Errorf("TLS 证书文件不存在: %s", c.TLSCertFile)
		}
		if !fileExists(c.TLSKeyFile) {
			return fmt.Errorf("TLS 私钥文件不存在: %s", c.TLSKeyFile)
		}
	}
	return nil
}

// ShouldOpenBrowser 判断当前启动是否应在系统默认浏览器中打开页面
func (c *Config) ShouldOpenBrowser() bool {
	return c.shouldOpenBrowser(runtime.GOOS)
}

func (c *Config) shouldOpenBrowser(goos string) bool {
	if goos == "linux" || c.NoOpen {
		return false
	}
	if c.OpenBrowser != nil {
		return *c.OpenBrowser
	}
	return goos == "windows"
}

// BrowserOpenURL 返回本机打开浏览器应访问的地址
func (c *Config) BrowserOpenURL() string {
	scheme := "http"
	if c.TLSEnabled {
		scheme = "https"
	}
	return fmt.Sprintf("%s://127.0.0.1:%d", scheme, c.HTTPPort)
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func writeDefaultYAML(path string, cfg *Config) error {
	// 默认生成的配置文件使用相对路径并留空 open_browser，避免绑死当前主机路径与系统差异，便于跨平台迁移
	persisted := *cfg
	persisted.DataDir = "data"
	persisted.LogDir = "logs"
	persisted.QueueDir = "queue"
	persisted.OpenBrowser = nil

	data, err := yaml.Marshal(&persisted)
	if err != nil {
		return err
	}
	header := "# Cronicle Go 单机版配置文件\n" +
		"# listen_addr 仅允许 \"127.0.0.1\"（仅本机访问）或 \"0.0.0.0\"（监听所有网卡）\n" +
		"# data_dir / log_dir / queue_dir 支持相对路径（相对于程序所在目录），便于跨机器迁移\n" +
		"# Windows 默认启动自动打开浏览器（可配置 open_browser: false 关闭），Linux 始终不自动打开\n\n"
	return os.WriteFile(path, append([]byte(header), data...), 0644)
}
