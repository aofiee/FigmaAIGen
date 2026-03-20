package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Character struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name           string          `gorm:"type:varchar(255);not null" json:"name"`
	Description    string          `gorm:"type:text" json:"description,omitempty"`
	Metadata       JSON            `gorm:"type:jsonb" json:"metadata,omitempty"`
	FaceEmbedding  Float64Array    `gorm:"type:float8[]" json:"-"`
	ReferenceCount int             `gorm:"default:0" json:"reference_count"`
	HasLoRA        bool            `gorm:"default:false" json:"has_lora"`
	CreatedAt      time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
}

func (c *Character) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
