package repository

import (
	"github.com/figmaigen/figmaigen/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CharacterRepository struct {
	db *gorm.DB
}

func NewCharacterRepository(db *gorm.DB) *CharacterRepository {
	return &CharacterRepository{db: db}
}

func (r *CharacterRepository) Create(char *model.Character) error {
	return r.db.Create(char).Error
}

func (r *CharacterRepository) GetByID(id uuid.UUID) (*model.Character, error) {
	var char model.Character
	err := r.db.First(&char, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &char, nil
}

func (r *CharacterRepository) List() ([]model.Character, error) {
	var chars []model.Character
	err := r.db.Order("created_at DESC").Find(&chars).Error
	return chars, err
}

func (r *CharacterRepository) Update(char *model.Character) error {
	return r.db.Save(char).Error
}

func (r *CharacterRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Character{}, "id = ?", id).Error
}
