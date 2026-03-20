#!/bin/bash
set -e

COMFYUI_DIR="./comfyui-local"
MODEL_DIR="$COMFYUI_DIR/models"

echo "=== Downloading AI Models for macOS ==="

mkdir -p "$MODEL_DIR/checkpoints"
mkdir -p "$MODEL_DIR/ipadapter"
mkdir -p "$MODEL_DIR/loras"
mkdir -p "$MODEL_DIR/controlnet"
mkdir -p "$MODEL_DIR/clip_vision"
mkdir -p "$MODEL_DIR/insightface/models/buffalo_l"

# SDXL Base
if [ ! -f "$MODEL_DIR/checkpoints/sd_xl_base_1.0.safetensors" ]; then
    echo "Downloading SDXL Base 1.0 (~6.9GB)..."
    curl -L --progress-bar -o "$MODEL_DIR/checkpoints/sd_xl_base_1.0.safetensors" \
        "https://huggingface.co/stabilityai/stable-diffusion-xl-base-1.0/resolve/main/sd_xl_base_1.0.safetensors"
else
    echo "SDXL Base already downloaded."
fi

# IP-Adapter FaceID Plus V2 for SDXL
if [ ! -f "$MODEL_DIR/ipadapter/ip-adapter-faceid-plusv2_sdxl.bin" ]; then
    echo "Downloading IP-Adapter FaceID Plus V2 (SDXL)..."
    curl -L --progress-bar -o "$MODEL_DIR/ipadapter/ip-adapter-faceid-plusv2_sdxl.bin" \
        "https://huggingface.co/h94/IP-Adapter-FaceID/resolve/main/ip-adapter-faceid-plusv2_sdxl.bin"
else
    echo "IP-Adapter FaceID Plus V2 already downloaded."
fi

# IP-Adapter FaceID Plus V2 LoRA
if [ ! -f "$MODEL_DIR/loras/ip-adapter-faceid-plusv2_sdxl_lora.safetensors" ]; then
    echo "Downloading IP-Adapter FaceID Plus V2 LoRA (SDXL)..."
    curl -L --progress-bar -o "$MODEL_DIR/loras/ip-adapter-faceid-plusv2_sdxl_lora.safetensors" \
        "https://huggingface.co/h94/IP-Adapter-FaceID/resolve/main/ip-adapter-faceid-plusv2_sdxl_lora.safetensors"
else
    echo "IP-Adapter LoRA already downloaded."
fi

# ControlNet OpenPose SDXL
if [ ! -f "$MODEL_DIR/controlnet/controlnet-openpose-sdxl-1.0.safetensors" ]; then
    echo "Downloading ControlNet OpenPose SDXL..."
    curl -L --progress-bar -o "$MODEL_DIR/controlnet/controlnet-openpose-sdxl-1.0.safetensors" \
        "https://huggingface.co/thibaud/controlnet-openpose-sdxl-1.0/resolve/main/OpenPoseXL2.safetensors"
else
    echo "ControlNet OpenPose already downloaded."
fi

# CLIP ViT-H
if [ ! -f "$MODEL_DIR/clip_vision/CLIP-ViT-H-14-laion2B-s32B-b79K.safetensors" ]; then
    echo "Downloading CLIP ViT-H..."
    curl -L --progress-bar -o "$MODEL_DIR/clip_vision/CLIP-ViT-H-14-laion2B-s32B-b79K.safetensors" \
        "https://huggingface.co/h94/IP-Adapter/resolve/main/models/image_encoder/model.safetensors"
else
    echo "CLIP ViT-H already downloaded."
fi

# InsightFace buffalo_l
if [ ! -f "$MODEL_DIR/insightface/models/buffalo_l/det_10g.onnx" ]; then
    echo "Downloading InsightFace buffalo_l..."
    curl -L --progress-bar -o /tmp/buffalo_l.zip \
        "https://github.com/deepinsight/insightface/releases/download/v0.7/buffalo_l.zip"
    unzip -o /tmp/buffalo_l.zip -d "$MODEL_DIR/insightface/models/buffalo_l/"
    rm /tmp/buffalo_l.zip
else
    echo "InsightFace buffalo_l already downloaded."
fi

echo ""
echo "=== All models downloaded ==="
echo "Models location: $MODEL_DIR"
