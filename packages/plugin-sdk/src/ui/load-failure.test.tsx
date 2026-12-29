import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nProvider } from "../i18n";
import { AccessDenied, LoadFailure, RouteGateCard } from "./load-failure";

const resources = {
  en: {
    proTable: {
      errorTitle: "Failed to load data",
      retry: "Retry",
    },
    uiCommon: {
      lockedIntro: "This is a {{tier}} feature.",
      upgradeTo: "Upgrade to {{tier}}",
      comparePlans: "Compare plans",
      notAvailable: "{{feature}} is not available.",
      accessDeniedTitle: "Access denied",
      accessDeniedBody: "You don’t have permission to view this page.",
      accessDeniedLink: "Open Settings → Members",
      routeUnavailableTitle: "Not part of this build",
      routeUnavailableBody: "This installation does not include this plugin.",
      pluginDisabledTitle: "Plugin disabled",
      pluginDisabledBody: "This plugin is disabled in this workspace. Ask a workspace owner or admin to enable it.",
      pluginDisabledAdminBody: "This plugin is disabled in this workspace.",
      pluginDisabledAdminLink: "Open Settings → Features",
      pluginId: "Plugin",
      errStatus500: "The server encountered an error. Refresh the page or try again.",
    },
  },
};

function renderWithI18n(ui: React.ReactElement) {
  return render(<I18nProvider resources={resources}>{ui}</I18nProvider>);
}

const header = <div data-testid="page-header">Storefront</div>;

function expectNoStatusCodes(container: HTMLElement) {
  expect(container.textContent ?? "").not.toMatch(/\b(401|402|403|404|500)\b/);
}

describe("LoadFailure", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders the upsell mask for 402 and hides the page header", () => {
    const { container } = renderWithI18n(
      <LoadFailure error={{ status: 402 }} feature="Storefront products" header={header} />,
    );
    expect(screen.getByTestId("octarq-gate-unlicensed")).toBeTruthy();
    expect(screen.getByText(/Storefront products/i)).toBeTruthy();
    expect(screen.getByText(/This is a/i)).toBeTruthy();
    expect(screen.queryByTestId("page-header")).toBeNull();
    expectNoStatusCodes(container);
  });

  it("treats 404 as unavailable, never as a paid upsell", () => {
    const { container } = renderWithI18n(
      <LoadFailure error={{ response: { status: 404 } }} feature="Storefront products" />,
    );
    expect(screen.getByTestId("octarq-gate-unavailable")).toBeTruthy();
    expect(screen.getByText("Not part of this build")).toBeTruthy();
    expect(screen.getByText("This installation does not include this plugin.")).toBeTruthy();
    expect(screen.queryByText(/This is a/i)).toBeNull();
    expect(screen.queryByTestId("octarq-gate-unlicensed")).toBeNull();
    expectNoStatusCodes(container);
  });

  it("renders the disabled gate when a 404 names a disabled plugin", () => {
    const { container } = renderWithI18n(
      <LoadFailure error={{ status: 404 }} state="disabled" feature="Storefront products" canEnablePlugin />,
    );
    expect(screen.getByTestId("octarq-gate-disabled")).toBeTruthy();
    expect(screen.getByText("Plugin disabled")).toBeTruthy();
    expect(screen.getByText("This plugin is disabled in this workspace.")).toBeTruthy();
    expect(screen.getByText("Open Settings → Features")).toBeTruthy();
    expect(screen.queryByTestId("octarq-gate-unavailable")).toBeNull();
    expectNoStatusCodes(container);
  });

  it("renders access denied for 403, above the page header", () => {
    const { container } = renderWithI18n(
      <LoadFailure error={{ status: 403 }} feature="Storefront products" header={header} />,
    );
    expect(screen.getByTestId("page-header")).toBeTruthy();
    expect(screen.getByTestId("octarq-gate-denied")).toBeTruthy();
    expect(screen.getByText("Access denied")).toBeTruthy();
    expect(screen.getByText("You don’t have permission to view this page.")).toBeTruthy();
    expect(screen.queryByText(/This is a/i)).toBeNull();
    expectNoStatusCodes(container);
  });

  it("renders a retryable failure for any other status and uses the detail", () => {
    const onRetry = vi.fn();
    renderWithI18n(
      <LoadFailure error={{ status: 500, detail: "upstream exploded" }} feature="Storefront products" header={header} onRetry={onRetry} />,
    );

    expect(screen.getByTestId("page-header")).toBeTruthy();
    expect(screen.getByText("upstream exploded")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /retry/i }));
    expect(onRetry).toHaveBeenCalledOnce();
  });

  it("uses readable copy instead of a bare status code when the error carries no detail", () => {
    const { container } = renderWithI18n(<LoadFailure error={{ status: 503 }} feature="Storefront products" />);
    expect(screen.getByText("The server encountered an error. Refresh the page or try again.")).toBeTruthy();
    expectNoStatusCodes(container);
  });

  it("shows the title once when there is nothing to add", () => {
    renderWithI18n(<LoadFailure error={{ unexpected: true }} feature="Storefront products" />);
    expect(screen.getAllByText("Failed to load data")).toHaveLength(1);
  });

  it("accepts an explicit status for callers that only kept the number", () => {
    renderWithI18n(<LoadFailure status={403} feature="Storefront products" />);
    expect(screen.getByTestId("octarq-gate-denied")).toBeTruthy();
  });

  it("prefers an explicit errorText over the error detail", () => {
    renderWithI18n(
      <LoadFailure error={{ status: 500, detail: "raw" }} errorText="Readable" feature="Storefront products" />,
    );
    expect(screen.getByText("Readable")).toBeTruthy();
    expect(screen.queryByText("raw")).toBeNull();
  });

  it("honours denied copy overrides", () => {
    renderWithI18n(
      <LoadFailure
        status={403}
        feature="Storefront products"
        deniedTitle="Workspace admin only"
        deniedBody="Ask the workspace owner."
      />,
    );
    expect(screen.getByText("Workspace admin only")).toBeTruthy();
    expect(screen.getByText("Ask the workspace owner.")).toBeTruthy();
  });
});

describe("RouteGateCard", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders four distinct gate states with distinct testids and copy", () => {
    const states = ["unlicensed", "denied", "unavailable", "disabled"] as const;
    const seen = new Set<string>();
    const titles = new Set<string>();
    for (const state of states) {
      const { container, unmount } = renderWithI18n(
        <RouteGateCard state={state} feature="Storefront products" pluginName="storefront" />,
      );
      const card = container.querySelector("[data-testid^='octarq-gate-']");
      expect(card).toBeTruthy();
      seen.add(card?.getAttribute("data-testid") ?? "");
      titles.add(container.querySelector("h2, h1")?.textContent ?? "");
      expectNoStatusCodes(container);
      unmount();
    }
    expect(seen.size).toBe(4);
    expect(titles.size).toBe(4);
  });
});

describe("AccessDenied", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders the shared copy by default", () => {
    renderWithI18n(<AccessDenied />);
    expect(screen.getByTestId("octarq-gate-denied")).toBeTruthy();
    expect(screen.getByText("Access denied")).toBeTruthy();
    expect(screen.getByText("You don’t have permission to view this page.")).toBeTruthy();
  });
});
