import { createRouter, createWebHistory } from "vue-router";

import BlogDetailPage from "../pages/BlogDetailPage.vue";
import BlogListPage from "../pages/BlogListPage.vue";
import HomePage from "../pages/HomePage.vue";
import WritePage from "../pages/WritePage.vue";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/",
      name: "home",
      component: HomePage,
    },
    {
      path: "/write",
      name: "write",
      component: WritePage,
    },
    {
      path: "/blog",
      name: "blog-list",
      component: BlogListPage,
    },
    {
      path: "/blog/:slug",
      name: "blog-detail",
      component: BlogDetailPage,
      props: true,
    },
    {
      path: "/:pathMatch(.*)*",
      redirect: "/",
    },
  ],
  scrollBehavior() {
    return { top: 0 };
  },
});

export default router;

