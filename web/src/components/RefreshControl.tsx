import { RefreshCw } from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { cn } from "@/lib/utils";

export const REFRESH_INTERVALS = [0, 10_000, 30_000, 60_000] as const;
export type RefreshInterval = (typeof REFRESH_INTERVALS)[number];

const STORAGE_PREFIX = "rdpanel:auto-refresh:";

function isRefreshInterval(v: number): v is RefreshInterval {
  return (REFRESH_INTERVALS as readonly number[]).includes(v);
}

function readStoredInterval(storageKey: string, fallback: RefreshInterval): RefreshInterval {
  try {
    const raw = localStorage.getItem(STORAGE_PREFIX + storageKey);
    if (raw === null) return fallback;
    const parsed = Number(raw);
    return isRefreshInterval(parsed) ? parsed : fallback;
  } catch {
    return fallback;
  }
}

function writeStoredInterval(storageKey: string, value: RefreshInterval): void {
  try {
    localStorage.setItem(STORAGE_PREFIX + storageKey, String(value));
  } catch {
    /* storage unavailable */
  }
}

/** Persisted auto-refresh interval in milliseconds (`0` = off). */
export function useAutoRefresh(
  storageKey: string,
  defaultInterval: RefreshInterval = 0,
): [RefreshInterval, (next: RefreshInterval) => void] {
  const [interval, setIntervalState] = useState<RefreshInterval>(() => readStoredInterval(storageKey, defaultInterval));

  useEffect(() => {
    setIntervalState(readStoredInterval(storageKey, defaultInterval));
  }, [storageKey, defaultInterval]);

  const setInterval = (next: RefreshInterval) => {
    setIntervalState(next);
    writeStoredInterval(storageKey, next);
  };

  return [interval, setInterval];
}

export interface RefreshControlProps {
  onRefresh: () => void;
  isFetching?: boolean;
  /** Current auto-refresh interval in ms (`0` = off). When provided with `onIntervalChange`, renders the interval selector. */
  interval?: RefreshInterval;
  onIntervalChange?: (intervalMs: RefreshInterval) => void;
  className?: string;
}

export function RefreshControl({
  onRefresh,
  isFetching = false,
  interval,
  onIntervalChange,
  className,
}: RefreshControlProps) {
  const { t } = useTranslation();

  return (
    <div className={cn("inline-flex items-center gap-1.5", className)}>
      <Button
        type="button"
        variant="outline"
        size="sm"
        onClick={onRefresh}
        disabled={isFetching}
        aria-label={t("common.refresh")}
      >
        <RefreshCw className={cn(isFetching && "animate-spin")} />
        <span className="hidden sm:inline">{t("common.refresh")}</span>
      </Button>
      {interval !== undefined && onIntervalChange && (
        <Select value={String(interval)} onValueChange={(v) => onIntervalChange(Number(v) as RefreshInterval)}>
          <SelectTrigger
            className="h-8 w-auto min-w-[4.5rem] px-2.5 text-xs"
            aria-label={t("common.autoRefresh")}
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent align="end">
            {REFRESH_INTERVALS.map((ms) => (
              <SelectItem key={ms} value={String(ms)}>
                {ms === 0 ? t("common.autoRefreshOff") : t("common.autoRefreshSeconds", { seconds: ms / 1000 })}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      )}
    </div>
  );
}
