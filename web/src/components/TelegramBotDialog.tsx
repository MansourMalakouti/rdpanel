import { ExternalLink, Loader2, RefreshCw } from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";

import type { TelegramBotStart } from "@/api/auth";
import { QrCanvas } from "@/components/QrCanvas";
import { TelegramIcon } from "@/components/TelegramIcon";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";

type PollResult = { done: boolean; expired?: boolean };

export function TelegramBotDialog({
  open,
  onOpenChange,
  title,
  description,
  start,
  poll,
  onFallbackWidget,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description: string;
  start: () => Promise<TelegramBotStart>;
  poll: (challengeId: string) => Promise<PollResult>;
  onFallbackWidget?: () => void;
}) {
  const { t } = useTranslation();
  const [challenge, setChallenge] = useState<TelegramBotStart | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [expired, setExpired] = useState(false);
  const [retryKey, setRetryKey] = useState(0);

  useEffect(() => {
    if (!open) {
      setChallenge(null);
      setError(null);
      setExpired(false);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError(null);
    setExpired(false);
    void start()
      .then((res) => {
        if (!cancelled) setChallenge(res);
      })
      .catch((err) => {
        if (!cancelled) setError(err instanceof Error ? err.message : t("telegram.botStartError"));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, retryKey]);

  useEffect(() => {
    if (!open || !challenge || expired) return;
    let cancelled = false;
    const timer = window.setInterval(() => {
      void poll(challenge.challenge_id)
        .then((res) => {
          if (cancelled) return;
          if (res.done) {
            onOpenChange(false);
          } else if (res.expired) {
            setExpired(true);
          }
        })
        .catch(() => {
          // Keep polling unless user closes or challenge expires
        });
    }, 1500);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, challenge, expired]);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <TelegramIcon className="h-5 w-5 text-[#2AABEE]" />
            {title}
          </DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>

        <div className="flex flex-col items-center gap-4 py-2">
          {loading ? (
            <div className="flex h-48 w-48 items-center justify-center rounded-md border">
              <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
            </div>
          ) : error ? (
            <div className="w-full space-y-3 text-center">
              <p className="rounded-md border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive">{error}</p>
              <Button type="button" variant="outline" size="sm" onClick={() => setRetryKey((k) => k + 1)}>
                <RefreshCw />
                {t("telegram.botRetry")}
              </Button>
            </div>
          ) : expired ? (
            <div className="w-full space-y-3 text-center">
              <p className="text-sm text-muted-foreground">{t("telegram.botExpired")}</p>
              <Button type="button" variant="outline" size="sm" onClick={() => setRetryKey((k) => k + 1)}>
                <RefreshCw />
                {t("telegram.botRetry")}
              </Button>
            </div>
          ) : challenge ? (
            <>
              <QrCanvas value={challenge.bot_url} size={184} label={t("telegram.botQrLabel")} />
              <div className="flex w-full flex-col gap-2">
                <Button asChild className="w-full bg-[#2AABEE] text-white hover:bg-[#229ED9]">
                  <a href={challenge.tg_url}>
                    <TelegramIcon />
                    {t("telegram.openInApp", { bot: `@${challenge.bot_username}` })}
                  </a>
                </Button>
                <Button asChild variant="outline" size="sm" className="w-full">
                  <a href={challenge.bot_url} target="_blank" rel="noopener noreferrer">
                    <ExternalLink />
                    {t("telegram.openInWeb")}
                  </a>
                </Button>
              </div>
              <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
                {t("telegram.waitingConfirm")}
              </p>
            </>
          ) : null}

          {onFallbackWidget && (
            <button
              type="button"
              className="text-xs text-muted-foreground underline-offset-4 hover:underline"
              onClick={() => {
                onOpenChange(false);
                onFallbackWidget();
              }}
            >
              {t("telegram.useBrowserWidget")}
            </button>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
