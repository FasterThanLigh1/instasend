import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { chooseLanguage, language, startLanguage } from "./language";

let stored: Map<string, string>;
let page: { documentElement: { lang: string } };

function openPage(browserLanguages: string[]) {
  vi.stubGlobal("navigator", { languages: browserLanguages });
  startLanguage();
}

beforeEach(() => {
  stored = new Map();
  page = { documentElement: { lang: "" } };
  vi.stubGlobal("document", page);
  vi.stubGlobal("localStorage", {
    getItem: (key: string) => stored.get(key) ?? null,
    setItem: (key: string, value: string) => stored.set(key, value),
  });
});

afterEach(() => vi.unstubAllGlobals());

it.each([
  [["vi-VN", "en-US"], "vi"],
  [["en-GB", "vi"], "en"],
  [["fr-FR", "vi-VN", "en"], "vi"],
  [["VI"], "vi"],
  [["ja-JP"], "en"],
  [[], "en"],
])("opens a browser that prefers %j in %s", (browserLanguages, expected) => {
  openPage(browserLanguages);

  expect(language.value).toBe(expected);
  expect(page.documentElement.lang).toBe(expected);
});

it("remembers the chosen language over the browser's", () => {
  openPage(["vi"]);
  chooseLanguage("en");
  expect(page.documentElement.lang).toBe("en");

  openPage(["vi"]);
  expect(language.value).toBe("en");
});

it("keeps following the browser until someone chooses", () => {
  openPage(["vi"]);
  openPage(["en"]);

  expect(language.value).toBe("en");
});

it("ignores a saved language it does not know", () => {
  stored.set("instasend.language", "fr");
  openPage(["vi"]);

  expect(language.value).toBe("vi");
});

it("still switches when the browser blocks storage", () => {
  const blocked = () => {
    throw new Error("blocked");
  };
  vi.stubGlobal("localStorage", { getItem: blocked, setItem: blocked });
  openPage(["vi"]);
  chooseLanguage("en");

  expect(language.value).toBe("en");
});
