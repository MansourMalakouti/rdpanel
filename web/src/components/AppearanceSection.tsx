import { Download, RotateCcw, Upload } from "lucide-react";
import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Segmented } from "@/components/ui/misc";
import {
  applyUserTheme,
  DEFAULT_USER_THEME,
  isHexColor,
  KIT_ACCENTS,
  KIT_PALETTES,
  RADII_VALUES,
  readStoredUserTheme,
  type BackdropKind,
  type RadiusPreset,
  type SurfaceContrast,
  type UserThemeOverride,
} from "@/lib/brand-theme";
import { applyMotion, applySkin, readStoredMotion, readStoredSkin, type MotionLevel, type Theme, type UiSkin } from "@/lib/theme";
import { useTheme } from "@/lib/theme-provider";
import { cn } from "@/lib/utils";

const BACKDROP_PREVIEWS_DARK: Record<BackdropKind, string> = {
  none: "#0b0b0e",
  aurora:
    "radial-gradient(65% 60% at 15% 15%, rgba(59,130,246,0.45), transparent 70%), radial-gradient(50% 50% at 85% 25%, rgba(168,85,247,0.4), transparent 70%), radial-gradient(60% 55% at 50% 100%, rgba(20,184,166,0.35), transparent 70%), #0e1017",
  sunset: "linear-gradient(165deg, rgba(249,115,22,0.45), rgba(219,39,119,0.35) 50%, rgba(124,58,237,0.4)), #140f18",
  ocean: "linear-gradient(180deg, rgba(14,165,233,0.4), rgba(30,58,138,0.5)), #0a1424",
  nebula:
    "radial-gradient(45% 45% at 75% 25%, rgba(236,72,153,0.45), transparent 70%), radial-gradient(50% 45% at 20% 75%, rgba(99,102,241,0.45), transparent 70%), #100e1a",
  dots: "radial-gradient(rgba(255,255,255,0.28) 1px, transparent 1.4px) 0 0 / 8px 8px, #111216",
  grid: "linear-gradient(rgba(255,255,255,0.12) 1px, transparent 1px) 0 0 / 10px 10px, linear-gradient(90deg, rgba(255,255,255,0.12) 1px, transparent 1px) 0 0 / 10px 10px, #111216",
};

const BACKDROP_PREVIEWS_LIGHT: Record<BackdropKind, string> = {
  none: "#f8fafc",
  aurora:
    "radial-gradient(65% 60% at 15% 15%, rgba(59,130,246,0.26), transparent 70%), radial-gradient(50% 50% at 85% 25%, rgba(168,85,247,0.22), transparent 70%), radial-gradient(60% 55% at 50% 100%, rgba(20,184,166,0.22), transparent 70%), #f8fafc",
  sunset: "linear-gradient(165deg, rgba(249,115,22,0.25), rgba(219,39,119,0.18) 50%, rgba(124,58,237,0.2)), #fdf8f6",
  ocean: "linear-gradient(180deg, rgba(14,165,233,0.24), rgba(30,58,138,0.2)), #f0f7ff",
  nebula:
    "radial-gradient(45% 45% at 75% 25%, rgba(236,72,153,0.24), transparent 70%), radial-gradient(50% 45% at 20% 75%, rgba(99,102,241,0.24), transparent 70%), #f8f7fc",
  dots: "radial-gradient(rgba(24,24,27,0.24) 1px, transparent 1.4px) 0 0 / 8px 8px, #f8fafc",
  grid: "linear-gradient(rgba(24,24,27,0.12) 1px, transparent 1px) 0 0 / 10px 10px, linear-gradient(90deg, rgba(24,24,27,0.12) 1px, transparent 1px) 0 0 / 10px 10px, #f8fafc",
};

const tileCls = (active: boolean) =>
  cn(
    "flex min-h-[44px] flex-col items-start gap-1.5 rounded-lg border p-2.5 text-left transition-all",
    active
      ? "border-primary bg-primary/10 text-foreground ring-1 ring-primary"
      : "border-border/60 bg-background/50 text-muted-foreground hover:border-border hover:text-foreground",
  );

