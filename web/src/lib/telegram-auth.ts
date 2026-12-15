import type { TelegramAuthInput } from "@/api/auth";

const TELEGRAM_ORIGIN = "https://oauth.telegram.org";

function isTelegramAuthInput(v: unknown): v is TelegramAuthInput {
  if (!v || typeof v !== "object") return false;
  const o = v as Record<string, unknown>;
  return typeof o.id === "number" && typeof o.auth_date === "number" && typeof o.hash === "string" && o.hash.length > 0;
}

/**
 * Parses a `#tgAuthResult=<base64>` URL hash left by Telegram Login Widget redirect fallback.
 */
export function parseTelegramAuthHash(hash: string): TelegramAuthInput | null {
  const m = /(?:^#|&)tgAuthResult=([^&]+)/.exec(hash);
  if (!m?.[1]) return null;
  try {
    const b64 = m[1].replace(/-/g, "+").replace(/_/g, "/");
    const padded = b64 + "=".repeat((4 - (b64.length % 4)) % 4);
    const bin = atob(padded);
    const bytes = Uint8Array.from(bin, (c) => c.charCodeAt(0));
    const json = new TextDecoder().decode(bytes);
    const parsed: unknown = JSON.parse(json);
    return isTelegramAuthInput(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

/** Removes `#tgAuthResult=...` from the current URL without reloading. */
export function clearTelegramAuthHash() {
  if (!window.location.hash.includes("tgAuthResult=")) return;
  window.history.replaceState(null, "", window.location.pathname + window.location.search);
}

/**
 * Opens Telegram OAuth in a centered popup and resolves with the auth payload,
 * or `null` if the user closed the popup before completing sign-in.
 */
export function openTelegramAuthPopup(botId: string): Promise<TelegramAuthInput | null> {
  const width = 550;
  const height = 470;
  const left = Math.max(0, Math.round(window.screenX + (window.outerWidth - width) / 2));
  const top = Math.max(0, Math.round(window.screenY + (window.outerHeight - height) / 2));
  const url =
    `${TELEGRAM_ORIGIN}/auth?bot_id=${encodeURIComponent(botId)}` +
    `&origin=${encodeURIComponent(window.location.origin)}` +
    `&request_access=write` +
    `&return_to=${encodeURIComponent(window.location.href)}`;

  const popup = window.open(url, "telegram_oauth", `width=${width},height=${height},left=${left},top=${top},status=0,location=0,menubar=0,toolbar=0`);
  if (!popup) {
    return Promise.reject(new Error("popup_blocked"));
  }

  return new Promise((resolve) => {
    let settled = false;
    const cleanup = () => {
      window.removeEventListener("message", onMessage);
      window.clearInterval(timer);
    };
    const finish = (result: TelegramAuthInput | null) => {
      if (settled) return;
      settled = true;
      cleanup();
      try {
        if (!popup.closed) popup.close();
      } catch {
        // ignore cross-origin close errors
      }
      resolve(result);
    };

    const onMessage = (event: MessageEvent) => {
      if (event.origin !== TELEGRAM_ORIGIN) return;
      let data: unknown = event.data;
      if (typeof data === "string") {
        try {
          data = JSON.parse(data);
        } catch {
          return;
        }
      }
      if (!data || typeof data !== "object") return;
      const msg = data as { event?: unknown; result?: unknown };
      if (msg.event === "auth_result" && isTelegramAuthInput(msg.result)) {
        finish(msg.result);
      }
    };

    window.addEventListener("message", onMessage);
    const timer = window.setInterval(() => {
      if (popup.closed) finish(null);
    }, 300);
  });
}
