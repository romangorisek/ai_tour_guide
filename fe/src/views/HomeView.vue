<script setup lang="ts">
import { useGuideLanguageStore } from "@/stores/guideLanguage";

const { t } = useGuideLanguageStore();
</script>

<template>
  <main class="home">
    <h1>{{ t("app.name") }}</h1>
  </main>
</template>

<style scoped>
.home {
  min-height: 100dvh;
  display: grid;
  place-items: center;
}
</style>
