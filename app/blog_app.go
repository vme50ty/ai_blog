package app

import (
	"context"
	"time"

	"blog/domain"
	"blog/service"
)

type BlogApp struct {
	blog *service.BlogService
}

type SiteView struct {
	Profile ProfileView `json:"profile"`
	Posts   []PostView  `json:"posts"`
	Source  SourceView  `json:"source"`
}

type ProfileView struct {
	Name      string    `json:"name"`
	Bio       string    `json:"bio"`
	AvatarURL string    `json:"avatar_url"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SourceView struct {
	ActiveSource    string `json:"active_source"`
	GitHubEnabled   bool   `json:"github_enabled"`
	GitHubConnected bool   `json:"github_connected"`
	GitHubReady     bool   `json:"github_ready"`
	Warning         string `json:"warning,omitempty"`
}

type PostView struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	Markdown    string    `json:"markdown,omitempty"`
	HTML        string    `json:"html,omitempty"`
	Tags        []string  `json:"tags"`
	PublishedAt time.Time `json:"published_at"`
	Source      string    `json:"source"`
}

type CreatePostCommand struct {
	Title        string
	Summary      string
	Markdown     string
	Tags         []string
	PushToGitHub bool
}

type CreatePostResult struct {
	Post    PostView `json:"post"`
	Warning string   `json:"warning,omitempty"`
}

type UpdateProfileCommand struct {
	Name      string
	Bio       string
	AvatarURL string
}

func NewBlogApp(blog *service.BlogService) *BlogApp {
	return &BlogApp{blog: blog}
}

func (a *BlogApp) GetSite(ctx context.Context) (SiteView, error) {
	profile, posts, source, err := a.blog.GetSite(ctx)
	if err != nil {
		return SiteView{}, err
	}

	views := make([]PostView, 0, len(posts))
	for _, post := range posts {
		views = append(views, toPostView(post, false))
	}

	return SiteView{
		Profile: toProfileView(profile),
		Posts:   views,
		Source: SourceView{
			ActiveSource:    source.ActiveSource,
			GitHubEnabled:   source.GitHubEnabled,
			GitHubConnected: source.GitHubConnected,
			GitHubReady:     source.GitHubReady,
			Warning:         source.Warning,
		},
	}, nil
}

func (a *BlogApp) GetProfile(ctx context.Context) (ProfileView, error) {
	profile, err := a.blog.GetProfile(ctx)
	if err != nil {
		return ProfileView{}, err
	}
	return toProfileView(profile), nil
}

func (a *BlogApp) UpdateProfile(ctx context.Context, cmd UpdateProfileCommand) (ProfileView, error) {
	profile, err := a.blog.UpdateProfile(ctx, service.UpdateProfileCommand{
		Name:      cmd.Name,
		Bio:       cmd.Bio,
		AvatarURL: cmd.AvatarURL,
	})
	if err != nil {
		return ProfileView{}, err
	}
	return toProfileView(profile), nil
}

func (a *BlogApp) ListPosts(ctx context.Context) ([]PostView, SourceView, error) {
	posts, source, err := a.blog.ListPosts(ctx)
	if err != nil {
		return nil, SourceView{}, err
	}

	views := make([]PostView, 0, len(posts))
	for _, post := range posts {
		views = append(views, toPostView(post, false))
	}

	return views, SourceView{
		ActiveSource:    source.ActiveSource,
		GitHubEnabled:   source.GitHubEnabled,
		GitHubConnected: source.GitHubConnected,
		GitHubReady:     source.GitHubReady,
		Warning:         source.Warning,
	}, nil
}

func (a *BlogApp) GetPost(ctx context.Context, slug string) (PostView, error) {
	post, err := a.blog.GetPost(ctx, slug)
	if err != nil {
		return PostView{}, err
	}
	return toPostView(post, true), nil
}

func (a *BlogApp) CreatePost(ctx context.Context, cmd CreatePostCommand) (CreatePostResult, error) {
	post, warning, err := a.blog.CreatePost(ctx, service.CreatePostCommand{
		Title:        cmd.Title,
		Summary:      cmd.Summary,
		Markdown:     cmd.Markdown,
		Tags:         cmd.Tags,
		PushToGitHub: cmd.PushToGitHub,
	})
	if err != nil {
		return CreatePostResult{}, err
	}

	return CreatePostResult{
		Post:    toPostView(post, true),
		Warning: warning,
	}, nil
}

func toProfileView(profile domain.Profile) ProfileView {
	return ProfileView{
		Name:      profile.Name,
		Bio:       profile.Bio,
		AvatarURL: profile.AvatarURL,
		UpdatedAt: profile.UpdatedAt,
	}
}

func toPostView(post *domain.Post, includeBody bool) PostView {
	view := PostView{
		Slug:        post.Slug,
		Title:       post.Title,
		Summary:     post.Summary,
		Tags:        append([]string(nil), post.Tags...),
		PublishedAt: post.PublishedAt,
		Source:      string(post.Source),
	}
	if includeBody {
		view.Markdown = post.Markdown
		view.HTML = post.HTML
	}
	return view
}
