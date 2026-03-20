package task

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/figmaigen/figmaigen/internal/model"
	"github.com/figmaigen/figmaigen/internal/repository"
	"github.com/figmaigen/figmaigen/internal/workflow"
	"github.com/hibiken/asynq"
)

// ComfyClient defines the interface for interacting with ComfyUI.
type ComfyClient interface {
	UploadImage(imagePath string) (string, error)
	QueuePrompt(workflow map[string]interface{}) (string, error)
	WaitForCompletion(promptID string, onProgress func(int)) error
	GetOutputImages(promptID string) ([]string, error)
	DownloadImage(filename, jobID string) (string, error)
}

type GenerateImageHandler struct {
	comfyClient ComfyClient
	genRepo     *repository.GenerationRepository
	storagePath string
}

func NewGenerateImageHandler(
	comfyClient ComfyClient,
	genRepo *repository.GenerationRepository,
	storagePath string,
) *GenerateImageHandler {
	return &GenerateImageHandler{
		comfyClient: comfyClient,
		genRepo:     genRepo,
		storagePath: storagePath,
	}
}

func (h *GenerateImageHandler) HandleGenerateImage(_ context.Context, t *asynq.Task) error {
	var payload GenerateImagePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	log.Printf("Processing generation job %s for character %s", payload.JobID, payload.CharacterID)

	// Update job status to processing
	job, err := h.genRepo.GetJobByID(payload.JobID)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}
	job.Status = model.JobStatusProcessing
	h.genRepo.UpdateJob(job)

	// Get character reference images from filesystem
	refDir := filepath.Join(h.storagePath, "characters", payload.CharacterID.String(), "references")
	entries, err := os.ReadDir(refDir)
	if err != nil || len(entries) == 0 {
		return h.failJob(job, "no reference images found for character")
	}

	var refPaths []string
	for _, e := range entries {
		if !e.IsDir() {
			refPaths = append(refPaths, filepath.Join(refDir, e.Name()))
		}
	}

	if len(refPaths) == 0 {
		return h.failJob(job, "no reference images found for character")
	}

	// Upload reference images to ComfyUI
	var uploadedRefs []string
	for _, refPath := range refPaths {
		name, err := h.comfyClient.UploadImage(refPath)
		if err != nil {
			log.Printf("Warning: failed to upload reference %s: %v", refPath, err)
			continue
		}
		uploadedRefs = append(uploadedRefs, name)
	}

	if len(uploadedRefs) == 0 {
		return h.failJob(job, "failed to upload any reference images to ComfyUI")
	}

	// Build ComfyUI workflow
	wf := workflow.BuildIPAdapterOpenPose(workflow.WorkflowParams{
		ReferenceImages: uploadedRefs,
		Prompt:          payload.Prompt,
		NegativePrompt:  payload.Negative,
		PoseType:        payload.PoseType,
		Width:           payload.Width,
		Height:          payload.Height,
		Seed:            payload.Seed,
		NumImages:       payload.NumImages,
	})

	// Submit to ComfyUI
	promptID, err := h.comfyClient.QueuePrompt(wf)
	if err != nil {
		return h.failJob(job, fmt.Sprintf("failed to queue prompt: %v", err))
	}

	log.Printf("Job %s: submitted to ComfyUI as prompt %s", payload.JobID, promptID)

	// Wait for completion with progress updates
	err = h.comfyClient.WaitForCompletion(promptID, func(pct int) {
		job.Progress = pct
		h.genRepo.UpdateJob(job)
	})
	if err != nil {
		return h.failJob(job, fmt.Sprintf("generation failed: %v", err))
	}

	// Download output images
	filenames, err := h.comfyClient.GetOutputImages(promptID)
	if err != nil {
		return h.failJob(job, fmt.Sprintf("failed to get output images: %v", err))
	}

	for _, filename := range filenames {
		outputPath, err := h.comfyClient.DownloadImage(filename, payload.JobID.String())
		if err != nil {
			log.Printf("Warning: failed to download image %s: %v", filename, err)
			continue
		}

		img := &model.GeneratedImage{
			JobID:    payload.JobID,
			FilePath: outputPath,
			Seed:     payload.Seed,
		}
		h.genRepo.CreateImage(img)
	}

	// Mark job as completed
	now := time.Now()
	job.Status = model.JobStatusCompleted
	job.Progress = 100
	job.CompletedAt = &now
	h.genRepo.UpdateJob(job)

	log.Printf("Job %s completed successfully with %d images", payload.JobID, len(filenames))
	return nil
}

func (h *GenerateImageHandler) failJob(job *model.GenerationJob, errMsg string) error {
	log.Printf("Job %s failed: %s", job.ID, errMsg)
	job.Status = model.JobStatusFailed
	job.ErrorMessage = errMsg
	h.genRepo.UpdateJob(job)
	return fmt.Errorf("%s", errMsg)
}
