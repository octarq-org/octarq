import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { I18nProvider } from "@octarq/plugin-sdk";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";

class FakeEventSource {
  static instances: FakeEventSource[] = [];
  static latest(): FakeEventSource {
    return FakeEventSource.instances[FakeEventSource.instances.length - 1]!;
  }
  url: string;
  withCredentials: boolean;
  closed = false;
  private listeners = new Map<string, Set<(event: Event) => void>>();

  constructor(url: string, init?: EventSourceInit) {
    this.url = url;
    this.withCredentials = init?.withCredentials ?? false;
    FakeEventSource.instances.push(this);
  }

  addEventListener(type: string, listener: EventListenerOrEventListenerObject) {
    const set = this.listeners.get(type) ?? new Set();
    const fn = typeof listener === "function" ? listener : listener.handleEvent.bind(listener);
    set.add(fn as (event: Event) => void);
    this.listeners.set(type, set);
  }

  removeEventListener(type: string, listener: EventListenerOrEventListenerObject) {
    const set = this.listeners.get(type);
    if (!set) return;
    const fn = typeof listener === "function" ? listener : listener.handleEvent.bind(listener);
    set.delete(fn as (event: Event) => void);
  }

  emit(type: string, event: Event) {
    for (const listener of this.listeners.get(type) ?? []) {
      listener(event);
    }
  }

  close() {
    this.closed = true;
  }
}

const customersSchema = {
  slug: "customers",
  label: "Customer",
  pluralLabel: "Customers",
  icon: "building-2",
  fields: [
    { name: "name", type: "string", label: "Name", required: true, listColumn: true },
    { name: "email", type: "email", label: "Email", widget: "email", indexed: true, listColumn: true },
    { name: "website", type: "url", label: "Website", widget: "url" },
    { name: "status", type: "string", label: "Status", options: ["active", "prospect", "churned"], default: "prospect", listColumn: true },
    { name: "tier", type: "string", label: "Tier", options: ["starter", "growth", "enterprise"], default: "starter", listColumn: true },
    { name: "tags", type: "tags", label: "Tags", widget: "tags" },
    { name: "onboarding_time", type: "time", label: "Onboarding time", widget: "time" },
    { name: "credit_limit", type: "decimal", label: "Credit limit", widget: "decimal" },
    { name: "notes", type: "text", label: "Notes", widget: "textarea" },
  ],
  searchFields: ["name", "email"],
};

const projectsSchema = {
  slug: "projects",
  label: "Project",
  pluralLabel: "Projects",
  icon: "folder-kanban",
  fields: [
    { name: "name", type: "string", label: "Name", required: true, listColumn: true },
    { name: "customer_id", type: "string", label: "Customer", required: true, indexed: true, listColumn: true, relation: { resource: "customers", labelField: "name" } },
    { name: "status", type: "string", label: "Status", options: ["planned", "active", "paused", "completed"], default: "planned", listColumn: true },
    { name: "budget", type: "decimal", label: "Budget", widget: "decimal", listColumn: true },
    { name: "start_date", type: "date", label: "Start date", widget: "date" },
    { name: "go_live_time", type: "time", label: "Go-live time", widget: "time" },
    { name: "services", type: "multiselect", label: "Services", widget: "multiselect", options: ["onboarding", "migration", "support", "training"] },
    { name: "members", type: "tags", label: "Members", widget: "tags" },
  ],
  searchFields: ["name"],
};

const contractsSchema = {
  slug: "contracts",
  label: "Contract",
  pluralLabel: "Contracts",
  icon: "file-signature",
  fields: [
    { name: "title", type: "string", label: "Title", required: true, listColumn: true },
    { name: "customer_id", type: "string", label: "Customer", required: true, indexed: true, listColumn: true, relation: { resource: "customers", labelField: "name" } },
    { name: "project_ids", type: "string", label: "Projects", relation: { resource: "projects", labelField: "name", many: true } },
    { name: "status", type: "string", label: "Status", options: ["draft", "active", "expired", "terminated"], default: "draft", listColumn: true },
    { name: "value", type: "decimal", label: "Value", widget: "decimal", listColumn: true },
    { name: "billing_frequency", type: "string", label: "Billing frequency", options: ["monthly", "annual"], default: "annual" },
    { name: "signed_date", type: "date", label: "Signed date", widget: "date" },
    { name: "renewal_time", type: "time", label: "Renewal time", widget: "time" },
    { name: "terms", type: "rich-text", label: "Terms", widget: "rich-text" },
    { name: "document_id", type: "file", label: "Document", widget: "upload" },
  ],
  searchFields: ["title"],
};

