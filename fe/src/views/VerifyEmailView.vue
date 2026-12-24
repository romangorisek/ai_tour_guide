<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import { useRouter } from "vue-router";
import { useGuideLanguageStore } from "@/stores/guideLanguage";
import { useTravelerStore } from "@/stores/traveler";

const { t, problemMessage } = useGuideLanguageStore();
const traveler = useTravelerStore();
const router = useRouter();
const sending = ref(false);
const sent = ref(false);
const error = ref<string | null>(null);

// The Traveler opens the link in their email app or browser, so the app
// checks again whenever it comes back to the foreground.
async function checkVerified(): Promise<void> {
  if (document.visibilityState !== "visible") {
    return;
  }
  try {
    await traveler.refreshVerified();
  } catch {
    // Offline: the next return to the app checks again.
    return;
  }
  if (!traveler.isSignedIn) {
    await router.push({ name: "sign-in" });
  } else if (traveler.isVerified) {
    await router.push({ name: "home" });
  }
}

onMounted(() => document.addEventListener("visibilitychange", checkVerified));
onUnmounted(() =>
  document.removeEventListener("visibilitychange", checkVerified),
);

async function sendAgain(): Promise<void> {
  sending.value = true;
  sent.value = false;
  error.value = null;
  try {
    await traveler.sendVerificationLink();
    sent.value = true;
  } catch (err) {
    error.value = problemMessage(err);
  } finally {
    sending.value = false;
  }
}

async function signOut(): Promise<void> {
  await traveler.signOut();
  await router.push({ name: "sign-in" });
}
</script>

<template>
  <main class="page stack">
    <h1>{{ t("verifyEmail.title") }}</h1>
    <p>
      {{ t("verifyEmail.sentTo") }} <strong>{{ traveler.email }}</strong>.
    </p>
    <p>{{ t("verifyEmail.instructions") }}</p>
    <p v-if="sent" class="alert alert-success" role="status">
      {{ t("verifyEmail.sent") }}
    </p>
    <p v-if="error" class="alert alert-danger" role="alert">{{ error }}</p>
    <button class="button" type="button" :disabled="sending" @click="sendAgain">
      {{ t("verifyEmail.sendAgain") }}
    </button>
    <button class="button button-danger" type="button" @click="signOut">
      {{ t("verifyEmail.signOut") }}
    </button>
  </main>
</template>
