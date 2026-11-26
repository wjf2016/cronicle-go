package storage

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "github.com/ncruces/go-sqlite3/driver"

	"cronicle-go/internal/model"
)

// Store 封装基于纯 Go SQLite 的单机持久化存储
type Store struct {
	db      *sql.DB
	idSeq   atomic.Uint64
	logDir  string
	expDays int
}

// Open 初始化目录、打开 SQLite 数据库、建表并完成默认种子数据初始化
// 若首次创建管理员账号，则返回非空的 initialAdminPass 供终端输出
func Open(dbPath, logDir string, expireDays int) (*Store, string, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, "", fmt.Errorf("创建数据库目录失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(logDir, "jobs"), 0755); err != nil {
		return nil, "", fmt.Errorf("创建作业日志目录失败: %w", err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)", filepath.ToSlash(dbPath))
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, "", fmt.Errorf("打开 SQLite 数据库失败: %w", err)
	}
	// 单连接池避免 SQLite 并发写锁竞争
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, "", fmt.Errorf("连接 SQLite 数据库失败: %w", err)
	}

	s := &Store{
		db:      db,
		logDir:  logDir,
		expDays: expireDays,
	}

	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, "", fmt.Errorf("初始化数据库表结构失败: %w", err)
	}

	initialPass, err := s.seedDefaults()
	if err != nil {
		_ = db.Close()
		return nil, "", fmt.Errorf("初始化默认种子数据失败: %w", err)
	}

	return s, initialPass, nil
}

// Close 关闭数据库连接
func (s *Store) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// NextID 生成与原版兼容的短唯一 ID（前缀 + base36 时间戳 + 序号）
func (s *Store) NextID(prefix string) string {
	seq := s.idSeq.Add(1) % (36 * 36)
	ms := time.Now().UnixMilli()
	return fmt.Sprintf("%s%08s%02s", prefix, toBase36(ms), toBase36(int64(seq)))
}