export function AppearanceSection() {
  const { t } = useTranslation();
  const { theme, setTheme } = useTheme();
  const [skin, setSkin] = useState<UiSkin>(() => readStoredSkin());
  const [motion, setMotion] = useState<MotionLevel>(() => readStoredMotion());
  const [userTheme, setUserTheme] = useState<UserThemeOverride>(() => readStoredUserTheme());
  const importRef = useRef<HTMLInputElement>(null);

  const updateUserTheme = (patch: Partial<UserThemeOverride>) => {
    const next = { ...userTheme, ...patch };
    setUserTheme(next);
    applyUserTheme(next);
  };

  const resetAll = () => {
    setUserTheme(DEFAULT_USER_THEME);
    applyUserTheme(DEFAULT_USER_THEME);
    setSkin("layered");
    applySkin("layered");
    setMotion("full");
    applyMotion("full");
    toast.success(t("appearance.resetDone"));
  };

  const exportPreset = () => {
    const payload = { ...userTheme, skin, motion, theme };
    const blob = new Blob([JSON.stringify(payload, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "rdpanel-appearance.json";
    a.click();
    URL.revokeObjectURL(url);
  };

  const handleImport = (file: File | undefined) => {
    if (!file) return;
    void file.text().then((raw) => {
      try {
        const parsed = JSON.parse(raw) as Partial<UserThemeOverride & { skin: UiSkin; motion: MotionLevel; theme: Theme }>;
        if (parsed.skin === "layered" || parsed.skin === "classic" || parsed.skin === "glass") {
          setSkin(parsed.skin);
          applySkin(parsed.skin);
        }
        if (parsed.motion === "full" || parsed.motion === "subtle" || parsed.motion === "off") {
          setMotion(parsed.motion);
          applyMotion(parsed.motion);
        }
        if (parsed.theme === "light" || parsed.theme === "dark" || parsed.theme === "system") {
          setTheme(parsed.theme);
        }
        updateUserTheme({
          palette: typeof parsed.palette === "string" || parsed.palette === null ? parsed.palette : userTheme.palette,
          accent: typeof parsed.accent === "string" || parsed.accent === null ? parsed.accent : userTheme.accent,
          surface: parsed.surface === "flat" || parsed.surface === "strong" ? parsed.surface : "subtle",
          radius: parsed.radius && parsed.radius in RADII_VALUES ? parsed.radius : "default",
          backdrop: parsed.backdrop ?? "none",
          glass: typeof parsed.glass === "number" ? Math.min(100, Math.max(50, parsed.glass)) : 85,
        });
        toast.success(t("appearance.importDone"));
      } catch {
        toast.error(t("appearance.importFailed"));
      }
    });
  };

  const isDark =
    theme === "dark" ||
    (theme === "system" && typeof window !== "undefined" && window.matchMedia("(prefers-color-scheme: dark)").matches);
  const palettesForMode = KIT_PALETTES.filter((p) => p.dark === isDark);
  const backdropPreviews = isDark ? BACKDROP_PREVIEWS_DARK : BACKDROP_PREVIEWS_LIGHT;
  const isCustomAccent = !!userTheme.accent && userTheme.accent !== "mono" && !KIT_ACCENTS.some((a) => a.hex === userTheme.accent);

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 gap-2.5">
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg bg-muted/35 p-3">
          <div className="min-w-0 flex-1">
            <p className="text-sm font-medium">{t("appearance.themeLabel")}</p>
            <p className="text-xs text-muted-foreground">{t("appearance.themeHint")}</p>
          </div>
          <Segmented
            aria-label={t("appearance.themeLabel")}
            value={theme}
            onChange={(v) => setTheme(v as Theme)}
            options={(["light", "dark", "system"] as const).map((k) => ({
              value: k,
              label: t(`theme.${k}`),
            }))}
          />
        </div>
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg bg-muted/35 p-3">
          <div className="min-w-0 flex-1">
            <p className="text-sm font-medium">{t("appearance.skinLabel")}</p>
            <p className="text-xs text-muted-foreground">{t("appearance.skinHint")}</p>
          </div>
          <Segmented
            aria-label={t("appearance.skinLabel")}
            value={skin}
            onChange={(v) => {
              const next = v as UiSkin;
              setSkin(next);
              applySkin(next);
            }}
            options={(["layered", "classic", "glass"] as const).map((k) => ({
              value: k,
              label: t(`appearance.skins.${k}`),
            }))}
          />
        </div>
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg bg-muted/35 p-3">
          <div className="min-w-0 flex-1">
            <p className="text-sm font-medium">{t("appearance.motionLabel")}</p>
            <p className="text-xs text-muted-foreground">{t("appearance.motionHint")}</p>
          </div>
          <Segmented
            aria-label={t("appearance.motionLabel")}
            value={motion}
            onChange={(v) => {
              const next = v as MotionLevel;
              setMotion(next);
              applyMotion(next);
            }}
            options={(["full", "subtle", "off"] as const).map((k) => ({
              value: k,
              label: t(`appearance.motions.${k}`),
            }))}
          />
        </div>
      </div>

      {/* Theme tiles (3-stripe preview like kemono-download-button) */}
      <div className="space-y-2.5 rounded-lg bg-muted/35 p-3">
        <div>
          <p className="text-sm font-medium">{t("appearance.paletteLabel")}</p>
          <p className="text-xs text-muted-foreground">{t("appearance.paletteHint")}</p>
        </div>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
          <button type="button" onClick={() => updateUserTheme({ palette: null })} className={tileCls(!userTheme.palette)}>
            <span className="flex h-7 w-full overflow-hidden rounded border border-border/60">
              <span className="h-full w-1/3 bg-background" />
              <span className="h-full w-1/3 bg-card" />
              <span className="h-full w-1/3 bg-primary" />
            </span>
            <span className="w-full truncate text-xs font-medium">{t("appearance.panelDefault")}</span>
          </button>
          {palettesForMode.map((p) => (
            <button
              key={p.id}
              type="button"
              onClick={() => {
                updateUserTheme({ palette: p.id });
                setTheme(p.dark ? "dark" : "light");
              }}
              className={tileCls(userTheme.palette === p.id)}
            >
              <span className="flex h-7 w-full overflow-hidden rounded border border-border/70">
                <span className="h-full w-2/5" style={{ backgroundColor: p.bg }} />
                <span className="h-full w-2/5" style={{ backgroundColor: p.surface }} />
                <span className="h-full w-1/5" style={{ backgroundColor: p.accent }} />
              </span>
              <span className="w-full truncate text-xs font-medium">{p.label}</span>
            </button>
          ))}
        </div>
      </div>

      {/* Accent colour tiles */}
      <div className="space-y-2.5 rounded-lg bg-muted/35 p-3">
        <p className="text-sm font-medium">{t("appearance.accentLabel")}</p>
        <div className="grid grid-cols-3 gap-2 sm:grid-cols-5">
          <button type="button" onClick={() => updateUserTheme({ accent: null })} className={tileCls(!userTheme.accent)}>
            <span className="mx-auto flex h-5 w-5 items-center justify-center rounded-full border border-border bg-gradient-to-tr from-background to-foreground" />
            <span className="w-full truncate text-center text-xs">{t("appearance.fromTheme")}</span>
          </button>
          <button type="button" onClick={() => updateUserTheme({ accent: "mono" })} className={tileCls(userTheme.accent === "mono")}>
            <span className="mx-auto h-5 w-5 rounded-full border border-border bg-gradient-to-r from-zinc-900 to-zinc-100" />
            <span className="w-full truncate text-center text-xs">{t("appearance.monoAccent")}</span>
          </button>
          {KIT_ACCENTS.map((a) => (
            <button
              key={a.id}
              type="button"
              onClick={() => updateUserTheme({ accent: a.hex })}
              className={tileCls(userTheme.accent === a.hex)}
            >
              <span className="mx-auto h-5 w-5 rounded-full border border-foreground/15" style={{ backgroundColor: a.hex }} />
              <span className="w-full truncate text-center text-xs">{t(`appearance.accents.${a.id}`)}</span>
            </button>
          ))}
          <label className={cn(tileCls(isCustomAccent), "cursor-pointer")}>
            <input
              type="color"
              aria-label={t("appearance.customAccent")}
              className="sr-only"
              value={isHexColor(userTheme.accent) ? userTheme.accent : "#6366f1"}
              onChange={(e) => updateUserTheme({ accent: e.target.value.toLowerCase() })}
            />
            <span
              className="mx-auto h-5 w-5 rounded-full border border-foreground/15"
              style={{ backgroundColor: isHexColor(userTheme.accent) ? userTheme.accent : "#6366f1" }}
            />
            <span className="w-full truncate text-center text-xs">{t("appearance.customAccent")}</span>
          </label>
        </div>
      </div>

      {/* Surfaces & Corners */}
      <div className="grid grid-cols-1 gap-3">
        <div className="space-y-2.5 rounded-lg bg-muted/35 p-3">
          <p className="text-sm font-medium">{t("appearance.surfaceLabel")}</p>
          <div className="grid grid-cols-3 gap-2">
            {(["flat", "subtle", "strong"] as SurfaceContrast[]).map((s) => (
              <button key={s} type="button" onClick={() => updateUserTheme({ surface: s })} className={tileCls(userTheme.surface === s)}>
                <span className="flex h-7 w-full items-center gap-1 rounded border border-border/60 bg-background p-1">
                  <span
                    className={cn(
                      "h-full flex-1 rounded-sm border",
                      s === "flat" ? "border-border/50 bg-transparent" : s === "subtle" ? "border-border/60 bg-card" : "border-foreground/30 bg-card shadow-sm",
                    )}
                  />
                  <span
                    className={cn(
                      "h-full flex-1 rounded-sm border",
                      s === "flat" ? "border-border/50 bg-transparent" : s === "subtle" ? "border-border/60 bg-card" : "border-foreground/30 bg-card shadow-sm",
                    )}
                  />
                </span>
                <span className="w-full truncate text-xs font-medium">{t(`appearance.surfaces.${s}`)}</span>
              </button>
            ))}
          </div>
        </div>

        <div className="space-y-2.5 rounded-lg bg-muted/35 p-3">
          <p className="text-sm font-medium">{t("appearance.radiusLabel")}</p>
          <div className="grid grid-cols-3 gap-2 sm:grid-cols-5">
            {(["sharp", "small", "default", "rounded", "softer"] as RadiusPreset[]).map((r) => (
              <button key={r} type="button" onClick={() => updateUserTheme({ radius: r })} className={tileCls(userTheme.radius === r)}>
                <span
                  className="mx-auto h-5 w-5 border border-foreground/40 bg-foreground/20"
                  style={{ borderRadius: RADII_VALUES[r] }}
                />
                <span className="w-full truncate text-center text-[11px]">{t(`appearance.radii.${r}`)}</span>
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Backdrop & Card Opacity */}
      <div className="space-y-3 rounded-lg bg-muted/35 p-3">
        <div>
          <p className="text-sm font-medium">{t("appearance.backdropLabel")}</p>
          <p className="text-xs text-muted-foreground">{t("appearance.backdropHint")}</p>
        </div>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
          {(["none", "aurora", "sunset", "ocean", "nebula", "dots", "grid"] as BackdropKind[]).map((b) => (
            <button key={b} type="button" onClick={() => updateUserTheme({ backdrop: b })} className={tileCls(userTheme.backdrop === b)}>
              <span className="h-7 w-full rounded border border-border/70" style={{ background: backdropPreviews[b] }} />
              <span className="w-full truncate text-xs font-medium">{t(`appearance.backdrops.${b}`)}</span>
            </button>
          ))}
        </div>
        {userTheme.backdrop !== "none" && (
          <div className="flex flex-wrap items-center gap-3 pt-1">
            <label htmlFor="rdp-card-opacity" className="text-xs font-medium text-muted-foreground">
              {t("appearance.cardOpacity")}
            </label>
            <input
              id="rdp-card-opacity"
              type="range"
              min={50}
              max={100}
              step={5}
              value={userTheme.glass}
              onChange={(e) => updateUserTheme({ glass: Number(e.target.value) })}
              className="h-6 flex-1 cursor-pointer accent-primary"
            />
            <span className="w-10 text-right font-mono text-xs">{userTheme.glass}%</span>
          </div>
        )}
      </div>

      {/* Export / Import / Reset */}
      <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
        <div className="flex flex-wrap gap-2">
          <Button type="button" size="sm" variant="outline" onClick={exportPreset}>
            <Download />
            {t("appearance.export")}
          </Button>
          <Button type="button" size="sm" variant="outline" onClick={() => importRef.current?.click()}>
            <Upload />
            {t("appearance.import")}
          </Button>
          <input
            ref={importRef}
            type="file"
            accept="application/json,.json"
            className="hidden"
            onChange={(e) => {
              handleImport(e.target.files?.[0]);
              e.target.value = "";
            }}
          />
        </div>
        <Button type="button" size="sm" variant="ghost" onClick={resetAll}>
          <RotateCcw />
          {t("appearance.resetDefault")}
        </Button>
      </div>
    </div>
  );
}
