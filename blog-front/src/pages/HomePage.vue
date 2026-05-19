<script setup>
import { computed, reactive, watch } from "vue";
import { RouterLink } from "vue-router";

import PostCard from "../components/PostCard.vue";
import { updateProfile } from "../services/blogApi";
import { formatDate, getSourceMeta } from "../services/formatters";
import { loadSite, useSiteState } from "../services/siteStore";

const siteState = useSiteState();

const form = reactive({
  name: "",
  bio: "",
  avatar_url: "",
});

const feedback = reactive({
  type: "",
  message: "",
  saving: false,
});

watch(
  () => siteState.site?.profile,
  (profile) => {
    if (!profile) {
      return;
    }

    form.name = profile.name || "";
    form.bio = profile.bio || "";
    form.avatar_url = profile.avatar_url || "";
  },
  { immediate: true },
);

const profile = computed(() => siteState.site?.profile);
const source = computed(() => siteState.site?.source || {});
const sourceMeta = computed(() => getSourceMeta(source.value));
const latestPosts = computed(() => (siteState.site?.posts || []).slice(0, 3));
const previewName = computed(() => form.name.trim() || "Northwind");
const previewBio = computed(
  () => form.bio.trim() || "欢迎来到我的博客。这里会放文章、笔记和正在成形的想法。",
);
const previewAvatar = computed(
  () => form.avatar_url.trim() || "/static/avatar.svg",
);

async function saveProfile() {
  feedback.saving = true;
  feedback.type = "";
  feedback.message = "";

  try {
    await updateProfile({
      name: form.name.trim(),
      bio: form.bio.trim(),
      avatar_url: form.avatar_url.trim(),
    });
    await loadSite(true);
    feedback.type = "success";
    feedback.message = "个人资料已保存。";
  } catch (error) {
    feedback.type = "error";
    feedback.message = error.message;
  } finally {
    feedback.saving = false;
  }
}

async function refreshSite() {
  await loadSite(true);
}
</script>

<template>
  <div class="page">
    <section class="page-hero">
      <div>
        <p class="eyebrow">Personal Home</p>
        <h1>把个人展示、写作和阅读分成清晰的四个界面。</h1>
        <p class="lead">
          现在主页只负责个人信息和站点状态。文章写作、列表浏览、详情阅读分别单独进入。
        </p>
      </div>

      <div class="hero-actions">
        <RouterLink class="button button--primary" to="/write">开始写博客</RouterLink>
        <RouterLink class="button button--ghost" to="/blog">查看博客列表</RouterLink>
      </div>
    </section>

    <section class="split-layout">
      <article class="hero-card">
        <div class="hero-card__avatar-wrap">
          <img class="hero-card__avatar" :src="previewAvatar" :alt="previewName" />
        </div>

        <div class="hero-card__body">
          <p class="eyebrow">博客主人</p>
          <h2>{{ previewName }}</h2>
          <p class="hero-card__bio">{{ previewBio }}</p>
          <p v-if="profile?.updated_at" class="meta-text">
            最近更新 {{ formatDate(profile.updated_at) }}
          </p>
        </div>
      </article>

      <form class="panel-card form-grid" @submit.prevent="saveProfile">
        <div class="panel-card__head">
          <div>
            <p class="eyebrow">Profile Settings</p>
            <h2>个人主页配置</h2>
          </div>
          <button class="button button--ghost button--small" type="button" @click="refreshSite">
            刷新数据
          </button>
        </div>

        <label class="field">
          <span>姓名</span>
          <input v-model="form.name" type="text" placeholder="你的名字" />
        </label>

        <label class="field">
          <span>头像 URL</span>
          <input
            v-model="form.avatar_url"
            type="url"
            placeholder="https://example.com/avatar.png"
          />
        </label>

        <label class="field field--full">
          <span>自我介绍</span>
          <textarea
            v-model="form.bio"
            rows="6"
            placeholder="写一段欢迎语。"
          ></textarea>
        </label>

        <div class="source-strip field--full">
          <div>
            <strong>{{ sourceMeta.badge }}</strong>
            <p>{{ source.warning || sourceMeta.hint }}</p>
          </div>
          <div class="status-grid">
            <div class="status-item">
              <span>GitHub 源开关</span>
              <strong>{{ source.github_enabled ? "已启用" : "未启用" }}</strong>
            </div>
            <div class="status-item">
              <span>仓库配置</span>
              <strong>{{ source.github_ready ? "已配置" : "未配置" }}</strong>
            </div>
            <div class="status-item">
              <span>拉取联通状态</span>
              <strong>{{ source.github_connected ? "已连接" : "未连接" }}</strong>
            </div>
          </div>
        </div>

        <div class="form-actions field--full">
          <button class="button button--primary" type="submit" :disabled="feedback.saving">
            {{ feedback.saving ? "保存中..." : "保存个人资料" }}
          </button>
          <p v-if="feedback.message" class="message" :data-state="feedback.type">
            {{ feedback.message }}
          </p>
        </div>
      </form>
    </section>

    <section class="panel-card">
      <div class="panel-card__head">
        <div>
          <p class="eyebrow">Latest Posts</p>
          <h2>最近文章</h2>
        </div>
        <RouterLink class="text-link" to="/blog">进入完整博客列表</RouterLink>
      </div>

      <div v-if="latestPosts.length" class="post-grid">
        <PostCard v-for="post in latestPosts" :key="post.slug" :post="post" />
      </div>
      <div v-else class="empty-state">
        <p>还没有博客文章。直接进入写作页发布第一篇。</p>
      </div>
    </section>
  </div>
</template>

