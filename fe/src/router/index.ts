import { createRouter, createWebHashHistory } from "vue-router";
import { useTravelerStore } from "@/stores/traveler";

declare module "vue-router" {
  interface RouteMeta {
    // Pages for Travelers who are not signed in; everything else needs Sign In.
    signedOutOnly?: boolean;
  }
}

// Hash history works without server rewrites and inside the Capacitor webview.
const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: "/",
      name: "home",
      component: () => import("@/views/HomeView.vue"),
    },
    {
      path: "/sign-in",
      name: "sign-in",
      component: () => import("@/views/SignInView.vue"),
      meta: { signedOutOnly: true },
    },
    {
      path: "/sign-up",
      name: "sign-up",
      component: () => import("@/views/SignUpView.vue"),
      meta: { signedOutOnly: true },
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});

router.beforeEach(async (to) => {
  const traveler = useTravelerStore();
  await traveler.restore();
  if (!traveler.isSignedIn && !to.meta.signedOutOnly) {
    return { name: "sign-in" };
  }
  if (traveler.isSignedIn && to.meta.signedOutOnly) {
    return { name: "home" };
  }
});

export default router;
