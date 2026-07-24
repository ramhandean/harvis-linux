package brain_test

import (
	"testing"

	"github.com/dean/harvis-linux/internal/brain"
)

func TestParseLLMResponse(t *testing.T) {
	rawJSON := "```json\n{\n  \"thought\": \"Click submit\",\n  \"actions\": [\n    {\"type\": \"click\", \"x\": 100, \"y\": 200}\n  ],\n  \"needs_clarification\": false\n}\n```"

	resp, err := brain.ParseLLMResponse(rawJSON)
	if err != nil {
		t.Fatalf("failed to parse LLM response: %v", err)
	}

	if resp.Thought != "Click submit" {
		t.Fatalf("expected thought 'Click submit', got %q", resp.Thought)
	}
	if len(resp.Actions) != 1 {
		t.Fatalf("expected 1 action, got %d", len(resp.Actions))
	}
	if resp.Actions[0].Type != "click" || resp.Actions[0].X != 100 || resp.Actions[0].Y != 200 {
		t.Fatalf("unexpected action: %+v", resp.Actions[0])
	}
}
