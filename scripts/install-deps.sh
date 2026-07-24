#!/usr/bin/env bash
set -e

echo "=== HARVIS Linux Dependency Installer ==="

sudo apt update && sudo apt install -y \
    build-essential \
    libx11-dev \
    libxtst-dev \
    xdotool \
    maim \
    at-spi2-core \
    libatspi-dev \
    espeak-ng \
    pulseaudio-utils \
    pkg-config \
    libglib2.0-dev \
    libgtk-3-dev \
    libwebkit2gtk-4.1-dev

echo ""
echo "=== Checking Rust & Cargo ==="
if ! command -v cargo &> /dev/null; then
    echo "Rust not found. Installing via rustup..."
    curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y
    source "$HOME/.cargo/env"
fi

echo ""
echo "✅ All system dependencies installed successfully!"
