package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config holds the full HARVIS daemon configuration.
type Config struct {
	Daemon     DaemonConfig     `toml:"daemon"`
	LLM        LLMConfig        `toml:"llm"`
	Voice      VoiceConfig      `toml:"voice"`
	Perception PerceptionConfig `toml:"perception"`
}

type DaemonConfig struct {
	Port     int    `toml:"port"`
	LogLevel string `toml:"log_level"`
}

type LLMConfig struct {
	Provider       string            `toml:"provider"`       // groq | openai | ollama | openrouter | custom
	APIKey         string            `toml:"api_key"`
	Model          string            `toml:"model"`
	MaxTokens      int               `toml:"max_tokens"`
	Temperature    float64           `toml:"temperature"`
	BaseURL        string            `toml:"base_url"`       // Custom API endpoint URL
	CustomHeaders  map[string]string `toml:"custom_headers"` // Custom HTTP headers
	SystemPrompt   string            `toml:"system_prompt"`  // Optional custom system prompt override
	TimeoutSeconds int               `toml:"timeout_seconds"`// HTTP client timeout
}

type VoiceConfig struct {
	Enabled    bool   `toml:"enabled"`
	WakeWord   string `toml:"wake_word"`
	ModelPath  string `toml:"model_path"`
	TTSEngine  string `toml:"tts_engine"` // espeak-ng | piper
	SampleRate int    `toml:"sample_rate"`
}

type PerceptionConfig struct {
	DisplayServer        string `toml:"display_server"`        // x11 | wayland
	ScreenshotMaxWidth   int    `toml:"screenshot_max_width"`
	ATSPIEnabled         bool   `toml:"atspi_enabled"`
	ATSPIDepthLimit      int    `toml:"atspi_depth_limit"`
	ATSPICacheDurationMs int    `toml:"atspi_cache_duration_ms"`
}

// Default returns sensible defaults for all settings.
func Default() *Config {
	return &Config{
		Daemon: DaemonConfig{
			Port:     19790,
			LogLevel: "info",
		},
		LLM: LLMConfig{
			Provider:       "groq",
			Model:          "llama-3.3-70b-versatile",
			MaxTokens:      4096,
			Temperature:    0.3,
			TimeoutSeconds: 120,
			CustomHeaders:  make(map[string]string),
		},
		Voice: VoiceConfig{
			Enabled:    true,
			WakeWord:   "hey harvis",
			ModelPath:  "./models/vosk-model-small-en-us-0.15",
			TTSEngine:  "espeak-ng",
			SampleRate: 16000,
		},
		Perception: PerceptionConfig{
			DisplayServer:        "x11",
			ScreenshotMaxWidth:   1024,
			ATSPIEnabled:         true,
			ATSPIDepthLimit:      5,
			ATSPICacheDurationMs: 500,
		},
	}
}

// Load reads config from the given path, falling back to defaults for
// missing fields. Environment variable HARVIS_LLM_API_KEY overrides api_key.
func Load(path string) (*Config, error) {
	cfg := Default()

	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return cfg, nil // Use defaults
		}
		path = filepath.Join(home, ".config", "harvis", "config.toml")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Config file doesn't exist yet — use defaults silently
		return cfg, nil
	}

	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, fmt.Errorf("config: failed to parse %s: %w", path, err)
	}

	// Environment variable override for API key (preferred for security)
	if envKey := os.Getenv("HARVIS_LLM_API_KEY"); envKey != "" {
		cfg.LLM.APIKey = envKey
	}

	return cfg, nil
}

// DefaultPath returns the OS-standard config file location.
func DefaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "harvis", "config.toml")
}
