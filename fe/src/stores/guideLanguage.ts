import { defineStore } from "pinia";
import { ref } from "vue";
import { ApiError } from "@/api/client";
import {
  translate,
  type GuideLanguage,
  type MessageKey,
} from "@/i18n/translate";

export const useGuideLanguageStore = defineStore("guideLanguage", () => {
  const guideLanguage = ref<GuideLanguage>("en");

  function setGuideLanguage(language: GuideLanguage): void {
    guideLanguage.value = language;
  }

  function t(key: MessageKey): string {
    return translate(guideLanguage.value, key);
  }

  // An ApiError's type is its i18n key, known only at runtime.
  function problemMessage(err: unknown): string {
    const key = err instanceof ApiError ? err.type : "unexpected-response";
    return translate(guideLanguage.value, key);
  }

  return { guideLanguage, setGuideLanguage, t, problemMessage };
});
