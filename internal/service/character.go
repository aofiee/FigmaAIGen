package service

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/figmaigen/figmaigen/internal/model"
	"github.com/figmaigen/figmaigen/internal/repository"
	"github.com/google/uuid"
)

type CharacterService struct {
	repo        *repository.CharacterRepository
	storagePath string
}

func NewCharacterService(repo *repository.CharacterRepository, storagePath string) *CharacterService {
	return &CharacterService{repo: repo, storagePath: storagePath}
}

func (s *CharacterService) Create(name, description string, metadata model.JSON, files []*multipart.FileHeader) (*model.Character, error) {
	char := &model.Character{
		Name:           name,
		Description:    description,
		Metadata:       metadata,
		ReferenceCount: len(files),
	}

	if err := s.repo.Create(char); err != nil {
		return nil, fmt.Errorf("failed to create character: %w", err)
	}

	charDir := filepath.Join(s.storagePath, "characters", char.ID.String(), "references")
	if err := os.MkdirAll(charDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create character directory: %w", err)
	}

	for _, fh := range files {
		if err := s.saveFile(fh, charDir); err != nil {
			return nil, fmt.Errorf("failed to save reference image: %w", err)
		}
	}

	if metadata != nil {
		metaPath := filepath.Join(s.storagePath, "characters", char.ID.String(), "metadata.json")
		metaBytes, _ := json.MarshalIndent(metadata, "", "  ")
		if err := os.WriteFile(metaPath, metaBytes, 0644); err != nil {
			return nil, fmt.Errorf("failed to write metadata: %w", err)
		}
	}

	return char, nil
}

func (s *CharacterService) GetByID(id uuid.UUID) (*model.Character, error) {
	return s.repo.GetByID(id)
}

func (s *CharacterService) List() ([]model.Character, error) {
	return s.repo.List()
}

func (s *CharacterService) Delete(id uuid.UUID) error {
	charDir := filepath.Join(s.storagePath, "characters", id.String())
	os.RemoveAll(charDir)
	return s.repo.Delete(id)
}

func (s *CharacterService) UpdateMetadata(id uuid.UUID, metadata model.JSON) (*model.Character, error) {
	char, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	char.Metadata = metadata
	if err := s.repo.Update(char); err != nil {
		return nil, err
	}

	metaPath := filepath.Join(s.storagePath, "characters", id.String(), "metadata.json")
	metaBytes, _ := json.MarshalIndent(metadata, "", "  ")
	os.WriteFile(metaPath, metaBytes, 0644)

	return char, nil
}

func (s *CharacterService) GetReferencePaths(id uuid.UUID) ([]string, error) {
	refDir := filepath.Join(s.storagePath, "characters", id.String(), "references")
	entries, err := os.ReadDir(refDir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if !e.IsDir() {
			paths = append(paths, filepath.Join(refDir, e.Name()))
		}
	}
	return paths, nil
}

func (s *CharacterService) saveFile(fh *multipart.FileHeader, dir string) error {
	src, err := fh.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dstPath := filepath.Join(dir, filepath.Base(fh.Filename))
	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}
