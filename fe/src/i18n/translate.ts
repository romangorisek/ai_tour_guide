// The app's own text, from the hand-written JSON files in this folder. A
// Guide Language without a file, or a key its file lacks, falls back to English.
import en from "./en.json";
import sl from "./sl.json";

/** A Guide Language, as a language code such as "en" or "sl". */
export type GuideLanguage = string;

/** A key of the app's text. en.json is the complete set. */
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
