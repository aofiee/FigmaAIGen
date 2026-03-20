package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GeneratedImage struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	JobID          uuid.UUID `gorm:"type:uuid;not null" json:"job_id"`
	FilePath       string    `gorm:"type:varchar(500);not null" json:"file_path"`
	FaceSimilarity *float64  `gorm:"type:float8" json:"face_similarity,omitempty"`
	Seed           int64     `gorm:"type:bigint" json:"seed"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (g *GeneratedImage) BeforeCreate(tx *gorm.DB) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	return nil
}
