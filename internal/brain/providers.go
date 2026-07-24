package brain

import (
	"fmt"

	"go.uber.org/zap"

	"github.com/dean/harvis-linux/internal/config"
)

// NewProvider creates an LLMProvider from the given config.
// Supported providers out-of-the-box: groq, openai, ollama, openrouter, or any "custom" endpoint.
func NewProvider(cfg config.LLMConfig, log *zap.Logger) (LLMProvider, error) {
	baseURL := cfg.BaseURL
	headers := cfg.CustomHeaders
	if headers == nil {
		headers = make(map[string]string)
	}

	switch cfg.Provider {
	case "groq":
		if baseURL == "" {
			baseURL = "https://api.groq.com/openai/v1"
		}
		if cfg.APIKey == "" {
			return nil, fmt.Errorf("brain: groq provider requires api_key (or HARVIS_LLM_API_KEY env var)")
		}
		return NewGenericLLMProvider("groq", cfg.APIKey, cfg.Model, baseURL, headers, cfg.TimeoutSeconds, log), nil

	case "openai":
		if baseURL == "" {
			baseURL = "https://api.openai.com/v1"
		}
		if cfg.APIKey == "" {
			return nil, fmt.Errorf("brain: openai provider requires api_key")
		}
		return NewGenericLLMProvider("openai", cfg.APIKey, cfg.Model, baseURL, headers, cfg.TimeoutSeconds, log), nil

	case "ollama":
		if baseURL == "" {
			baseURL = "http://localhost:11434/v1"
		}
		apiKey := cfg.APIKey
		if apiKey == "" {
			apiKey = "ollama" // Ollama allows dummy key
		}
		return NewGenericLLMProvider("ollama", apiKey, cfg.Model, baseURL, headers, cfg.TimeoutSeconds, log), nil

	case "openrouter":
		if baseURL == "" {
			baseURL = "https://openrouter.ai/api/v1"
		}
		if cfg.APIKey == "" {
			return nil, fmt.Errorf("brain: openrouter provider requires api_key")
		}
		return NewGenericLLMProvider("openrouter", cfg.APIKey, cfg.Model, baseURL, headers, cfg.TimeoutSeconds, log), nil

	case "custom":
		fallthrough
	default:
		// For any custom provider or local API proxy (LM Studio, vLLM, LocalAI, etc.)
		if baseURL == "" {
			return nil, fmt.Errorf("brain: custom provider requires base_url in config (e.g. http://localhost:1234/v1)")
		}
		providerName := cfg.Provider
		if providerName == "" {
			providerName = "custom"
		}
		return NewGenericLLMProvider(providerName, cfg.APIKey, cfg.Model, baseURL, headers, cfg.TimeoutSeconds, log), nil
	}
}
