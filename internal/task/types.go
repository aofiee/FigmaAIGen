package task

import "github.com/google/uuid"

const TypeGenerateImage = "generate:image"

type GenerateImagePayload struct {
	JobID       uuid.UUID `json:"job_id"`
	CharacterID uuid.UUID `json:"character_id"`
	Prompt      string    `json:"prompt"`
	Negative    string    `json:"negative"`
	PoseType    string    `json:"pose_type,omitempty"`
	PoseImage   string    `json:"pose_image,omitempty"`
	NumImages   int       `json:"num_images"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	Seed        int64     `json:"seed"`
}
