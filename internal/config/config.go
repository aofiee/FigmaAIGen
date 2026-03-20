package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
	RedisURL    string
	ComfyUIURL  string
	ServerPort  string
	StoragePath string
}

func Load() *Config {
	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://user:pass@localhost:5432/figmaigen?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		ComfyUIURL:  getEnv("COMFYUI_URL", "http://localhost:8188"),
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		StoragePath: getEnv("STORAGE_PATH", "./storage"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
