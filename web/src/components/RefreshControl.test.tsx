import { act, render, renderHook, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeAll, beforeEach, describe, expect, it, vi } from "vitest";

import { RefreshControl, useAutoRefresh } from "@/components/RefreshControl";
import { initI18n } from "@/i18n";

beforeAll(async () => {
  localStorage.setItem("rdpanel-lang", "en");
  await initI18n();
});

beforeEach(() => {
  localStorage.clear();
  vi.restoreAllMocks();
});

describe("RefreshControl", () => {
  it("calls onRefresh when clicked and omits selector when interval props are absent", async () => {
    const user = userEvent.setup();
    const onRefresh = vi.fn();
    render(<RefreshControl onRefresh={onRefresh} />);

    const btn = screen.getByRole("button", { name: "Refresh" });
    expect(btn).toBeEnabled();
    expect(screen.queryByRole("combobox", { name: "Auto-refresh" })).not.toBeInTheDocument();

    await user.click(btn);
    expect(onRefresh).toHaveBeenCalledTimes(1);
  });

  it("disables the button and spins the icon while isFetching is true", () => {
    const { container } = render(<RefreshControl onRefresh={() => undefined} isFetching />);

    const btn = screen.getByRole("button", { name: "Refresh" });
    expect(btn).toBeDisabled();
    expect(container.querySelector("svg")).toHaveClass("animate-spin");
  });

  it("renders the auto-refresh selector when interval and onIntervalChange are provided", () => {
    render(<RefreshControl onRefresh={() => undefined} interval={30_000} onIntervalChange={() => undefined} />);

    const trigger = screen.getByRole("combobox", { name: "Auto-refresh" });
    expect(trigger).toHaveTextContent("30s");
  });
});

describe("useAutoRefresh", () => {
  it("uses the default interval and persists updates to localStorage", () => {
    const { result } = renderHook(() => useAutoRefresh("devices", 30_000));
    expect(result.current[0]).toBe(30_000);

    act(() => {
      result.current[1](10_000);
    });
    expect(result.current[0]).toBe(10_000);
    expect(localStorage.getItem("rdpanel:auto-refresh:devices")).toBe("10000");
  });

  it("ignores invalid stored values and handles localStorage errors gracefully", () => {
    localStorage.setItem("rdpanel:auto-refresh:audit", "99999");
    const { result } = renderHook(() => useAutoRefresh("audit", 0));
    expect(result.current[0]).toBe(0);

    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("storage blocked");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("storage blocked");
    });

    const { result: blocked } = renderHook(() => useAutoRefresh("dashboard", 60_000));
    expect(blocked.current[0]).toBe(60_000);
    act(() => {
      blocked.current[1](0);
    });
    expect(blocked.current[0]).toBe(0);
  });

  it("loads the corresponding value when storageKey changes", () => {
    localStorage.setItem("rdpanel:auto-refresh:devices", "10000");
    localStorage.setItem("rdpanel:auto-refresh:my-devices", "60000");

    const { result, rerender } = renderHook(
      ({ key }: { key: string }) => useAutoRefresh(key, 30_000),
      { initialProps: { key: "devices" } },
    );
    expect(result.current[0]).toBe(10_000);

    rerender({ key: "my-devices" });
    expect(result.current[0]).toBe(60_000);
  });
});
