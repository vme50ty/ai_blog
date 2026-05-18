const state = {
  site: null,
  posts: [],
  currentPost: null,
};

const refs = {
  tabs: Array.from(document.querySelectorAll(".tab")),
  panels: Array.from(document.querySelectorAll(".panel")),
  profileForm: document.getElementById("profileForm"),
  profileMessage: document.getElementById("profileMessage"),
  profileName: document.getElementById("profileName"),
  profileBio: document.getElementById("profileBio"),
  profileAvatarURL: document.getElementById("profileAvatarURL"),
  githubEnabledStatus: document.getElementById("githubEnabledStatus"),
  githubReadyStatus: document.getElementById("githubReadyStatus"),
  githubConnectedStatus: document.getElementById("githubConnectedStatus"),
  profileNamePreview: document.getElementById("profileNamePreview"),
  profileBioPreview: document.getElementById("profileBioPreview"),
  profileAvatarPreview: document.getElementById("profileAvatarPreview"),
  miniName: document.getElementById("miniName"),
  miniBio: document.getElementById("miniBio"),
  miniAvatar: document.getElementById("miniAvatar"),
  sourceBadge: document.getElementById("sourceBadge"),
  sourceHint: document.getElementById("sourceHint"),
  refreshSite: document.getElementById("refreshSite"),
  postForm: document.getElementById("postForm"),
  postMessage: document.getElementById("postMessage"),
  postTitle: document.getElementById("postTitle"),
  postSummary: document.getElementById("postSummary"),
  postTags: document.getElementById("postTags"),
  postMarkdown: document.getElementById("postMarkdown"),
  pushToGitHub: document.getElementById("pushToGitHub"),
  markdownPreview: document.getElementById("markdownPreview"),
  postList: document.getElementById("postList"),
  postDetail: document.getElementById("postDetail"),
  postCardTemplate: document.getElementById("postCardTemplate"),
};

document.addEventListener("DOMContentLoaded", () => {
  refs.tabs.forEach((tab) => {
    tab.addEventListener("click", () => switchTab(tab.dataset.tab));
  });

  refs.profileForm.addEventListener("submit", handleSaveProfile);
  refs.postForm.addEventListener("submit", handleCreatePost);
  refs.postMarkdown.addEventListener("input", handleMarkdownPreview);
  refs.refreshSite.addEventListener("click", () => {
    void loadSite();
  });

  refs.profileName.addEventListener("input", syncProfilePreview);
  refs.profileBio.addEventListener("input", syncProfilePreview);
  refs.profileAvatarURL.addEventListener("input", syncProfilePreview);

  void loadSite();
  handleMarkdownPreview();
});

async function loadSite() {
  setMessage(refs.profileMessage, "", "");
  setMessage(refs.postMessage, "", "");

  try {
    const response = await fetchJSON("/api/site");
    state.site = response.data;
    state.posts = response.data.posts;
    renderProfile(response.data.profile);
    renderSource(response.data.source);
    renderPostList(response.data.posts);

    if (state.posts.length > 0) {
      await selectPost(state.posts[0].slug, false);
    } else {
      renderEmptyDetail("还没有博客内容。先去“博客书写界面”创建第一篇。");
    }
  } catch (error) {
    renderListError(error.message);
    renderEmptyDetail("站点数据加载失败。");
  }
}

