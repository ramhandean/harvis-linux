package automation

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
)

// ActionResult holds the output of an executed action.
type ActionResult struct {
	Success bool
	Output  string // stdout for RunBash
	Error   error
}

// Executor wraps xdotool (X11) and bash for UI automation.
// For Wayland support, swap to ydotool in the future.
type Executor struct {
	displayServer string
	log           *zap.Logger
	onAction      func(action, detail string) // Called after each action (for IPC event emission)
}

// NewExecutor creates an Executor for the given display server.
func NewExecutor(displayServer string, log *zap.Logger) *Executor {
	return &Executor{
		displayServer: displayServer,
		log:           log,
	}
}

// OnAction registers a callback invoked after every action executes.
// Use this to emit ACTION_LOG IPC events.
func (e *Executor) OnAction(fn func(action, detail string)) {
	e.onAction = fn
}

// notify fires the registered callback, if any.
func (e *Executor) notify(action, detail string) {
	if e.onAction != nil {
		e.onAction(action, detail)
	}
}

// --- Action methods ---

// Click moves the mouse to (x, y) and performs a left-click.
func (e *Executor) Click(x, y int) error {
	defer e.notify("click", fmt.Sprintf("(%d, %d)", x, y))
	return e.xdotool("mousemove", "--sync", strconv.Itoa(x), strconv.Itoa(y),
		"click", "1")
}

// RightClick moves the mouse to (x, y) and performs a right-click.
func (e *Executor) RightClick(x, y int) error {
	defer e.notify("right_click", fmt.Sprintf("(%d, %d)", x, y))
	return e.xdotool("mousemove", "--sync", strconv.Itoa(x), strconv.Itoa(y),
		"click", "3")
}

// DoubleClick performs a double left-click at (x, y).
func (e *Executor) DoubleClick(x, y int) error {
	defer e.notify("double_click", fmt.Sprintf("(%d, %d)", x, y))
	return e.xdotool("mousemove", "--sync", strconv.Itoa(x), strconv.Itoa(y),
		"click", "--repeat", "2", "1")
}

// MoveMouse moves the mouse to (x, y) without clicking.
func (e *Executor) MoveMouse(x, y int) error {
	defer e.notify("move_mouse", fmt.Sprintf("(%d, %d)", x, y))
	return e.xdotool("mousemove", strconv.Itoa(x), strconv.Itoa(y))
}

// Type sends keystrokes for the given text string.
// Uses --clearmodifiers to avoid interference from held Shift/Ctrl etc.
func (e *Executor) Type(text string) error {
	defer e.notify("type", fmt.Sprintf("%q", text))
	return e.xdotool("type", "--clearmodifiers", "--delay", "30", "--", text)
}

// KeyCombo sends a key combination (e.g. "ctrl+c", "super+space", "Return").
func (e *Executor) KeyCombo(keys string) error {
	defer e.notify("key_combo", keys)
	return e.xdotool("key", "--clearmodifiers", keys)
}

// Scroll scrolls at (x, y). direction: 4=up, 5=down.
func (e *Executor) Scroll(x, y, direction int) error {
	dir := "down"
	if direction == 4 {
		dir = "up"
	}
	defer e.notify("scroll", fmt.Sprintf("%s @ (%d, %d)", dir, x, y))
	return e.xdotool("mousemove", strconv.Itoa(x), strconv.Itoa(y),
		"click", strconv.Itoa(direction))
}

// FocusWindow brings the window with the given X11 window ID to focus.
func (e *Executor) FocusWindow(windowID string) error {
	defer e.notify("focus_window", windowID)
	return e.xdotool("windowfocus", windowID)
}

// RunBash executes a shell command with a 30s timeout.
// Returns the combined stdout output and any error.
// WARNING: Caller should confirm dangerous commands before invoking this.
func (e *Executor) RunBash(command string) (string, error) {
	defer e.notify("run_bash", command)
	e.log.Info("automation: run_bash", zap.String("command", command))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", "-c", command)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		combined := strings.TrimSpace(stdout.String() + "\n" + stderr.String())
		return combined, fmt.Errorf("bash: %w — output: %s", err, combined)
	}
	return strings.TrimSpace(stdout.String()), nil
}

// --- Internal xdotool runner ---

func (e *Executor) xdotool(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "xdotool", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("xdotool %s failed: %w — %s",
			strings.Join(args, " "), err, stderr.String())
	}
	return nil
}

// --- Action dispatcher ---

// Action represents a structured LLM-prescribed action.
type Action struct {
	Type    string `json:"type"`    // click | type | key_combo | run_bash | double_click | scroll | move_mouse
	X       int    `json:"x,omitempty"`
	Y       int    `json:"y,omitempty"`
	Text    string `json:"text,omitempty"`
	Keys    string `json:"keys,omitempty"`
	Command string `json:"command,omitempty"`
	Direction int  `json:"direction,omitempty"` // 4=up 5=down for scroll
}

// Execute dispatches a single Action to the appropriate executor method.
func (e *Executor) Execute(a Action) (string, error) {
	switch a.Type {
	case "click":
		return "", e.Click(a.X, a.Y)
	case "right_click":
		return "", e.RightClick(a.X, a.Y)
	case "double_click":
		return "", e.DoubleClick(a.X, a.Y)
	case "move_mouse":
		return "", e.MoveMouse(a.X, a.Y)
	case "type":
		return "", e.Type(a.Text)
	case "key_combo":
		return "", e.KeyCombo(a.Keys)
	case "scroll":
		return "", e.Scroll(a.X, a.Y, a.Direction)
	case "run_bash":
		return e.RunBash(a.Command)
	default:
		return "", fmt.Errorf("executor: unknown action type %q", a.Type)
	}
}

// ExecuteSequence runs a list of Actions in order, stopping on first error.
func (e *Executor) ExecuteSequence(actions []Action) ([]string, error) {
	results := make([]string, 0, len(actions))
	for i, a := range actions {
		out, err := e.Execute(a)
		if err != nil {
			return results, fmt.Errorf("action[%d] %q failed: %w", i, a.Type, err)
		}
		results = append(results, out)
		// Small delay between actions for UI to settle
		time.Sleep(150 * time.Millisecond)
	}
	return results, nil
}
