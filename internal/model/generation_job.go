package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type JobStatus string

const (
	JobStatusQueued     JobStatus = "queued"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
)

type GenerationJob struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CharacterID    uuid.UUID  `gorm:"type:uuid;not null" json:"character_id"`
	Character      *Character `gorm:"foreignKey:CharacterID" json:"character,omitempty"`
	Prompt         string     `gorm:"type:text;not null" json:"prompt"`
	NegativePrompt string     `gorm:"type:text" json:"negative_prompt,omitempty"`
	PoseType       string     `gorm:"type:varchar(50)" json:"pose_type,omitempty"`
	Status         JobStatus  `gorm:"type:varchar(20);default:'queued'" json:"status"`
	Progress       int        `gorm:"default:0" json:"progress"`
	NumImages      int        `gorm:"default:1" json:"num_images"`
	Width          int        `gorm:"default:1024" json:"width"`
	Height         int        `gorm:"default:1024" json:"height"`
	Seed           int64      `gorm:"type:bigint" json:"seed"`
	ErrorMessage   string     `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt      time.Time  `gorm:"autoCreateTime" json:"created_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`

	GeneratedImages []GeneratedImage `gorm:"foreignKey:JobID" json:"generated_images,omitempty"`
}

func (j *GenerationJob) BeforeCreate(tx *gorm.DB) error {
	if j.ID == uuid.Nil {
		j.ID = uuid.New()
	}
	return nil
}
