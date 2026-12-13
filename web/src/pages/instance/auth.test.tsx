// @vitest-environment happy-dom
import { describe, expect, it, vi, afterEach } from "vitest";
import { screen, cleanup, waitFor, fireEvent } from "@testing-library/react";
import { api } from "../../api";
import * as ui from "@octarq/plugin-sdk";
import { AuthenticationSettings } from "./auth";
import { makeInstanceSettings } from "../../test/fixtures";
import { renderWithProviders } from "../../test/render";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const makeSettings = (overrides: Parameters<typeof makeInstanceSettings>[0] = {}) =>
  makeInstanceSettings({ appName: "Octarq", baseDomain: "", ...overrides });

function renderAuthSettings() {
  return renderWithProviders(<AuthenticationSettings />);
}

describe("AuthenticationSettings suite", () => {
  it("renders authentication settings with toggles and provider accordions", async () => {
    vi.spyOn(api, "instanceSettings").mockResolvedValue(
      makeSettings({
        allowRegistration: true,
        requireEmailVerification: false,
        googleClientId: "google-client-id-123",
        googleClientSecretSet: true,
      }),
    );

    renderAuthSettings();

    expect(await screen.findByText(/allow public sign-up/i)).toBeTruthy();
    expect(screen.getByText(/require email verification/i)).toBeTruthy();
    expect(screen.getByText(/email registration & password sign-in/i)).toBeTruthy();
    expect(screen.getByText("Google")).toBeTruthy();
    expect(screen.getByText("GitHub")).toBeTruthy();
  });

  it.each([
    ["toggles public sign-up setting", 0, { allowRegistration: true }, { allowRegistration: false }],
    ["toggles require email verification setting", 1, { requireEmailVerification: false }, { requireEmailVerification: true }],
  ])("%s", async (_, index, initial, expected) => {
    vi.spyOn(api, "instanceSettings").mockResolvedValue(makeSettings(initial));
    const updateSpy = vi.spyOn(api, "updateInstanceSettings").mockResolvedValue(makeSettings(expected));
    const toastSpy = vi.spyOn(ui.toast, "success");

    renderAuthSettings();

    const switches = await screen.findAllByRole("switch");
    fireEvent.click(switches[index]);

    await waitFor(() => {
      expect(updateSpy).toHaveBeenCalledWith(expected);
      expect(toastSpy).toHaveBeenCalled();
    });
  });

  it("configures and saves Google OAuth provider", async () => {
    vi.spyOn(api, "instanceSettings").mockResolvedValue(makeSettings({ googleClientId: "" }));
    const updateSpy = vi.spyOn(api, "updateInstanceSettings").mockResolvedValue(
      makeSettings({ googleClientId: "new-google-id", googleClientSecretSet: true }),
    );
    const toastSpy = vi.spyOn(ui.toast, "success");

    renderAuthSettings();

    const googleAccordionBtn = await screen.findByRole("button", { name: /google/i });
    fireEvent.click(googleAccordionBtn);

    const googleIdInput = screen.getByPlaceholderText("*.apps.googleusercontent.com");
    fireEvent.change(googleIdInput, { target: { value: "new-google-id" } });

    const googleSecretInput = screen.getByPlaceholderText("Secret value");
    fireEvent.change(googleSecretInput, { target: { value: "google-secret-value" } });

    const saveButtons = screen.getAllByRole("button", { name: /^save$/i });
    fireEvent.click(saveButtons[0]);

    await waitFor(() => {
      expect(updateSpy).toHaveBeenCalledWith({
        googleClientId: "new-google-id",
        googleClientSecret: "google-secret-value",
      });
      expect(toastSpy).toHaveBeenCalled();
    });
  });

  it("clears Google client secret after confirmation", async () => {
    vi.spyOn(api, "instanceSettings").mockResolvedValue(
      makeSettings({ googleClientId: "google-id", googleClientSecretSet: true }),
    );
    const confirmSpy = vi.spyOn(ui, "confirmDialog").mockResolvedValue(true);
    const updateSpy = vi.spyOn(api, "updateInstanceSettings").mockResolvedValue(
      makeSettings({ googleClientId: "google-id", googleClientSecretSet: false }),
    );
    const toastSpy = vi.spyOn(ui.toast, "success");

    renderAuthSettings();

    const googleAccordionBtn = await screen.findByRole("button", { name: /google/i });
    fireEvent.click(googleAccordionBtn);

    const clearBtn = screen.getByRole("button", { name: /clear/i });
    fireEvent.click(clearBtn);

    await waitFor(() => {
      expect(confirmSpy).toHaveBeenCalled();
      expect(updateSpy).toHaveBeenCalledWith({ googleClientSecret: "" });
      expect(toastSpy).toHaveBeenCalled();
    });
  });
});
