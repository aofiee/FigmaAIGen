package main

import (
	"log"

	"github.com/figmaigen/figmaigen/internal/config"
	"github.com/figmaigen/figmaigen/internal/handler"
	"github.com/figmaigen/figmaigen/internal/model"
	"github.com/figmaigen/figmaigen/internal/repository"
	"github.com/figmaigen/figmaigen/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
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

	// Asynq client
	redisOpt, err := asynq.ParseRedisURI(cfg.RedisURL)
	if err != nil {
		log.Fatalf("Failed to parse Redis URL: %v", err)
	}
	asynqClient := asynq.NewClient(redisOpt)
	defer asynqClient.Close()

	// Repositories
	charRepo := repository.NewCharacterRepository(db)
	genRepo := repository.NewGenerationRepository(db)

	// Services
	comfyClient := service.NewComfyUIClient(cfg.ComfyUIURL, cfg.StoragePath)
	charService := service.NewCharacterService(charRepo, cfg.StoragePath)
	genService := service.NewGenerationService(genRepo, charRepo, asynqClient)

	// Handlers
	charHandler := handler.NewCharacterHandler(charService)
	genHandler := handler.NewGenerationHandler(genService)
	healthHandler := handler.NewHealthHandler(comfyClient)
	poseHandler := handler.NewPoseHandler(cfg.StoragePath)

	// Fiber app
	app := fiber.New(fiber.Config{
		BodyLimit: 50 * 1024 * 1024, // 50MB
	})
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New())

	// Static file serving for generated images
	app.Static("/storage", cfg.StoragePath)

	// Routes
	api := app.Group("/api/v1")

	// Health
	api.Get("/health", healthHandler.Health)

	// Characters
	chars := api.Group("/characters")
	chars.Post("/", charHandler.Create)
	chars.Get("/", charHandler.List)
	chars.Get("/:id", charHandler.Get)
	chars.Delete("/:id", charHandler.Delete)
	chars.Put("/:id/metadata", charHandler.UpdateMetadata)

	// Generation
	api.Post("/generate", genHandler.Generate)
	api.Get("/generate/:job_id", genHandler.GetJob)
	api.Get("/generate/:job_id/images", genHandler.GetJobImages)

	// Poses
	poses := api.Group("/poses")
	poses.Get("/", poseHandler.List)
	poses.Post("/", poseHandler.Upload)

	log.Printf("Starting API server on :%s", cfg.ServerPort)
	if err := app.Listen(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
