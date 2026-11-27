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
