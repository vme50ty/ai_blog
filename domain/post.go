package domain

import (
	"context"
	"errors"
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type PostSource string

const (
	SourceLocal  PostSource = "local"
	SourceGitHub PostSource = "github"
)

var (
	ErrInvalidTitle    = errors.New("title is required")
	ErrInvalidMarkdown = errors.New("markdown content is required")
	ErrPostNotFound    = errors.New("post not found")
)

var (
	slugPattern      = regexp.MustCompile(`[^a-z0-9]+`)
	inlineCodeRegexp = regexp.MustCompile("`([^`]+)`")
	linkRegexp       = regexp.MustCompile(`\[(.+?)\]\((https?://[^\s)]+)\)`)
	boldRegexp       = regexp.MustCompile(`\*\*(.+?)\*\*`)
	italicRegexp     = regexp.MustCompile(`\*(.+?)\*`)
)

type Post struct {
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Markdown    string     `json:"markdown"`
	HTML        string     `json:"html"`
	Tags        []string   `json:"tags"`
	PublishedAt time.Time  `json:"published_at"`
	Source      PostSource `json:"source"`
	FileName    string     `json:"file_name"`
}

type PostRepository interface {
	List(ctx context.Context) ([]*Post, error)
	FindBySlug(ctx context.Context, slug string) (*Post, error)
	Save(ctx context.Context, post *Post) error
}

type RemotePostRepository interface {
	List(ctx context.Context, cfg GitHubConfig) ([]*Post, error)
	FindBySlug(ctx context.Context, cfg GitHubConfig, slug string) (*Post, error)
	Save(ctx context.Context, cfg GitHubConfig, post *Post) error
}

func NewPost(now time.Time, title, summary, markdown string, tags []string, source PostSource) (*Post, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, ErrInvalidTitle
	}

	markdown = normalizeMarkdown(markdown)
	if markdown == "" {
		return nil, ErrInvalidMarkdown
	}

	slug := BuildSlug(title)
	if slug == "" {
		slug = fmt.Sprintf("post-%d", now.Unix())
	}

	summary = strings.TrimSpace(summary)
	if summary == "" {
		summary = BuildSummary(markdown)
	}

	post := &Post{
		Slug:        slug,
		Title:       title,
		Summary:     summary,
		Markdown:    markdown,
		HTML:        RenderMarkdownToHTML(markdown),
		Tags:        normalizeTags(tags),
		PublishedAt: now,
		Source:      source,
	}
	return post, nil
}

func ParsePostFile(fileName string, content []byte, source PostSource, fallbackTime time.Time) (*Post, error) {
	raw := strings.ReplaceAll(string(content), "\r\n", "\n")
	meta, markdown := parseFrontMatter(raw)
	markdown = normalizeMarkdown(markdown)
	if markdown == "" {
		return nil, ErrInvalidMarkdown
	}

	title := strings.TrimSpace(meta["title"])
	if title == "" {
		title = extractTitleFromMarkdown(markdown)
	}
	if title == "" {
		base := strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
		title = strings.ReplaceAll(base, "-", " ")
	}
	if title == "" {
		return nil, ErrInvalidTitle
	}

	slug := strings.TrimSpace(meta["slug"])
	if slug == "" {
		slug = BuildSlug(title)
	}
	if slug == "" {
		slug = BuildSlug(strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName)))
	}
	if slug == "" {
		slug = fmt.Sprintf("post-%d", fallbackTime.Unix())
	}

	summary := strings.TrimSpace(meta["summary"])
	if summary == "" {
		summary = BuildSummary(markdown)
	}

	publishedAt := parsePublishedAt(meta["published_at"], fallbackTime)
	post := &Post{
		Slug:        slug,
		Title:       title,
		Summary:     summary,
		Markdown:    markdown,
		HTML:        RenderMarkdownToHTML(markdown),
		Tags:        parseTags(meta["tags"]),
		PublishedAt: publishedAt,
		Source:      source,
		FileName:    filepath.Base(fileName),
	}
	return post, nil
}

func EncodePostFile(post *Post) []byte {
	var builder strings.Builder
	builder.WriteString("---\n")
	builder.WriteString(fmt.Sprintf("title: %s\n", post.Title))
	builder.WriteString(fmt.Sprintf("slug: %s\n", post.Slug))
	builder.WriteString(fmt.Sprintf("summary: %s\n", strings.TrimSpace(post.Summary)))
	builder.WriteString(fmt.Sprintf("published_at: %s\n", post.PublishedAt.Format(time.RFC3339)))
	if len(post.Tags) > 0 {
		builder.WriteString(fmt.Sprintf("tags: %s\n", strings.Join(post.Tags, ", ")))
	} else {
		builder.WriteString("tags: \n")
	}
	builder.WriteString("---\n\n")
	builder.WriteString(strings.TrimSpace(post.Markdown))
	builder.WriteString("\n")
	return []byte(builder.String())
}

func SortPosts(posts []*Post) {
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].PublishedAt.After(posts[j].PublishedAt)
	})
}

func BuildSlug(raw string) string {
	slug := strings.ToLower(strings.TrimSpace(raw))
	slug = slugPattern.ReplaceAllString(slug, "-")
	return strings.Trim(slug, "-")
}

