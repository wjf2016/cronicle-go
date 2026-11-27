package config

import (
	"os"
	"path/filepath"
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

	cfg, created, err := LoadOrInit(CLIOverrides{
		DataDir: dir,
		Port:    4000,
	})
	if err != nil {
		t.Fatalf("LoadOrInit failed: %v", err)
	}
	if cfg.HTTPPort != 4000 {
		t.Fatalf("expected port 4000, got %d", cfg.HTTPPort)
	}
	_ = created
	_ = cfgPath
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
