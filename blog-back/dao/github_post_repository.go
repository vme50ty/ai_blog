package dao

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"time"

	"blog/domain"
)

type GitHubPostRepository struct {
	client *http.Client
}

type githubContentEntry struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Type        string `json:"type"`
	Content     string `json:"content"`
	Encoding    string `json:"encoding"`
	SHA         string `json:"sha"`
	DownloadURL string `json:"download_url"`
}

type githubCommitRequest struct {
	Message string `json:"message"`
	Content string `json:"content"`
	Branch  string `json:"branch,omitempty"`
	SHA     string `json:"sha,omitempty"`
}

func NewGitHubPostRepository(client *http.Client) *GitHubPostRepository {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &GitHubPostRepository{client: client}
}

func (r *GitHubPostRepository) List(ctx context.Context, cfg domain.GitHubConfig) ([]*domain.Post, error) {
	cfg = cfg.Normalize()
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", cfg.Owner, cfg.Repo, cfg.DocsPath, cfg.Branch)

	var entries []githubContentEntry
	if err := r.requestJSON(ctx, cfg, http.MethodGet, apiURL, nil, &entries); err != nil {
		return nil, err
	}

	posts := make([]*domain.Post, 0, len(entries))
	for _, entry := range entries {
		if entry.Type != "file" || filepath.Ext(entry.Name) != ".md" {
			continue
		}

		post, err := r.fetchPost(ctx, cfg, entry.Path)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	domain.SortPosts(posts)
	return posts, nil
}

func (r *GitHubPostRepository) FindBySlug(ctx context.Context, cfg domain.GitHubConfig, slug string) (*domain.Post, error) {
	posts, err := r.List(ctx, cfg)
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

func (r *GitHubPostRepository) Save(ctx context.Context, cfg domain.GitHubConfig, post *domain.Post) error {
	cfg = cfg.Normalize()
	if !cfg.IsConfigured() {
		return fmt.Errorf("GitHub repository is not configured")
	}

	fileName := post.FileName
	if fileName == "" {
		fileName = post.Slug + ".md"
	}

	remotePath := path.Join(cfg.DocsPath, fileName)
	currentSHA := ""

	existing, err := r.fetchContentEntry(ctx, cfg, remotePath)
	if err == nil {
		currentSHA = existing.SHA
	}

	payload := githubCommitRequest{
		Message: fmt.Sprintf("blog: update %s", post.Title),
		Content: base64.StdEncoding.EncodeToString(domain.EncodePostFile(post)),
		Branch:  cfg.Branch,
		SHA:     currentSHA,
	}

	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", cfg.Owner, cfg.Repo, remotePath)
	return r.requestJSON(ctx, cfg, http.MethodPut, apiURL, payload, nil)
}

func (r *GitHubPostRepository) fetchPost(ctx context.Context, cfg domain.GitHubConfig, filePath string) (*domain.Post, error) {
	entry, err := r.fetchContentEntry(ctx, cfg, filePath)
	if err != nil {
		return nil, err
	}

	decoded, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(entry.Content, "\n", ""))
	if err != nil {
		return nil, err
	}

	post, err := domain.ParsePostFile(entry.Name, decoded, domain.SourceGitHub, time.Now())
	if err != nil {
		return nil, err
	}
	post.FileName = entry.Name
	return post, nil
}

func (r *GitHubPostRepository) fetchContentEntry(ctx context.Context, cfg domain.GitHubConfig, filePath string) (*githubContentEntry, error) {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", cfg.Owner, cfg.Repo, filePath, cfg.Branch)
	entry := &githubContentEntry{}
	if err := r.requestJSON(ctx, cfg, http.MethodGet, apiURL, nil, entry); err != nil {
		return nil, err
	}
	return entry, nil
}

func (r *GitHubPostRepository) requestJSON(ctx context.Context, cfg domain.GitHubConfig, method, url string, payload any, target any) error {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "northwind-blog")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.Token)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("GitHub API %s returned %d: %s", method, resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	if target == nil || len(respBody) == 0 {
		return nil
	}
	return json.Unmarshal(respBody, target)
}
