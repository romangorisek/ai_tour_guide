<script setup lang="ts">
import { ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import EmailPasswordForm from "@/components/EmailPasswordForm.vue";
import { useGuideLanguageStore } from "@/stores/guideLanguage";
import { useTravelerStore } from "@/stores/traveler";

const { t, problemMessage } = useGuideLanguageStore();
const traveler = useTravelerStore();
const router = useRouter();
const busy = ref(false);
const error = ref<string | null>(null);

async function submit(email: string, password: string): Promise<void> {
  busy.value = true;
  error.value = null;
  try {
    await traveler.signIn(email, password);
    await router.push({ name: "home" });
  } catch (err) {
    error.value = problemMessage(err);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <main class="page stack">
    <h1>{{ t("signIn.title") }}</h1>
    <EmailPasswordForm
      :submit-label="t('signIn.submit')"
      password-autocomplete="current-password"
      :busy="busy"
      :error="error"
      @submit="submit"
    />
    <RouterLink class="button button-text" :to="{ name: 'sign-up' }">{{
      t("signIn.toSignUp")
    }}</RouterLink>
  </main>
</template>
