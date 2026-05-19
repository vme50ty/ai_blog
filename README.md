# Northwind Blog

这是一个单仓库管理的个人博客项目：

1. 个人介绍页面
2. 博客书写界面
3. 博客列表页面
4. 博客具体页面

`blog-back` 是 Go 后端，负责 API 和 Markdown / GitHub 数据源。

`blog-front` 是 Vue 3 前端，负责四个页面和前端路由。

## 目录结构

- `/home/admin/project/blog`: 仓库根目录
- `/home/admin/project/blog/blog-back`: Go 后端
- `/home/admin/project/blog/blog-front`: Vue 前端
- `/home/admin/project/blog/blog-back/docs`: 本地 Markdown 文章
- `/home/admin/project/blog/blog-back/data/profile.json`: 个人资料
- `/home/admin/project/blog/blog-back/config/blog.json`: GitHub 内容源配置

## 本地开发

先启动 Go 后端：

```bash
cd blog-back
go run .
```

前端单独开发时，在另一个终端启动 Vue：

```bash
cd blog-front
npm install
npm run dev
```

`vite` 默认跑在 `http://127.0.0.1:5173`，并会把 `/api` 和 `/health` 代理到 `http://127.0.0.1:8080`。

## 生产运行

先构建前端：

```bash
cd blog-front
npm install
npm run build
```

然后启动 Go 服务：

```bash
cd ../blog-back
BLOG_ADDR=0.0.0.0:18080 go run .
```

Go 服务会默认托管 `../blog-front/dist`，因此这些地址会直接可用：

- `http://182.92.8.230:18080/`: 个人主页
- `http://182.92.8.230:18080/write`: 博客书写界面
- `http://182.92.8.230:18080/blog`: 博客列表页面
- `http://182.92.8.230:18080/blog/{slug}`: 博客具体页面

如果前端构建目录不在默认位置，可以通过环境变量覆盖：

```bash
BLOG_FRONTEND_DIR=/absolute/path/to/blog-front/dist BLOG_ADDR=0.0.0.0:18080 go run .
```

## 内容来源

- 本地文章来自 `blog-back/docs/*.md`
- 个人资料来自 `blog-back/data/profile.json`
- GitHub 仓库配置来自后端文件 `blog-back/config/blog.json`

前端不会暴露 GitHub 仓库地址、分支或 token。

## GitHub 配置

编辑 [blog.json](/home/admin/project/blog/blog-back/config/blog.json)：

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

`blog-back/docs/` 下每篇文章使用 front matter：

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
