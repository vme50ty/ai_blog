package service

import (
	"context"
	"fmt"
	"time"

	"blog/domain"
)

type BlogService struct {
	profiles domain.ProfileRepository
	configs  domain.ConfigRepository
	local    domain.PostRepository
	remote   domain.RemotePostRepository
	now      func() time.Time
}

type CreatePostCommand struct {
	Title        string
	Summary      string
	Markdown     string
	Tags         []string
	PushToGitHub bool
}

type UpdateProfileCommand struct {
	Name      string
	Bio       string
	AvatarURL string
}

type SourceState struct {
	ActiveSource    string `json:"active_source"`
	GitHubEnabled   bool   `json:"github_enabled"`
	GitHubConnected bool   `json:"github_connected"`
	GitHubReady     bool   `json:"github_ready"`
	Warning         string `json:"warning,omitempty"`
}

func NewBlogService(profiles domain.ProfileRepository, configs domain.ConfigRepository, local domain.PostRepository, remote domain.RemotePostRepository) *BlogService {
	return &BlogService{
		profiles: profiles,
		configs:  configs,
		local:    local,
		remote:   remote,
		now:      time.Now,
	}
}

func (s *BlogService) GetSite(ctx context.Context) (domain.Profile, []*domain.Post, SourceState, error) {
	profile, err := s.GetProfile(ctx)
	if err != nil {
		return domain.Profile{}, nil, SourceState{}, err
	}

	posts, state, err := s.ListPosts(ctx)
	if err != nil {
		return domain.Profile{}, nil, SourceState{}, err
	}

	return profile, posts, state, nil
}

func (s *BlogService) GetProfile(ctx context.Context) (domain.Profile, error) {
	profile, err := s.profiles.Load(ctx)
	if err != nil {
		return domain.Profile{}, err
	}
	return profile.Normalize(s.now()), nil
}

func (s *BlogService) UpdateProfile(ctx context.Context, cmd UpdateProfileCommand) (domain.Profile, error) {
	profile := domain.Profile{
		Name:      cmd.Name,
		Bio:       cmd.Bio,
		AvatarURL: cmd.AvatarURL,
	}
	profile = profile.Normalize(s.now())

	if err := s.profiles.Save(ctx, profile); err != nil {
		return domain.Profile{}, err
	}
	return profile, nil
}

func (s *BlogService) ListPosts(ctx context.Context) ([]*domain.Post, SourceState, error) {
	config, err := s.getConfig(ctx)
	if err != nil {
		return nil, SourceState{}, err
	}

	localPosts, err := s.local.List(ctx)
	if err != nil {
		return nil, SourceState{}, err
	}

	state := SourceState{
		ActiveSource:  "local",
		GitHubEnabled: config.GitHub.Enabled,
		GitHubReady:   config.GitHub.IsConfigured(),
	}

	if !config.GitHub.Enabled || !config.GitHub.IsConfigured() || s.remote == nil {
		return localPosts, state, nil
	}

	remotePosts, err := s.remote.List(ctx, config.GitHub)
	if err != nil {
		state.Warning = "GitHub 拉取失败，已回退到本地 docs：" + err.Error()
		return localPosts, state, nil
	}

	state.GitHubConnected = true
	if len(localPosts) == 0 {
		state.ActiveSource = "github"
	} else {
		state.ActiveSource = "hybrid"
	}

	return mergePosts(localPosts, remotePosts), state, nil
}

func (s *BlogService) GetPost(ctx context.Context, slug string) (*domain.Post, error) {
	config, err := s.getConfig(ctx)
	if err != nil {
		return nil, err
	}

	if config.GitHub.Enabled && config.GitHub.IsConfigured() && s.remote != nil {
		post, remoteErr := s.remote.FindBySlug(ctx, config.GitHub, slug)
		if remoteErr == nil {
			return post, nil
		}
	}

	return s.local.FindBySlug(ctx, slug)
}

func (s *BlogService) CreatePost(ctx context.Context, cmd CreatePostCommand) (*domain.Post, string, error) {
	now := s.now()
	post, err := domain.NewPost(now, cmd.Title, cmd.Summary, cmd.Markdown, cmd.Tags, domain.SourceLocal)
	if err != nil {
		return nil, "", err
	}

	posts, _, err := s.ListPosts(ctx)
	if err != nil {
		return nil, "", err
	}

	post.Slug = ensureUniqueSlug(post.Slug, posts)
	post.FileName = fmt.Sprintf("%s-%s.md", now.Format("20060102150405"), post.Slug)
	post.HTML = domain.RenderMarkdownToHTML(post.Markdown)

	if err := s.local.Save(ctx, post); err != nil {
		return nil, "", err
	}

	warning := ""
	if cmd.PushToGitHub {
		config, err := s.getConfig(ctx)
		if err != nil {
			return nil, "", err
		}

		if !config.GitHub.Enabled || !config.GitHub.IsConfigured() || s.remote == nil {
			warning = "本地 Markdown 已保存，但 GitHub 仓库尚未配置完整。"
		} else if err := s.remote.Save(ctx, config.GitHub, post); err != nil {
			warning = "本地 Markdown 已保存，但 GitHub 上传失败：" + err.Error()
		}
	}

	return post, warning, nil
}

func (s *BlogService) getConfig(ctx context.Context) (domain.BlogConfig, error) {
	config, err := s.configs.Load(ctx)
	if err != nil {
		return domain.BlogConfig{}, err
	}
	return config.Normalize(), nil
}

func mergePosts(localPosts, remotePosts []*domain.Post) []*domain.Post {
	merged := make(map[string]*domain.Post, len(localPosts)+len(remotePosts))
	for _, post := range localPosts {
		merged[post.Slug] = post
	}
	for _, post := range remotePosts {
		merged[post.Slug] = post
	}

	posts := make([]*domain.Post, 0, len(merged))
	for _, post := range merged {
		posts = append(posts, post)
	}
	domain.SortPosts(posts)
	return posts
}

func ensureUniqueSlug(slug string, posts []*domain.Post) string {
	if slug == "" {
		slug = fmt.Sprintf("post-%d", time.Now().Unix())
	}

	exists := make(map[string]struct{}, len(posts))
	for _, post := range posts {
		exists[post.Slug] = struct{}{}
	}

	if _, ok := exists[slug]; !ok {
		return slug
	}

	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d", slug, i)
		if _, ok := exists[candidate]; !ok {
			return candidate
		}
	}
}
