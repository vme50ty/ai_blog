package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"blog/dao"
	"blog/domain"
)

type stubRemoteRepository struct{}

func (stubRemoteRepository) List(context.Context, domain.GitHubConfig) ([]*domain.Post, error) {
	return nil, nil
}

func (stubRemoteRepository) FindBySlug(context.Context, domain.GitHubConfig, string) (*domain.Post, error) {
	return nil, domain.ErrPostNotFound
}

func (stubRemoteRepository) Save(context.Context, domain.GitHubConfig, *domain.Post) error {
	return nil
}

func TestCreatePostWritesMarkdownFile(t *testing.T) {
	tempDir := t.TempDir()
	profiles := dao.NewFileProfileRepository(filepath.Join(tempDir, "data", "profile.json"))
	configs := dao.NewFileBlogConfigRepository(filepath.Join(tempDir, "config", "blog.json"))
	posts := dao.NewFilePostRepository(filepath.Join(tempDir, "docs"))
	service := NewBlogService(profiles, configs, posts, stubRemoteRepository{})

	post, warning, err := service.CreatePost(context.Background(), CreatePostCommand{
		Title:    "新的文章",
		Markdown: "# Hello\n\nThis is the body.",
		Tags:     []string{"Go", "Blog"},
	})
	if err != nil {
		t.Fatalf("CreatePost() error = %v", err)
	}
	if warning != "" {
		t.Fatalf("unexpected warning: %q", warning)
	}
	if post.FileName == "" {
		t.Fatal("expected file name to be set")
	}

	fullPath := filepath.Join(tempDir, "docs", post.FileName)
	if _, err := os.Stat(fullPath); err != nil {
		t.Fatalf("expected markdown file to exist: %v", err)
	}
}

func TestUpdateProfilePersistsProfileOnly(t *testing.T) {
	tempDir := t.TempDir()
	profiles := dao.NewFileProfileRepository(filepath.Join(tempDir, "data", "profile.json"))
	configs := dao.NewFileBlogConfigRepository(filepath.Join(tempDir, "config", "blog.json"))
	posts := dao.NewFilePostRepository(filepath.Join(tempDir, "docs"))
	service := NewBlogService(profiles, configs, posts, stubRemoteRepository{})

	profile, err := service.UpdateProfile(context.Background(), UpdateProfileCommand{
		Name:      "Alice",
		Bio:       "Writes notes.",
		AvatarURL: "/static/avatar.svg",
	})
	if err != nil {
		t.Fatalf("UpdateProfile() error = %v", err)
	}

	if profile.Name != "Alice" || profile.Bio != "Writes notes." {
		t.Fatalf("unexpected profile: %#v", profile)
	}
}
