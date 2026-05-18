package domain

import (
	"context"
	"strings"
	"time"
)

type Profile struct {
	Name      string    `json:"name"`
	Bio       string    `json:"bio"`
	AvatarURL string    `json:"avatar_url"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProfileRepository interface {
	Load(ctx context.Context) (Profile, error)
	Save(ctx context.Context, profile Profile) error
}

func DefaultProfile(now time.Time) Profile {
	return Profile{
		Name:      "Northwind",
		Bio:       "欢迎来到我的博客。我会在这里记录写代码、做产品和生活观察。",
		AvatarURL: "/static/avatar.svg",
		UpdatedAt: now,
	}
}

func (p Profile) Normalize(now time.Time) Profile {
	normalized := p
	normalized.Name = strings.TrimSpace(normalized.Name)
	if normalized.Name == "" {
		normalized.Name = "Northwind"
	}

	normalized.Bio = strings.TrimSpace(normalized.Bio)
	if normalized.Bio == "" {
		normalized.Bio = "欢迎来到我的博客。这里会放文章、笔记和一些正在成形的想法。"
	}

	normalized.AvatarURL = strings.TrimSpace(normalized.AvatarURL)
	if normalized.AvatarURL == "" {
		normalized.AvatarURL = "/static/avatar.svg"
	}

	normalized.UpdatedAt = now
	return normalized
}

func (p Profile) UpdatedAtOrNow(now time.Time) time.Time {
	if p.UpdatedAt.IsZero() {
		return now
	}
	return p.UpdatedAt
}
