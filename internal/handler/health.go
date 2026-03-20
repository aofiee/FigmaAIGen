package handler

import (
	"github.com/figmaigen/figmaigen/internal/service"
	"github.com/gofiber/fiber/v2"
)

type HealthHandler struct {
	comfyClient *service.ComfyUIClient
}

func NewHealthHandler(comfyClient *service.ComfyUIClient) *HealthHandler {
	return &HealthHandler{comfyClient: comfyClient}
}

func (h *HealthHandler) Health(c *fiber.Ctx) error {
	comfyStatus := "unhealthy"
	if h.comfyClient.IsHealthy() {
		comfyStatus = "healthy"
	}

	return c.JSON(fiber.Map{
		"status":  "ok",
		"comfyui": comfyStatus,
	})
}
