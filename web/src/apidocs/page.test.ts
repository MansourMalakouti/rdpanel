import { afterEach, describe, expect, it, vi } from "vitest";

import { SUPPORTED_LANGUAGES } from "@/i18n/languages";

import { csrfBeforeRequest, docsLanguage, docsStrings, mountApiDocs, readCookie, relaxCsrfParam } from "./page";

const sources = import.meta.glob<string>(["/src/**/*.{ts,tsx}", "!/src/apidocs/**"], {
  query: "?raw",
  import: "default",
  eager: true,
});

afterEach(() => {
  document.body.innerHTML = "";
  localStorage.clear();
  vi.unstubAllGlobals();
});

describe("api docs page", () => {
  it("keeps Scalar out of the SPA bundle (only the api-docs entry imports it)", () => {
    expect(sources["/src/main.tsx"]).toBeDefined();
    const offenders = Object.entries(sources)
      .filter(([, src]) => src.includes("@scalar/api-reference") || src.includes("swagger-ui"))
      .map(([p]) => p);
    expect(offenders).toEqual([]);
  });

  it("mounts Scalar with the fetched spec and the panel chrome", async () => {
    document.body.innerHTML = `<main id="apidocs-root"></main>`;
    localStorage.setItem("rdpanel-lang", "ru");
    localStorage.setItem("rdpanel-theme", "dark");
    const spec = { openapi: "3.1.0", components: { parameters: { CsrfHeader: { name: "X-CSRF-Token", in: "header", required: true } } } };
    const fetchMock = vi.fn((url: string) => Promise.resolve(new Response(url === "openapi.json" ? JSON.stringify(spec) : "{}")));
    vi.stubGlobal("fetch", fetchMock);
    const createRef = vi.fn(() => ({}));

    await mountApiDocs(createRef);

    expect(createRef).toHaveBeenCalledTimes(1);
    const [el, opts] = createRef.mock.calls[0] as unknown as [HTMLElement, Record<string, unknown>];
    expect(el).toBe(document.getElementById("apidocs-root"));
    expect(opts.content).toMatchObject({ components: { parameters: { CsrfHeader: { required: false } } } });
    expect(opts.darkMode).toBe(true);
    expect(opts.withDefaultFonts).toBe(false);
    expect(typeof opts.onBeforeRequest).toBe("function");
    expect(document.title).toBe("Документация API · RD Panel");
    expect(document.documentElement.lang).toBe("ru");
    expect(document.documentElement.classList.contains("dark")).toBe(true);
    expect(fetchMock).toHaveBeenCalledWith("admin/auth/csrf", { credentials: "same-origin" });
  });

  it("shows an error instead of Scalar when the spec cannot be loaded", async () => {
    document.body.innerHTML = `<main id="apidocs-root"></main>`;
    vi.stubGlobal("fetch", vi.fn(() => Promise.resolve(new Response("", { status: 401 }))));
    const createRef = vi.fn();
    await mountApiDocs(createRef);
    expect(createRef).not.toHaveBeenCalled();
    expect(document.getElementById("apidocs-root")?.textContent).toContain("/api/v1/openapi.json");
  });

  it("relaxes only the CSRF header parameter", () => {
    const spec = relaxCsrfParam(
      { components: { parameters: { C: { name: "X-CSRF-Token", in: "header", required: true }, P: { name: "page", in: "query", required: true } } } },
      "auto",
    );
    expect(spec.components?.parameters?.C).toMatchObject({ required: false, description: "auto" });
    expect(spec.components?.parameters?.P?.required).toBe(true);
  });

  it("adds X-CSRF-Token from the rdpanel_csrf cookie to non-GET requests only", () => {
    const cookie = "a=1; rdpanel_csrf=tok%3D1; b=2";
    expect(readCookie("rdpanel_csrf", cookie)).toBe("tok=1");
    const postHeaders = new Headers();
    csrfBeforeRequest({ requestBuilder: { method: "POST", headers: postHeaders } }, cookie);
    expect(postHeaders.get("X-CSRF-Token")).toBe("tok=1");
    const getHeaders = new Headers();
    csrfBeforeRequest({ requestBuilder: { method: "get", headers: getHeaders } }, cookie);
    expect(getHeaders.get("X-CSRF-Token")).toBeNull();
    const delHeaders: Record<string, string> = {};
    csrfBeforeRequest({ request: { method: "DELETE", headers: delHeaders } }, "x=1");
    expect(delHeaders).toEqual({});
  });

  it("picks the panel language", () => {
    expect(docsLanguage(null, "ru-RU")).toBe("ru");
    expect(docsLanguage("en", "ru-RU")).toBe("en");
    expect(docsLanguage(null, "zh-CN")).toBe("zh");
    expect(docsLanguage("zh", "en-US")).toBe("zh");
    expect(docsLanguage(null, "de")).toBe("de");
    expect(docsLanguage(null, "de-DE")).toBe("de");
    expect(docsLanguage("de", "ru-RU")).toBe("de");
    expect(docsLanguage(null, "qaa-ZZ")).toBe("en");
  });

  const files = import.meta.glob("../i18n/locales/*.json", { eager: true, import: "apiDocs" });
  it.each(SUPPORTED_LANGUAGES)("passes the %s request controls to Scalar", async (code) => {
    expect(docsLanguage(null, code)).toBe(code);
    const strings = docsStrings(code);
    expect(strings).toEqual(files["../i18n/locales/" + code + ".json"]);
    document.body.innerHTML = '<main id="apidocs-root"></main>';
    localStorage.setItem("rdpanel-lang", code);
    vi.stubGlobal("fetch", vi.fn(async () => new Response("{}")));
    const createRef = vi.fn();
    await mountApiDocs(createRef);
    expect(createRef.mock.calls[0]?.[1].localization).toMatchObject({
      locale: code === "zh" ? "zh-CN" : code,
      translations: {
        authentication: { title: strings.controls.authorize },
        operation: { testRequest: strings.controls.tryOut },
        apiClient: { addressBar: { send: strings.controls.execute }, header: { closeClient: strings.controls.cancel } },
      },
    });
  });

  it("falls back to English only for unknown languages", () => {
    expect(docsStrings("ru").title).not.toBe(docsStrings("en").title);
    expect(docsStrings("xx")).toEqual(docsStrings("en"));
  });
});
