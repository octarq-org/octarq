import { afterEach, describe, it, expect, vi } from "vitest";
import { cleanup, render, screen, fireEvent, waitFor } from "@testing-library/react";
import {
  IntegrationConfigProvider,
  openIntegrationConfig,
  useIntegrationConfig,
  type IntegrationConfigFn,
} from "./integration-config";

afterEach(cleanup);

describe("integration-config", () => {
  it("returns { saved: false } when no provider is mounted", async () => {
    const res = await openIntegrationConfig({ category: "communication", provider: "slack" });
    expect(res).toEqual({ saved: false });

    let hookResult: unknown;
    function Consumer() {
      const open = useIntegrationConfig();
      return (
        <button
          onClick={async () => {
            hookResult = await open({ category: "communication", provider: "telegram" });
          }}
        >
          open
        </button>
      );
    }

    render(<Consumer />);
    fireEvent.click(screen.getByText("open"));
    await waitFor(() => expect(hookResult).toEqual({ saved: false }));
  });

  it("delegates options to provider handler via openIntegrationConfig and useIntegrationConfig", async () => {
    const handler = vi.fn<IntegrationConfigFn>(async (opts) => ({
      saved: true,
      itemId: 42,
      provider: opts.provider,
      name: "Ops Slack",
    }));

    let hookResult: unknown;
    function Consumer() {
      const open = useIntegrationConfig();
      return (
        <button
          onClick={async () => {
            hookResult = await open({
              category: "communication",
              provider: "telegram",
              mode: "create",
              title: "Add Telegram",
            });
          }}
        >
          open
        </button>
      );
    }

    const { unmount } = render(
      <IntegrationConfigProvider handler={handler}>
        <Consumer />
      </IntegrationConfigProvider>,
    );

    const imperativeRes = await openIntegrationConfig({
      category: "communication",
      provider: "slack",
      mode: "edit-or-create",
    });
    expect(handler).toHaveBeenNthCalledWith(1, {
      category: "communication",
      provider: "slack",
      mode: "edit-or-create",
    });
    expect(imperativeRes).toEqual({
      saved: true,
      itemId: 42,
      provider: "slack",
      name: "Ops Slack",
    });

    fireEvent.click(screen.getByText("open"));
    await waitFor(() =>
      expect(hookResult).toEqual({
        saved: true,
        itemId: 42,
        provider: "telegram",
        name: "Ops Slack",
      }),
    );
    expect(handler).toHaveBeenNthCalledWith(2, {
      category: "communication",
      provider: "telegram",
      mode: "create",
      title: "Add Telegram",
    });

    unmount();
  });

  it("cleans up dispatcher on unmount", async () => {
    const handler = vi.fn<IntegrationConfigFn>(async () => ({
      saved: true,
      itemId: 7,
    }));

    const { unmount } = render(
      <IntegrationConfigProvider handler={handler}>
        <div>mounted</div>
      </IntegrationConfigProvider>,
    );

    expect(await openIntegrationConfig({ category: "llm", provider: "openai" })).toEqual({
      saved: true,
      itemId: 7,
    });
    expect(handler).toHaveBeenCalledTimes(1);

    unmount();

    expect(await openIntegrationConfig({ category: "llm", provider: "openai" })).toEqual({
      saved: false,
    });
    expect(handler).toHaveBeenCalledTimes(1);
  });
});
