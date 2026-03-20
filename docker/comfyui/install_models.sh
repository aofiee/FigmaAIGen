#!/bin/bash
set -e

MODEL_DIR="/app/ComfyUI/models"

echo "=== Downloading AI Models ==="

# SDXL Base
if [ ! -f "$MODEL_DIR/checkpoints/sd_xl_base_1.0.safetensors" ]; then
    echo "Downloading SDXL Base 1.0..."
    wget -q --show-progress -O "$MODEL_DIR/checkpoints/sd_xl_base_1.0.safetensors" \
        "https://huggingface.co/stabilityai/stable-diffusion-xl-base-1.0/resolve/main/sd_xl_base_1.0.safetensors"
fi

# SDXL Refiner
if [ ! -f "$MODEL_DIR/checkpoints/sd_xl_refiner_1.0.safetensors" ]; then
    echo "Downloading SDXL Refiner 1.0..."
    wget -q --show-progress -O "$MODEL_DIR/checkpoints/sd_xl_refiner_1.0.safetensors" \
        "https://huggingface.co/stabilityai/stable-diffusion-xl-refiner-1.0/resolve/main/sd_xl_refiner_1.0.safetensors"
fi

# IP-Adapter FaceID Plus V2 for SDXL
mkdir -p "$MODEL_DIR/ipadapter"
if [ ! -f "$MODEL_DIR/ipadapter/ip-adapter-faceid-plusv2_sdxl.bin" ]; then
    echo "Downloading IP-Adapter FaceID Plus V2 (SDXL)..."
    wget -q --show-progress -O "$MODEL_DIR/ipadapter/ip-adapter-faceid-plusv2_sdxl.bin" \
        "https://huggingface.co/h94/IP-Adapter-FaceID/resolve/main/ip-adapter-faceid-plusv2_sdxl.bin"
fi

# IP-Adapter FaceID Plus V2 LoRA for SDXL
mkdir -p "$MODEL_DIR/loras"
if [ ! -f "$MODEL_DIR/loras/ip-adapter-faceid-plusv2_sdxl_lora.safetensors" ]; then
    echo "Downloading IP-Adapter FaceID Plus V2 LoRA (SDXL)..."
    wget -q --show-progress -O "$MODEL_DIR/loras/ip-adapter-faceid-plusv2_sdxl_lora.safetensors" \
        "https://huggingface.co/h94/IP-Adapter-FaceID/resolve/main/ip-adapter-faceid-plusv2_sdxl_lora.safetensors"
fi

# ControlNet OpenPose SDXL
mkdir -p "$MODEL_DIR/controlnet"
if [ ! -f "$MODEL_DIR/controlnet/controlnet-openpose-sdxl-1.0.safetensors" ]; then
    echo "Downloading ControlNet OpenPose SDXL..."
    wget -q --show-progress -O "$MODEL_DIR/controlnet/controlnet-openpose-sdxl-1.0.safetensors" \
        "https://huggingface.co/thibaud/controlnet-openpose-sdxl-1.0/resolve/main/OpenPoseXL2.safetensors"
fi

# InsightFace buffalo_l model
mkdir -p "$MODEL_DIR/insightface/models/buffalo_l"
if [ ! -f "$MODEL_DIR/insightface/models/buffalo_l/det_10g.onnx" ]; then
    echo "Downloading InsightFace buffalo_l..."
    wget -q --show-progress -O /tmp/buffalo_l.zip \
        "https://github.com/deepinsight/insightface/releases/download/v0.7/buffalo_l.zip"
    unzip -o /tmp/buffalo_l.zip -d "$MODEL_DIR/insightface/models/buffalo_l/"
    rm /tmp/buffalo_l.zip
fi

# CLIP ViT-H (for IP-Adapter image encoding)
mkdir -p "$MODEL_DIR/clip_vision"
if [ ! -f "$MODEL_DIR/clip_vision/CLIP-ViT-H-14-laion2B-s32B-b79K.safetensors" ]; then
    echo "Downloading CLIP ViT-H..."
    wget -q --show-progress -O "$MODEL_DIR/clip_vision/CLIP-ViT-H-14-laion2B-s32B-b79K.safetensors" \
        "https://huggingface.co/h94/IP-Adapter/resolve/main/models/image_encoder/model.safetensors"
fi

echo "=== All models downloaded ==="
