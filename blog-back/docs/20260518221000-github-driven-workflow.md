---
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
