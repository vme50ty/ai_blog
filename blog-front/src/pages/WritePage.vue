<script setup>
import { computed, reactive } from "vue";
import { useRouter } from "vue-router";

import { createPost } from "../services/blogApi";
import { parseTags, sourceLabel } from "../services/formatters";
import { renderMarkdown } from "../services/markdown";
import { loadSite, useSiteState } from "../services/siteStore";

const router = useRouter();
const siteState = useSiteState();

const form = reactive({
  title: "",
  summary: "",
  tags: "",
  markdown: "",
  pushToGitHub: false,
});

const feedback = reactive({
  saving: false,
  type: "",
  message: "",
});

const previewHtml = computed(() => {
  const markdown = form.markdown.trim();
  if (!markdown) {
    return "<p>在左侧输入 Markdown，这里会显示预览。</p>";
  }
  return renderMarkdown(markdown);
});

const recentPosts = computed(() => (siteState.site?.posts || []).slice(0, 4));

async function submitPost() {
  feedback.saving = true;
  feedback.type = "";
  feedback.message = "";

  try {
    const result = await createPost({
      title: form.title.trim(),
      summary: form.summary.trim(),
      markdown: form.markdown.trim(),
      tags: parseTags(form.tags),
      push_to_github: form.pushToGitHub,
    });

    await loadSite(true);

    if (result.warning) {
      feedback.type = "warn";
      feedback.message = result.warning;
    }

    await router.push(`/blog/${result.post.slug}`);
  } catch (error) {
    feedback.type = "error";
    feedback.message = error.message;
  } finally {
    feedback.saving = false;
  }
}
</script>

<template>
  <div class="page">
    <section class="page-hero">
      <div>
        <p class="eyebrow">Writer Studio</p>
        <h1>博客书写界面</h1>
        <p class="lead">
          Markdown 编辑和预览并排展示。保存成功后直接跳转到对应详情页。
        </p>
      </div>

      <div class="hero-actions">
        <RouterLink class="button button--ghost" to="/blog">先看列表</RouterLink>
      </div>
    </section>

    <section class="editor-layout">
      <form class="panel-card form-grid" @submit.prevent="submitPost">
        <div class="panel-card__head">
          <div>
            <p class="eyebrow">Editor</p>
            <h2>新建文章</h2>
          </div>
        </div>

        <label class="field">
          <span>标题</span>
          <input
            v-model="form.title"
            type="text"
            placeholder="例如：我为什么重做这个博客"
          />
        </label>

        <label class="field">
          <span>摘要</span>
          <input
            v-model="form.summary"
            type="text"
            placeholder="不填则自动截取正文前 120 个字符"
          />
        </label>

        <label class="field">
          <span>标签</span>
          <input v-model="form.tags" type="text" placeholder="Go, Blog, Notes" />
        </label>

        <label class="field">
          <span>同步策略</span>
          <label class="checkbox-row">
            <input v-model="form.pushToGitHub" type="checkbox" />
            <span>同时尝试推送到 GitHub</span>
          </label>
        </label>

        <label class="field field--full">
          <span>Markdown 正文</span>
          <textarea
            v-model="form.markdown"
            rows="18"
            placeholder="# 标题&#10;&#10;这里开始写你的文章。"
          ></textarea>
        </label>

        <div class="form-actions field--full">
          <button class="button button--primary" type="submit" :disabled="feedback.saving">
            {{ feedback.saving ? "保存中..." : "保存博客" }}
          </button>
          <p v-if="feedback.message" class="message" :data-state="feedback.type">
            {{ feedback.message }}
          </p>
        </div>
      </form>

      <div class="content-stack">
        <article class="panel-card preview-card">
          <div class="panel-card__head">
            <div>
              <p class="eyebrow">Preview</p>
              <h2>Markdown 预览</h2>
            </div>
          </div>

          <div class="markdown-body markdown-body--preview" v-html="previewHtml"></div>
        </article>

        <article class="panel-card">
          <div class="panel-card__head">
            <div>
              <p class="eyebrow">Recent</p>
              <h2>最近文章</h2>
            </div>
          </div>

          <div v-if="recentPosts.length" class="related-list">
            <RouterLink
              v-for="post in recentPosts"
              :key="post.slug"
              class="related-link"
              :to="`/blog/${post.slug}`"
            >
              <strong>{{ post.title }}</strong>
              <span>{{ sourceLabel(post.source) }}</span>
            </RouterLink>
          </div>
          <div v-else class="empty-state empty-state--compact">
            <p>还没有文章。</p>
          </div>
        </article>
      </div>
    </section>
  </div>
</template>

