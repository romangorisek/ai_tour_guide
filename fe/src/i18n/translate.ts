import en from "./en.json";
import sl from "./sl.json";

export type GuideLanguage = string;

// en.json is the complete set; the other languages may lag behind it.
export type MessageKey = keyof typeof en;

export type Catalogs = { en: Record<string, string> } & Record<
  GuideLanguage,
  Record<string, string>
>;

const catalogs: Catalogs = { en, sl };

// key is a plain string, not a MessageKey, because ApiError types from the
// server are i18n keys only known at runtime.
export function translate(
  language: GuideLanguage,
  key: string,
  from: Catalogs = catalogs,
): string {
  return from[language]?.[key] ?? from.en[key] ?? key;
}
