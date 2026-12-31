// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import * as ui from "@octarq/plugin-sdk";
import { api } from "../../api";
import { renderWithProviders } from "../../test/render";
import { parseUA, SecuritySettings } from "./security";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("parseUA", () => {
  const osCases: Array<[string, string, string]> = [
    [
      "classifies an iPhone as iOS, not macOS",
      "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
      "iOS",
    ],
    [
      "classifies an iPad as iOS, not macOS",
      "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
      "iOS",
    ],
    [
      "classifies Android as Android, not Linux",
      "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
      "Android",
    ],
    [
      "keeps a real desktop macOS as macOS",
      "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
      "macOS",
    ],
    [
      "keeps a real desktop Linux as Linux",
      "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
      "Linux",
    ],
  ];

  it.each(osCases)("%s", (_, ua, expected) => {
    expect(parseUA(ua).os).toBe(expected);
  });

  it("classifies Edge as Microsoft Edge, not Chrome", () => {
    const ua =
      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0";
    expect(parseUA(ua).browser).toBe("Microsoft Edge");
  });

  it("classifies Safari as Safari and Chrome as Chrome", () => {
    const safari =
      "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15";
    const chrome =
      "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36";
    expect(parseUA(safari).browser).toBe("Safari");
    expect(parseUA(chrome).browser).toBe("Chrome");
  });

  it("marks an empty UA as uaUnknown", () => {
    expect(parseUA("").browserKey).toBe("uaUnknown");
    expect(parseUA("").os).toBe("");
  });

  it("marks an unrecognized UA as uaBrowser", () => {
    const ua = "SomeRandomClient/1.0";
    expect(parseUA(ua).browserKey).toBe("uaBrowser");
    expect(parseUA(ua).browser).toBeUndefined();
  });
});

describe("SecuritySettings 2FA disable panel", () => {
  function mockEnabled2FA() {
    vi.spyOn(api, "twoFAStatus").mockResolvedValue({ enabled: true });
    vi.spyOn(api, "authConfig").mockResolvedValue({ googleEnabled: false, githubEnabled: false } as any);
    vi.spyOn(api, "sessions").mockResolvedValue([]);
    vi.spyOn(api, "identities").mockResolvedValue([]);
    global.fetch = vi.fn(async () => ({
      ok: true,
      json: async () => [],
    } as Response)) as unknown as typeof fetch;
  }

  it("collapses disable instructions and code input by default until toggled", async () => {
    mockEnabled2FA();
    renderWithProviders(<SecuritySettings />);

    const toggle = await screen.findByRole("button", { name: "Disable 2FA" });
    expect(toggle).toBeTruthy();
    expect(screen.queryByText("Required for password sign-in.")).toBeNull();
    expect(screen.queryByText("Enter an authenticator code or recovery code, and confirm your password.")).toBeNull();
    expect(screen.queryByPlaceholderText("123456 or recovery code")).toBeNull();

    fireEvent.click(toggle);

    expect(screen.getByText("Required for password sign-in.")).toBeTruthy();
    expect(screen.getByText("Enter an authenticator code or recovery code, and confirm your password.")).toBeTruthy();
    const input = screen.getByPlaceholderText("123456 or recovery code") as HTMLInputElement;
    fireEvent.change(input, { target: { value: "654321" } });

    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByPlaceholderText("123456 or recovery code")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Disable 2FA" }));
    expect((screen.getByPlaceholderText("123456 or recovery code") as HTMLInputElement).value).toBe("");
  });

  it("disables 2FA after entering code and confirming password, then collapses panel", async () => {
    mockEnabled2FA();
    const confirmSpy = vi.spyOn(ui, "confirmPassword").mockResolvedValue("secret-pw");
    const disableSpy = vi.spyOn(api, "twoFADisable").mockResolvedValue({ ok: true } as any);

    renderWithProviders(<SecuritySettings />);
    fireEvent.click(await screen.findByRole("button", { name: "Disable 2FA" }));

    fireEvent.change(screen.getByPlaceholderText("123456 or recovery code"), { target: { value: "123456" } });
    fireEvent.click(screen.getByRole("button", { name: "Disable 2FA" }));

    await waitFor(() => {
      expect(confirmSpy).toHaveBeenCalledOnce();
      expect(disableSpy).toHaveBeenCalledWith({ code: "123456", password: "secret-pw" });
      expect(screen.queryByPlaceholderText("123456 or recovery code")).toBeNull();
    });
  });
});
