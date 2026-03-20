package repository

import (
	"github.com/figmaigen/figmaigen/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GenerationRepository struct {
	db *gorm.DB
}

func NewGenerationRepository(db *gorm.DB) *GenerationRepository {
	return &GenerationRepository{db: db}
}

func (r *GenerationRepository) CreateJob(job *model.GenerationJob) error {
	return r.db.Create(job).Error
}

func (r *GenerationRepository) GetJobByID(id uuid.UUID) (*model.GenerationJob, error) {
	var job model.GenerationJob
	err := r.db.Preload("GeneratedImages").Preload("Character").First(&job, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *GenerationRepository) UpdateJob(job *model.GenerationJob) error {
	return r.db.Save(job).Error
}

func (r *GenerationRepository) CreateImage(img *model.GeneratedImage) error {
	return r.db.Create(img).Error
}

func (r *GenerationRepository) GetImagesByJobID(jobID uuid.UUID) ([]model.GeneratedImage, error) {
	var images []model.GeneratedImage
	err := r.db.Where("job_id = ?", jobID).Find(&images).Error
	return images, err
}
