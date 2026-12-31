import { afterEach, describe, expect, it } from "vitest";
import { registerUIPlugin, resetRegistry, type UIPlugin } from "@octarq/plugin-sdk";
import type { TFunc } from "../i18n";
import { agentFailureText, resolveAgentFailure } from "./agentFailureText";

const identityT: TFunc = (_key, fallbackOrVars) =>
  typeof fallbackOrVars === "string" ? fallbackOrVars : _key;

function registerGatewayRoute() {
  registerUIPlugin({
    name: "llmgateway",
    routes: [{ path: "/settings/gateway", Component: () => null }],
  } as unknown as UIPlugin);
}

afterEach(() => resetRegistry());

describe("agentFailureText", () => {
  it("maps spend error codes to spend or gateway navigation actions", () => {
    registerGatewayRoute();

    expect(resolveAgentFailure(identityT, { status: 409, code: "spend_account_paused" }, "err")).toEqual({
      message: "This account is paused. Resume it in Spend.",
      actions: [{ kind: "navigate", to: "/spend", label: "Open Spend" }],
    });

    expect(resolveAgentFailure(identityT, { status: 409, code: "spend_budget_exceeded" }, "err")).toEqual({
      message: "This account reached its monthly budget limit. Raise the limit in Spend.",
      actions: [{ kind: "navigate", to: "/spend", label: "Open Spend" }],
    });

    expect(resolveAgentFailure(identityT, { status: 400, code: "spend_model_price_missing" }, "err")).toEqual({
      message: "The pricing dataset has no price for this model. Choose another model.",
      actions: [{ kind: "navigate", to: "/settings/gateway", label: "Model Gateway" }],
    });

    expect(resolveAgentFailure(identityT, { status: 0, code: "spend_not_recorded" }, "err")).toEqual({
      message: "The turn finished. Its spend was not saved. Check the billing setup.",
      actions: [{ kind: "navigate", to: "/spend", label: "Open Spend" }],
    });

    expect(resolveAgentFailure(identityT, { status: 404, code: "spend_account_not_found" }, "err")).toEqual({
      message: "This account no longer exists. Select another account.",
      actions: [{ kind: "navigate", to: "/spend", label: "Open Spend" }],
    });
  });

  it("maps unconfigured LLM errors to Model Gateway action only when route is registered", () => {
    const withoutRoute = resolveAgentFailure(identityT, { status: 400, code: "llm_not_configured" }, "");
    expect(withoutRoute.actions).toEqual([]);

    registerGatewayRoute();

    const byCode = resolveAgentFailure(identityT, { status: 400, code: "llm_not_configured" }, "");
    expect(byCode.actions).toEqual([{ kind: "navigate", to: "/settings/gateway", label: "Model Gateway" }]);

    const byMessage = resolveAgentFailure(
      identityT,
      { status: 400 },
      "AI is not configured: add an LLM provider in Workspace -> LLM Gateway",
    );
    expect(byMessage.actions).toEqual([{ kind: "navigate", to: "/settings/gateway", label: "Model Gateway" }]);
  });

  it("returns no actions for 403 forbidden", () => {
    const info = resolveAgentFailure(identityT, { status: 403, code: "forbidden" }, "Forbidden");
    expect(info.message).toBe("Only an admin can bill a turn to an account.");
    expect(info.actions).toEqual([]);
  });

  it("includes a Retry action for transient 5xx, 429, RUN_ERROR, and network failures", () => {
    const info = resolveAgentFailure(identityT, { status: 503 }, "HTTP 503: Service Unavailable");
    expect(info.message).toBe("HTTP 503: Service Unavailable");
    expect(info.actions).toEqual([{ kind: "retry", label: "Retry" }]);
    expect(agentFailureText(identityT, { status: 503 }, "HTTP 503: Service Unavailable")).toBe(
      "HTTP 503: Service Unavailable",
    );
  });

  it("resolves action and fallback labels through t() rather than hardcoded English", () => {
    registerGatewayRoute();
    const keyT: TFunc = (key) => `[${key}]`;

    expect(resolveAgentFailure(keyT, { status: 409, code: "spend_account_paused" }, "err")).toEqual({
      message: "[copilot.agentPaused]",
      actions: [{ kind: "navigate", to: "/spend", label: "[copilot.openSpend]" }],
    });

    expect(resolveAgentFailure(keyT, { status: 400, code: "llm_not_configured" }, "")).toEqual({
      message: "[copilot.llmUnconfigured]",
      actions: [{ kind: "navigate", to: "/settings/gateway", label: "[nav.gateway]" }],
    });

    expect(resolveAgentFailure(keyT, { status: 503 }, "HTTP 503")).toEqual({
      message: "HTTP 503",
      actions: [{ kind: "retry", label: "[common.retry]" }],
    });
  });
});
