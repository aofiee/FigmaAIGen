# FigmaAIGen

AI-powered character image generation system. Takes predefined character designs (exported from Figma) and generates new images of the same character in different poses, actions, and scenes — while preserving identity, style, and visual consistency.

## Architecture

- **Go Fiber API** — REST API for character management and generation requests
- **Asynq Worker** — Background job processor (Redis-backed task queue)
- **ComfyUI** — GPU inference server running SDXL + IP-Adapter FaceID Plus V2 + ControlNet OpenPose
- **PostgreSQL** — Metadata, jobs, and generated image records
- **Redis** — Task queue backend

## AI Stack

| Component | Purpose |
|-----------|---------|
| SDXL Base 1.0 | Base image generation |
| IP-Adapter FaceID Plus V2 | Face identity preservation (zero-training) |
| ControlNet OpenPose | Pose control via skeleton keypoints |
| InsightFace buffalo_l | Face detection and embedding extraction |

## Quick Start

### Prerequisites
- Docker & Docker Compose
- NVIDIA GPU with 8GB+ VRAM (for ComfyUI)
- Go 1.22+ (for local development)

### 1. Download AI Models
```bash
make download-models
```

### 2. Start All Services
```bash
make docker-up
```

### 3. Local Development
```bash
# Start infrastructure only
make infra-up

# Run API server
make run-api

# Run worker (in another terminal)
make run-worker
```

## API Endpoints

### Characters
```
POST   /api/v1/characters              — Upload character (multipart: images + metadata)
GET    /api/v1/characters              — List characters
GET    /api/v1/characters/:id          — Get character details
DELETE /api/v1/characters/:id          — Delete character
PUT    /api/v1/characters/:id/metadata — Update character metadata
```

### Generation
```
POST   /api/v1/generate                — Request image generation
GET    /api/v1/generate/:job_id        — Get job status + results
GET    /api/v1/generate/:job_id/images — List generated images
```

### Poses
```
GET    /api/v1/poses                   — List available pose presets
POST   /api/v1/poses                   — Upload custom pose image
```

### Health
```
GET    /api/v1/health                  — API health + worker status
```

## Example Usage

### Upload a Character
```bash
curl -X POST http://localhost:8080/api/v1/characters \
  -F "name=Hero" \
  -F "description=Main character with blue hoodie" \
  -F "images=@ref1.png" \
  -F "images=@ref2.png" \
  -F "images=@ref3.png" \
  -F 'metadata={"colors":["blue","white"],"style":"anime"}'
```

### Generate an Image
```bash
curl -X POST http://localhost:8080/api/v1/generate \
  -H "Content-Type: application/json" \
  -d '{
    "character_id": "<uuid>",
    "prompt": "character riding a motorcycle, dynamic angle",
    "pose_type": "openpose_riding",
    "num_images": 2,
    "width": 1024,
    "height": 1024
  }'
```

### Check Job Status
```bash
curl http://localhost:8080/api/v1/generate/<job_id>
```

## Project Structure

```
FigmaAIGen/
├── cmd/api/          — Fiber API server
├── cmd/worker/       — Asynq background worker
├── internal/
│   ├── config/       — Configuration
│   ├── handler/      — HTTP route handlers
│   ├── model/        — Database models (GORM)
│   ├── repository/   — Database access layer
│   ├── service/      — Business logic + ComfyUI client
│   ├── task/         — Asynq task definitions
│   └── workflow/     — ComfyUI workflow JSON builder
├── docker/comfyui/   — ComfyUI Docker setup
├── migrations/       — PostgreSQL migrations
├── models/           — AI models (gitignored)
└── storage/          — Runtime data (characters, outputs)
```

## Identity Preservation

The system uses multiple techniques to maintain character consistency:

1. **IP-Adapter FaceID Plus V2** — Extracts face identity features from reference images at inference time
2. **Multi-reference conditioning** — Feed 3-5 reference images for stronger identity lock
3. **Negative prompt enforcement** — Always includes anti-drift terms
4. **Post-generation verification** — Compares output face embeddings to reference (cosine similarity > 0.6)
5. **LoRA escalation path** — Train a character-specific LoRA when IP-Adapter consistency is insufficient
