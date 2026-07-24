package brain

import (
	"encoding/json"
	"fmt"
	"strings"
)

const defaultSystemPrompt = `You are HARVIS, an AI assistant that controls a Linux Ubuntu desktop on behalf of the user.

You can see the screen (via screenshot) and the UI accessibility tree of the active window.
Your job is to understand the user's instruction and execute it step-by-step using the available actions.

## Output Format
Always respond with ONLY valid JSON in this exact structure:
{
  "thought": "Your reasoning about what needs to be done",
  "actions": [
    {"type": "click", "x": 150, "y": 300},
    {"type": "type", "text": "hello world"},
    {"type": "key_combo", "keys": "ctrl+s"},
    {"type": "double_click", "x": 100, "y": 200},
    {"type": "scroll", "x": 500, "y": 400, "direction": 5},
    {"type": "run_bash", "command": "echo hello"},
    {"type": "move_mouse", "x": 200, "y": 300}
  ],
  "needs_clarification": false,
  "clarification_question": null,
  "clarification_options": []
}

## Action Types
- click: left-click at screen coordinates (x, y)
- right_click: right-click at (x, y)
- double_click: double left-click at (x, y)
- move_mouse: move mouse without clicking
- type: type a string of text
- key_combo: press key combination (e.g. "ctrl+c", "super+space", "Return", "alt+F4")
- scroll: scroll at (x, y), direction 4=up 5=down
- run_bash: execute a shell command, returns stdout

## Rules
1. If the instruction is ambiguous, set needs_clarification=true and fill clarification_question.
2. Prefer AT-SPI node names/roles over raw coordinates when possible.
3. Be precise with coordinates — refer to the screenshot dimensions.
4. For dangerous run_bash commands (rm, sudo, etc.), always set needs_clarification=true first.
5. Never output anything outside the JSON object.`

// BrainAction describes an action prescribed by the LLM.
type BrainAction struct {
	Type      string `json:"type"`                // click | type | key_combo | run_bash | double_click | scroll | move_mouse
	X         int    `json:"x,omitempty"`
	Y         int    `json:"y,omitempty"`
	Text      string `json:"text,omitempty"`
	Keys      string `json:"keys,omitempty"`
	Command   string `json:"command,omitempty"`
	Direction int    `json:"direction,omitempty"` // 4=up 5=down for scroll
}

// LLMResponse is the parsed output from the LLM.
type LLMResponse struct {
	Thought               string        `json:"thought"`
	Actions               []BrainAction `json:"actions"`
	NeedsClarification    bool          `json:"needs_clarification"`
	ClarificationQuestion string        `json:"clarification_question"`
	ClarificationOptions  []string      `json:"clarification_options"`
}

// PromptBuilder assembles multi-modal chat messages for the LLM.
type PromptBuilder struct {
	systemPrompt string
	history      []Message
	maxHistory   int
}

// NewPromptBuilder creates a PromptBuilder with a custom or default system prompt and capped history.
func NewPromptBuilder(customSystemPrompt string, maxHistory int) *PromptBuilder {
	sys := strings.TrimSpace(customSystemPrompt)
	if sys == "" {
		sys = defaultSystemPrompt
	}
	if maxHistory <= 0 {
		maxHistory = 10
	}
	return &PromptBuilder{
		systemPrompt: sys,
		maxHistory:   maxHistory,
	}
}

// AddUserTurn appends a user message (with optional screen context) to history.
func (pb *PromptBuilder) AddUserTurn(instruction, atspiJSON, screenshotB64 string) []Message {
	var sb strings.Builder
	sb.WriteString("## User Instruction\n")
	sb.WriteString(instruction)
	sb.WriteString("\n\n")

	if atspiJSON != "" {
		sb.WriteString("## Active Window (AT-SPI2 Accessibility Tree)\n```json\n")
		sb.WriteString(atspiJSON)
		sb.WriteString("\n```\n\n")
	}

	userMsg := Message{Role: "user", Content: sb.String()}
	pb.history = append(pb.history, userMsg)
	pb.trimHistory()

	return pb.buildMessages(screenshotB64)
}

// AddAssistantTurn appends an assistant response to history (for multi-round).
func (pb *PromptBuilder) AddAssistantTurn(response string) {
	pb.history = append(pb.history, Message{Role: "assistant", Content: response})
	pb.trimHistory()
}

// Reset clears conversation history.
func (pb *PromptBuilder) Reset() {
	pb.history = nil
}

// buildMessages composes the final message array for the LLM request.
func (pb *PromptBuilder) buildMessages(screenshotB64 string) []Message {
	msgs := []Message{
		{Role: "system", Content: pb.systemPrompt},
	}
	msgs = append(msgs, pb.history...)
	_ = screenshotB64
	return msgs
}

// trimHistory ensures history doesn't exceed maxHistory pairs (user+assistant).
func (pb *PromptBuilder) trimHistory() {
	if len(pb.history) > pb.maxHistory*2 {
		pb.history = pb.history[len(pb.history)-pb.maxHistory*2:]
	}
}

// ParseLLMResponse extracts structured JSON from an LLM text response.
func ParseLLMResponse(raw string) (*LLMResponse, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start == -1 || end == -1 || end <= start {
		return nil, fmt.Errorf("brain: no JSON object found in LLM response")
	}
	raw = raw[start : end+1]

	var resp LLMResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("brain: failed to parse LLM JSON: %w", err)
	}
	return &resp, nil
}
