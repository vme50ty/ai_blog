package domain

import (
	"strings"
	"testing"
	"time"
)

func TestParsePostFile(t *testing.T) {
	raw := []byte(`---
title: 我的第一篇文章
slug: my-first-post
summary: 一个关于博客重构的说明
published_at: 2026-05-18T22:00:00+08:00
tags: Go, Blog, Go
---

# 我的第一篇文章

欢迎来到新的博客。`)

	post, err := ParsePostFile("docs/my-first-post.md", raw, SourceLocal, time.Now())
	if err != nil {
		t.Fatalf("ParsePostFile() error = %v", err)
	}

	if post.Title != "我的第一篇文章" {
		t.Fatalf("unexpected title: %q", post.Title)
	}
	if post.Slug != "my-first-post" {
		t.Fatalf("unexpected slug: %q", post.Slug)
	}
	if post.Summary != "一个关于博客重构的说明" {
		t.Fatalf("unexpected summary: %q", post.Summary)
	}
	if len(post.Tags) != 2 || post.Tags[0] != "go" || post.Tags[1] != "blog" {
		t.Fatalf("unexpected tags: %#v", post.Tags)
	}
	if !strings.Contains(post.HTML, "<h1>我的第一篇文章</h1>") {
		t.Fatalf("unexpected html: %q", post.HTML)
	}
}

func TestRenderMarkdownToHTML(t *testing.T) {
	html := RenderMarkdownToHTML("# 标题\n\n- one\n- two\n\n`code`")

	expectations := []string{
		"<h1>标题</h1>",
		"<ul><li>one</li><li>two</li></ul>",
		"<p><code>code</code></p>",
	}
	for _, expected := range expectations {
		if !strings.Contains(html, expected) {
			t.Fatalf("expected HTML to contain %q, got %q", expected, html)
		}
	}
}