const invoicesSchema = {
  slug: "invoices",
  label: "Invoice",
  pluralLabel: "Invoices",
  icon: "receipt",
  fields: [
    { name: "number", type: "string", label: "Number", required: true, unique: true, indexed: true, listColumn: true },
    { name: "customer_id", type: "string", label: "Customer", required: true, indexed: true, listColumn: true, relation: { resource: "customers", labelField: "name" } },
    { name: "contract_id", type: "string", label: "Contract", indexed: true, relation: { resource: "contracts", labelField: "title" } },
    { name: "project_id", type: "string", label: "Project", indexed: true, relation: { resource: "projects", labelField: "name" } },
    { name: "status", type: "string", label: "Status", options: ["draft", "sent", "paid", "void"], default: "draft", listColumn: true },
    { name: "amount", type: "decimal", label: "Amount", widget: "decimal", listColumn: true },
    { name: "due_date", type: "date", label: "Due date", widget: "date" },
    { name: "line_items", type: "json", label: "Line items" },
    { name: "tags", type: "tags", label: "Tags", widget: "tags" },
    { name: "paid_at", type: "timestamp", label: "Paid at" },
  ],
  actions: [
    { name: "mark_paid", label: "Mark paid", variant: "outline", confirm: "Mark this invoice as paid?" },
    { name: "void", label: "Void", variant: "destructive", confirm: "Void this invoice?" },
  ],
  searchFields: ["number"],
};

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function stubB2BApi(options?: { remindFailStatus?: number; remindFailMessage?: string }) {
  const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
    const rawUrl = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url;
    const url = new URL(rawUrl, "http://localhost");
    const path = url.pathname;
    const method = (init?.method ?? "GET").toUpperCase();

    if (path === "/api/b2b/summary" && method === "GET") {
      return Promise.resolve(
        jsonResponse({
          appName: "B2B SaaS",
          customers: 3,
          projects: 2,
          contracts: 2,
          openInvoices: 1,
          paidInvoices: 4,
          voidInvoices: 1,
        }),
      );
    }
    if (path === "/api/b2b/invoices/inv-1/remind" && method === "POST") {
      if (options?.remindFailStatus) {
        return Promise.resolve(
          jsonResponse({ message: options.remindFailMessage ?? "Invoice is already paid." }, options.remindFailStatus),
        );
      }
      return Promise.resolve(
        jsonResponse({ ok: true, id: "inv-1", number: "INV-2027-001", topic: "invoices" }),
      );
    }
    if (path === "/api/resources/customers/schema") {
      return Promise.resolve(jsonResponse({ resource: customersSchema }));
    }
    if (path === "/api/resources/customers") {
      return Promise.resolve(
        jsonResponse({
          items: [
            {
              id: "cust-1",
              name: "Northwind Traders",
              email: "finance@northwind.test",
              status: "active",
              tier: "enterprise",
              credit_limit: "50000.00",
              onboarding_time: "09:30",
              tags: ["vip", "annual"],
            },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    if (path === "/api/resources/projects/schema") {
      return Promise.resolve(jsonResponse({ resource: projectsSchema }));
    }
    if (path === "/api/resources/projects") {
      return Promise.resolve(
        jsonResponse({
          items: [
            {
              id: "proj-1",
              name: "ERP Rollout",
              customer_id: "cust-1",
              status: "active",
              budget: "25000.00",
              start_date: "2027-01-15",
              go_live_time: "14:00",
              services: ["onboarding", "migration"],
              members: ["alice", "bob"],
            },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    if (path === "/api/resources/contracts/schema") {
      return Promise.resolve(jsonResponse({ resource: contractsSchema }));
    }
    if (path === "/api/resources/contracts") {
      return Promise.resolve(
        jsonResponse({
          items: [
            {
              id: "ctr-1",
              title: "FY27 Master Services Agreement",
              customer_id: "cust-1",
              project_ids: ["proj-1"],
              status: "active",
              value: "120000.00",
              billing_frequency: "annual",
              signed_date: "2027-01-02",
              renewal_time: "10:00",
              terms: "<p>Net 30 with <strong>annual renewal</strong>.</p>",
            },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    if (path === "/api/resources/invoices/schema") {
      return Promise.resolve(jsonResponse({ resource: invoicesSchema }));
    }
    if (path === "/api/resources/invoices") {
      return Promise.resolve(
        jsonResponse({
          items: [
            {
              id: "inv-1",
              number: "INV-2027-001",
              customer_id: "cust-1",
              contract_id: "ctr-1",
              project_id: "proj-1",
              status: "sent",
              amount: "12500.00",
              due_date: "2027-02-01",
              tags: ["q1"],
            },
          ],
          total: 1,
          page: 1,
          pageSize: 20,
        }),
      );
    }
    return Promise.resolve(jsonResponse({ message: `Unhandled route: ${method} ${path}` }, 404));
  });
  vi.stubGlobal("fetch", fetchMock);
  vi.stubGlobal("EventSource", FakeEventSource);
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
  FakeEventSource.instances = [];
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("B2B SaaS App", () => {
  it("renders summary cards and switches across Customers, Projects, Contracts, and Invoices", async () => {
    stubB2BApi();
    renderApp();

    expect(screen.getByRole("heading", { name: "B2B SaaS" })).toBeTruthy();
    await waitFor(() => {
      expect(screen.getByTestId("summary-customers").textContent).toBe("3");
      expect(screen.getByTestId("summary-projects").textContent).toBe("2");
      expect(screen.getByTestId("summary-contracts").textContent).toBe("2");
      expect(screen.getByTestId("summary-open-invoices").textContent).toBe("1");
    });

    expect(await screen.findByText("Northwind Traders")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Projects" }));
    expect(screen.getByRole("heading", { name: "Projects" })).toBeTruthy();
    expect(await screen.findByText("ERP Rollout")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Contracts" }));
    expect(screen.getByRole("heading", { name: "Contracts" })).toBeTruthy();
    expect(await screen.findByText("FY27 Master Services Agreement")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Invoices" }));
    expect(screen.getByRole("heading", { name: "Invoices" })).toBeTruthy();
    expect(await screen.findByText("INV-2027-001")).toBeTruthy();
  });

  it("subscribes to invoice realtime events and sends reminders with success and error handling", async () => {
    const fetchMock = stubB2BApi();
    renderApp();

    const source = FakeEventSource.latest();
    expect(source.url).toBe("/api/realtime/stream?events=invoices");
    expect(source.withCredentials).toBe(true);
    expect(screen.getByTestId("realtime-status").textContent).toBe("Connecting");

    act(() => {
      source.emit("open", new Event("open"));
    });
    expect(screen.getByTestId("realtime-status").textContent).toBe("Live");

    act(() => {
      source.emit(
        "invoices",
        new MessageEvent("invoices", {
          data: JSON.stringify({
            id: "evt-1",
            orgId: 1,
            key: "invoices",
            payload: {
              type: "invoice.reminder",
              id: "inv-1",
              number: "INV-2027-001",
              note: "Due this Friday",
            },
          }),
        }),
      );
    });
    expect(await screen.findByText("Due this Friday")).toBeTruthy();

    await waitFor(() => {
      const select = screen.getByLabelText("Invoice") as HTMLSelectElement;
      expect(select.tagName).toBe("SELECT");
      expect(select.value).toBe("inv-1");
    });

    fireEvent.change(screen.getByLabelText("Reminder note"), { target: { value: "Follow-up" } });
    fireEvent.click(screen.getByRole("button", { name: "Send reminder" }));

    expect(await screen.findByText("Reminder sent for INV-2027-001.")).toBeTruthy();
    expect(
      fetchMock.mock.calls.some(([url, init]) => {
        const s = typeof url === "string" ? url : url instanceof URL ? url.toString() : url.url;
        return s.includes("/api/b2b/invoices/inv-1/remind?note=Follow-up") && init?.method === "POST";
      }),
    ).toBe(true);
  });

  it("displays an error alert when sending a reminder fails", async () => {
    stubB2BApi({ remindFailStatus: 409, remindFailMessage: "Paid or void invoices cannot receive payment reminders." });
    renderApp();

    await waitFor(() => {
      const select = screen.getByLabelText("Invoice") as HTMLSelectElement;
      expect(select.tagName).toBe("SELECT");
      expect(select.value).toBe("inv-1");
    });

    fireEvent.click(screen.getByRole("button", { name: "Send reminder" }));
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("Paid or void invoices cannot receive payment reminders.");
  });
});
