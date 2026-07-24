package brain

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

// StreamChunk represents a single token chunk from an SSE LLM stream.
type StreamChunk struct {
	Token string
	Done  bool
	Error error
}

// Message is an OpenAI-compatible chat message.
type Message struct {
	Role    string `json:"role"` // system | user | assistant
	Content string `json:"content"`
}

// ChatRequest is the input to an LLM completion call.
type ChatRequest struct {
	Messages    []Message
	MaxTokens   int
	Temperature float64
}

// LLMProvider abstracts different LLM backends.
type LLMProvider interface {
	Name() string
	ChatCompletion(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
}

// GenericLLMProvider supports any OpenAI-compatible, Custom, Groq, Ollama, OpenRouter, or LM Studio endpoint.
type GenericLLMProvider struct {
	providerName  string
	apiKey        string
	model         string
	baseURL       string
	customHeaders map[string]string
	client        *http.Client
	log           *zap.Logger
}

// NewGenericLLMProvider creates a highly customizable LLM client.
func NewGenericLLMProvider(
	name string,
	apiKey string,
	model string,
	baseURL string,
	customHeaders map[string]string,
	timeoutSeconds int,
	log *zap.Logger,
) *GenericLLMProvider {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 120
	}
	if customHeaders == nil {
		customHeaders = make(map[string]string)
	}
	// Clean baseURL
	baseURL = strings.TrimRight(baseURL, "/")

	return &GenericLLMProvider{
		providerName:  name,
		apiKey:        apiKey,
		model:         model,
		baseURL:       baseURL,
		customHeaders: customHeaders,
		client:        &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second},
		log:           log,
	}
}

func (p *GenericLLMProvider) Name() string { return p.providerName }

func (p *GenericLLMProvider) ChatCompletion(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error) {
	ch := make(chan StreamChunk, 64)

	body := map[string]interface{}{
		"model":       p.model,
		"messages":    req.Messages,
		"stream":      true,
	}
	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}
	if req.Temperature > 0 {
		body["temperature"] = req.Temperature
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("%s: marshal request: %w", p.providerName, err)
	}

	go func() {
		defer close(ch)
		var lastErr error

		// Exponential backoff retry (3 attempts)
		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				delay := time.Duration(math.Pow(2, float64(attempt))) * time.Second
				p.log.Info("brain: retrying LLM request",
					zap.String("provider", p.providerName),
					zap.Int("attempt", attempt+1),
					zap.Duration("delay", delay),
					zap.Error(lastErr))
				select {
				case <-ctx.Done():
					ch <- StreamChunk{Error: ctx.Err()}
					return
				case <-time.After(delay):
				}
			}

			lastErr = p.stream(ctx, bodyBytes, ch)
			if lastErr == nil {
				return
			}
		}
		ch <- StreamChunk{Error: fmt.Errorf("%s: all retries failed: %w", p.providerName, lastErr)}
	}()

	return ch, nil
}

// stream performs one SSE streaming request and sends chunks to ch.
func (p *GenericLLMProvider) stream(ctx context.Context, bodyBytes []byte, ch chan<- StreamChunk) error {
	endpoint := p.baseURL
	if !strings.HasSuffix(endpoint, "/chat/completions") && !strings.HasSuffix(endpoint, "/completions") {
		endpoint = endpoint + "/chat/completions"
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}

	// Default Headers
	if p.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	// Inject User-Defined Custom Headers
	for key, val := range p.customHeaders {
		httpReq.Header.Set(key, val)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%s: HTTP %d — %s", p.providerName, resp.StatusCode, string(body))
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			ch <- StreamChunk{Done: true}
			return nil
		}

		// Try OpenAI standard SSE format
		var event struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &event); err == nil && len(event.Choices) > 0 {
			token := event.Choices[0].Delta.Content
			if token != "" {
				ch <- StreamChunk{Token: token}
				continue
			}
		}

		// Fallback for custom / Ollama raw response format: {"response": "token"}
		var rawEvent struct {
			Response string `json:"response"`
		}
		if err := json.Unmarshal([]byte(data), &rawEvent); err == nil && rawEvent.Response != "" {
			ch <- StreamChunk{Token: rawEvent.Response}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

// Convenience alias constructors
type GroqProvider struct{ *GenericLLMProvider }
type OpenAIProvider struct{ *GenericLLMProvider }
type OllamaProvider struct{ *GenericLLMProvider }
type OpenRouterProvider struct{ *GenericLLMProvider }
type CustomProvider struct{ *GenericLLMProvider }
