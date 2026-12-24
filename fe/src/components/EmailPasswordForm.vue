<script setup lang="ts">
import { ref } from "vue";
import { useGuideLanguageStore } from "@/stores/guideLanguage";

defineProps<{
  submitLabel: string;
  passwordAutocomplete: "current-password" | "new-password";
  busy: boolean;
  error: string | null;
}>();
const emit = defineEmits<{ submit: [email: string, password: string] }>();

const { t } = useGuideLanguageStore();
const email = ref("");
const password = ref("");
</script>

<template>
  <form class="stack" @submit.prevent="emit('submit', email, password)">
    <label class="field">
      <span class="field-label">{{ t("form.email") }}</span>
      <input
        v-model="email"
        type="email"
        autocomplete="email"
        autocapitalize="none"
        required
      />
    </label>
    <label class="field">
      <span class="field-label">{{ t("form.password") }}</span>
      <input
        v-model="password"
        type="password"
        :autocomplete="passwordAutocomplete"
        required
      />
    </label>
    <p v-if="error" class="alert alert-danger" role="alert">{{ error }}</p>
    <button class="button button-primary" type="submit" :disabled="busy">
      {{ submitLabel }}
    </button>
  </form>
</template>
