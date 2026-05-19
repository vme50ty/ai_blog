const dateFormatter = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "short",
  day: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

const sourceMap = {
  local: {
    badge: "本地 docs",
    hint: "当前主要从项目里的 docs/*.md 读取内容。",
  },
  github: {
    badge: "GitHub",
    hint: "当前内容直接来自 GitHub 仓库中的 Markdown。",
  },
  hybrid: {
    badge: "本地 + GitHub",
    hint: "当前同时合并展示本地 docs 和 GitHub 仓库内容。",
  },
};

export function formatDate(value) {
  if (!value) {
    return "";
  }
  return dateFormatter.format(new Date(value));
}

export function getSourceMeta(source) {
  return sourceMap[source?.active_source] || sourceMap.local;
}

export function sourceLabel(source) {
  return source === "github" ? "GitHub" : "Local docs";
}

export function parseTags(raw) {
  return raw
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

