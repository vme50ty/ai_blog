<script setup>
import { computed, onMounted } from "vue";
import { RouterLink } from "vue-router";

import PostCard from "../components/PostCard.vue";
import { getSourceMeta } from "../services/formatters";
import { loadSite, useSiteState } from "../services/siteStore";

const siteState = useSiteState();

const profile = computed(() => siteState.site?.profile);
const posts = computed(() => siteState.site?.posts || []);
const source = computed(() => siteState.site?.source || {});
const sourceMeta = computed(() => getSourceMeta(source.value));

onMounted(() => {
  void loadSite();
});

async function refreshSite() {
  await loadSite(true);
}
</script>

<template>
  <div class="page">
    <section class="page-hero">
      <div>
        <p class="eyebrow">Blog Library</p>
        <h1>博客列表页面</h1>
        <p class="lead">
          统一展示文章摘要、来源、标签和发布时间。详情页单独打开，不再和列表挤在同一块区域里。
        </p>
      </div>

      <div class="hero-actions">
        <RouterLink class="button button--primary" to="/write">写新文章</RouterLink>
        <button class="button button--ghost" type="button" @click="refreshSite">刷新列表</button>
      </div>
    </section>

    <section class="library-layout">
      <aside class="sidebar-card">
        <img
          class="sidebar-card__avatar"
          :src="profile?.avatar_url || '/static/avatar.svg'"
          :alt="profile?.name || 'Northwind'"
        />
        <p class="eyebrow">Profile</p>
        <h2>{{ profile?.name || "Northwind" }}</h2>
        <p class="sidebar-card__bio">
          {{ profile?.bio || "欢迎来到我的博客。我用它整理文章、想法和正在推进的项目。" }}
        </p>

        <div class="source-strip source-strip--stacked">
          <strong>{{ sourceMeta.badge }}</strong>
          <p>{{ source.warning || sourceMeta.hint }}</p>
        </div>
      </aside>

      <div class="content-stack">
        <div v-if="posts.length" class="post-grid">
          <PostCard v-for="post in posts" :key="post.slug" :post="post" />
        </div>
        <div v-else class="panel-card empty-state">
          <p>当前还没有文章。先进入写作页创建第一篇。</p>
        </div>
      </div>
    </section>
  </div>
</template>

