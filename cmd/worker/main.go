package main

import (
	"log"

	"github.com/figmaigen/figmaigen/internal/config"
	"github.com/figmaigen/figmaigen/internal/model"
	"github.com/figmaigen/figmaigen/internal/repository"
	"github.com/figmaigen/figmaigen/internal/service"
	"github.com/figmaigen/figmaigen/internal/task"
	"github.com/hibiken/asynq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	// Database
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate
	if err := db.AutoMigrate(&model.Character{}, &model.GenerationJob{}, &model.GeneratedImage{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Repositories
	genRepo := repository.NewGenerationRepository(db)

	// ComfyUI client
	comfyClient := service.NewComfyUIClient(cfg.ComfyUIURL, cfg.StoragePath)

	// Task handler
	genHandler := task.NewGenerateImageHandler(comfyClient, genRepo, cfg.StoragePath)

	// Asynq server
	redisOpt, err := asynq.ParseRedisURI(cfg.RedisURL)
	if err != nil {
		log.Fatalf("Failed to parse Redis URL: %v", err)
	}

	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: 1, // One generation at a time (GPU bound)
		Queues:      map[string]int{"default": 1},
	})

	mux := asynq.NewServeMux()
	mux.HandleFunc(task.TypeGenerateImage, genHandler.HandleGenerateImage)

	log.Println("Starting Asynq worker...")
	if err := srv.Run(mux); err != nil {
		log.Fatalf("Failed to start worker: %v", err)
	}
}
