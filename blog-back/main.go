package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"blog/app"
	"blog/dao"
	"blog/domain"
	"blog/handler"
	"blog/service"
)

func main() {
	baseDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	profileRepo := dao.NewFileProfileRepository(filepath.Join(baseDir, "data", "profile.json"))
	configRepo := dao.NewFileBlogConfigRepository(filepath.Join(baseDir, "config", "blog.json"))
	postRepo := dao.NewFilePostRepository(filepath.Join(baseDir, "docs"))
	githubRepo := dao.NewGitHubPostRepository(nil)
	blogService := service.NewBlogService(profileRepo, configRepo, postRepo, githubRepo)
	blogApp := app.NewBlogApp(blogService)

	if err := seedContent(baseDir, profileRepo, configRepo, postRepo); err != nil {
		log.Printf("seed content warning: %v", err)
	}

	server := &http.Server{
		Addr:              serverAddress(),
		Handler:           handler.NewRouter(blogApp, frontendBuildDir(baseDir)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("blog server listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func serverAddress() string {
	if addr := os.Getenv("BLOG_ADDR"); addr != "" {
		return addr
	}
	return ":8080"
}

func frontendBuildDir(baseDir string) string {
	if dir := os.Getenv("BLOG_FRONTEND_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(baseDir, "..", "blog-front", "dist")
}

func seedContent(baseDir string, profiles *dao.FileProfileRepository, configs *dao.FileBlogConfigRepository, posts *dao.FilePostRepository) error {
	if err := os.MkdirAll(filepath.Join(baseDir, "docs"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(baseDir, "data"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(baseDir, "config"), 0o755); err != nil {
		return err
	}

	if _, err := os.Stat(filepath.Join(baseDir, "data", "profile.json")); errors.Is(err, os.ErrNotExist) {
		profile := profileSeedContent()
		if err := profiles.Save(nil, profile); err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(baseDir, "config", "blog.json")); errors.Is(err, os.ErrNotExist) {
		if err := configs.Save(nil, domain.DefaultBlogConfig()); err != nil {
			return err
		}
	}

	firstPath := filepath.Join(baseDir, "docs", "20260518220000-welcome-to-my-blog.md")
	if _, err := os.Stat(firstPath); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(firstPath, []byte(welcomeDoc), 0o644); err != nil {
			return err
		}
	}

	secondPath := filepath.Join(baseDir, "docs", "20260518221000-github-driven-workflow.md")
	if _, err := os.Stat(secondPath); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(secondPath, []byte(githubWorkflowDoc), 0o644); err != nil {
			return err
		}
	}

	if _, err := posts.List(nil); err != nil {
		return err
	}
	return nil
}

func profileSeedContent() domain.Profile {
	return domain.Profile{
		Name:      "Northwind",
		Bio:       "欢迎来到我的博客。我用它整理文章、想法和正在推进的项目。",
		AvatarURL: "/static/avatar.svg",
		UpdatedAt: time.Date(2026, 5, 18, 22, 0, 0, 0, time.Local),
	}
}

const welcomeDoc = `---
title: 欢迎来到我的博客
slug: welcome-to-my-blog
summary: 这是博客首页的第一篇文章，用来说明这个站点如何组织内容。
published_at: 2026-05-18T22:00:00+08:00
tags: welcome, personal, blog
---

# 欢迎来到我的博客

这个博客现在被拆成了四个清晰的区域：

- 个人介绍页：展示名字、头像和简介
- 写作页：直接写 Markdown，提交后保存到 docs/
- 博客列表页：统一展示题目、简介和来源
- 博客详情页：展示全文、发布时间和标签

后续你只要继续往 docs/ 目录里提交 Markdown 文件，前台就会把它们渲染出来。
`

const githubWorkflowDoc = `---
title: GitHub 驱动的写作流程
slug: github-driven-workflow
summary: 博客可以从本地 docs 读取，也可以从 GitHub 仓库里的 Markdown 内容同步。
published_at: 2026-05-18T22:10:00+08:00
tags: github, markdown, workflow
---

# GitHub 驱动的写作流程

当你在个人介绍区配置好 GitHub 的仓库信息后，这个博客会优先尝试从对应仓库的 docs/ 目录读取 Markdown 内容。

## 推荐流程

- 在本地写文章并保存到 docs/
- 把这些 Markdown 文件推送到 GitHub
- 前台刷新后，博客列表自动展示最新文章

如果你在写作页勾选“同步推送到 GitHub”，后端也会尝试直接调用 GitHub API 写入仓库。
`