func BuildSummary(markdown string) string {
	text := markdownToPlainText(markdown)
	if len([]rune(text)) <= 120 {
		return text
	}
	runes := []rune(text)
	return strings.TrimSpace(string(runes[:120])) + "..."
}

func RenderMarkdownToHTML(markdown string) string {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	var builder strings.Builder

	var paragraph []string
	var listItems []string
	inCodeBlock := false
	codeFenceLanguage := ""
	var codeLines []string

	flushParagraph := func() {
		if len(paragraph) == 0 {
			return
		}
		builder.WriteString("<p>")
		builder.WriteString(renderInline(strings.Join(paragraph, " ")))
		builder.WriteString("</p>")
		paragraph = nil
	}

	flushList := func() {
		if len(listItems) == 0 {
			return
		}
		builder.WriteString("<ul>")
		for _, item := range listItems {
			builder.WriteString("<li>")
			builder.WriteString(renderInline(item))
			builder.WriteString("</li>")
		}
		builder.WriteString("</ul>")
		listItems = nil
	}

	flushCode := func() {
		if !inCodeBlock {
			return
		}
		builder.WriteString("<pre><code")
		if codeFenceLanguage != "" {
			builder.WriteString(` class="language-`)
			builder.WriteString(html.EscapeString(codeFenceLanguage))
			builder.WriteString(`"`)
		}
		builder.WriteString(">")
		builder.WriteString(html.EscapeString(strings.Join(codeLines, "\n")))
		builder.WriteString("</code></pre>")
		inCodeBlock = false
		codeFenceLanguage = ""
		codeLines = nil
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			flushParagraph()
			flushList()
			if inCodeBlock {
				flushCode()
				continue
			}

			inCodeBlock = true
			codeFenceLanguage = strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			codeLines = nil
			continue
		}

		if inCodeBlock {
			codeLines = append(codeLines, line)
			continue
		}

		if trimmed == "" {
			flushParagraph()
			flushList()
			continue
		}

		if level, text, ok := markdownHeading(trimmed); ok {
			flushParagraph()
			flushList()
			builder.WriteString(fmt.Sprintf("<h%d>%s</h%d>", level, renderInline(text), level))
			continue
		}

		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			flushParagraph()
			listItems = append(listItems, strings.TrimSpace(trimmed[2:]))
			continue
		}

		if strings.HasPrefix(trimmed, "> ") {
			flushParagraph()
			flushList()
			builder.WriteString("<blockquote><p>")
			builder.WriteString(renderInline(strings.TrimSpace(trimmed[2:])))
			builder.WriteString("</p></blockquote>")
			continue
		}

		paragraph = append(paragraph, trimmed)
	}

	flushParagraph()
	flushList()
	flushCode()
	return builder.String()
}

func markdownToPlainText(markdown string) string {
	text := strings.ReplaceAll(markdown, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	parts := make([]string, 0, len(lines))
	inCodeBlock := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock || trimmed == "" {
			continue
		}

		trimmed = strings.TrimLeft(trimmed, "#-*>\t ")
		parts = append(parts, trimmed)
	}

	plain := strings.Join(parts, " ")
	plain = linkRegexp.ReplaceAllString(plain, "$1")
	plain = strings.NewReplacer("**", "", "*", "", "`", "", "_", "").Replace(plain)
	return strings.Join(strings.Fields(plain), " ")
}

func parseFrontMatter(raw string) (map[string]string, string) {
	meta := make(map[string]string)
	if !strings.HasPrefix(raw, "---\n") {
		return meta, raw
	}

	parts := strings.SplitN(raw, "\n---\n", 2)
	if len(parts) != 2 {
		return meta, raw
	}

	for _, line := range strings.Split(strings.TrimPrefix(parts[0], "---\n"), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		meta[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
	}
	return meta, parts[1]
}

func parsePublishedAt(raw string, fallback time.Time) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}

	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04", "2006-01-02"} {
		parsed, err := time.Parse(layout, raw)
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func parseTags(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return normalizeTags(strings.Split(raw, ","))
}

func normalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(tags))
	normalized := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		normalized = append(normalized, tag)
	}
	return normalized
}

func normalizeMarkdown(markdown string) string {
	return strings.TrimSpace(strings.ReplaceAll(markdown, "\r\n", "\n"))
}

func extractTitleFromMarkdown(markdown string) string {
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}

func markdownHeading(line string) (int, string, bool) {
	for level := 6; level >= 1; level-- {
		prefix := strings.Repeat("#", level) + " "
		if strings.HasPrefix(line, prefix) {
			return level, strings.TrimSpace(strings.TrimPrefix(line, prefix)), true
		}
	}
	return 0, "", false
}

func renderInline(text string) string {
	rendered := html.EscapeString(text)
	rendered = linkRegexp.ReplaceAllString(rendered, `<a href="$2" target="_blank" rel="noreferrer">$1</a>`)
	rendered = inlineCodeRegexp.ReplaceAllString(rendered, `<code>$1</code>`)
	rendered = boldRegexp.ReplaceAllString(rendered, `<strong>$1</strong>`)
	rendered = italicRegexp.ReplaceAllString(rendered, `<em>$1</em>`)
	return rendered
}
