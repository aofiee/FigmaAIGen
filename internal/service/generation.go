package service

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/figmaigen/figmaigen/internal/model"
	"github.com/figmaigen/figmaigen/internal/repository"
	"github.com/figmaigen/figmaigen/internal/task"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

type GenerateRequest struct {
	CharacterID    uuid.UUID `json:"character_id"`
	Prompt         string    `json:"prompt"`
	NegativePrompt string    `json:"negative_prompt,omitempty"`
	PoseType       string    `json:"pose_type,omitempty"`
	PoseImage      string    `json:"pose_image,omitempty"`
	NumImages      int       `json:"num_images"`
	Width          int       `json:"width"`
	Height         int       `json:"height"`
	Seed           int64     `json:"seed"`
}

type GenerationService struct {
	repo        *repository.GenerationRepository
	charRepo    *repository.CharacterRepository
	asynqClient *asynq.Client
}

func NewGenerationService(
	repo *repository.GenerationRepository,
	charRepo *repository.CharacterRepository,
	asynqClient *asynq.Client,
) *GenerationService {
	return &GenerationService{
		repo:        repo,
		charRepo:    charRepo,
		asynqClient: asynqClient,
	}
}

func (s *GenerationService) Generate(req *GenerateRequest) (*model.GenerationJob, error) {
	// Validate character exists
	if _, err := s.charRepo.GetByID(req.CharacterID); err != nil {
		return nil, fmt.Errorf("character not found: %w", err)
	}

	if req.NumImages <= 0 {
		req.NumImages = 1
	}
	if req.Width <= 0 {
		req.Width = 1024
	}
	if req.Height <= 0 {
		req.Height = 1024
	}
	if req.Seed < 0 {
		req.Seed = rand.Int63()
	}

	defaultNegative := "different person, wrong colors, deformed, blurry, low quality, bad anatomy, extra limbs"
	if req.NegativePrompt == "" {
		req.NegativePrompt = defaultNegative
	} else {
		req.NegativePrompt = req.NegativePrompt + ", " + defaultNegative
	}

	job := &model.GenerationJob{
		CharacterID:    req.CharacterID,
		Prompt:         req.Prompt,
		NegativePrompt: req.NegativePrompt,
		PoseType:       req.PoseType,
		Status:         model.JobStatusQueued,
		NumImages:      req.NumImages,
		Width:          req.Width,
		Height:         req.Height,
		Seed:           req.Seed,
	}

	if err := s.repo.CreateJob(job); err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	// Enqueue async task
	payload := task.GenerateImagePayload{
		JobID:       job.ID,
		CharacterID: req.CharacterID,
		Prompt:      req.Prompt,
		Negative:    req.NegativePrompt,
		PoseType:    req.PoseType,
		PoseImage:   req.PoseImage,
		NumImages:   req.NumImages,
		Width:       req.Width,
		Height:      req.Height,
		Seed:        req.Seed,
	}

	payloadBytes, _ := json.Marshal(payload)
	t := asynq.NewTask(task.TypeGenerateImage, payloadBytes)
	if _, err := s.asynqClient.Enqueue(t, asynq.MaxRetry(2), asynq.Timeout(10*time.Minute)); err != nil {
		job.Status = model.JobStatusFailed
		job.ErrorMessage = "failed to enqueue task"
		s.repo.UpdateJob(job)
		return nil, fmt.Errorf("failed to enqueue task: %w", err)
	}

	return job, nil
}

func (s *GenerationService) GetJob(id uuid.UUID) (*model.GenerationJob, error) {
	return s.repo.GetJobByID(id)
}

func (s *GenerationService) GetJobImages(jobID uuid.UUID) ([]model.GeneratedImage, error) {
	return s.repo.GetImagesByJobID(jobID)
}
