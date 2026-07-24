package ipc

import (
	"encoding/json"
	"time"
)

// EventType enumerates all JSON events exchanged between daemon and UI.
type EventType string

const (
	// Daemon → UI
	EventStateChange       EventType = "STATE_CHANGE"
	EventActionLog         EventType = "ACTION_LOG"
	EventSpeechTranscribed EventType = "SPEECH_TRANSCRIBED"
	EventLLMStream         EventType = "LLM_STREAM"
	EventClarification     EventType = "CLARIFICATION"
	EventError             EventType = "ERROR"
	EventConfigData        EventType = "CONFIG_DATA"
	EventConfigSaveResult EventType = "CONFIG_SAVE_RESULT"
	EventConfigTestResult EventType = "CONFIG_TEST_RESULT"

	// UI → Daemon
	EventTextPrompt         EventType = "TEXT_PROMPT"
	EventClarificationReply EventType = "CLARIFICATION_REPLY"
	EventAbort              EventType = "ABORT"
	EventConfigGet          EventType = "CONFIG_GET"
	EventConfigSave         EventType = "CONFIG_SAVE"
	EventConfigTestLLM      EventType = "CONFIG_TEST_LLM"
)

// DaemonState represents the operational state of the Go daemon.
type DaemonState string

const (
	StateIdle       DaemonState = "IDLE"
	StateListening  DaemonState = "LISTENING"
	StateThinking   DaemonState = "THINKING"
	StateWorking    DaemonState = "WORKING"
	StateTerminated DaemonState = "TERMINATED"
)

// Event is the top-level envelope for all IPC messages.
type Event struct {
	Type      EventType   `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp int64       `json:"timestamp"` // Unix milliseconds
}

// NewEvent creates an Event with the current timestamp.
func NewEvent(t EventType, payload interface{}) Event {
	return Event{
		Type:      t,
		Payload:   payload,
		Timestamp: time.Now().UnixMilli(),
	}
}

// MarshalEvent serializes an Event to JSON bytes.
func MarshalEvent(t EventType, payload interface{}) ([]byte, error) {
	return json.Marshal(NewEvent(t, payload))
}

// --- Payload types ---

// StateChangePayload is sent when the daemon changes operational state.
type StateChangePayload struct {
	State   DaemonState `json:"state"`
	Message string      `json:"message,omitempty"`
}

// ActionLogPayload describes an action being executed.
type ActionLogPayload struct {
	Action string `json:"action"`
	Detail string `json:"detail"`
}

// SpeechTranscribedPayload carries STT results.
type SpeechTranscribedPayload struct {
	Text  string `json:"text"`
	Final bool   `json:"final"` // false = partial result
}

// LLMStreamPayload carries streaming token chunks from the LLM.
type LLMStreamPayload struct {
	Token string `json:"token"`
	Done  bool   `json:"done"`
}

// ClarificationPayload requests a user choice from the UI.
type ClarificationPayload struct {
	Question string   `json:"question"`
	Options  []string `json:"options,omitempty"`
}

// ErrorPayload describes an error condition.
type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// TextPromptPayload carries a typed user command (UI → Daemon).
type TextPromptPayload struct {
	Text string `json:"text"`
}

// ClarificationReplyPayload carries the user's answer (UI → Daemon).
type ClarificationReplyPayload struct {
	Answer string `json:"answer"`
}

// ConfigSaveResultPayload returns the outcome of a config save operation.
type ConfigSaveResultPayload struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ConfigTestResultPayload returns LLM connection test results.
type ConfigTestResultPayload struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Response string `json:"response,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
}
