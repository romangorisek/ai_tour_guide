import { defineStore } from "pinia";
import { ref } from "vue";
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

  return { guideLanguage, setGuideLanguage, t };
});
