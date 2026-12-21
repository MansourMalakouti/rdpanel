import { describe, expect, it } from "vitest";

import i18n, { initI18n } from "@/i18n";
import { findLanguage, languageName, matchLanguage, SUPPORTED_LANGUAGES } from "@/i18n/languages";

type Tree = { [k: string]: string | Tree };

/** Every file in locales/, whole (the app itself loads them on demand). */
const files = import.meta.glob<Tree>("./locales/*.json", { eager: true, import: "default" });
const resources: Record<string, { translation: Tree }> = Object.fromEntries(
  Object.entries(files).map(([path, tree]) => [path.replace(/^.*\/|\.json$/g, ""), { translation: tree }]),
);
const en = resources.en!.translation;

const PLURAL = /_(zero|one|two|few|many|other)$/;

function keys(tree: Tree, prefix = ""): string[] {
  return Object.entries(tree).flatMap(([k, v]) =>
    typeof v === "string" ? [prefix + k] : keys(v, `${prefix}${k}.`),
  );
}

/** Keys with plural suffixes collapsed for comparison across languages. */
function baseKeys(tree: Tree): string[] {
  return [...new Set(keys(tree).filter((k) => k !== "meta.dir" && k !== "meta.htmlLang").map((k) => k.replace(PLURAL, "")))].sort();
}

describe("locales", () => {
  it.each(SUPPORTED_LANGUAGES)("%s has exactly the same keys as en (modulo plural forms)", (lang) => {
    expect(baseKeys(resources[lang]!.translation)).toEqual(baseKeys(en));
  });

  it.each(SUPPORTED_LANGUAGES)("%s has every plural form it needs", (lang) => {
    const localeKeys = new Set(keys(resources[lang]!.translation));
    const plurals = [...new Set(keys(en).filter((k) => PLURAL.test(k)).map((k) => k.replace(PLURAL, "")))];
    const forms = new Intl.PluralRules(lang).resolvedOptions().pluralCategories;
    expect(plurals.length).toBeGreaterThan(0);
    for (const base of plurals) {
      for (const form of forms) expect(localeKeys.has(`${base}_${form}`), `${base}_${form}`).toBe(true);
    }
  });

  it.each(SUPPORTED_LANGUAGES)("%s has no empty strings and keeps interpolation variables", (lang) => {
    const vars = (s: string) => [...s.matchAll(/\{\{(\w+)\}\}/g)].map((m) => m[1]).sort();
    const flat = (t: Tree, p = ""): Record<string, string> =>
      Object.entries(t).reduce<Record<string, string>>((acc, [k, v]) => {
        if (typeof v === "string") acc[p + k] = v;
        else Object.assign(acc, flat(v, `${p}${k}.`));
        return acc;
      }, {});
    const e = flat(en);
    const locale = flat(resources[lang]!.translation);
    for (const [k, v] of Object.entries(locale)) {
      expect(v.trim(), k).not.toBe("");
      const enValue = e[k] ?? e[k.replace(PLURAL, "_other")];
      if (enValue === undefined) continue;
      expect(vars(v), k).toEqual(vars(enValue));
    }
  });
});

describe("language list", () => {
  it("is discovered from the locale files, English first", () => {
    const codes = Object.keys(resources);
    expect(SUPPORTED_LANGUAGES).toEqual(["en", ...codes.filter((code) => code !== "en").sort((a, b) => a.localeCompare(b))]);
    expect(new Set(codes.map((code) => code.toLowerCase())).size).toBe(codes.length);
  });

  it("skips unknown preferences and defaults to English", () => {
    expect(findLanguage("qaa-ZZ")).toBeUndefined();
    expect(matchLanguage("qaa")).toBe("en");
  });

  it.each(Object.keys(resources))("detects and loads %s with its own translations and metadata", async (code) => {
    const { translation } = resources[code]!;
    const meta = translation.meta as Tree;
    expect(new Intl.Locale(code).toString()).toBe(code);
    expect(meta.name).toBe(languageName(code));
    expect(languageName(code)).not.toBe(code);
    expect(["ltr", "rtl"]).toContain(meta.dir ?? "ltr");
    expect(() => new Intl.Locale(String(meta.htmlLang ?? code))).not.toThrow();
    expect(findLanguage(code.toUpperCase())).toBe(code);
    expect(matchLanguage(null, "qaa-ZZ", code, "en")).toBe(code);
    if (!code.includes("-")) {
      expect(findLanguage(code.toUpperCase() + "-ZZ")).toBe(code);
      expect(findLanguage(code + "_ZZ")).toBe(code);
    }

    await initI18n();
    try {
      await i18n.changeLanguage(code);
      expect(i18n.resolvedLanguage).toBe(code);
      expect(i18n.getResourceBundle(code, "translation")).toEqual(translation);
      expect(i18n.t("nav.devices")).toBe((translation.nav as Tree).devices);
      expect(document.documentElement.lang).toBe(meta.htmlLang ?? code);
      expect(document.documentElement.dir).toBe(meta.dir ?? "ltr");
    } finally {
      await i18n.changeLanguage("en");
    }
  });
});

describe("translation keys used in the code", () => {
  // Literal t("a.b") calls in the app (not mocks or tests): a key missing from
  // the locales renders as the raw key, and the parity test above cannot see it.
  const sources = import.meta.glob(["/src/**/*.{ts,tsx}", "!/src/**/*.test.{ts,tsx}", "!/src/mocks/**", "!/src/test/**"], {
    query: "?raw",
    import: "default",
    eager: true,
  }) as Record<string, string>;
  const known = new Set(baseKeys(en));

  it("every literal key exists in en", () => {
    const missing: string[] = [];
    let checked = 0;
    for (const [file, src] of Object.entries(sources)) {
      for (const m of src.matchAll(/\bt\(\s*"([A-Za-z0-9_]+(?:\.[A-Za-z0-9_]+)+)"/g)) {
        checked++;
        if (m[1] && !known.has(m[1])) missing.push(`${m[1]} (${file})`);
      }
    }
    expect(checked).toBeGreaterThan(0);
    expect(missing).toEqual([]);
  });
});
