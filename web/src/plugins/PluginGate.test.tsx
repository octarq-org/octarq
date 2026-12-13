// @vitest-environment happy-dom
import { describe, it, expect, afterEach } from "vitest";
import { screen, waitFor, cleanup } from "@testing-library/react";
import { PluginGate, PluginGateContext, usePluginGate } from "./PluginGate";
import type { UIPlugin, UIRoute } from "@octarq/plugin-sdk";
import { useEffect, lazy } from "react";
import { renderWithProviders } from "../test/render";

function Trigger404() {
  const gate = usePluginGate();
  useEffect(() => {
    gate.degrade(404);
  }, [gate]);
  return null;
}

const dummyPlugin: UIPlugin = {
  name: "test-plugin",
  routes: [],
  widgets: [],
};

const dummyRoute: UIRoute = {
  path: "/test",
  Component: lazy(async () => ({ default: () => <div>Test Route</div> })),
};

function renderGate(loaded: boolean, disabledPlugins: Set<string>, children: React.ReactNode) {
  return renderWithProviders(
    <PluginGateContext.Provider value={{ loaded, disabledPlugins, disabledPaths: new Set<string>() } as any}>
      <PluginGate plugin={dummyPlugin} route={dummyRoute}>
        {children}
      </PluginGate>
    </PluginGateContext.Provider>,
    { router: true },
  );
}

afterEach(() => {
  cleanup();
});

describe("PluginGate", () => {
  it("(a) renders PluginDisabled when disabledPlugins matches", () => {
    renderGate(true, new Set<string>(["test-plugin"]), <div>Content</div>);

    expect(screen.getByText("Plugin disabled")).not.toBeNull();
    expect(screen.queryByText("Not part of this build")).toBeNull();
  });

  it("(b) renders PluginUnavailable for 404 degrade", async () => {
    renderGate(true, new Set<string>(), <Trigger404 />);

    await waitFor(() => {
      expect(screen.getByText("Not part of this build")).not.toBeNull();
    });
    expect(screen.queryByText("Plugin disabled")).toBeNull();
  });

  it("(c) renders PluginDisabled for a 404 degrade on a disabled plugin", async () => {
    renderGate(false, new Set<string>(["test-plugin"]), <Trigger404 />);

    await waitFor(() => {
      expect(screen.getByText("Plugin disabled")).not.toBeNull();
    });
    expect(screen.queryByText("Not part of this build")).toBeNull();
  });
});
