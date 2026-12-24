import { createRouter, createWebHashHistory } from "vue-router";
import { useTravelerStore } from "@/stores/traveler";

declare module "vue-router" {
  interface RouteMeta {
    signedOutOnly?: boolean;
    unverifiedOnly?: boolean;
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
    {
      path: "/verify-email",
      name: "verify-email",
      component: () => import("@/views/VerifyEmailView.vue"),
      meta: { unverifiedOnly: true },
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
  // The API refuses an Unverified Traveler almost everything (email-not-verified).
  if (traveler.isSignedIn && !traveler.isVerified && !to.meta.unverifiedOnly) {
    return { name: "verify-email" };
  }
  if (traveler.isVerified && to.meta.unverifiedOnly) {
    return { name: "home" };
  }
});

export default router;
