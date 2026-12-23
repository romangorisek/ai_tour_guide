<script setup lang="ts">
import { useRouter } from "vue-router";
import { useGuideLanguageStore } from "@/stores/guideLanguage";
import { useTravelerStore } from "@/stores/traveler";

const { t } = useGuideLanguageStore();
const traveler = useTravelerStore();
const router = useRouter();

async function signOut(): Promise<void> {
  await traveler.signOut();
  await router.push({ name: "sign-in" });
}
</script>

<template>
  <main class="page stack">
    <h1>{{ t("app.name") }}</h1>
    <p>
      {{ t("home.signedInAs") }} <strong>{{ traveler.email }}</strong>
    </p>
    <button class="button button-danger" type="button" @click="signOut">
      {{ t("home.signOut") }}
    </button>
  </main>
</template>
