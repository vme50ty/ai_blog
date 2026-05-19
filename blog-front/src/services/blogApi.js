async function request(path, options = {}) {
  const headers = new Headers(options.headers || {});
  if (options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const response = await fetch(path, {
    ...options,
    headers,
  });
  const payload = await response.json().catch(() => ({}));

  if (!response.ok) {
    throw new Error(payload.error || "请求失败");
  }

  return payload.data;
}

export function fetchSite() {
  return request("/api/site");
}

export function updateProfile(payload) {
  return request("/api/profile", {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export function createPost(payload) {
  return request("/api/posts", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export function fetchPost(slug) {
  return request(`/api/posts/${encodeURIComponent(slug)}`);
}

