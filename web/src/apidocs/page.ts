/**
 * Standalone Scalar API Reference page served by the backend at /api/v1/docs
 * (web/api-docs.html, a separate Vite entry: nothing here lands in the SPA bundle).
 */
import { DEFAULT_LANGUAGE, htmlDir, htmlLang, type Language, matchLanguage } from "@/i18n/languages";
import { apiDocs as enStrings } from "@/i18n/locales/en.json";
import { applyTheme, readStoredTheme } from "@/lib/theme";

export type DocsStrings = typeof enStrings;

/** Panel language: the stored choice (i18next key), else the browser language. */
export function docsLanguage(stored: string | null, navigatorLang: string): Language {
  return matchLanguage(stored, navigatorLang);
}

// Only the apiDocs section of every locale (a few lines each) lands in this bundle.
const strings = import.meta.glob<DocsStrings>("../i18n/locales/*.json", { eager: true, import: "apiDocs" });

export function docsStrings(lang: Language): DocsStrings {
  return strings[`../i18n/locales/${lang}.json`] ?? strings[`../i18n/locales/${DEFAULT_LANGUAGE}.json`] ?? enStrings;
}

export function readCookie(name: string, cookie: string = document.cookie): string | null {
  for (const part of cookie.split(";")) {
    const [k, ...v] = part.trim().split("=");
    if (k === name) return decodeURIComponent(v.join("="));
  }
  return null;
}

interface ScalarBeforeRequestInput {
  request?: { method?: string; headers?: Headers | Record<string, string> };
  requestBuilder?: { method?: string; headers?: Headers | Record<string, string> };
}

function setHeader(headers: Headers | Record<string, string> | undefined, name: string, value: string) {
  if (!headers) return;
  if (typeof (headers as Headers).set === "function") (headers as Headers).set(name, value);
  else (headers as Record<string, string>)[name] = value;
}

/** Adds the double-submit CSRF header (rdpanel_csrf cookie) to non-GET "Try it out" calls. */
export function csrfBeforeRequest({ request, requestBuilder }: ScalarBeforeRequestInput, cookie?: string) {
  const target = requestBuilder ?? request;
  if (!target) return;
  const method = (target.method ?? request?.method ?? "GET").toUpperCase();
  if (method === "GET" || method === "HEAD" || method === "OPTIONS") return;
  const token = readCookie("rdpanel_csrf", cookie);
  if (token) setHeader(target.headers, "X-CSRF-Token", token);
}

type Spec = { components?: { parameters?: Record<string, { in?: string; name?: string; required?: boolean; description?: string }> } };

/**
 * The contract marks X-CSRF-Token as a required header; the interceptor fills it, so
 * make it optional here or the client refuses to execute until it is typed in.
 */
export function relaxCsrfParam(spec: Spec, note: string): Spec {
  for (const p of Object.values(spec.components?.parameters ?? {})) {
    if (p.in === "header" && p.name?.toLowerCase() === "x-csrf-token") {
      p.required = false;
      p.description = note;
    }
  }
  return spec;
}

export type ApiReferenceFactory = (element: HTMLElement, configuration: Record<string, unknown>) => unknown;

function safeGet(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function injectSidebarBackLink(root: HTMLElement, backLabel: string, hint: string): boolean {
  if (root.querySelector(".apidocs-back-link")) return true;
  const sidebar = root.querySelector("aside, .sidebar");
  if (!sidebar) return false;
  const link = root.ownerDocument.createElement("a");
  link.id = "apidocs-back";
  link.href = "/";
  link.className = "apidocs-back-link";
  link.title = hint;
  link.textContent = `← ${backLabel}`;
  sidebar.prepend(link);
  return true;
}

/** Fills the page chrome, applies the panel theme and mounts Scalar API Reference. */
export async function mountApiDocs(createRef: ApiReferenceFactory, doc: Document = document) {
  applyTheme(readStoredTheme({ getItem: safeGet }));
  const lang = docsLanguage(safeGet("rdpanel-lang"), navigator.language);
  const s = docsStrings(lang);
  doc.documentElement.lang = htmlLang(lang);
  doc.documentElement.dir = htmlDir(lang);
  doc.title = `${s.title} · RD Panel`;

  // Make sure the CSRF cookie exists before the first "Try it out" (signed-in users).
  if (!readCookie("rdpanel_csrf")) void fetch("admin/auth/csrf", { credentials: "same-origin" }).catch(() => undefined);

  const root = doc.getElementById("apidocs-root");
  // Relative: /api/v1/docs → /api/v1/openapi.json, whatever host serves it.
  let spec: Spec;
  try {
    const res = await fetch("openapi.json", { credentials: "same-origin", headers: { Accept: "application/json" } });
    if (!res.ok) throw new Error(String(res.status));
    spec = (await res.json()) as Spec;
  } catch {
    if (root) root.textContent = s.loadFailed;
    return undefined;
  }
  if (!root) return undefined;
  if (typeof MutationObserver !== "undefined") {
    const obs = new MutationObserver(() => {
      if (injectSidebarBackLink(root, s.back, s.pageHint)) obs.disconnect();
    });
    obs.observe(root, { childList: true, subtree: true });
  }
  const isDark = doc.documentElement.classList.contains("dark");
  return createRef(root, {
    content: relaxCsrfParam(spec, s.csrfAuto),
    localization: {
      locale: lang === "zh" ? "zh-CN" : lang,
      direction: htmlDir(lang),
      // Use the panel's labels even for languages without a built-in Scalar dictionary.
      translations: {
        authentication: { title: s.controls.authorize, required: s.controls.authorize },
        operation: { test: s.controls.tryOut, testRequest: s.controls.tryOut },
        apiClient: {
          addressBar: { send: s.controls.execute, sendRequest: s.controls.execute },
          header: { closeClient: s.controls.cancel },
          responseLoadingOverlay: { cancel: s.controls.cancel },
        },
      },
    },
    theme: "default",
    darkMode: isDark,
    withDefaultFonts: false,
    hideClientButton: true,
    onBeforeRequest: (input: ScalarBeforeRequestInput) => csrfBeforeRequest(input),
  });
}
