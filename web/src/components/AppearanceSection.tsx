import { useState } from "react";
import { useTranslation } from "react-i18next";

import { Segmented } from "@/components/ui/misc";
import { applyMotion, applySkin, readStoredMotion, readStoredSkin, type MotionLevel, type Theme, type UiSkin } from "@/lib/theme";
import { useTheme } from "@/lib/theme-provider";

export function AppearanceSection() {
  const { t } = useTranslation();
  const { theme, setTheme } = useTheme();
  const [skin, setSkin] = useState<UiSkin>(() => readStoredSkin());
  const [motion, setMotion] = useState<MotionLevel>(() => readStoredMotion());

  return (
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
  );
}
