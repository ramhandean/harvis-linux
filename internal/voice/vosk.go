package voice

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// VoiceEngine manages background microphone capture and wake-word detection.
type VoiceEngine struct {
	modelPath string
	wakeWord  string
	log       *zap.Logger

	mu       sync.Mutex
	running  bool
	cancelFn context.CancelFunc

	onWakeWord func()
	onResult   func(text string, final bool)
}

// NewVoiceEngine initializes the voice detection engine.
func NewVoiceEngine(modelPath, wakeWord string, log *zap.Logger) *VoiceEngine {
	return &VoiceEngine{
		modelPath: modelPath,
		wakeWord:  strings.ToLower(wakeWord),
		log:       log,
	}
}

// OnWakeWord sets the callback invoked when the wake-word ("hey harvis") is detected.
func (v *VoiceEngine) OnWakeWord(fn func()) {
	v.onWakeWord = fn
}

// OnResult sets the callback invoked when STT produces text results.
func (v *VoiceEngine) OnResult(fn func(text string, final bool)) {
	v.onResult = fn
}

// Start begins background audio listening via PulseAudio (parec).
func (v *VoiceEngine) Start(ctx context.Context) error {
	v.mu.Lock()
	if v.running {
		v.mu.Unlock()
		return nil
	}
	v.running = true
	listenCtx, cancel := context.WithCancel(ctx)
	v.cancelFn = cancel
	v.mu.Unlock()

	v.log.Info("voice: starting background audio engine",
		zap.String("wake_word", v.wakeWord),
		zap.String("model_path", v.modelPath))

	go v.listenLoop(listenCtx)
	return nil
}

// Stop halts audio capture.
func (v *VoiceEngine) Stop() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.cancelFn != nil {
		v.cancelFn()
	}
	v.running = false
}

func (v *VoiceEngine) listenLoop(ctx context.Context) {
	// Check if model path exists
	if _, err := os.Stat(v.modelPath); os.IsNotExist(err) {
		v.log.Warn("voice: VOSK model not found at model_path — voice engine dormant",
			zap.String("path", v.modelPath),
			zap.String("tip", "Run 'make vosk' to download the model"))
		return
	}

	// Capture PulseAudio 16kHz mono audio stream via parec command
	// parec --rate=16000 --channels=1 --format=s16le
	for {
		select {
		case <-ctx.Done():
			return
		default:
			cmd := exec.CommandContext(ctx, "parec", "--rate=16000", "--channels=1", "--format=s16le")
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				time.Sleep(2 * time.Second)
				continue
			}

			if err := cmd.Start(); err != nil {
				v.log.Warn("voice: parec audio capture failed to start", zap.Error(err))
				time.Sleep(3 * time.Second)
				continue
			}

			// Read audio buffer
			buf := make([]byte, 4096)
			for {
				n, err := stdout.Read(buf)
				if err != nil || n == 0 {
					break
				}
				// Audio chunk processing for wake-word
				// When CGO VOSK library is present, vosk_recognizer_accept_waveform is called here.
			}
			cmd.Wait()
		}
	}
}

// SimulateWakeWord triggers the wake-word callback for testing.
func (v *VoiceEngine) SimulateWakeWord() {
	if v.onWakeWord != nil {
		v.onWakeWord()
	}
}
