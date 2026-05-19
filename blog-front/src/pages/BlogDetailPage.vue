<script setup>
import { computed, onMounted, reactive, watch } from "vue";
import { RouterLink, useRoute } from "vue-router";

import { fetchPost } from "../services/blogApi";
import { formatDate, sourceLabel } from "../services/formatters";
import { loadSite, useSiteState } from "../services/siteStore";

const route = useRoute();
const siteState = useSiteState();

const state = reactive({
  loading: true,
  error: "",
  post: null,
});

const relatedPosts = computed(() =>
  (siteState.site?.posts || [])
    .filter((post) => post.slug !== route.params.slug)
    .slice(0, 3),
);

async function loadPost() {
  state.loading = true;
  state.error = "";

  try {
    state.post = await fetchPost(route.params.slug);
  } catch (error) {
    state.post = null;
    state.error = error.message;
  } finally {
    state.loading = false;
  }
}

onMounted(() => {
  void loadSite();
  void loadPost();
});

watch(
  () => route.params.slug,
  () => {
    void loadPost();
  },
);
</script>

<template>
  <div class="page">
    <section class="page-hero">
      <div>
        <p class="eyebrow">Reader</p>
        <h1>博客具体页面</h1>
        <p class="lead">全文阅读、标签展示和来源信息都单独放到详情页。</p>
      </div>

      <div class="hero-actions">
        <RouterLink class="button button--ghost" to="/blog">返回博客列表</RouterLink>
        <RouterLink class="button button--primary" to="/write">继续写作</RouterLink>
      </div>
    </section>

    <section v-if="state.loading" class="panel-card empty-state">
      <p>文章加载中...</p>
    </section>

    <section v-else-if="state.error" class="panel-card empty-state">
      <p>{{ state.error }}</p>
    </section>

    <section v-else-if="state.post" class="detail-layout">
      <article class="article-card">
        <div class="article-card__meta">
          <span class="post-card__source" :data-source="state.post.source">
            {{ sourceLabel(state.post.source) }}
          </span>
          <span>{{ formatDate(state.post.published_at) }}</span>
          <span>/{{ state.post.slug }}</span>
        </div>

        <h1>{{ state.post.title }}</h1>
        <p class="lead lead--compact">{{ state.post.summary }}</p>

        <div v-if="state.post.tags?.length" class="tag-row">
          <span v-for="tag in state.post.tags" :key="tag" class="tag">{{ tag }}</span>
        </div>

        <div class="markdown-body" v-html="state.post.html"></div>
      </article>

      <aside class="sidebar-card">
        <p class="eyebrow">More Reading</p>
        <h2>继续浏览</h2>
        <p class="sidebar-card__bio">还可以返回列表，或者直接进入写作页继续发布内容。</p>

        <div class="aside-actions">
          <RouterLink class="button button--ghost button--small" to="/blog">查看列表</RouterLink>
          <RouterLink class="button button--ghost button--small" to="/write">写新文章</RouterLink>
        </div>

        <div v-if="relatedPosts.length" class="related-list">
          <RouterLink
            v-for="post in relatedPosts"
            :key="post.slug"
            class="related-link"
            :to="`/blog/${post.slug}`"
          >
            <strong>{{ post.title }}</strong>
            <span>{{ formatDate(post.published_at) }}</span>
          </RouterLink>
        </div>
      </aside>
    </section>
  </div>
</template>

