package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateListenAddr(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig(dir)
	cfg.ListenAddr = "127.0.0.1"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected 127.0.0.1 valid, got %v", err)
	}
	cfg.ListenAddr = "0.0.0.0"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected 0.0.0.0 valid, got %v", err)
	}
	cfg.ListenAddr = "192.168.1.10"
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected 192.168.1.10 invalid, got nil")
	}
}

func TestLoadOrInitYAMLAndOverrides(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "cronicle.yaml")
	if err := os.WriteFile(cfgPath, []byte("listen_addr: 127.0.0.1\nhttp_port: 3012\n"), 0644); err != nil {
		t.Fatalf("write temp config failed: %v", err)
	}

	cfg, created, err := LoadOrInit(CLIOverrides{
		ConfigPath: cfgPath,
		DataDir:    dir,
		Port:       4000,
	})
	if err != nil {
		t.Fatalf("LoadOrInit failed: %v", err)
	}
	if cfg.HTTPPort != 4000 {
		t.Fatalf("expected port 4000, got %d", cfg.HTTPPort)
	}
	if created {
		t.Fatalf("did not expect config to be created when file exists")
	}
}

func TestLoadOrInitCreatesRelativePathConfig(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	cfg, created, err := LoadOrInit(CLIOverrides{})
	if err != nil {
		t.Fatalf("LoadOrInit failed: %v", err)
	}
	if !created {
		t.Fatalf("expected config to be created in empty dir")
	}
	if cfg.ConfigFilePath != filepath.Join(dir, "cronicle.yaml") {
		t.Fatalf("expected config in %q, got %q", dir, cfg.ConfigFilePath)
	}
	if cfg.DataDir != filepath.Join(dir, "data") {
		t.Fatalf("expected runtime data dir resolved to %q, got %q", filepath.Join(dir, "data"), cfg.DataDir)
	}
}

func TestBaseExecutableDirAndRelativeDataDir(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd failed: %v", err)
	}
	if got := BaseExecutableDir(); got != cwd {
		t.Fatalf("expected BaseExecutableDir=%q, got %q", cwd, got)
	}
}

func TestWebHookTextTemplatesOverridesDefaultMap(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "cronicle.yaml")
	content := `
listen_addr: 127.0.0.1
http_port: 3012
universal_web_hook: https://example.com/hook
web_hook_text_templates:
  job_failure: '失败: [event_title]'
web_hook_config_keys:
  - base_app_url
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatalf("write temp config failed: %v", err)
	}

	cfg, _, err := LoadOrInit(CLIOverrides{
		ConfigPath: cfgPath,
		DataDir:    dir,
	})
	if err != nil {
		t.Fatalf("LoadOrInit failed: %v", err)
	}
	if len(cfg.WebHookTextTemplates) != 1 || cfg.WebHookTextTemplates["job_failure"] != "失败: [event_title]" {
		t.Fatalf("expected only job_failure template, got %#v", cfg.WebHookTextTemplates)
	}
	if _, exists := cfg.WebHookTextTemplates["job_start"]; exists {
		t.Fatalf("did not expect default job_start template to be merged")
	}
	if len(cfg.WebHookConfigKeys) != 1 || cfg.WebHookConfigKeys[0] != "base_app_url" {
		t.Fatalf("expected web_hook_config_keys to contain base_app_url, got %#v", cfg.WebHookConfigKeys)
	}
}

func TestShouldOpenBrowser(t *testing.T) {
	cfg := DefaultConfig(t.TempDir())
	if !cfg.shouldOpenBrowser("windows") {
		t.Fatalf("expected windows default to open browser")
	}
	if cfg.shouldOpenBrowser("linux") {
		t.Fatalf("expected linux default not to open browser")
	}

	cfg.OpenBrowser = boolPtr(true)
	if cfg.shouldOpenBrowser("linux") {
		t.Fatalf("expected linux never to open browser even when open_browser=true")
	}
	if !cfg.shouldOpenBrowser("windows") {
		t.Fatalf("expected windows to open browser when open_browser=true")
	}

	cfg.NoOpen = true
	if cfg.shouldOpenBrowser("windows") {
		t.Fatalf("expected NoOpen to disable opening browser")
	}
}

func TestWriteDefaultYAMLUsesRelativePaths(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "cronicle.yaml")
	cfg := DefaultConfig(dir)
	if err := writeDefaultYAML(cfgPath, cfg); err != nil {
		t.Fatalf("writeDefaultYAML failed: %v", err)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read generated yaml failed: %v", err)
	}
	text := string(raw)
	for _, want := range []string{"data_dir: data", "log_dir: logs", "queue_dir: queue"} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected generated yaml to contain %q, got:\n%s", want, text)
		}
	}
	if strings.Contains(text, "\nopen_browser:") {
		t.Fatalf("did not expect generated yaml to pin open_browser, got:\n%s", text)
	}
}
