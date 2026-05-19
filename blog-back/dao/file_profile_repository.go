package dao

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"blog/domain"
)

type FileProfileRepository struct {
	path string
	now  func() time.Time
}

func NewFileProfileRepository(path string) *FileProfileRepository {
	return &FileProfileRepository{
		path: path,
		now:  time.Now,
	}
}

func (r *FileProfileRepository) Load(context.Context) (domain.Profile, error) {
	data, err := os.ReadFile(r.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.DefaultProfile(r.now()), nil
		}
		return domain.Profile{}, err
	}

	profile := domain.DefaultProfile(r.now())
	if err := json.Unmarshal(data, &profile); err != nil {
		return domain.Profile{}, err
	}
	return profile.Normalize(profile.UpdatedAtOrNow(r.now())), nil
}

func (r *FileProfileRepository) Save(_ context.Context, profile domain.Profile) error {
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return err
	}

	profile = profile.Normalize(profile.UpdatedAtOrNow(r.now()))

	content, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}

	tempPath := r.path + ".tmp"
	if err := os.WriteFile(tempPath, content, 0o644); err != nil {
		return err
	}
	return os.Rename(tempPath, r.path)
}
