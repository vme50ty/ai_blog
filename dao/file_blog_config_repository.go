package dao

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"blog/domain"
)

type FileBlogConfigRepository struct {
	path string
}

func NewFileBlogConfigRepository(path string) *FileBlogConfigRepository {
	return &FileBlogConfigRepository{path: path}
}

func (r *FileBlogConfigRepository) Load(context.Context) (domain.BlogConfig, error) {
	data, err := os.ReadFile(r.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.DefaultBlogConfig(), nil
		}
		return domain.BlogConfig{}, err
	}

	config := domain.DefaultBlogConfig()
	if err := json.Unmarshal(data, &config); err != nil {
		return domain.BlogConfig{}, err
	}
	return config.Normalize(), nil
}

func (r *FileBlogConfigRepository) Save(_ context.Context, config domain.BlogConfig) error {
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return err
	}

	config = config.Normalize()
	content, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	tempPath := r.path + ".tmp"
	if err := os.WriteFile(tempPath, content, 0o644); err != nil {
		return err
	}
	return os.Rename(tempPath, r.path)
}
