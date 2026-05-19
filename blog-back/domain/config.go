package domain

import (
	"context"
	"strings"
)

type GitHubConfig struct {
	Enabled  bool   `json:"enabled"`
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	Branch   string `json:"branch"`
	DocsPath string `json:"docs_path"`
	Token    string `json:"token,omitempty"`
}

type BlogConfig struct {
	GitHub GitHubConfig `json:"github"`
}

type ConfigRepository interface {
	Load(ctx context.Context) (BlogConfig, error)
	Save(ctx context.Context, config BlogConfig) error
}

func DefaultBlogConfig() BlogConfig {
	return BlogConfig{
		GitHub: GitHubConfig{
			Enabled:  false,
			Branch:   "main",
			DocsPath: "docs",
		},
	}
}

func (cfg BlogConfig) Normalize() BlogConfig {
	normalized := cfg
	normalized.GitHub = normalized.GitHub.Normalize()
	return normalized
}

func (cfg GitHubConfig) Normalize() GitHubConfig {
	normalized := cfg
	normalized.Owner = strings.TrimSpace(normalized.Owner)
	normalized.Repo = strings.TrimSpace(normalized.Repo)
	normalized.Branch = strings.TrimSpace(normalized.Branch)
	if normalized.Branch == "" {
		normalized.Branch = "main"
	}

	normalized.DocsPath = strings.Trim(strings.TrimSpace(normalized.DocsPath), "/")
	if normalized.DocsPath == "" {
		normalized.DocsPath = "docs"
	}

	normalized.Token = strings.TrimSpace(normalized.Token)
	return normalized
}

func (cfg GitHubConfig) IsConfigured() bool {
	normalized := cfg.Normalize()
	return normalized.Owner != "" && normalized.Repo != ""
}