func toBase36(n int64) string {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	if n == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = digits[n%36]
		n /= 36
	}
	return string(buf[i:])
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
	username TEXT PRIMARY KEY,
	password_hash TEXT NOT NULL,
	full_name TEXT NOT NULL,
	email TEXT NOT NULL,
	active INTEGER NOT NULL DEFAULT 1,
	privileges_json TEXT NOT NULL,
	created INTEGER NOT NULL,
	modified INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	username TEXT NOT NULL,
	created INTEGER NOT NULL,
	expires_at INTEGER NOT NULL,
	ip TEXT NOT NULL DEFAULT '',
	user_agent TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_sessions_username ON sessions(username);
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS api_keys (
	id TEXT PRIMARY KEY,
	key_value TEXT NOT NULL UNIQUE,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	active INTEGER NOT NULL DEFAULT 1,
	privileges_json TEXT NOT NULL,
	username TEXT NOT NULL DEFAULT '',
	created INTEGER NOT NULL,
	modified INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	enabled INTEGER NOT NULL DEFAULT 1,
	max_children INTEGER NOT NULL DEFAULT 0,
	notify_success TEXT NOT NULL DEFAULT '',
	notify_fail TEXT NOT NULL DEFAULT '',
	web_hook TEXT NOT NULL DEFAULT '',
	cpu_limit INTEGER NOT NULL DEFAULT 0,
	cpu_sustain INTEGER NOT NULL DEFAULT 0,
	memory_limit INTEGER NOT NULL DEFAULT 0,
	memory_sustain INTEGER NOT NULL DEFAULT 0,
	log_max_size INTEGER NOT NULL DEFAULT 0,
	color TEXT NOT NULL DEFAULT '',
	username TEXT NOT NULL DEFAULT '',
	api_key TEXT NOT NULL DEFAULT '',
	created INTEGER NOT NULL,
	modified INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS plugins (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	enabled INTEGER NOT NULL DEFAULT 1,
	command TEXT NOT NULL,
	builtin INTEGER NOT NULL DEFAULT 0,
	params_json TEXT NOT NULL,
	cwd TEXT NOT NULL DEFAULT '',
	uid TEXT NOT NULL DEFAULT '',
	gid TEXT NOT NULL DEFAULT '',
	username TEXT NOT NULL DEFAULT '',
	api_key TEXT NOT NULL DEFAULT '',
	created INTEGER NOT NULL,
	modified INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS events (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	enabled INTEGER NOT NULL DEFAULT 1,
	category TEXT NOT NULL,
	plugin TEXT NOT NULL,
	timezone TEXT NOT NULL DEFAULT '',
	timing_json TEXT NOT NULL DEFAULT '{}',
	params_json TEXT NOT NULL DEFAULT '{}',
	max_children INTEGER NOT NULL DEFAULT 0,
	timeout INTEGER NOT NULL DEFAULT 0,
	retries INTEGER NOT NULL DEFAULT 0,
	retry_delay INTEGER NOT NULL DEFAULT 0,
	catch_up INTEGER NOT NULL DEFAULT 0,
	detached INTEGER NOT NULL DEFAULT 0,
	queue INTEGER NOT NULL DEFAULT 0,
	queue_max INTEGER NOT NULL DEFAULT 0,
	chain TEXT NOT NULL DEFAULT '',
	chain_error TEXT NOT NULL DEFAULT '',
	notify_success TEXT NOT NULL DEFAULT '',
	notify_fail TEXT NOT NULL DEFAULT '',
	web_hook TEXT NOT NULL DEFAULT '',
	cpu_limit INTEGER NOT NULL DEFAULT 0,
	cpu_sustain INTEGER NOT NULL DEFAULT 0,
	memory_limit INTEGER NOT NULL DEFAULT 0,
	memory_sustain INTEGER NOT NULL DEFAULT 0,
	log_max_size INTEGER NOT NULL DEFAULT 0,
	notes TEXT NOT NULL DEFAULT '',
	username TEXT NOT NULL DEFAULT '',
	api_key TEXT NOT NULL DEFAULT '',
	created INTEGER NOT NULL,
	modified INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_events_category ON events(category);
CREATE INDEX IF NOT EXISTS idx_events_plugin ON events(plugin);

CREATE TABLE IF NOT EXISTS event_queue (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	event_id TEXT NOT NULL,
	payload_json TEXT NOT NULL,
	created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_event_queue_event ON event_queue(event_id, id);

CREATE TABLE IF NOT EXISTS jobs (
	id TEXT PRIMARY KEY,
	event_id TEXT NOT NULL,
	event_title TEXT NOT NULL,
	category_id TEXT NOT NULL,
	category_title TEXT NOT NULL DEFAULT '',
	plugin_id TEXT NOT NULL,
	plugin_title TEXT NOT NULL DEFAULT '',
	hostname TEXT NOT NULL DEFAULT '',
	code INTEGER NOT NULL DEFAULT 0,
	description TEXT NOT NULL DEFAULT '',
	time_start REAL NOT NULL,
	time_end REAL NOT NULL DEFAULT 0,
	elapsed REAL NOT NULL DEFAULT 0,
	log_file_size INTEGER NOT NULL DEFAULT 0,
	label TEXT NOT NULL DEFAULT '',
	action TEXT NOT NULL DEFAULT 'job_complete',
	epoch INTEGER NOT NULL,
	expires_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_jobs_epoch ON jobs(epoch DESC);
CREATE INDEX IF NOT EXISTS idx_jobs_event_epoch ON jobs(event_id, epoch DESC);
CREATE INDEX IF NOT EXISTS idx_jobs_expires ON jobs(expires_at);

CREATE TABLE IF NOT EXISTS activity_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	action TEXT NOT NULL,
	epoch INTEGER NOT NULL,
	username TEXT NOT NULL DEFAULT '',
	api_key TEXT NOT NULL DEFAULT '',
	api_title TEXT NOT NULL DEFAULT '',
	ip TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	data_json TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS idx_activity_epoch ON activity_logs(id DESC);

CREATE TABLE IF NOT EXISTS scheduler_state (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	state_json TEXT NOT NULL,
	updated_at INTEGER NOT NULL
);
`
	_, err := s.db.Exec(schema)
	return err
}

func generateRandomPassword(length int) (string, error) {
	const charset = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	out := make([]byte, length)
	for i := range out {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		out[i] = charset[idx.Int64()]
	}
	return string(out), nil
}

func (s *Store) seedDefaults() (string, error) {
	now := time.Now().Unix()
	var initialPass string

	// 1. 默认管理员用户
	var userCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		return "", err
	}
	if userCount == 0 {
		pass, err := generateRandomPassword(12)
		if err != nil {
			return "", err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
		if err != nil {
			return "", err
		}
		privsJSON, _ := json.Marshal(map[string]int{"admin": 1})
		_, err = s.db.Exec(`
			INSERT INTO users (username, password_hash, full_name, email, active, privileges_json, created, modified)
			VALUES (?, ?, ?, ?, 1, ?, ?, ?)`,
			"admin", string(hash), "Administrator", "admin@localhost", string(privsJSON), now, now,
		)
		if err != nil {
			return "", err
		}
		initialPass = pass
	}

	// 2. 默认分类 General
	var catCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM categories`).Scan(&catCount); err != nil {
		return initialPass, err
	}
	if catCount == 0 {
		_, err := s.db.Exec(`
			INSERT INTO categories (id, title, description, enabled, max_children, username, created, modified)
			VALUES (?, ?, ?, 1, 0, 'admin', ?, ?)`,
			"general", "General", "For events that don't fit anywhere else.", now, now,
		)
		if err != nil {
			return initialPass, err
		}
	}

	// 3. 三大内置插件（Go 原生执行）
	var plugCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM plugins`).Scan(&plugCount); err != nil {
		return initialPass, err
	}
	if plugCount == 0 {
		builtinPlugins := []model.Plugin{
			{
				ID:       "shellplug",
				Title:    "Shell Script",
				Enabled:  true,
				Command:  "builtin:shell",
				Builtin:  true,
				Username: "admin",
				Created:  now,
				Modified: now,
				Params: []model.PluginParam{
					{ID: "interpreter", Type: "select", Title: "Interpreter", Items: []string{"auto", "cmd", "powershell", "sh", "bash"}, Value: "auto"},
					{ID: "script", Type: "textarea", Rows: 10, Title: "Script Source", Value: "@echo off\r\nREM Windows default cmd.exe (.bat); switch Interpreter or use #!/bin/sh on Linux\r\necho Hello from Cronicle Go!"},
					{ID: "annotate", Type: "checkbox", Title: "Add Date/Time Stamps to Log", Value: 0},
					{ID: "json", Type: "checkbox", Title: "Interpret JSON in Output", Value: 0},
				},
			},
			{
				ID:       "urlplug",
				Title:    "HTTP Request",
				Enabled:  true,
				Command:  "builtin:url",
				Builtin:  true,
				Username: "admin",
				Created:  now,
				Modified: now,
				Params: []model.PluginParam{
					{ID: "method", Type: "select", Title: "Method", Items: []string{"GET", "HEAD", "POST", "PUT", "DELETE"}, Value: "GET"},
					{ID: "url", Type: "textarea", Rows: 3, Title: "URL", Value: "http://"},
					{ID: "headers", Type: "textarea", Rows: 4, Title: "Request Headers", Value: "User-Agent: Cronicle-Go/1.0"},
					{ID: "data", Type: "textarea", Rows: 4, Title: "Request Body", Value: ""},
					{ID: "timeout", Type: "text", Size: 5, Title: "Timeout (Seconds)", Value: "30"},
					{ID: "connect_timeout", Type: "text", Size: 5, Title: "Connect Timeout (Seconds)", Value: "10"},
					{ID: "follow", Type: "checkbox", Title: "Follow Redirects", Value: 0},
					{ID: "ssl_cert_bypass", Type: "checkbox", Title: "SSL Cert Bypass", Value: 0},
					{ID: "success_match", Type: "text", Size: 20, Title: "Success Match", Value: ""},
					{ID: "error_match", Type: "text", Size: 20, Title: "Error Match", Value: ""},
				},
			},
			{
				ID:       "testplug",
				Title:    "Test Plugin",
				Enabled:  true,
				Command:  "builtin:test",
				Builtin:  true,
				Username: "admin",
				Created:  now,
				Modified: now,
				Params: []model.PluginParam{
					{ID: "duration", Type: "text", Size: 10, Title: "Test Duration (seconds)", Value: "10"},
					{ID: "progress", Type: "checkbox", Title: "Report Progress", Value: 1},
					{ID: "burn", Type: "checkbox", Title: "Burn Memory/CPU", Value: 0},
					{ID: "action", Type: "select", Title: "Simulate Action", Items: []string{"Success", "Failure", "Crash"}, Value: "Success"},
					{ID: "secret", Type: "hidden", Title: "Secret", Value: "Will not be shown in Event UI"},
				},
			},
		}

		for _, p := range builtinPlugins {
			paramsJSON, _ := json.Marshal(p.Params)
			_, err := s.db.Exec(`
				INSERT INTO plugins (id, title, enabled, command, builtin, params_json, username, created, modified)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				p.ID, p.Title, boolToInt(p.Enabled), p.Command, boolToInt(p.Builtin), string(paramsJSON), p.Username, p.Created, p.Modified,
			)
			if err != nil {
				return initialPass, err
			}
		}
	}

	// 4. 调度器状态
	var stateCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM scheduler_state WHERE id = 1`).Scan(&stateCount); err != nil {
		return initialPass, err
	}
	if stateCount == 0 {
		state := model.SchedulerState{
			Enabled:  true,
			Cursors:  map[string]int64{},
			JobCodes: map[string]int{},
			Stats: model.DailyStats{
				StatsDay: time.Now().Format("2006-01-02"),
			},
		}
		stateJSON, _ := json.Marshal(state)
		_, err := s.db.Exec(`INSERT INTO scheduler_state (id, state_json, updated_at) VALUES (1, ?, ?)`, string(stateJSON), now)
		if err != nil {
			return initialPass, err
		}
	}

	return initialPass, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func intToBool(v int) bool {
	return v != 0
}
