package dao

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"blog/domain"
)

type FilePostRepository struct {
	dir string
}

func NewFilePostRepository(dir string) *FilePostRepository {
	return &FilePostRepository{dir: dir}
}

func (r *FilePostRepository) List(context.Context) ([]*domain.Post, error) {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, err
	}

	posts := make([]*domain.Post, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}

		fullPath := filepath.Join(r.dir, entry.Name())
		content, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, err
		}

		info, err := entry.Info()
		if err != nil {
			return nil, err
		}

		post, err := domain.ParsePostFile(entry.Name(), content, domain.SourceLocal, info.ModTime())
		if err != nil {
			return nil, err
		}
		post.FileName = entry.Name()
		posts = append(posts, post)
	}

	domain.SortPosts(posts)
	return posts, nil
}

func (r *FilePostRepository) FindBySlug(ctx context.Context, slug string) (*domain.Post, error) {
	posts, err := r.List(ctx)
	if err != nil {
		return nil, err
	}

	for _, post := range posts {
		if post.Slug == slug {
			return post, nil
		}
	}
	return nil, domain.ErrPostNotFound
}

func (r *FilePostRepository) Save(_ context.Context, post *domain.Post) error {
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return err
	}

	fileName := strings.TrimSpace(post.FileName)
	if fileName == "" {
		fileName = post.Slug + ".md"
	}

	if filepath.Ext(fileName) != ".md" {
		fileName += ".md"
	}

	post.FileName = fileName
	fullPath := filepath.Join(r.dir, fileName)
	return os.WriteFile(fullPath, domain.EncodePostFile(post), 0o644)
}
