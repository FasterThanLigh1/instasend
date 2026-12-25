import { ref } from "vue";

export type Language = "vi" | "en";

const STORAGE_KEY = "instasend.language";
const FALLBACK_LANGUAGE: Language = "en";

export const language = ref<Language>(FALLBACK_LANGUAGE);

/** Uses the language this person chose before, or the one their browser prefers. */
export function startLanguage(): void {
  show(loadChoice() ?? preferredLanguage(navigator.languages));
}

export function chooseLanguage(chosen: Language): void {
  show(chosen);
  try {
    localStorage.setItem(STORAGE_KEY, chosen);
  } catch {
    // Storage can be turned off. The choice then lasts until the page closes.
  }
}

function show(shown: Language): void {
  language.value = shown;
  document.documentElement.lang = shown;
}

function loadChoice(): Language | undefined {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    return isLanguage(saved) ? saved : undefined;
  } catch {
    return undefined;
  }
}

function preferredLanguage(browserLanguages: readonly string[]): Language {
  // "vi-VN" and "vi" are the same language here.
  return browserLanguages.map((tag) => tag.toLowerCase().split("-")[0]).find(isLanguage) ?? FALLBACK_LANGUAGE;
}

function isLanguage(value: unknown): value is Language {
  return value === "vi" || value === "en";
}
