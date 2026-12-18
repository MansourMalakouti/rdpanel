import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";

import type { Schemas } from "@/api/client";
import { dashboardApi } from "@/api/system";

/** Panel colours from GET /branding (components.schemas.Theme). */
export type BrandTheme = Schemas["Theme"];

export const DEFAULT_BRAND_THEME: BrandTheme = { preset: "rustdesk", accent: null, background_light: null, background_dark: null };

/** Cached copy of the last theme, so a reload paints the right colours before /branding answers. */
export const BRAND_THEME_STORAGE_KEY = "rdpanel-brand-theme";
export const BRAND_BG_STORAGE_KEY = "rdpanel-brand-bg";
export const USER_THEME_STORAGE_KEY = "rdpanel-user-theme";

export interface KitPalette {
  id: string;
  label: string;
  bg: string;
  surface: string;
  text: string;
  accent: string;
  dark: boolean;
  mono?: boolean;
}

/** Ready-made dark & light themes ported from kemono-download-button & pinus-ui-kit. */
export const KIT_PALETTES: readonly KitPalette[] = [
  { id: "zinc", label: "Zinc (shadcn)", bg: "#09090b", surface: "#18181b", text: "#fafafa", accent: "#fafafa", dark: true, mono: true },
  { id: "black", label: "Black (OLED)", bg: "#000000", surface: "#0c0c0d", text: "#fafafa", accent: "#fafafa", dark: true, mono: true },
  { id: "neutral", label: "Neutral grey", bg: "#0a0a0a", surface: "#171717", text: "#fafafa", accent: "#fafafa", dark: true, mono: true },
  { id: "slate", label: "Slate", bg: "#020617", surface: "#0f172a", text: "#f8fafc", accent: "#f8fafc", dark: true, mono: true },
  { id: "stone", label: "Stone", bg: "#0c0a09", surface: "#1c1917", text: "#fafaf9", accent: "#fafaf9", dark: true, mono: true },
  { id: "dim", label: "Dim (soft)", bg: "#1c1c22", surface: "#25252c", text: "#f4f4f5", accent: "#f4f4f5", dark: true, mono: true },
  { id: "dark", label: "Dark", bg: "#111113", surface: "#1b1b1f", text: "#e6e6ea", accent: "#3ea6ff", dark: true },
  { id: "midnight", label: "Midnight", bg: "#000000", surface: "#0d0d0f", text: "#e4e4e7", accent: "#4cc2ff", dark: true },
  { id: "dimblue", label: "Dim blue", bg: "#15202b", surface: "#1c2a38", text: "#e1e8ed", accent: "#1d9bf0", dark: true },
  { id: "nord", label: "Nord", bg: "#2e3440", surface: "#3b4252", text: "#eceff4", accent: "#88c0d0", dark: true },
  { id: "dusk", label: "Dusk", bg: "#17141f", surface: "#221d2d", text: "#ece6f5", accent: "#c084fc", dark: true },
  { id: "forest", label: "Forest", bg: "#0f1712", surface: "#17221b", text: "#e3efe6", accent: "#4ade80", dark: true },
  { id: "rose", label: "Rose", bg: "#1a1215", surface: "#251a1e", text: "#f3e6ea", accent: "#fb7185", dark: true },
  { id: "coffee", label: "Coffee", bg: "#1c1714", surface: "#27201b", text: "#efe5da", accent: "#f0a35e", dark: true },
  { id: "dracula", label: "Dracula", bg: "#282a36", surface: "#343746", text: "#f8f8f2", accent: "#bd93f9", dark: true },
  { id: "onedark", label: "One Dark", bg: "#282c34", surface: "#31363f", text: "#abb2bf", accent: "#61afef", dark: true },
  { id: "tokyostorm", label: "Tokyo Night Storm", bg: "#24283b", surface: "#2f344d", text: "#c0caf5", accent: "#7aa2f7", dark: true },
  { id: "mocha", label: "Catppuccin Mocha", bg: "#1e1e2e", surface: "#2a2b3c", text: "#cdd6f4", accent: "#cba6f7", dark: true },
  { id: "macchiato", label: "Catppuccin Macchiato", bg: "#24273a", surface: "#2f3247", text: "#cad3f5", accent: "#8aadf4", dark: true },
  { id: "frappe", label: "Catppuccin Frappé", bg: "#303446", surface: "#3b3f54", text: "#c6d0f5", accent: "#ca9ee6", dark: true },
  { id: "gruvbox", label: "Gruvbox", bg: "#282828", surface: "#32302f", text: "#ebdbb2", accent: "#fabd2f", dark: true },
  { id: "solarized", label: "Solarized Dark", bg: "#002b36", surface: "#073642", text: "#93a1a1", accent: "#268bd2", dark: true },
  { id: "everforest", label: "Everforest", bg: "#2d353b", surface: "#343f44", text: "#d3c6aa", accent: "#a7c080", dark: true },
  { id: "rosepine", label: "Rosé Pine Moon", bg: "#232136", surface: "#2a273f", text: "#e0def4", accent: "#c4a7e7", dark: true },
  { id: "kanagawa", label: "Kanagawa", bg: "#1f1f28", surface: "#2a2a37", text: "#dcd7ba", accent: "#7e9cd8", dark: true },
  { id: "ayumirage", label: "Ayu Mirage", bg: "#1f2430", surface: "#272d38", text: "#cccac2", accent: "#ffcc66", dark: true },
  { id: "githubdimmed", label: "GitHub Dimmed", bg: "#22272e", surface: "#2d333b", text: "#adbac7", accent: "#539bf5", dark: true },
  { id: "palenight", label: "Palenight", bg: "#292d3e", surface: "#32364a", text: "#a6accd", accent: "#82aaff", dark: true },
  { id: "monokai", label: "Monokai Pro", bg: "#2d2a2e", surface: "#363337", text: "#fcfcfa", accent: "#ffd866", dark: true },
  // Light palettes
  { id: "zinc-light", label: "Zinc (light)", bg: "#f4f4f5", surface: "#ffffff", text: "#18181b", accent: "#18181b", dark: false, mono: true },
  { id: "slate-light", label: "Slate (light)", bg: "#f1f5f9", surface: "#ffffff", text: "#0f172a", accent: "#0f172a", dark: false, mono: true },
  { id: "stone-light", label: "Stone (light)", bg: "#f5f5f4", surface: "#fafaf9", text: "#1c1917", accent: "#1c1917", dark: false, mono: true },
  { id: "paper", label: "Soft light", bg: "#e9ecf0", surface: "#f6f7f9", text: "#1f2328", accent: "#0a7fd0", dark: false },
  { id: "sepia", label: "Sepia (light)", bg: "#efe6d6", surface: "#faf5eb", text: "#3d3326", accent: "#b5651d", dark: false },
  { id: "github-light", label: "GitHub Light", bg: "#f6f8fa", surface: "#ffffff", text: "#1f2328", accent: "#0969da", dark: false },
  { id: "onelight", label: "One Light", bg: "#fafafa", surface: "#ffffff", text: "#383a42", accent: "#4078f2", dark: false },
  { id: "nord-light", label: "Nord Light", bg: "#eceff4", surface: "#f8fafc", text: "#2e3440", accent: "#5e81ac", dark: false },
  { id: "latte", label: "Catppuccin Latte", bg: "#eff1f5", surface: "#fafbfd", text: "#4c4f69", accent: "#8839ef", dark: false },
  { id: "tokyoday", label: "Tokyo Night Day", bg: "#e1e2e7", surface: "#f2f3f6", text: "#3760bf", accent: "#2e7de9", dark: false },
  { id: "gruvbox-light", label: "Gruvbox Light", bg: "#fbf1c7", surface: "#f9f5d7", text: "#3c3836", accent: "#d65d0e", dark: false },
  { id: "solarized-light", label: "Solarized Light", bg: "#fdf6e3", surface: "#eee8d5", text: "#586e75", accent: "#268bd2", dark: false },
  { id: "everforest-light", label: "Everforest Light", bg: "#fdf6e3", surface: "#f4f0d9", text: "#5c6a72", accent: "#8da101", dark: false },
  { id: "rosepine-dawn", label: "Rosé Pine Dawn", bg: "#faf4ed", surface: "#fffaf3", text: "#575279", accent: "#907aa9", dark: false },
  { id: "forest-light", label: "Forest (light)", bg: "#edf5ef", surface: "#f7fbf8", text: "#1b3322", accent: "#16a34a", dark: false },
  { id: "rose-light", label: "Rose (light)", bg: "#fdf2f4", surface: "#fff8f9", text: "#4c1d2b", accent: "#e11d48", dark: false },
];

