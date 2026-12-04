import { createRouter, createWebHashHistory } from "vue-router";

// Hash history works without server rewrites and inside the Capacitor webview.
const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: "/",
      name: "home",
      component: () => import("@/views/HomeView.vue"),
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});

export default router;
