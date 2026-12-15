import { Check } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { Segmented } from "@/components/ui/misc";
import {
  applyUserTheme,
  KIT_ACCENTS,
  KIT_PALETTES,
  readStoredUserTheme,
  type UserThemeOverride,
} from "@/lib/brand-theme";
import { applyMotion, applySkin, readStoredMotion, readStoredSkin, type MotionLevel, type Theme, type UiSkin } from "@/lib/theme";
import { useTheme } from "@/lib/theme-provider";
import { cn } from "@/lib/utils";

export function AppearanceSection() {
  const { t } = useTranslation();
  const { theme, setTheme } = useTheme();
  const [skin, setSkin] = useState<UiSkin>(() => readStoredSkin());
  const [motion, setMotion] = useState<MotionLevel>(() => readStoredMotion());
  const [userTheme, setUserTheme] = useState<UserThemeOverride>(() => readStoredUserTheme());

  const updateUserTheme = (patch: Partial<UserThemeOverride>) => {
    const next = { ...userTheme, ...patch };
    setUserTheme(next);
    applyUserTheme(next);
  };

  return (
    <div className="space-y-4">
      <div className="grid gap-4 md:grid-cols-3">
        <div className="space-y-2 rounded-lg bg-muted/35 p-3">
          <p className="text-sm font-medium">{t("appearance.themeLabel")}</p>
          <p className="text-xs text-muted-foreground">{t("appearance.themeHint")}</p>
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
        <div className="space-y-2 rounded-lg bg-muted/35 p-3">
          <p className="text-sm font-medium">{t("appearance.skinLabel")}</p>
          <p className="text-xs text-muted-foreground">{t("appearance.skinHint")}</p>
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
        <div className="space-y-2 rounded-lg bg-muted/35 p-3">
          <p className="text-sm font-medium">{t("appearance.motionLabel")}</p>
          <p className="text-xs text-muted-foreground">{t("appearance.motionHint")}</p>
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

      <div className="space-y-2.5 rounded-lg bg-muted/35 p-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <p className="text-sm font-medium">{t("appearance.paletteLabel")}</p>
            <p className="text-xs text-muted-foreground">{t("appearance.paletteHint")}</p>
          </div>
          {(userTheme.palette || userTheme.accent) && (
            <button
              type="button"
              className="text-xs text-primary hover:underline"
              onClick={() => updateUserTheme({ palette: null, accent: null })}
            >
              {t("appearance.resetDefault")}
            </button>
          )}
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            onClick={() => updateUserTheme({ palette: null })}
            className={cn(
              "inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium transition-colors",
              !userTheme.palette ? "border-primary bg-primary/10 text-foreground" : "border-border/60 bg-background/60 text-muted-foreground hover:text-foreground",
            )}
          >
            {t("appearance.panelDefault")}
          </button>
          {KIT_PALETTES.map((p) => {
            const active = userTheme.palette === p.id;
            return (
              <button
                key={p.id}
                type="button"
                onClick={() => {
                  updateUserTheme({ palette: p.id });
                  setTheme(p.dark ? "dark" : "light");
                }}
                className={cn(
                  "inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs font-medium transition-colors",
                  active ? "border-primary bg-primary/10 text-foreground" : "border-border/60 bg-background/60 text-muted-foreground hover:text-foreground",
                )}
              >
                <span className="inline-flex h-3 w-3 shrink-0 overflow-hidden rounded-full border border-white/20">
                  <span className="h-full w-1/2" style={{ backgroundColor: p.bg }} />
                  <span className="h-full w-1/2" style={{ backgroundColor: p.accent }} />
                </span>
                {p.label}
              </button>
            );
          })}
        </div>
      </div>

      <div className="space-y-2 rounded-lg bg-muted/35 p-3">
        <p className="text-sm font-medium">{t("appearance.accentLabel")}</p>
        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => updateUserTheme({ accent: null })}
            className={cn(
              "inline-flex h-7 items-center rounded-md border px-2.5 text-xs font-medium transition-colors",
              !userTheme.accent ? "border-primary bg-primary/10 text-foreground" : "border-border/60 bg-background/60 text-muted-foreground hover:text-foreground",
            )}
          >
            {t("appearance.panelDefault")}
          </button>
          {KIT_ACCENTS.map((a) => {
            const active = userTheme.accent === a.hex;
            return (
              <button
                key={a.id}
                type="button"
                aria-label={a.id}
                title={a.id}
                onClick={() => updateUserTheme({ accent: a.hex })}
                className={cn(
                  "inline-flex h-7 w-7 items-center justify-center rounded-full border transition-transform hover:scale-110",
                  active ? "ring-2 ring-foreground ring-offset-2 ring-offset-background" : "border-white/20",
                )}
                style={{ backgroundColor: a.hex }}
              >
                {active && <Check className="h-3.5 w-3.5 text-white drop-shadow" />}
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
}