/** 10 named accent swatches from kemono-download-button. */
export const KIT_ACCENTS: ReadonlyArray<{ id: string; hex: string }> = [
  { id: "blue", hex: "#3b82f6" },
  { id: "cyan", hex: "#06b6d4" },
  { id: "violet", hex: "#8b5cf6" },
  { id: "pink", hex: "#ec4899" },
  { id: "crimson", hex: "#f43f5e" },
  { id: "red", hex: "#ef4444" },
  { id: "orange", hex: "#f97316" },
  { id: "amber", hex: "#f59e0b" },
  { id: "yellow", hex: "#eab308" },
  { id: "green", hex: "#22c55e" },
];

export type SurfaceContrast = "flat" | "subtle" | "strong";
export type RadiusPreset = "sharp" | "small" | "default" | "rounded" | "softer";
export type BackdropKind = "none" | "aurora" | "sunset" | "ocean" | "nebula" | "dots" | "grid";

export const RADII_VALUES: Record<RadiusPreset, string> = {
  sharp: "2px",
  small: "5px",
  default: "0.5rem",
  rounded: "12px",
  softer: "16px",
};

export interface UserThemeOverride {
  palette: string | null;
  accent: string | null; // "mono" | "#rrggbb" | null
  surface: SurfaceContrast;
  radius: RadiusPreset;
  backdrop: BackdropKind;
  glass: number; // 50..100
}

