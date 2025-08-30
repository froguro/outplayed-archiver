package storage

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"

    "outplayed-archiver/models"
)

type Storage struct {
    basePath string
}

func New(basePath string) *Storage {
    return &Storage{basePath: basePath}
}

func (s *Storage) Initialize() error {
    // Create clips directory
    clipsDir := filepath.Join(s.basePath, "clips")
    if err := os.MkdirAll(clipsDir, 0755); err != nil {
        return fmt.Errorf("failed to create clips directory: %w", err)
    }

    // Create metadata directory
    metadataDir := filepath.Join(s.basePath, "metadata")
    if err := os.MkdirAll(metadataDir, 0755); err != nil {
        return fmt.Errorf("failed to create metadata directory: %w", err)
    }

    return nil
}

func (s *Storage) SaveClip(clip *models.Clip) error {
    metadataPath := filepath.Join(s.basePath, "metadata", fmt.Sprintf("%s.json", clip.ID))
    
    data, err := json.MarshalIndent(clip, "", "  ")
    if err != nil {
        return fmt.Errorf("failed to marshal clip metadata: %w", err)
    }

    return os.WriteFile(metadataPath, data, 0644)
}

func (s *Storage) GetClipPath(clipID, filename string) string {
    return filepath.Join(s.basePath, "clips", fmt.Sprintf("%s_%s", clipID, filename))
}

func (s *Storage) ClipExists(originalURL string) (bool, error) {
    metadataDir := filepath.Join(s.basePath, "metadata")
    
    entries, err := os.ReadDir(metadataDir)
    if err != nil {
        return false, err
    }

    for _, entry := range entries {
        if entry.IsDir() {
            continue
        }

        data, err := os.ReadFile(filepath.Join(metadataDir, entry.Name()))
        if err != nil {
            continue
        }

        var clip models.Clip
        if err := json.Unmarshal(data, &clip); err != nil {
            continue
        }

        if clip.OriginalURL == originalURL {
            return true, nil
        }
    }

    return false, nil
}

