import { createMemoryHistory } from "@tanstack/react-router";
import { describe, expect, it } from "vitest";

import { meQueryKey } from "@/api/auth";
import en from "@/i18n/locales/en.json";
import { createQueryClient } from "@/lib/query";
import { NAV, NAV_ITEMS, visibleSections } from "@/nav";
import { createAppRouter } from "@/router";

function lookup(key: string): unknown {
  return key.split(".").reduce<unknown>((o, k) => (o as Record<string, unknown> | undefined)?.[k], en);
}

describe("nav", () => {
  it("keeps Overview and My public to signed-in users and System admin-only", () => {
    const titles = visibleSections(false).map((s) => s.titleKey);
    expect(titles).toEqual(expect.arrayContaining(["nav.overview", "nav.my"]));
    expect(titles).not.toContain("nav.system");
    expect(visibleSections(true)).toEqual(NAV);
    expect(NAV.map((s) => s.titleKey)).toContain("nav.system");
  });

  describe.each(["user", "admin"] as const)("direct access as %s", (role) => {
    it.each(NAV.flatMap((section) => section.items))("matches sidebar visibility for $path", async ({ path }) => {
      const visible = visibleSections(role === "admin").some((s) => s.items.some((item) => item.path === path));
      const client = createQueryClient();
      client.setQueryData(meQueryKey, { user: { role } });
      const router = createAppRouter(client, createMemoryHistory({ initialEntries: [path] }));
      await router.load();
      expect(router.state.matches.at(-1)).toMatchObject({
        status: "success",
        fullPath: visible ? path : "/forbidden",
      });
    });
  });

  it("has unique paths and translated labels", () => {
    const paths = NAV_ITEMS.map((i) => i.path);
    expect(new Set(paths).size).toBe(paths.length);
    for (const item of NAV_ITEMS) {
      expect(typeof lookup(item.labelKey)).toBe("string");
    }
  });
});
