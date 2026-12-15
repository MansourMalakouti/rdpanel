/** Theme preference persisted in localStorage; "system" follows the OS setting. */
export type Theme = "light" | "dark" | "system";

export const THEME_STORAGE_KEY = "rdpanel-theme";

export function readStoredTheme(storage: Pick<Storage, "getItem"> = localStorage): Theme {
  const v = storage.getItem(THEME_STORAGE_KEY);
  return v === "light" || v === "dark" || v === "system" ? v : "system";
}

/** Resolves "system" to a concrete theme. */
export function resolveTheme(theme: Theme, prefersDark: boolean): "light" | "dark" {
  if (theme === "system") return prefersDark ? "dark" : "light";
  return theme;
}

/** Applies the resolved theme to <html> (Tailwind `darkMode: "class"`). */
export function applyTheme(theme: Theme, root: HTMLElement = document.documentElement): "light" | "dark" {
  const prefersDark = window.matchMedia?.("(prefers-color-scheme: dark)").matches ?? false;
  const resolved = resolveTheme(theme, prefersDark);
  root.classList.toggle("dark", resolved === "dark");
  root.style.colorScheme = resolved;
  return resolved;
}

/** Cycles light → dark → system. */
export function nextTheme(theme: Theme): Theme {
  return theme === "light" ? "dark" : theme === "dark" ? "system" : "light";
}

/** Surface skin: layered (calm depth), classic (flat shadcn), or glass (translucent). */
export type UiSkin = "layered" | "classic" | "glass";

export const SKIN_STORAGE_KEY = "rdpanel-skin";

export function readStoredSkin(storage: Pick<Storage, "getItem"> = localStorage): UiSkin {
  const v = storage.getItem(SKIN_STORAGE_KEY);
  return v === "layered" || v === "classic" || v === "glass" ? v : "layered";
}

export function applySkin(skin: UiSkin, root: HTMLElement = document.documentElement): UiSkin {
  root.dataset.skin = skin;
  try {
    localStorage.setItem(SKIN_STORAGE_KEY, skin);
  } catch {
    // ignore storage errors
  }
  return skin;
}

/** Motion intensity from pinus-ui-kit: full springs, subtle ease-out, or off. */
export type MotionLevel = "full" | "subtle" | "off";

export const MOTION_STORAGE_KEY = "rdpanel-motion";

export function readStoredMotion(storage: Pick<Storage, "getItem"> = localStorage): MotionLevel {
  const v = storage.getItem(MOTION_STORAGE_KEY);
  return v === "full" || v === "subtle" || v === "off" ? v : "full";
}

export function applyMotion(motion: MotionLevel, root: HTMLElement = document.documentElement): MotionLevel {
  root.dataset.motion = motion;
  try {
    localStorage.setItem(MOTION_STORAGE_KEY, motion);
  } catch {
    // ignore storage errors
  }
  return motion;
}
