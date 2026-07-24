package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/BurntSushi/toml"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/dean/harvis-linux/internal/brain"
	"github.com/dean/harvis-linux/internal/config"
	"github.com/dean/harvis-linux/internal/ipc"
)

func main() {
	// --- CLI Flags ---
	configPath := flag.String("config", "", "Path to config file (default: ~/.config/harvis/config.toml)")
	debug := flag.Bool("debug", false, "Enable debug logging")
	flag.Parse()

	// --- Load Config ---
	cfgPath := *configPath
	if cfgPath == "" {
		cfgPath = config.DefaultPath()
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "harvis: config error: %v\n", err)
		os.Exit(1)
	}

	// --- Logger ---
	log := buildLogger(cfg.Daemon.LogLevel, *debug)
	defer log.Sync()

	log.Info("HARVIS daemon starting",
		zap.Int("port", cfg.Daemon.Port),
		zap.String("llm_provider", cfg.LLM.Provider),
		zap.String("display", cfg.Perception.DisplayServer),
	)

	// --- IPC Hub & Server ---
	hub := ipc.NewHub(log)
	go hub.Run()

	srv := ipc.NewServer(hub, cfg.Daemon.Port, log)
	httpServer := &http.Server{
		Addr:         fmt.Sprintf("127.0.0.1:%d", cfg.Daemon.Port),
		Handler:      srv.Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0, // Long-lived WebSocket connections
		IdleTimeout:  120 * time.Second,
	}

	// --- Inbound message dispatcher ---
	go dispatchInbound(hub, cfg, cfgPath, log)

	// --- Start HTTP server ---
	go func() {
		log.Info("IPC WebSocket server listening", zap.String("addr", httpServer.Addr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("IPC server error", zap.Error(err))
		}
	}()

	// Announce IDLE state to any early-connecting UI clients
	time.Sleep(200 * time.Millisecond)
	hub.Send(ipc.EventStateChange, ipc.StateChangePayload{
		State:   ipc.StateIdle,
		Message: "HARVIS daemon ready",
	})

	// --- Graceful shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	log.Info("Received shutdown signal", zap.String("signal", sig.String()))

	hub.Send(ipc.EventStateChange, ipc.StateChangePayload{
		State:   ipc.StateTerminated,
		Message: "Daemon shutting down",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Error("HTTP server shutdown error", zap.Error(err))
	}

	log.Info("HARVIS daemon stopped")
}

// dispatchInbound routes inbound UI messages to the appropriate handler.
func dispatchInbound(hub *ipc.Hub, cfg *config.Config, cfgPath string, log *zap.Logger) {
	for msg := range hub.Inbound() {
		switch msg.Type {
		case ipc.EventTextPrompt:
			log.Info("Text prompt received", zap.String("raw", string(msg.Payload)))
			hub.Send(ipc.EventActionLog, ipc.ActionLogPayload{
				Action: "TEXT_PROMPT",
				Detail: string(msg.Payload),
			})

		case ipc.EventConfigGet:
			hub.Send(ipc.EventConfigData, cfg)

		case ipc.EventConfigSave:
			var newCfg config.Config
			if err := json.Unmarshal(msg.Payload, &newCfg); err != nil {
				hub.Send(ipc.EventConfigSaveResult, ipc.ConfigSaveResultPayload{
					Success: false,
					Message: fmt.Sprintf("Invalid JSON: %v", err),
				})
				continue
			}

			// Ensure directory exists
			dir := filepath.Dir(cfgPath)
			if err := os.MkdirAll(dir, 0755); err != nil {
				hub.Send(ipc.EventConfigSaveResult, ipc.ConfigSaveResultPayload{
					Success: false,
					Message: fmt.Sprintf("Failed to create directory: %v", err),
				})
				continue
			}

			// Encode to TOML
			f, err := os.Create(cfgPath)
			if err != nil {
				hub.Send(ipc.EventConfigSaveResult, ipc.ConfigSaveResultPayload{
					Success: false,
					Message: fmt.Sprintf("Failed to write config: %v", err),
				})
				continue
			}

			if err := toml.NewEncoder(f).Encode(newCfg); err != nil {
				f.Close()
				hub.Send(ipc.EventConfigSaveResult, ipc.ConfigSaveResultPayload{
					Success: false,
					Message: fmt.Sprintf("Failed to encode TOML: %v", err),
				})
				continue
			}
			f.Close()

			*cfg = newCfg // Update active in-memory config
			log.Info("Configuration saved successfully", zap.String("path", cfgPath))

			hub.Send(ipc.EventConfigSaveResult, ipc.ConfigSaveResultPayload{
				Success: true,
				Message: "Configuration saved and applied live!",
			})

		case ipc.EventConfigTestLLM:
			go handleTestLLM(hub, msg.Payload, log)

		case ipc.EventClarificationReply:
			log.Info("Clarification reply received", zap.String("raw", string(msg.Payload)))

		case ipc.EventAbort:
			log.Info("Abort requested by UI")

		default:
			log.Warn("Unknown inbound event type", zap.String("type", string(msg.Type)))
		}
	}
}

// handleTestLLM performs a ping completion test using the provided LLM config.
func handleTestLLM(hub *ipc.Hub, rawPayload json.RawMessage, log *zap.Logger) {
	var targetLLM config.LLMConfig
	if err := json.Unmarshal(rawPayload, &targetLLM); err != nil {
		hub.Send(ipc.EventConfigTestResult, ipc.ConfigTestResultPayload{
			Success: false,
			Message: fmt.Sprintf("Invalid LLM config payload: %v", err),
		})
		return
	}

	provider, err := brain.NewProvider(targetLLM, log)
	if err != nil {
		hub.Send(ipc.EventConfigTestResult, ipc.ConfigTestResultPayload{
			Success: false,
			Message: fmt.Sprintf("Provider setup failed: %v", err),
		})
		return
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	ch, err := provider.ChatCompletion(ctx, brain.ChatRequest{
		Messages: []brain.Message{
			{Role: "user", Content: "Respond with the word 'HARVIS_ONLINE' if you receive this message."},
		},
		MaxTokens:   50,
		Temperature: 0.1,
	})
	if err != nil {
		hub.Send(ipc.EventConfigTestResult, ipc.ConfigTestResultPayload{
			Success: false,
			Message: fmt.Sprintf("Request failed: %v", err),
		})
		return
	}

	var responseText string
	for chunk := range ch {
		if chunk.Error != nil {
			hub.Send(ipc.EventConfigTestResult, ipc.ConfigTestResultPayload{
				Success: false,
				Message: fmt.Sprintf("Stream error: %v", chunk.Error),
			})
			return
		}
		responseText += chunk.Token
	}

	latency := time.Since(start).Milliseconds()
	hub.Send(ipc.EventConfigTestResult, ipc.ConfigTestResultPayload{
		Success:   true,
		Message:   "Connection successful!",
		Response:  responseText,
		LatencyMs: latency,
	})
}

// buildLogger creates a zap logger from config settings.
func buildLogger(level string, debug bool) *zap.Logger {
	lvl := zapcore.InfoLevel
	if debug {
		lvl = zapcore.DebugLevel
	} else {
		switch level {
		case "debug":
			lvl = zapcore.DebugLevel
		case "warn":
			lvl = zapcore.WarnLevel
		case "error":
			lvl = zapcore.ErrorLevel
		}
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(lvl)
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	log, _ := cfg.Build()
	return log
}