export const DEFAULT_USER_THEME: UserThemeOverride = {
  palette: null,
  accent: null,
  surface: "subtle",
  radius: "default",
  backdrop: "none",
  glass: 85,
};

export function readStoredUserTheme(storage: Pick<Storage, "getItem"> = localStorage): UserThemeOverride {
  try {
    const raw = storage.getItem(USER_THEME_STORAGE_KEY);
    if (!raw) return DEFAULT_USER_THEME;
    const parsed = JSON.parse(raw) as Partial<UserThemeOverride>;
    const palette = typeof parsed.palette === "string" && KIT_PALETTES.some((p) => p.id === parsed.palette) ? parsed.palette : null;
    const accent = parsed.accent === "mono" || isHexColor(parsed.accent) ? parsed.accent.toLowerCase() : null;
    const surface: SurfaceContrast = parsed.surface === "flat" || parsed.surface === "strong" ? parsed.surface : "subtle";
    const radius: RadiusPreset = parsed.radius && parsed.radius in RADII_VALUES ? parsed.radius : "default";
    const backdrop: BackdropKind =
      parsed.backdrop === "aurora" ||
      parsed.backdrop === "sunset" ||
      parsed.backdrop === "ocean" ||
      parsed.backdrop === "nebula" ||
      parsed.backdrop === "dots" ||
      parsed.backdrop === "grid"
        ? parsed.backdrop
        : "none";
    const glass = typeof parsed.glass === "number" ? Math.min(100, Math.max(50, Math.round(parsed.glass))) : 85;
    return { palette, accent, surface, radius, backdrop, glass };
  } catch {
    return DEFAULT_USER_THEME;
  }
}

