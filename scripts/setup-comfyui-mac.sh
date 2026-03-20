#!/bin/bash
set -e

COMFYUI_DIR="./comfyui-local"

echo "=== Setting up ComfyUI for macOS (Apple Silicon) ==="

# Check Python
if ! command -v python3 &> /dev/null; then
    echo "ERROR: python3 not found. Install via: brew install python@3.11"
    exit 1
fi

# Clone ComfyUI if not present
if [ ! -d "$COMFYUI_DIR" ]; then
    echo "Cloning ComfyUI..."
    git clone https://github.com/comfyanonymous/ComfyUI.git "$COMFYUI_DIR"
fi

cd "$COMFYUI_DIR"

# Create venv if not present
if [ ! -d "venv" ]; then
    echo "Creating Python venv..."
    python3 -m venv venv
fi

source venv/bin/activate

# Install PyTorch with MPS support
echo "Installing PyTorch (MPS backend for Apple Silicon)..."
pip install --upgrade pip
pip install torch torchvision torchaudio

# Install ComfyUI requirements
echo "Installing ComfyUI requirements..."
pip install -r requirements.txt

# Install custom nodes
echo "Installing custom nodes..."
cd custom_nodes

if [ ! -d "ComfyUI_IPAdapter_plus" ]; then
    git clone https://github.com/cubiq/ComfyUI_IPAdapter_plus.git
fi
pip install -r ComfyUI_IPAdapter_plus/requirements.txt

if [ ! -d "comfyui_controlnet_aux" ]; then
    git clone https://github.com/Fannovel16/comfyui_controlnet_aux.git
fi
pip install -r comfyui_controlnet_aux/requirements.txt

cd ..

# Install InsightFace (CPU mode on Mac)
echo "Installing InsightFace..."
pip install insightface onnxruntime

echo ""
echo "=== Setup complete! ==="
echo ""
echo "To download models, run:"
echo "  make download-models-mac"
echo ""
echo "To start ComfyUI:"
echo "  make run-comfyui"
