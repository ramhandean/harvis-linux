package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dean/harvis-linux/internal/config"
)

func TestConfigDefaultPort(t *testing.T) {
	cfg := config.Default()
	if cfg.Daemon.Port != 19790 {
		t.Fatalf("expected default port 19790, got %d", cfg.Daemon.Port)
	}
}

func TestConfigEnvOverride(t *testing.T) {
	os.Setenv("HARVIS_LLM_API_KEY", "test-secret-key")
	defer os.Unsetenv("HARVIS_LLM_API_KEY")

	// Create temp config file
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.toml")
	err := os.WriteFile(cfgPath, []byte("[daemon]\nport = 19790\n"), 0644)
	if err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LLM.APIKey != "test-secret-key" {
		t.Fatalf("expected API key override 'test-secret-key', got %q", cfg.LLM.APIKey)
	}
}