function backdropCssLayers(kind: BackdropKind, bgHex: string, textHex: string, accentHex: string): string | null {
  const tint = (c: string, p: number) => `color-mix(in srgb, ${c} ${p}%, transparent)`;
  switch (kind) {
    case "aurora":
      return [
        `radial-gradient(60% 50% at 12% 8%, ${tint(accentHex, 32)}, transparent 70%)`,
        `radial-gradient(45% 40% at 88% 18%, ${tint("#a855f7", 26)}, transparent 70%)`,
        `radial-gradient(60% 55% at 50% 105%, ${tint("#14b8a6", 22)}, transparent 70%)`,
      ].join(",") + `, ${bgHex}`;
    case "sunset":
      return `linear-gradient(165deg, ${tint("#f97316", 22)}, ${tint("#db2777", 16)} 45%, ${tint("#7c3aed", 18)}), ${bgHex}`;
    case "ocean":
      return `linear-gradient(180deg, ${tint("#0ea5e9", 18)}, ${tint("#1e3a8a", 24)}), ${bgHex}`;
    case "nebula":
      return [
        `radial-gradient(40% 35% at 75% 25%, ${tint("#ec4899", 24)}, transparent 70%)`,
        `radial-gradient(45% 40% at 20% 70%, ${tint("#6366f1", 26)}, transparent 70%)`,
        `radial-gradient(30% 30% at 55% 55%, ${tint(accentHex, 14)}, transparent 70%)`,
      ].join(",") + `, ${bgHex}`;
    case "dots":
      return `radial-gradient(${tint(textHex, 16)} 1px, transparent 1.6px) 0 0 / 22px 22px, ${bgHex}`;
    case "grid":
      return [
        `linear-gradient(${tint(textHex, 7)} 1px, transparent 1px) 0 0 / 32px 32px`,
        `linear-gradient(90deg, ${tint(textHex, 7)} 1px, transparent 1px) 0 0 / 32px 32px`,
      ].join(",") + `, ${bgHex}`;
    default:
      return null;
  }
}

export function applyUserTheme(next: UserThemeOverride, persist = true, root: HTMLElement = document.documentElement) {
  if (persist) {
    try {
      localStorage.setItem(USER_THEME_STORAGE_KEY, JSON.stringify(next));
    } catch {
      // ignore storage errors
    }
  }
  applyBrandTheme(readStoredBrandTheme(), false, root);
}

const STYLE_ID = "rdpanel-brand-theme";
const HEX = /^#[0-9a-f]{6}$/i;

export function isHexColor(v: unknown): v is string {
  return typeof v === "string" && HEX.test(v);
}

function sanitize(t: Partial<BrandTheme> | null | undefined): BrandTheme {
  const color = (v: unknown) => (isHexColor(v) ? v.toLowerCase() : null);
  return {
    preset: t?.preset === "shadcn" ? "shadcn" : "rustdesk",
    accent: color(t?.accent),
    background_light: color(t?.background_light),
    background_dark: color(t?.background_dark),
  };
}

export function readStoredBrandTheme(storage: Pick<Storage, "getItem"> = localStorage): BrandTheme {
  try {
    const raw = storage.getItem(BRAND_THEME_STORAGE_KEY);
    return raw ? sanitize(JSON.parse(raw) as Partial<BrandTheme>) : DEFAULT_BRAND_THEME;
  } catch {
    return DEFAULT_BRAND_THEME;
  }
}

interface Hsl {
  h: number;
  s: number;
  l: number;
}

export function hexToHsl(hex: string): Hsl {
  const n = parseInt(hex.slice(1), 16);
  const r = ((n >> 16) & 255) / 255;
  const g = ((n >> 8) & 255) / 255;
  const b = (n & 255) / 255;
  const max = Math.max(r, g, b);
  const min = Math.min(r, g, b);
  const l = (max + min) / 2;
  let h = 0;
  let s = 0;
  if (max !== min) {
    const d = max - min;
    s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
    if (max === r) h = (g - b) / d + (g < b ? 6 : 0);
    else if (max === g) h = (b - r) / d + 2;
    else h = (r - g) / d + 4;
    h *= 60;
  }
  return { h: Math.round(h), s: Math.round(s * 1000) / 10, l: Math.round(l * 1000) / 10 };
}

