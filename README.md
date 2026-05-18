# Northwind Blog

这是一个可直接运行的个人博客，前端分成四个区域：

1. 个人介绍页面
2. 博客书写界面
3. 博客列表页面
4. 博客具体页面

## 运行

```bash
go run .
```

对外暴露端口时：

```bash
BLOG_ADDR=0.0.0.0:18080 go run .
```

## 内容来源

- 本地文章来自 `docs/*.md`
- 个人资料来自 `data/profile.json`
- GitHub 仓库配置来自后端文件 `config/blog.json`

前端不会暴露 GitHub 仓库地址、分支或 token。

## GitHub 配置

编辑 [blog.json](/home/admin/project/blog/config/blog.json)：

```json
{
  "github": {
    "enabled": true,
    "owner": "your-name",
    "repo": "your-blog-repo",
    "branch": "main",
    "docs_path": "docs",
    "token": "github_pat_xxx"
  }
}
```

含义：

- `enabled`: 是否启用 GitHub 作为内容源
- `owner`: GitHub 用户或组织
- `repo`: 仓库名
- `branch`: 读取/写入的分支
- `docs_path`: 仓库内 Markdown 所在目录
- `token`: 仅后端使用，用于 GitHub API 拉取和推送

## Markdown 文件格式

`docs/` 下每篇文章使用 front matter：

```md
---
title: 标题
slug: article-slug
summary: 摘要
published_at: 2026-05-18T22:00:00+08:00
tags: go, blog, notes
---

# 正文标题

这里开始写 Markdown 内容。
```

## API

- `GET /api/site`
- `GET /api/profile`
- `PUT /api/profile`
- `GET /api/posts`
- `POST /api/posts`
- `GET /api/posts/{slug}`
