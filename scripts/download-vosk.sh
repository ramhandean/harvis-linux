#!/usr/bin/env bash
set -e

MODELS_DIR="./models"
mkdir -p "$MODELS_DIR"

VOSK_MODEL_NAME="vosk-model-small-en-us-0.15"
VOSK_MODEL_URL="https://alphacephei.com/vosk/models/${VOSK_MODEL_NAME}.zip"

if [ -d "${MODELS_DIR}/${VOSK_MODEL_NAME}" ]; then
    echo "✅ VOSK model already downloaded at ${MODELS_DIR}/${VOSK_MODEL_NAME}"
    exit 0
fi

echo "=== Downloading VOSK English Small Model (~40MB) ==="
wget -q --show-progress "$VOSK_MODEL_URL" -O "${MODELS_DIR}/model.zip"

echo "Extracting model..."
unzip -q "${MODELS_DIR}/model.zip" -d "$MODELS_DIR"
rm "${MODELS_DIR}/model.zip"

echo "✅ VOSK model ready!"
