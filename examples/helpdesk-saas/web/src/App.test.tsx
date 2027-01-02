import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { I18nProvider } from "@octarq/plugin-sdk";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";

const customersSchema = {
  slug: "customers",
  label: "Customer",
  pluralLabel: "Customers",
  icon: "users",
  fields: [
    { name: "name", type: "string", label: "Name", required: true, listColumn: true },
    { name: "email", type: "email", label: "Email", widget: "email", indexed: true, listColumn: true },
    { name: "website", type: "url", label: "Website", widget: "url" },
    { name: "brand_color", type: "color", label: "Brand color", widget: "color" },
    { name: "plan", type: "string", label: "Plan", options: ["starter", "growth", "enterprise"], default: "starter", listColumn: true },
    { name: "channels", type: "multiselect", label: "Support channels", widget: "multiselect", options: ["email", "chat", "phone", "slack"] },
    { name: "monthly_spend", type: "decimal", label: "Monthly spend", widget: "decimal" },
    { name: "support_window_start", type: "time", label: "Support window start", widget: "time" },
    { name: "notes", type: "text", label: "Notes", widget: "textarea" },
    { name: "logo", type: "file", label: "Logo", widget: "upload" },
  ],
  searchFields: ["name", "email"],
};

const ticketsSchema = {
  slug: "tickets",
  label: "Ticket",
  pluralLabel: "Tickets",
  icon: "life-buoy",
  fields: [
    { name: "subject", type: "string", label: "Subject", required: true, listColumn: true },
    { name: "description", type: "text", label: "Description", widget: "textarea" },
    { name: "details", type: "rich-text", label: "Details", widget: "rich-text" },
    { name: "status", type: "string", label: "Status", options: ["open", "pending", "resolved"], default: "open", listColumn: true },
    { name: "priority", type: "string", label: "Priority", options: ["low", "normal", "high"], default: "normal", listColumn: true },
    { name: "customer_id", type: "string", label: "Customer", indexed: true, relation: { resource: "customers", labelField: "name" } },
    { name: "impacted_customer_ids", type: "string", label: "Impacted customers", relation: { resource: "customers", labelField: "name", many: true } },
    { name: "assignee", type: "string", label: "Assignee", listColumn: true },
    { name: "due_at", type: "timestamp", label: "Due at" },
    { name: "due_date", type: "date", label: "Due date", widget: "date" },
    { name: "tags", type: "tags", label: "Tags", widget: "tags" },
  ],
  searchFields: ["subject", "description"],
};

const messagesSchema = {
  slug: "messages",
  label: "Message",
  pluralLabel: "Messages",
  icon: "message-square",
  fields: [
    { name: "ticket_id", type: "string", label: "Ticket", required: true, indexed: true, listColumn: true, relation: { resource: "tickets", labelField: "subject" } },
    { name: "author", type: "string", label: "Author", listColumn: true },
    { name: "body", type: "text", label: "Body", required: true, widget: "textarea" },
  ],
  searchFields: ["author", "body"],
};

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function stubHelpdeskApi() {
  const fetchMock = vi.fn((input: RequestInfo | URL) => {
    const rawUrl = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url;
    const url = new URL(rawUrl, "http://localhost");
    const path = url.pathname;

    if (path === "/api/resources/customers/schema") {
      return Promise.resolve(jsonResponse({ resource: customersSchema }));
    }
    if (path === "/api/resources/customers") {
      return Promise.resolve(
        jsonResponse({
          items: [
            {
              id: "cust-1",
              name: "Acme Corp",
              email: "support@acme.test",
              plan: "enterprise",
              channels: ["email", "slack"],
              monthly_spend: "2499.5",
              support_window_start: "09:00",
            },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    if (path === "/api/resources/tickets/schema") {
      return Promise.resolve(jsonResponse({ resource: ticketsSchema }));
    }
    if (path === "/api/resources/tickets") {
      return Promise.resolve(
        jsonResponse({
          items: [
            {
              id: "tkt-1",
              subject: "SSO login redirect loop",
              description: "Users loop after IdP callback.",
              details: "<p>Reproduced on <strong>Chrome 125</strong> after SAML assertion.</p>",
              status: "open",
              priority: "high",
              customer_id: "cust-1",
              impacted_customer_ids: ["cust-1"],
              assignee: "alex",
              due_date: "2026-06-30",
              tags: ["sso", "urgent"],
            },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    if (path === "/api/resources/messages/schema") {
      return Promise.resolve(jsonResponse({ resource: messagesSchema }));
    }
    if (path === "/api/resources/messages") {
      return Promise.resolve(
        jsonResponse({
          items: [
            {
              id: "msg-1",
              ticket_id: "tkt-1",
              author: "alex",
              body: "Investigating the SAML callback state.",
            },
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

describe("Helpdesk SaaS App", () => {
  it("switches between Customers, Tickets, and Messages tabs and renders ticket rich-text details", async () => {
    stubHelpdeskApi();
    renderApp();

    expect(screen.getByRole("heading", { name: "Helpdesk SaaS" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Customers" })).toBeTruthy();
    expect(screen.getByText("Tenant-scoped customer records with plan and search.")).toBeTruthy();
    expect(await screen.findByText("Acme Corp")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Tickets" }));
    expect(screen.getByRole("heading", { name: "Tickets" })).toBeTruthy();
    expect(screen.getByText("Support tickets with status, priority, assignee, and due date.")).toBeTruthy();
    expect(await screen.findByText("SSO login redirect loop")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Edit" }));
    const detailsInput = (await screen.findByLabelText("Details")) as HTMLTextAreaElement;
    expect(detailsInput.value).toContain("<strong>Chrome 125</strong>");
    const preview = screen.getByTestId("rich-text-preview-details");
    expect(preview.querySelector("strong")?.textContent).toBe("Chrome 125");
    expect(screen.getByLabelText("Customer")).toBeTruthy();
    expect(screen.getByRole("group", { name: "Impacted customers" })).toBeTruthy();
    expect((screen.getByLabelText("Due date") as HTMLInputElement).value).toBe("2026-06-30");
    expect((screen.getByLabelText("Tags") as HTMLInputElement).value).toBe("sso, urgent");
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));

    fireEvent.click(screen.getByRole("button", { name: "Messages" }));
    expect(screen.getByRole("heading", { name: "Messages" })).toBeTruthy();
    expect(screen.getByText("Conversation messages linked to a ticket.")).toBeTruthy();
    expect(await screen.findByText("alex")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Customers" }));
    expect(screen.getByRole("heading", { name: "Customers" })).toBeTruthy();
    expect(await screen.findByText("Acme Corp")).toBeTruthy();
  });
});
