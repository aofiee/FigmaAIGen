package handler

import (
	"io"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
)

type PoseHandler struct {
	storagePath string
}

func NewPoseHandler(storagePath string) *PoseHandler {
	return &PoseHandler{storagePath: storagePath}
}

func (h *PoseHandler) List(c *fiber.Ctx) error {
	poseDir := filepath.Join(h.storagePath, "poses")
	entries, err := os.ReadDir(poseDir)
	if err != nil {
		return c.JSON([]string{})
	}

	var poses []fiber.Map
	for _, e := range entries {
		if !e.IsDir() {
			name := e.Name()
			ext := filepath.Ext(name)
			poses = append(poses, fiber.Map{
				"name":     name[:len(name)-len(ext)],
				"filename": name,
			})
		}
	}

	return c.JSON(poses)
}

func (h *PoseHandler) Upload(c *fiber.Ctx) error {
	file, err := c.FormFile("image")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "image file required"})
	}

	poseDir := filepath.Join(h.storagePath, "poses")
	os.MkdirAll(poseDir, 0755)

	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to open file"})
	}
	defer src.Close()

	dstPath := filepath.Join(poseDir, filepath.Base(file.Filename))
	dst, err := os.Create(dstPath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save file"})
	}
	defer dst.Close()

	io.Copy(dst, src)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"name":     file.Filename,
		"filename": filepath.Base(file.Filename),
	})
}
