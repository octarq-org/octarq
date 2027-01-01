import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { I18nProvider } from "@octarq/plugin-sdk";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";

const agentsSchema = {
  slug: "agents",
  label: "Agent",
  pluralLabel: "Agents",
  icon: "bot",
  fields: [
    { name: "name", type: "string", label: "Name", required: true, listColumn: true },
    { name: "model", type: "string", label: "Model", options: ["sonnet", "opus", "haiku"], default: "sonnet", listColumn: true },
    { name: "team", type: "string", label: "Team", listColumn: true },
    { name: "enabled", type: "boolean", label: "Enabled", listColumn: true },
  ],
  searchFields: ["name", "team"],
};

const runsSchema = {
  slug: "runs",
  label: "Run",
  pluralLabel: "Runs",
  icon: "play",
  fields: [
    { name: "agent_id", type: "string", label: "Agent", required: true, indexed: true, listColumn: true },
    { name: "task", type: "text", label: "Task", required: true, widget: "textarea" },
    { name: "status", type: "string", label: "Status", options: ["queued", "running", "succeeded", "failed"], default: "queued", listColumn: true },
    { name: "tokens", type: "integer", label: "Tokens", listColumn: true },
    { name: "cost", type: "number", label: "Cost", listColumn: true },
  ],
  searchFields: ["task", "agent_id"],
};

const approvalsSchema = {
  slug: "approvals",
  label: "Approval",
  pluralLabel: "Approvals",
  icon: "shield-check",
  fields: [
    { name: "subject", type: "string", label: "Subject", required: true, listColumn: true },
    { name: "run_id", type: "string", label: "Run", indexed: true },
    { name: "kind", type: "string", label: "Kind", options: ["deploy", "refund", "outbound_message"], listColumn: true },
    { name: "status", type: "string", label: "Status", options: ["pending", "approved", "rejected"], default: "pending", listColumn: true },
    { name: "risk", type: "string", label: "Risk", options: ["low", "medium", "high"], listColumn: true },
    { name: "amount", type: "number", label: "Amount" },
  ],
  searchFields: ["subject", "kind"],
};

const usageEventsSchema = {
  slug: "usage_events",
  label: "Usage event",
  pluralLabel: "Usage events",
  icon: "receipt",
  fields: [
    { name: "account", type: "string", label: "Account", required: true, listColumn: true },
    { name: "kind", type: "string", label: "Kind", options: ["usage", "credit", "adjustment"], default: "usage", listColumn: true },
    { name: "amount", type: "number", label: "Amount", required: true, listColumn: true },
    { name: "note", type: "text", label: "Note", widget: "textarea" },
  ],
  searchFields: ["account", "note"],
};

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function stubAgentOpsApi() {
  const fetchMock = vi.fn((input: RequestInfo | URL) => {
    const rawUrl = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url;
    const url = new URL(rawUrl, "http://localhost");
    const path = url.pathname;

    if (path === "/api/resources/agents/schema") {
      return Promise.resolve(jsonResponse({ resource: agentsSchema }));
    }
    if (path === "/api/resources/agents") {
      return Promise.resolve(
        jsonResponse({
          items: [
            { id: "ag-1", name: "Triage Bot", model: "sonnet", team: "platform", enabled: true },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    if (path === "/api/resources/runs/schema") {
      return Promise.resolve(jsonResponse({ resource: runsSchema }));
    }
    if (path === "/api/resources/runs") {
      return Promise.resolve(
        jsonResponse({
          items: [
            { id: "run-1", agent_id: "ag-1", task: "Classify billing queue", status: "succeeded", tokens: 4200, cost: 0.14 },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    if (path === "/api/resources/approvals/schema") {
      return Promise.resolve(jsonResponse({ resource: approvalsSchema }));
    }
    if (path === "/api/resources/approvals") {
      return Promise.resolve(
        jsonResponse({
          items: [
            { id: "apr-1", subject: "Production rollout v2.4", run_id: "run-1", kind: "deploy", status: "pending", risk: "high", amount: 0 },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    if (path === "/api/resources/usage_events/schema") {
      return Promise.resolve(jsonResponse({ resource: usageEventsSchema }));
    }
    if (path === "/api/resources/usage_events") {
      return Promise.resolve(
        jsonResponse({
          items: [
            { id: "usg-1", account: "acct-enterprise", kind: "usage", amount: 18.5, note: "Monthly inference batch" },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    return Promise.resolve(jsonResponse({ message: `Unhandled route: ${path}` }, 404));
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

function renderApp() {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
    },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <I18nProvider>
        <App />
      </I18nProvider>
    </QueryClientProvider>,
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("Agent Ops App", () => {
  it("switches between Agents, Runs, Approvals, and Usage events tabs and renders stubbed records", async () => {
    stubAgentOpsApi();
    renderApp();

    expect(screen.getByRole("heading", { name: "Agent Ops" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Agents" })).toBeTruthy();
    expect(screen.getByText("Model configuration for each tenant agent.")).toBeTruthy();
    expect(await screen.findByText("Triage Bot")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Runs" }));
    expect(screen.getByRole("heading", { name: "Runs" })).toBeTruthy();
    expect(screen.getByText("Agent task runs with token and cost accounting.")).toBeTruthy();
    expect(await screen.findByText("ag-1")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Approvals" }));
    expect(screen.getByRole("heading", { name: "Approvals" })).toBeTruthy();
    expect(screen.getByText("Human approval queue for agent actions.")).toBeTruthy();
    expect(await screen.findByText("Production rollout v2.4")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Usage events" }));
    expect(screen.getByRole("heading", { name: "Usage events" })).toBeTruthy();
    expect(screen.getByText("Tenant usage ledger entries for billing.")).toBeTruthy();
    expect(await screen.findByText("acct-enterprise")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Agents" }));
    expect(screen.getByRole("heading", { name: "Agents" })).toBeTruthy();
    expect(await screen.findByText("Triage Bot")).toBeTruthy();
  });
});
