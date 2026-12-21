import { describe, expect, it } from "vitest";

import { renderMarkdown, substituteVars } from "./Markdown";

describe("welcome text variables", () => {
  it("preserves unknown placeholders, including inherited properties", () => {
    const vars = Object.create({ inherited: "hidden" }) as Record<string, string>;
    for (const key of ["unknown", "inherited", ...Object.getOwnPropertyNames(Object.prototype)]) {
      const placeholder = "{{ " + key + " }}";
      expect(substituteVars(placeholder, vars)).toBe(placeholder);
    }
  });

  it("renders supplied values as literal text without recursive expansion", () => {
    for (const username of ["**admin**", "<b>user</b>", "[name](url)", "{{other}}", "A & B"]) {
      const element = document.createElement("div");
      element.innerHTML = renderMarkdown(substituteVars("Hello {{username}}", { username, other: "other" }));
      expect(element.textContent?.trim()).toBe("Hello " + username);
      expect(element.querySelector("p")?.childElementCount).toBe(0);
    }
  });
});
