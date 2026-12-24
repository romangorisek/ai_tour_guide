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
    await traveler.signUp(email, password);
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
    <h1>{{ t("signUp.title") }}</h1>
    <EmailPasswordForm
      :submit-label="t('signUp.submit')"
      password-autocomplete="new-password"
      :busy="busy"
      :error="error"
      @submit="submit"
    />
    <RouterLink class="button button-text" :to="{ name: 'sign-in' }">{{
      t("signUp.toSignIn")
    }}</RouterLink>
  </main>
</template>
