<script setup>
import { computed } from "vue";

import { formatDate, sourceLabel } from "../services/formatters";

const props = defineProps({
  post: {
    type: Object,
    required: true,
  },
});

const articleLink = computed(() => `/blog/${props.post.slug}`);
</script>

<template>
  <article class="post-card">
    <div class="post-card__meta">
      <span class="post-card__source" :data-source="post.source">
        {{ sourceLabel(post.source) }}
      </span>
      <span>{{ formatDate(post.published_at) }}</span>
    </div>

    <h3 class="post-card__title">{{ post.title }}</h3>
    <p class="post-card__summary">{{ post.summary }}</p>

    <div v-if="post.tags?.length" class="tag-row">
      <span v-for="tag in post.tags" :key="tag" class="tag">{{ tag }}</span>
    </div>

    <RouterLink class="button button--ghost button--small" :to="articleLink">
      查看全文
    </RouterLink>
  </article>
</template>

