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

function Trigger402() {
  const gate = usePluginGate();
  useEffect(() => {
    gate.degrade(402);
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

    expect(screen.getByTestId("octarq-gate-disabled").textContent).toContain("Plugin disabled");
    expect(screen.queryByText("Not part of this build")).toBeNull();
  });

  it("(b) renders PluginUnavailable for 404 degrade", async () => {
    renderGate(true, new Set<string>(), <Trigger404 />);

    await waitFor(() => {
      expect(screen.getByTestId("octarq-gate-unavailable").textContent).toContain("Not part of this build");
    });
    expect(screen.queryByText("Plugin disabled")).toBeNull();
    expect(screen.queryByText(/This is a/)).toBeNull();
  });

  it("(c) renders PluginDisabled for a 404 degrade on a disabled plugin", async () => {
    renderGate(false, new Set<string>(["test-plugin"]), <Trigger404 />);

    await waitFor(() => {
      expect(screen.getByTestId("octarq-gate-disabled")).not.toBeNull();
    });
    expect(screen.queryByText("Not part of this build")).toBeNull();
  });

  it("(d) renders the unlicensed gate for a 402 degrade", async () => {
    renderGate(true, new Set<string>(), <Trigger402 />);

    await waitFor(() => {
      expect(screen.getByTestId("octarq-gate-unlicensed").textContent).toContain("This feature is part of the Pro plan.");
    });
    expect(screen.queryByTestId("octarq-gate-unavailable")).toBeNull();
  });

  it("(d2) renders the Elite tier copy for an elite route 402 degrade", async () => {
    const eliteRoute: UIRoute = {
      ...dummyRoute,
      requiredTier: "elite",
    };
    renderWithProviders(
      <PluginGateContext.Provider value={{ loaded: true, disabledPlugins: new Set<string>(), disabledPaths: new Set<string>() } as any}>
        <PluginGate plugin={dummyPlugin} route={eliteRoute}>
          <Trigger402 />
        </PluginGate>
      </PluginGateContext.Provider>,
      { router: true },
    );

    await waitFor(() => {
      expect(screen.getByTestId("octarq-gate-unlicensed").textContent).toContain("This feature is part of the Elite plan.");
    });
  });

  it("(e) renders LoadFailure instead of PluginUnavailable for a 500 degrade", async () => {
    function Trigger500() {
      const gate = usePluginGate();
      useEffect(() => {
        gate.degrade(500);
      }, [gate]);
      return null;
    }

    renderGate(true, new Set<string>(), <Trigger500 />);

    await waitFor(() => {
      expect(screen.getByRole("button", { name: /retry/i })).not.toBeNull();
    });
    expect(screen.queryByTestId("octarq-gate-unavailable")).toBeNull();
    expect(screen.queryByText("Not part of this build")).toBeNull();
  });

  it("(f) renders retryable LoadFailure when a child throws without status and recovers on retry", async () => {
    let shouldThrow = true;
    function FlakyChild() {
      if (shouldThrow) {
        throw new Error("render boom");
      }
      return <div>Recovered content</div>;
    }

    const consoleError = console.error;
    console.error = () => {};
    try {
      renderGate(true, new Set<string>(), <FlakyChild />);

      const retry = await screen.findByRole("button", { name: /retry/i });
      expect(screen.queryByTestId("octarq-gate-unavailable")).toBeNull();
      expect(screen.queryByText("Not part of this build")).toBeNull();
      expect(screen.getByText("render boom")).not.toBeNull();

      shouldThrow = false;
      retry.click();

      await waitFor(() => {
        expect(screen.getByText("Recovered content")).not.toBeNull();
      });
    } finally {
      console.error = consoleError;
    }
  });
});
