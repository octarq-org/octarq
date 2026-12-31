import { uiRoutes } from "@octarq/plugin-sdk";
import type { TFunc } from "../i18n";
import type { ChatFailure } from "./command/streamChat";

export type AgentFailureAction =
  | { kind: "navigate"; to: string; label: string }
  | { kind: "retry"; label: string };

export interface AgentFailureInfo {
  message: string;
  actions: AgentFailureAction[];
}

const UNCONFIGURED_PATTERN = /not configured|add an llm provider|model gateway/i;

function hasRoute(path: string): boolean {
  return uiRoutes().some((r) => r.path === path);
}

export function resolveAgentFailure(
  t: TFunc,
  failure: ChatFailure | undefined,
  fallback: string,
): AgentFailureInfo {
  const gatewayActions: AgentFailureAction[] = hasRoute("/settings/gateway")
    ? [{ kind: "navigate", to: "/settings/gateway", label: t("nav.gateway", "Model Gateway") }]
    : [];
  const spendAction: AgentFailureAction = {
    kind: "navigate",
    to: "/spend",
    label: t("copilot.openSpend", "Open Spend"),
  };

  switch (failure?.code) {
    case "spend_account_paused":
      return {
        message: t("copilot.agentPaused", "This account is paused. Resume it in Spend."),
        actions: [spendAction],
      };
    case "spend_budget_exceeded":
      return {
        message: t(
          "copilot.agentBudgetExceeded",
          "This account reached its monthly budget limit. Raise the limit in Spend.",
        ),
        actions: [spendAction],
      };
    case "spend_model_price_missing":
      return {
        message: t(
          "copilot.agentPriceMissing",
          "The pricing dataset has no price for this model. Choose another model.",
        ),
        actions: gatewayActions,
      };
    case "spend_not_recorded":
      return {
        message: t(
          "copilot.agentSpendNotRecorded",
          "The turn finished. Its spend was not saved. Check the billing setup.",
        ),
        actions: [spendAction],
      };
    case "spend_account_not_found":
      return {
        message: t("copilot.agentNotFound", "This account no longer exists. Select another account."),
        actions: [spendAction],
      };
    case "llm_not_configured":
    case "provider_not_configured":
      return {
        message:
          fallback.trim() ||
          t("copilot.llmUnconfigured", "AI is not configured. No LLM gateway plugin is installed."),
        actions: gatewayActions,
      };
  }

  if (failure?.status === 403 && failure.code === "forbidden") {
    return {
      message: t("copilot.agentForbidden", "Only an admin can bill a turn to an account."),
      actions: [],
    };
  }

  if (UNCONFIGURED_PATTERN.test(fallback)) {
    return {
      message:
        fallback.trim() ||
        t("copilot.llmUnconfigured", "AI is not configured. No LLM gateway plugin is installed."),
      actions: gatewayActions,
    };
  }

  return {
    message: fallback,
    actions: [{ kind: "retry", label: t("common.retry", "Retry") }],
  };
}

export function agentFailureText(t: TFunc, failure: ChatFailure | undefined, fallback: string): string {
  return resolveAgentFailure(t, failure, fallback).message;
}
