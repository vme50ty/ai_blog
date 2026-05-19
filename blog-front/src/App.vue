<script setup>
import { computed, onMounted } from "vue";
import { RouterLink, RouterView } from "vue-router";

import { loadSite, useSiteState } from "./services/siteStore";

const siteState = useSiteState();

const profileName = computed(() => siteState.site?.profile?.name || "Northwind");

onMounted(() => {
  void loadSite();
});
</script>

<template>
  <div class="app-shell">
    <div class="backdrop backdrop--left"></div>
    <div class="backdrop backdrop--right"></div>

    <header class="topbar">
      <RouterLink class="brand" to="/">
        <span class="brand__eyebrow">Northwind Blog</span>
        <span class="brand__title">{{ profileName }}</span>
      </RouterLink>

      <nav class="topbar__nav" aria-label="主导航">
        <RouterLink class="nav-link" to="/">个人主页</RouterLink>
        <RouterLink class="nav-link" to="/write">博客书写</RouterLink>
        <RouterLink class="nav-link" to="/blog">博客列表</RouterLink>
      </nav>

      <div class="topbar__status">
        <span v-if="siteState.loading && !siteState.site" class="pill">加载中</span>
        <span v-else class="pill pill--accent">已连接 API</span>
      </div>
    </header>

    <p v-if="siteState.error && !siteState.site" class="global-error">
      {{ siteState.error }}
    </p>

    <main class="content-frame">
      <RouterView />
    </main>
  </div>
</template>

