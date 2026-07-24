.PHONY: all deps vosk daemon ui dev-daemon dev-ui dev clean test install

GO ?= go
PORT ?= 19790

all: daemon ui

deps:
	@bash ./scripts/install-deps.sh

vosk:
	@bash ./scripts/download-vosk.sh

daemon:
	@echo "=== Building HARVIS Go Daemon ==="
	$(GO) build -o bin/harvis-daemon ./cmd/daemon

ui:
	@echo "=== Building HARVIS Tauri UI Overlay ==="
	cd ui && npm run tauri build

dev-daemon:
	@echo "=== Running Go Daemon in Dev Mode (Port $(PORT)) ==="
	$(GO) run ./cmd/daemon --debug

dev-ui:
	@echo "=== Running Tauri UI in Dev Mode ==="
	cd ui && npm run tauri dev

dev:
	@echo "=== Running HARVIS (Daemon + UI) ==="
	@make -j2 dev-daemon dev-ui

test:
	@echo "=== Running Unit Tests ==="
	$(GO) test -v ./internal/...

install: daemon
	@echo "=== Installing HARVIS Daemon & Service ==="
	sudo cp bin/harvis-daemon /usr/local/bin/
	mkdir -p ~/.config/harvis
	cp -n configs/harvis.example.toml ~/.config/harvis/config.toml || true
	mkdir -p ~/.config/systemd/user
	cp systemd/harvis.service ~/.config/systemd/user/
	systemctl --user daemon-reload
	@echo "✅ Installed! Enable autostart with: systemctl --user enable --now harvis"

clean:
	rm -rf bin/ ui/src-tauri/target ui/build models/
