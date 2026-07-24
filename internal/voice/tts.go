package voice

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// TTSEngine describes the text-to-speech backend.
type TTSEngine string

const (
	EngineEspeak TTSEngine = "espeak-ng"
	EnginePiper  TTSEngine = "piper"
)

// TTS handles non-blocking text-to-speech synthesis.
type TTS struct {
	engine   TTSEngine
	language string
	log      *zap.Logger

	mu      sync.Mutex
	cancelFn context.CancelFunc
}

// NewTTS creates a TTS engine. engine is "espeak-ng" or "piper".
func NewTTS(engine, language string, log *zap.Logger) *TTS {
	return &TTS{
		engine:   TTSEngine(engine),
		language: language,
		log:      log,
	}
}

// Speak synthesizes and plays text asynchronously.
// Any currently playing speech is cancelled first.
func (t *TTS) Speak(text string) {
	t.mu.Lock()
	// Cancel any currently running TTS
	if t.cancelFn != nil {
		t.cancelFn()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.cancelFn = cancel
	t.mu.Unlock()

	go func() {
		defer cancel()
		if err := t.speak(ctx, text); err != nil {
			if ctx.Err() == nil { // Only log if not intentionally cancelled
				t.log.Warn("tts: speak error", zap.Error(err))
			}
		}
	}()
}

// SpeakSync synthesizes and plays text synchronously.
func (t *TTS) SpeakSync(ctx context.Context, text string) error {
	return t.speak(ctx, text)
}

func (t *TTS) speak(ctx context.Context, text string) error {
	switch t.engine {
	case EngineEspeak:
		return t.speakEspeak(ctx, text)
	case EnginePiper:
		return t.speakPiper(ctx, text)
	default:
		return fmt.Errorf("tts: unknown engine %q", t.engine)
	}
}

// speakEspeak uses espeak-ng for TTS (fast, robotic, offline).
func (t *TTS) speakEspeak(ctx context.Context, text string) error {
	lang := t.detectLanguage(text)
	cmd := exec.CommandContext(ctx, "espeak-ng",
		"-v", lang,        // Language/voice
		"-s", "150",       // Speed (words per minute)
		"-a", "180",       // Amplitude/volume
		"--", text,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("espeak-ng: %w — %s", err, stderr.String())
	}
	return nil
}

// speakPiper pipes text through piper-tts and plays via aplay.
func (t *TTS) speakPiper(ctx context.Context, text string) error {
	// piper --model <model.onnx> --output-raw | aplay -r 22050 -f S16_LE -t raw -
	piperCmd := exec.CommandContext(ctx, "piper",
		"--model", t.piperModelPath(),
		"--output-raw",
	)
	piperCmd.Stdin = strings.NewReader(text)
	var piperOut bytes.Buffer
	piperCmd.Stdout = &piperOut

	if err := piperCmd.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("piper: %w", err)
	}

	// Play raw PCM via aplay
	aplayCmd := exec.CommandContext(ctx, "aplay", "-r", "22050", "-f", "S16_LE", "-t", "raw", "-")
	aplayCmd.Stdin = &piperOut
	var stderr bytes.Buffer
	aplayCmd.Stderr = &stderr
	if err := aplayCmd.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("aplay: %w — %s", err, stderr.String())
	}
	return nil
}

// detectLanguage makes a simple heuristic choice between English and Indonesian
// based on common Indonesian words in the text.
func (t *TTS) detectLanguage(text string) string {
	lower := strings.ToLower(text)
	idWords := []string{"yang", "dan", "ini", "itu", "ada", "dengan", "untuk", "dari", "ke", "di"}
	idCount := 0
	for _, w := range idWords {
		if strings.Contains(lower, " "+w+" ") {
			idCount++
		}
	}
	if idCount >= 2 {
		return "id" // Indonesian
	}
	return "en" // English
}

func (t *TTS) piperModelPath() string {
	if t.language == "id" {
		return "./models/piper/id-id-medium.onnx"
	}
	return "./models/piper/en-us-medium.onnx"
}
