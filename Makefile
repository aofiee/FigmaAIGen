.PHONY: build run-api run-worker dev setup-comfyui run-comfyui \
       docker-up docker-down infra-up infra-down \
       download-models download-models-mac migrate-up migrate-down clean

# ========== Local Development (macOS M2) ==========

# Build Go binaries
build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker

# Start Postgres + Redis in Docker, then run API + Worker locally
dev: infra-up
	@echo "Infrastructure is up. Run in separate terminals:"
	@echo "  make run-api"
	@echo "  make run-worker"
	@echo "  make run-comfyui"

# Run API server (connects to local postgres/redis/comfyui)
run-api:
	DATABASE_URL="postgres://user:pass@localhost:5432/figmaigen?sslmode=disable" \
	REDIS_URL="redis://localhost:6379" \
	COMFYUI_URL="http://localhost:8188" \
	STORAGE_PATH="./storage" \
	go run ./cmd/api

# Run Asynq worker
run-worker:
	DATABASE_URL="postgres://user:pass@localhost:5432/figmaigen?sslmode=disable" \
	REDIS_URL="redis://localhost:6379" \
	COMFYUI_URL="http://localhost:8188" \
	STORAGE_PATH="./storage" \
	go run ./cmd/worker

# ========== ComfyUI (macOS native) ==========

# One-time setup: clone ComfyUI + install deps + custom nodes
setup-comfyui:
	bash scripts/setup-comfyui-mac.sh

# Download AI models into comfyui-local/models/
download-models-mac:
	bash scripts/download-models-mac.sh

# Start ComfyUI with MPS (Apple Silicon GPU)
run-comfyui:
	cd comfyui-local && source venv/bin/activate && \
	python3 main.py --listen 0.0.0.0 --port 8188 --force-fp16

# ========== Docker (Infrastructure) ==========

# Start only Postgres + Redis
infra-up:
	docker compose up -d postgres redis

infra-down:
	docker compose down

# Full Docker stack (requires NVIDIA GPU - Linux only)
docker-up:
	docker compose --profile full --profile gpu up -d

docker-down:
	docker compose --profile full --profile gpu down

docker-build:
	docker compose --profile full build

docker-logs:
	docker compose logs -f

# ========== Database ==========

migrate-up:
	migrate -path migrations -database "postgres://user:pass@localhost:5432/figmaigen?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://user:pass@localhost:5432/figmaigen?sslmode=disable" down

# ========== Download models (Docker/Linux) ==========
download-models:
	bash docker/comfyui/install_models.sh

# ========== Cleanup ==========
clean:
	rm -rf bin/
	docker compose down -v
