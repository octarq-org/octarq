// @vitest-environment happy-dom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { InstanceExitRedirect } from "./redirect";

function renderRedirect(entry: string, props: { base?: string; to?: string } = {}) {
  render(
    <MemoryRouter initialEntries={[entry]}>
      <Routes>
        <Route
          path="/settings/*"
          element={
            <Routes>
              <Route path="/instance/*" element={<InstanceExitRedirect {...props} />} />
              <Route path="/auth" element={<InstanceExitRedirect {...props} />} />
            </Routes>
          }
        />
      </Routes>
    </MemoryRouter>,
  );
}

describe("InstanceExitRedirect", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  const cases: Array<[string, string, { base?: string; to?: string }, string]> = [
    ["sends /settings/instance to the console root", "/settings/instance", {}, "/instance"],
    ["sends /settings/instance/auth to /instance/auth", "/settings/instance/auth", {}, "/instance/auth"],
    ["sends /settings/auth to /instance/auth via the explicit target", "/settings/auth", { to: "/instance/auth" }, "/instance/auth"],
  ];

  it.each(cases)("%s", async (_, entry, props, expected) => {
    const replace = vi.fn();
    Object.defineProperty(window, "location", { value: { replace }, writable: true });

    renderRedirect(entry, props);

    await waitFor(() => expect(replace).toHaveBeenCalledWith(expected));
  });
});
