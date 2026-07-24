# HARVIS Linux — Agent Guidelines & Project Rules

This document defines architecture rules, design standards, and operational guidelines for agents working on `harvis-linux`.

---

## 🚫 CRITICAL SECURITY & WORKSPACE RULES

1. **NO Reading `.env` Files**: Never inspect or read `.env` or sensitive secret files under any circumstance (User Rule `[RULE[user_global]]`).
2. **IPC Port Constraint**: Always use port **`19790`** for WebSocket communication (`ws://127.0.0.1:19790/ws`) to avoid conflicts with user development projects (e.g. 8080, 3000, 5173).
3. **No Hardcoded LLM Endpoints**: The LLM engine must remain 100% provider-agnostic. All endpoint URLs, API keys, models, headers, and system prompts must be fully configurable via `~/.config/harvis/config.toml` or environment variables (`HARVIS_LLM_API_KEY`).

---

## 🏗️ ARCHITECTURAL PRINCIPLES

### 1. Go Daemon (`cmd/daemon` & `internal/`)
- **Concurrency & Safety**: Use thread-safe data structures (`sync.Mutex` / `sync.RWMutex`) and context-aware cancellation (`context.Context`) for all background tasks (perception, streaming LLM calls, audio listeners).
- **Graceful Shutdown**: Always handle OS signals (`SIGINT`, `SIGTERM`) to clean up open sockets, D-Bus connections, and temporary files.
- **IPC Protocol**: All messages between Go daemon and Tauri UI overlay must conform to the `Event` schema defined in [`internal/ipc/events.go`](file:///home/dean/Documents/me/harvis-linux/internal/ipc/events.go).

### 2. Universal LLM Flexibility (`internal/brain/`)
- Supports out-of-the-box providers: `groq`, `openai`, `ollama`, `openrouter`, and `custom`.
- Supports any OpenAI-compatible API, local LM Studio, LocalAI, vLLM, or custom proxies via `base_url` and `custom_headers`.
- Prompt architecture must accept user-defined `system_prompt` overrides.

### 3. Screen Perception & Action Automation (`internal/perception/` & `internal/automation/`)
- **Display Server Compatibility**: Support X11 (`maim` screenshot + `xdotool` automation) and Wayland (`grim` screenshot).
- **AT-SPI2 Accessibility**: Always limit D-Bus tree depth (`atspi_depth_limit`) and use caching (`atspi_cache_duration_ms`) to avoid IPC latency.
- **Action Logging**: Every executed action (`click`, `type`, `run_bash`, etc.) must trigger an `ACTION_LOG` event to update the UI HUD in real-time.

### 4. Floating HUD / Overlay UI (`ui/`)
- **Always-on-Top & Transparent**: Tauri window MUST retain `transparent: true`, `decorations: false`, and `alwaysOnTop: true`.
- **Styling**: Use Tailwind CSS for rich, modern aesthetics (glassmorphism, vibrant gradients, micro-animations).
- **Core Visual States**:
  - `IDLE`: Breathing cyan orbit.
  - `LISTENING`: Green equalizer ring.
  - `THINKING`: Amber rotating orbit.
  - `WORKING`: Hot-pink laser scan beam.
  - `TERMINATED`: Grey static alert.

---

## 🧪 TESTING & VERIFICATION

- Run Go unit tests before committing changes:
  ```bash
  go test -v ./internal/...
  ```
- Build the daemon binary to verify compilation:
  ```bash
  make daemon
  ```
