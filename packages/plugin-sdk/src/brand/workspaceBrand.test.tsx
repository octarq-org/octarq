// @vitest-environment jsdom
import { cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { brandAccentStyle, EMPTY_WORKSPACE_BRAND, useWorkspaceBrand } from "./index";

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function Probe() {
  const { brand, loading, error } = useWorkspaceBrand();
  return (
    <div data-testid="state">{loading ? "loading" : error ? `error:${error}` : `${brand.appName}|${brand.logoUrl}|${brand.brandColor}|${brand.brandColor2}`}</div>
  );
}

describe("useWorkspaceBrand", () => {
  it("loads workspace brand tokens from the auth config and builds accent CSS variables", async () => {
    const fetchMock = vi.fn(async () => jsonResponse({
      appName: "Acme Portal",
      logoUrl: "https://cdn.example/acme.png",
      brandColor: "#AA3300",
      brandColor2: "#123ABC",
    }));
    vi.stubGlobal("fetch", fetchMock);
    const view = render(<Probe />);
    expect(view.getByTestId("state").textContent).toBe("loading");
    await waitFor(() => expect(view.getByTestId("state").textContent).toBe("Acme Portal|https://cdn.example/acme.png|#AA3300|#123ABC"));
    expect(fetchMock).toHaveBeenCalledWith("/api/auth/config", expect.objectContaining({ credentials: "include" }));
    expect(brandAccentStyle({ brandColor: "#AA3300", brandColor2: "#123ABC" })).toEqual({ "--primary": "#aa3300", "--accent-violet": "#123abc" });
    expect(brandAccentStyle({ brandColor: "#AA3300", brandColor2: "not-a-color" })).toEqual({ "--primary": "#aa3300", "--accent-violet": "#aa3300" });
    expect(brandAccentStyle({ brandColor: "javascript:alert(1)", brandColor2: "#123ABC" })).toEqual({});
  });

  it("falls back to empty brand and reports the failure when the config request fails", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => jsonResponse({ message: "down" }, 503)));
    const view = render(<Probe />);
    await waitFor(() => expect(view.getByTestId("state").textContent).toBe("error:HTTP 503"));
    expect(EMPTY_WORKSPACE_BRAND).toEqual({ appName: "octarq", logoUrl: "", brandColor: "", brandColor2: "" });
  });

  it("rejects malformed config payloads without throwing", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => jsonResponse(["unexpected"])));
    const view = render(<Probe />);
    await waitFor(() => expect(view.getByTestId("state").textContent).toBe("error:invalid brand response"));
  });
});