async function handleSaveProfile(event) {
  event.preventDefault();

  const payload = {
    name: refs.profileName.value.trim(),
    bio: refs.profileBio.value.trim(),
    avatar_url: refs.profileAvatarURL.value.trim(),
  };

  try {
    const response = await fetchJSON("/api/profile", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    renderProfile(response.data);
    setMessage(refs.profileMessage, "个人资料已保存。", "success");
    await loadSite();
  } catch (error) {
    setMessage(refs.profileMessage, error.message, "error");
  }
}

async function handleCreatePost(event) {
  event.preventDefault();

  const payload = {
    title: refs.postTitle.value.trim(),
    summary: refs.postSummary.value.trim(),
    markdown: refs.postMarkdown.value.trim(),
    tags: parseTags(refs.postTags.value),
    push_to_github: refs.pushToGitHub.checked,
  };

  try {
    const response = await fetchJSON("/api/posts", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    refs.postForm.reset();
    handleMarkdownPreview();

    if (response.data.warning) {
      setMessage(refs.postMessage, response.data.warning, "warn");
    } else {
      setMessage(refs.postMessage, "博客已保存到 docs。", "success");
    }

    await loadSite();
    await selectPost(response.data.post.slug, true);
    switchTab("detail");
  } catch (error) {
    setMessage(refs.postMessage, error.message, "error");
  }
}

async function selectPost(slug, focusDetail) {
  try {
    const response = await fetchJSON(`/api/posts/${encodeURIComponent(slug)}`);
    state.currentPost = response.data;
    renderPostDetail(response.data);
    if (focusDetail) {
      switchTab("detail");
    }
  } catch (error) {
    renderEmptyDetail(error.message);
  }
}

function renderProfile(profile) {
  refs.profileName.value = profile.name || "";
  refs.profileBio.value = profile.bio || "";
  refs.profileAvatarURL.value = profile.avatar_url || "";
  syncProfilePreview();
}

function syncProfilePreview() {
  const name = refs.profileName.value.trim() || "Northwind";
  const bio = refs.profileBio.value.trim() || "欢迎来到我的博客。这里会放文章、笔记和正在成形的想法。";
  const avatar = refs.profileAvatarURL.value.trim() || "/static/avatar.svg";

  refs.profileNamePreview.textContent = name;
  refs.profileBioPreview.textContent = bio;
  refs.profileAvatarPreview.src = avatar;

  refs.miniName.textContent = name;
  refs.miniBio.textContent = bio;
  refs.miniAvatar.src = avatar;
}

function renderSource(source) {
  const mapping = {
    local: { badge: "本地 docs", hint: "当前主要从项目里的 docs/*.md 读取内容。" },
    github: { badge: "GitHub", hint: "当前内容直接来自 GitHub 仓库中的 Markdown。" },
    hybrid: { badge: "本地 + GitHub", hint: "当前同时合并展示本地 docs 和 GitHub 仓库内容。" },
  };

  const info = mapping[source.active_source] || mapping.local;
  refs.sourceBadge.textContent = info.badge;
  refs.sourceHint.textContent = source.warning || info.hint;
  refs.githubEnabledStatus.textContent = source.github_enabled ? "已启用" : "未启用";
  refs.githubReadyStatus.textContent = source.github_ready ? "已配置" : "未配置";
  refs.githubConnectedStatus.textContent = source.github_connected ? "已连接" : "未连接";
}

function renderPostList(posts) {
  refs.postList.innerHTML = "";

  if (!posts || posts.length === 0) {
    refs.postList.innerHTML = '<div class="card preview-card"><p>还没有博客文章。去“博客书写界面”写第一篇。</p></div>';
    return;
  }

  posts.forEach((post) => {
    const fragment = refs.postCardTemplate.content.cloneNode(true);
    const source = fragment.querySelector(".post-card__source");
    const date = fragment.querySelector(".post-card__date");
    const title = fragment.querySelector(".post-card__title");
    const summary = fragment.querySelector(".post-card__summary");
    const tags = fragment.querySelector(".post-card__tags");
    const button = fragment.querySelector('[data-action="open-detail"]');

    source.textContent = post.source === "github" ? "GitHub" : "Local docs";
    source.dataset.source = post.source;
    date.textContent = formatDate(post.published_at);
    title.textContent = post.title;
    summary.textContent = post.summary;
    tags.innerHTML = (post.tags || []).map((tag) => `<span class="tag">${escapeHTML(tag)}</span>`).join("");
    button.addEventListener("click", () => {
      void selectPost(post.slug, true);
    });

    refs.postList.appendChild(fragment);
  });
}

function renderPostDetail(post) {
  refs.postDetail.className = "card article-view";
  refs.postDetail.innerHTML = `
    <div class="article-meta">
      <span class="article-source" data-source="${escapeHTML(post.source)}">${post.source === "github" ? "GitHub" : "Local docs"}</span>
      <span>${escapeHTML(formatDate(post.published_at))}</span>
      <span>${escapeHTML(post.slug)}</span>
    </div>
    <h3 class="article-title">${escapeHTML(post.title)}</h3>
    <p class="panel__lead">${escapeHTML(post.summary)}</p>
    <div class="post-card__tags">${(post.tags || []).map((tag) => `<span class="tag">${escapeHTML(tag)}</span>`).join("")}</div>
    <div class="markdown-body">${post.html || ""}</div>
  `;
}

function renderEmptyDetail(message) {
  refs.postDetail.className = "card article-view article-view--empty";
  refs.postDetail.innerHTML = `<p>${escapeHTML(message)}</p>`;
}

function renderListError(message) {
  refs.postList.innerHTML = `<div class="card preview-card"><p>${escapeHTML(message)}</p></div>`;
}

function handleMarkdownPreview() {
  const markdown = refs.postMarkdown.value.trim();
  if (!markdown) {
    refs.markdownPreview.innerHTML = "<p>在左侧输入 Markdown，这里会显示预览。</p>";
    return;
  }
  refs.markdownPreview.innerHTML = renderMarkdown(markdown);
}

function switchTab(tabName) {
  refs.tabs.forEach((tab) => {
    tab.classList.toggle("is-active", tab.dataset.tab === tabName);
  });
  refs.panels.forEach((panel) => {
    panel.classList.toggle("is-active", panel.dataset.panel === tabName);
  });
}

async function fetchJSON(url, init) {
  const response = await fetch(url, init);
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(payload.error || "请求失败");
  }
  return payload;
}

function parseTags(raw) {
  return raw
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

function formatDate(value) {
  return new Intl.DateTimeFormat("zh-CN", {
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

function setMessage(node, message, stateName) {
  node.textContent = message;
  if (stateName) {
    node.dataset.state = stateName;
  } else {
    delete node.dataset.state;
  }
}

function escapeHTML(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function renderMarkdown(markdown) {
  const lines = markdown.replaceAll("\r\n", "\n").split("\n");
  let html = "";
  let paragraph = [];
  let listItems = [];
  let inCode = false;
  let codeLines = [];

  const flushParagraph = () => {
    if (!paragraph.length) return;
    html += `<p>${renderInline(paragraph.join(" "))}</p>`;
    paragraph = [];
  };

  const flushList = () => {
    if (!listItems.length) return;
    html += `<ul>${listItems.map((item) => `<li>${renderInline(item)}</li>`).join("")}</ul>`;
    listItems = [];
  };

  const flushCode = () => {
    if (!inCode) return;
    html += `<pre><code>${escapeHTML(codeLines.join("\n"))}</code></pre>`;
    inCode = false;
    codeLines = [];
  };

  for (const line of lines) {
    const trimmed = line.trim();
    if (trimmed.startsWith("```")) {
      flushParagraph();
      flushList();
      if (inCode) {
        flushCode();
      } else {
        inCode = true;
      }
      continue;
    }

    if (inCode) {
      codeLines.push(line);
      continue;
    }

    if (!trimmed) {
      flushParagraph();
      flushList();
      continue;
    }

    const heading = parseHeading(trimmed);
    if (heading) {
      flushParagraph();
      flushList();
      html += `<h${heading.level}>${renderInline(heading.text)}</h${heading.level}>`;
      continue;
    }

    if (trimmed.startsWith("- ") || trimmed.startsWith("* ")) {
      flushParagraph();
      listItems.push(trimmed.slice(2).trim());
      continue;
    }

    if (trimmed.startsWith("> ")) {
      flushParagraph();
      flushList();
      html += `<blockquote><p>${renderInline(trimmed.slice(2).trim())}</p></blockquote>`;
      continue;
    }

    paragraph.push(trimmed);
  }

  flushParagraph();
  flushList();
  flushCode();
  return html;
}

function parseHeading(line) {
  for (let level = 6; level >= 1; level -= 1) {
    const prefix = `${"#".repeat(level)} `;
    if (line.startsWith(prefix)) {
      return { level, text: line.slice(prefix.length).trim() };
    }
  }
  return null;
}

function renderInline(text) {
  let html = escapeHTML(text);
  html = html.replace(/\[(.+?)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noreferrer">$1</a>');
  html = html.replace(/`([^`]+)`/g, "<code>$1</code>");
  html = html.replace(/\*\*(.+?)\*\*/g, "<strong>$1</strong>");
  html = html.replace(/\*(.+?)\*/g, "<em>$1</em>");
  return html;
}