/** Relative luminance (WCAG) of a #RRGGBB colour. */
export function luminance(hex: string): number {
  const n = parseInt(hex.slice(1), 16);
  const ch = (v: number) => {
    const c = v / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * ch((n >> 16) & 255) + 0.7152 * ch((n >> 8) & 255) + 0.0722 * ch(n & 255);
}

const hsl = ({ h, s, l }: Hsl, dl = 0, maxS = 100) =>
  `${h} ${Math.min(s, maxS)}% ${Math.round(Math.min(100, Math.max(0, l + dl)) * 10) / 10}%`;

/** CSS custom properties for an accent colour. */
export function accentVars(hex: string): Record<string, string> {
  const c = hexToHsl(hex);
  const fg = luminance(hex) > 0.45 ? "0 0% 9%" : "0 0% 100%";
  return { "--primary": hsl(c), "--primary-foreground": fg, "--ring": hsl(c) };
}

/**
 * CSS custom properties for a page background. Cards, hover, borders and the
 * sidebar are lighter (dark mode) or darker (light mode) steps of the same hue.
 */
export function backgroundVars(hex: string, dark: boolean): Record<string, string> {
  const c = hexToHsl(hex);
  const sign = dark ? 1 : -1;
  const step = (d: number) => hsl(c, sign * d, 30);
  const v: Record<string, string> = {
    "--background": hsl(c),
    "--card": dark ? step(4.5) : hsl(c, 6, 30),
    "--popover": dark ? step(4.5) : hsl(c, 6, 30),
    "--secondary": step(dark ? 8 : 5),
    "--muted": step(dark ? 8 : 5),
    "--accent": step(dark ? 12 : 9),
    "--border": step(dark ? 10 : 12),
    "--input": step(dark ? 14 : 17),
    "--sidebar": dark ? step(4.5) : step(5),
    "--sidebar-border": step(dark ? 8 : 12),
    "--sidebar-accent": step(dark ? 8 : 9),
  };
  // A light background in dark mode (or the reverse) needs readable text.
  const lightBg = luminance(hex) > 0.4;
  const fg = lightBg ? "0 0% 9%" : "0 0% 98%";
  const muted = lightBg ? "0 0% 38%" : "0 0% 62%";
  if (lightBg === dark) {
    for (const k of ["--foreground", "--card-foreground", "--popover-foreground", "--secondary-foreground", "--accent-foreground"]) v[k] = fg;
    v["--muted-foreground"] = muted;
    v["--sidebar-foreground"] = fg;
  }
  return v;
}

/** The stylesheet that applies the overrides; "" when the theme has none. */
export function brandThemeCss(t: BrandTheme): string {
  const block = (sel: string, vars: Record<string, string>) =>
    Object.keys(vars).length ? `${sel}{${Object.entries(vars).map(([k, v]) => `${k}:${v};`).join("")}}` : "";
  const lightAccent = t.accent && luminance(t.accent) > 0.72 ? "#18181b" : t.accent;
  const light = { ...(t.background_light ? backgroundVars(t.background_light, false) : {}), ...(lightAccent ? accentVars(lightAccent) : {}) };
  const dark = { ...(t.background_dark ? backgroundVars(t.background_dark, true) : {}), ...(t.accent ? accentVars(t.accent) : {}) };
  // The extra [data-brand] beats the preset selectors (:root[data-theme], .dark[data-theme]).
  return block(":root[data-brand]", light) + block(":root.dark[data-brand]", dark);
}

/**
 * Applies a theme to <html>: the preset as data-theme, the colour overrides
 * as a <style> element. persist=false previews without touching the cache.
 */
export function applyBrandTheme(
  theme: Partial<BrandTheme> | null | undefined,
  persist = true,
  root: HTMLElement = document.documentElement,
  ignoreUserOverride = false,
) {
  const base = sanitize(theme);
  if (persist) {
    try {
      localStorage.setItem(BRAND_THEME_STORAGE_KEY, JSON.stringify(base));
    } catch {
      /* storage off: colours still apply for this page */
    }
  }
  const user = typeof localStorage !== "undefined" ? readStoredUserTheme() : DEFAULT_USER_THEME;
  const isDark = root.classList.contains("dark");
  const pal = !ignoreUserOverride && user.palette ? KIT_PALETTES.find((p) => p.id === user.palette) : undefined;
  const userAccent = ignoreUserOverride ? null : user.accent;
  const monoHex = isDark ? (pal?.dark ? pal.text : "#fafafa") : (pal && !pal.dark ? pal.text : "#18181b");
  const effectiveAccent =
    userAccent === "mono" ? monoHex : (userAccent ?? pal?.accent ?? base.accent);
  const t: BrandTheme = {
    preset: base.preset,
    background_light: pal && !pal.dark ? pal.bg : base.background_light,
    background_dark: pal && pal.dark ? pal.bg : base.background_dark,
    accent: effectiveAccent,
  };
  if (t.preset === "rustdesk") root.removeAttribute("data-theme");
  else root.setAttribute("data-theme", t.preset);
  root.dataset.surface = user.surface;
  root.dataset.backdrop = user.backdrop;
  let css = brandThemeCss(t);
  const extraVars: string[] = [];
  if (user.radius !== "default") extraVars.push(`--radius:${RADII_VALUES[user.radius]};`);
  if (user.backdrop !== "none") {
    const isDark = root.classList.contains("dark");
    const matchingPal = pal && pal.dark === isDark ? pal : undefined;
    const bgHex = matchingPal?.bg ?? (isDark ? base.background_dark ?? "#18191e" : base.background_light ?? "#ffffff");
    const txtHex = matchingPal?.text ?? (isDark ? "#fafafa" : "#18181b");
    const rawAcc = effectiveAccent ?? "#3b82f6";
    const accHex = !isDark && luminance(rawAcc) > 0.72 ? "#3b82f6" : rawAcc;
    const layers = backdropCssLayers(user.backdrop, bgHex, txtHex, accHex);
    if (layers) {
      extraVars.push(`--rdp-backdrop-bg:${layers};`);
      extraVars.push(`--rdp-card-alpha:${user.glass}%;`);
    }
  }
  if (extraVars.length) {
    css += `:root{${extraVars.join("")}}`;
  }
  root.toggleAttribute("data-brand", css !== "");
  let el = document.getElementById(STYLE_ID) as HTMLStyleElement | null;
  if (css) {
    if (!el) {
      el = document.createElement("style");
      el.id = STYLE_ID;
      document.head.appendChild(el);
    }
    el.textContent = css;
  } else {
    el?.remove();
  }
}

export function readStoredBrandBackground(): string | null {
  try {
    const raw = localStorage.getItem(BRAND_BG_STORAGE_KEY);
    return raw && raw.startsWith("/") ? raw : null;
  } catch {
    return null;
  }
}

export function applyBrandBackground(url: string | null | undefined, persist = true, root: HTMLElement = document.documentElement) {
  const clean = url && url.startsWith("/") ? url : null;
  if (persist) {
    try {
      if (clean) localStorage.setItem(BRAND_BG_STORAGE_KEY, clean);
      else localStorage.removeItem(BRAND_BG_STORAGE_KEY);
    } catch {
      /* storage off */
    }
  }
  if (clean) {
    root.dataset.brandBg = "1";
    root.style.setProperty("--rdp-brand-bg", `url("${encodeURI(clean)}")`);
  } else {
    delete root.dataset.brandBg;
    root.style.removeProperty("--rdp-brand-bg");
  }
}

/** Keeps <html> in step with the panel's saved theme (GET /branding). */
export function useBrandThemeSync() {
  const q = useQuery({ queryKey: ["branding"], queryFn: () => dashboardApi.branding(), staleTime: 5 * 60_000 });
  const theme = q.data?.theme;
  const backgroundUrl = q.data?.background_url;
  useEffect(() => {
    if (theme) applyBrandTheme(theme);
  }, [theme]);
  useEffect(() => {
    if (q.data) applyBrandBackground(backgroundUrl);
  }, [q.data, backgroundUrl]);
}
