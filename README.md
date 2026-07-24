# HARVIS Linux — Desktop AI Assistant

**HARVIS** (Heuristic Autonomous Reasoning Vision Assistant) is a Linux Ubuntu AI assistant featuring a Go background daemon ("Brain & Muscle") and a transparent floating UI overlay (Tauri v2 + SvelteKit + Tailwind CSS).

---

## 🌟 Key Features

1. **Go Daemon Core**: Low-footprint background service managing screen perception, action execution, LLM reasoning, and IPC.
2. **WebSocket IPC Bridge (Port 19790)**: Fast, non-conflicting bi-directional WebSocket communication between daemon and UI overlay.
3. **Screen Perception**: X11 screen capture (`maim`) + AT-SPI2 accessibility tree parsing (`godbus/dbus`) for deep context awareness.
4. **Linux Action Execution**: Automated mouse clicks, typing, key combinations, and shell commands (`xdotool` / `bash`).
5. **Multi-round VLA Brain**: SSE streaming LLM client supporting **Groq** (default), OpenAI, and Ollama (local) with multi-round conversational history.
6. **Floating HUD / Overlay**: Always-on-top transparent widget with a 5-state animated core orb (`IDLE`, `LISTENING`, `THINKING`, `WORKING`, `TERMINATED`), slide-up text prompt input, and clarification cards.
7. **Voice & System Integration**: PulseAudio mic stream listener, `espeak-ng` offline TTS with English & Indonesian auto-detection, and systemd service autostart.

---

## 🏗️ Project Architecture

```text
harvis-linux/
├── cmd/
│   └── daemon/          # Go daemon entry point (main.go)
├── internal/
│   ├── automation/      # Input simulation (xdotool wrapper)
│   ├── brain/           # LLM client (SSE streaming) & prompt builder
│   ├── config/          # TOML configuration loader
│   ├── ipc/             # WebSocket server (Port 19790) & JSON events
│   ├── perception/      # Screenshot capture & AT-SPI2 D-Bus tree parser
│   └── voice/           # VOSK wake-word & espeak-ng/piper TTS
├── ui/                  # Tauri v2 + SvelteKit overlay UI
│   ├── src/
│   │   ├── lib/
│   │   │   ├── components/  # Orb.svelte, PromptInput.svelte, QuestionCard.svelte
│   │   │   └── stores/      # daemon.ts (WebSocket client store)
│   │   └── routes/          # +page.svelte (HUD layout)
│   └── src-tauri/       # Tauri v2 Rust config (transparent, alwaysOnTop)
├── configs/             # harvis.example.toml
├── scripts/             # install-deps.sh & download-vosk.sh
├── systemd/             # harvis.service
├── Makefile
└── go.mod
```

---

## 🚀 Quick Start

### 1. Prerequisites (Ubuntu)

Run the automated dependency setup script to install system libraries:

```bash
make deps
```

Or manually install:
```bash
sudo apt update && sudo apt install -y \
    build-essential libx11-dev libxtst-dev xdotool maim \
    at-spi2-core libatspi-dev espeak-ng pulseaudio-utils pkg-config \
    libglib2.0-dev libgtk-3-dev libwebkit2gtk-4.1-dev
```

### 2. Configure API Key

Copy the example configuration to your user config folder:

```bash
mkdir -p ~/.config/harvis
cp configs/harvis.example.toml ~/.config/harvis/config.toml
```

Set your **Groq API key** in environment or in `~/.config/harvis/config.toml`:

```bash
export HARVIS_LLM_API_KEY="gsk_your_groq_api_key_here"
```

### 3. Build & Run

#### Build Daemon Binary:
```bash
make daemon
```

#### Run Daemon in Dev Mode:
```bash
make dev-daemon
```

#### Run Tauri UI Overlay in Dev Mode:
```bash
make dev-ui
```

#### Run Unit Tests:
```bash
make test
```

---

## ⚙️ Configuration (`config.toml`)

```toml
[daemon]
port      = 19790                  # Non-conflicting custom port
log_level = "info"

[llm]
provider    = "groq"               # groq | openai | ollama
model       = "llama-3.3-70b-versatile"
max_tokens  = 4096
temperature = 0.3

[voice]
enabled    = true
wake_word  = "hey harvis"
model_path = "./models/vosk-model-small-en-us-0.15"
tts_engine = "espeak-ng"

[perception]
display_server = "x11"
atspi_enabled  = true
```

---

## 📜 Systemd Service Setup (Autostart on Boot)

Install binary and autostart service:

```bash
make install
systemctl --user enable --now harvis
```

Check service status:
```bash
systemctl --user status harvis
```

---

## 📄 License

MIT License.
