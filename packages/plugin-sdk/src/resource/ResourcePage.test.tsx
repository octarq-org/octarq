// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { I18nProvider, LANGS, useI18n } from "../i18n";
import { RESOURCE_DEFAULT_I18N } from "../i18n/resourceDefaults";
import { TestHarness, mockPluginApi, type MockRoute } from "../testing";
import { toast } from "../ui/toast";
import { ResourcePage } from "./ResourcePage";
import { ResourceApiError, buildListQuery, resourceApi, resourceErrorMessage } from "./api";
import type { ResourceSchema } from "./types";

afterEach(() => {
  cleanup();
  localStorage.removeItem("lang");
  vi.restoreAllMocks();
});

const schema: ResourceSchema = {
  slug: "customers",
  label: "Customer",
  pluralLabel: "Customers",
  description: "B2B accounts",
  fields: [
    { name: "name", type: "string", label: "Name", required: true, listColumn: true, filterable: true, sortable: true },
    { name: "code", type: "string", label: "Code", listColumn: true },
    { name: "seats", type: "integer", label: "Seats", listColumn: true, filterable: true, sortable: true },
    { name: "vip", type: "boolean", label: "VIP", listColumn: true },
    { name: "status", type: "string", label: "Status", options: ["active", "paused"], default: "active" },
    { name: "notes", type: "text", label: "Notes" },
    { name: "metadata", type: "json", label: "Metadata" },
    { name: "created_by", type: "string", label: "Created by", readOnly: true },
  ],
};

const record = { id: "c1", name: "Acme", code: "A-1", seats: 12, vip: true, notes: null, created_at: "2026-01-01T00:00:00Z" };

function routes(extra: MockRoute[] = []): MockRoute[] {
  return [
    { path: "/api/resources/customers/schema", body: { resource: schema } },
    { path: /^\/api\/resources\/customers(\?.*)?$/, body: { items: [record], total: 1, page: 1, pageSize: 20 } },
    ...extra,
  ];
}

describe("ResourcePage", () => {
  it("lists, sorts, filters, creates, edits, deletes and bulk deletes through the resource API", async () => {
    const api = mockPluginApi(
      routes([
        { method: "POST", path: "/api/resources/customers", body: { item: { ...record, id: "c2", name: "Beta" } } },
        { method: "PATCH", path: "/api/resources/customers", body: { item: { ...record, name: "Acme 2" } } },
        { method: "DELETE", path: /^\/api\/resources\/customers\/delete\?id=/, body: { ok: true, id: "c1" } },
        { method: "POST", path: "/api/resources/customers/bulk", body: { action: "delete", affected: 1 } },
      ]),
    );
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" />
        </TestHarness>,
      );
      expect(await screen.findByText("Acme")).toBeTruthy();
      expect(screen.getByRole("heading", { name: "Customers" })).toBeTruthy();
      expect(screen.getByText("Yes")).toBeTruthy();
      expect(screen.queryByText("Created by")).toBeNull();

      fireEvent.click(screen.getByRole("button", { name: "Sort by Name" }));
      await waitFor(() => expect(api.calls.some((call) => call.url.includes("sort=name"))).toBe(true));
      fireEvent.click(screen.getByRole("button", { name: "Sort by Name" }));
      await waitFor(() => expect(api.calls.some((call) => call.url.includes("sort=-name"))).toBe(true));
      fireEvent.change(screen.getByLabelText("Filter by Seats"), { target: { value: "10" } });
      await waitFor(() => expect(api.calls.some((call) => decodeURIComponent(call.url).includes('"seats":10'))).toBe(true));
      fireEvent.change(screen.getByLabelText("Search"), { target: { value: "ac" } });
      await waitFor(() => expect(api.calls.some((call) => call.url.includes("q=ac"))).toBe(true));

      fireEvent.click(screen.getByRole("button", { name: "New Customer" }));
      fireEvent.change(await screen.findByLabelText("Name"), { target: { value: "Beta" } });
      fireEvent.change(screen.getByLabelText("Seats"), { target: { value: "3" } });
      fireEvent.change(screen.getByLabelText("Metadata"), { target: { value: '{"tier":2}' } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await waitFor(() =>
        expect(api.calls.find((call) => call.method === "POST" && call.url === "/api/resources/customers")?.body).toMatchObject({
          name: "Beta",
          seats: 3,
          metadata: { tier: 2 },
          status: "active",
        }),
      );

      fireEvent.click(screen.getByRole("button", { name: "New Customer" }));
      fireEvent.click(await screen.findByRole("button", { name: "Save" }));
      expect(await screen.findByText("Name is required.")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "Cancel" }));

      fireEvent.click(screen.getByRole("button", { name: "Edit" }));
      const name = await screen.findByLabelText("Name");
      expect((name as HTMLInputElement).value).toBe("Acme");
      fireEvent.change(name, { target: { value: "Acme 2" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await waitFor(() =>
        expect(api.calls.find((call) => call.method === "PATCH")?.body).toMatchObject({
          id: "c1",
          name: "Acme 2",
          seats: 12,
          vip: true,
        }),
      );

      const row = screen.getByText("Acme").closest("tr") as HTMLTableRowElement;
      fireEvent.click(within(row).getByRole("button", { name: "Delete" }));
      await screen.findByText("Delete Customer?");
      const forms = Array.from(document.querySelectorAll("form"));
      const confirm = forms[forms.length - 1];
      fireEvent.click(within(confirm).getByRole("button", { name: "Delete" }));
      await waitFor(() => expect(api.calls.some((call) => call.method === "DELETE" && call.url.includes("id=c1"))).toBe(true));

      fireEvent.click(screen.getByLabelText("Select c1"));
      fireEvent.click(screen.getByRole("button", { name: "Delete selected" }));
      await screen.findByText("Delete 1 records?");
      const bulkForms = Array.from(document.querySelectorAll("form"));
      fireEvent.click(within(bulkForms[bulkForms.length - 1]).getByRole("button", { name: "Delete" }));
      await waitFor(() =>
        expect(api.calls.find((call) => call.url === "/api/resources/customers/bulk")?.body).toEqual({ action: "delete", ids: ["c1"] }),
      );
    } finally {
      api.restore();
    }
  });

  it("shows schema/list errors and an empty state with a working create action", async () => {
    const api = mockPluginApi([{ path: "/api/resources/customers/schema", status: 500, body: { detail: "Schema unavailable" } }]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" />
        </TestHarness>,
      );
      expect(await screen.findByText("Schema unavailable")).toBeTruthy();
    } finally {
      api.restore();
    }
    cleanup();
    const api2 = mockPluginApi([
      { path: "/api/resources/customers/schema", body: { resource: schema } },
      { path: /^\/api\/resources\/customers(\?.*)?$/, body: { items: [], total: 0, page: 1, pageSize: 20 } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" readOnly />
        </TestHarness>,
      );
      expect(await screen.findByText("No customers found")).toBeTruthy();
      expect(screen.queryByRole("button", { name: "New Customer" })).toBeNull();
    } finally {
      api2.restore();
    }
    cleanup();
    const api3 = mockPluginApi([
      { path: /^\/api\/resources\/customers(\?.*)?$/, status: 503, body: { message: "List unavailable" } },
      ...routes(),
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" />
        </TestHarness>,
      );
      expect(await screen.findByText("List unavailable")).toBeTruthy();
    } finally {
      api3.restore();
    }
  });

  it("supports select all, page size, readOnly rows, option filters and validation errors", async () => {
    const api = mockPluginApi(
      routes([
        { method: "POST", path: "/api/resources/customers", status: 409, body: { message: "Duplicate code" } },
      ]),
    );
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" pageSize={10} />
        </TestHarness>,
      );
      expect(await screen.findByText("Acme")).toBeTruthy();
      fireEvent.click(screen.getByLabelText("Select all records"));
      expect(await screen.findByText("1 selected")).toBeTruthy();
      fireEvent.click(screen.getByLabelText("Select all records"));
      expect(screen.queryByText("1 selected")).toBeNull();
      fireEvent.click(screen.getByRole("button", { name: "New Customer" }));
      fireEvent.change(await screen.findByLabelText("Seats"), { target: { value: "1.5" } });
      fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Bad" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Seats must be a whole number.")).toBeTruthy();
      fireEvent.change(screen.getByLabelText("Seats"), { target: { value: "2" } });
      fireEvent.change(screen.getByLabelText("Metadata"), { target: { value: "{bad" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Metadata must be valid JSON.")).toBeTruthy();
      fireEvent.change(screen.getByLabelText("Metadata"), { target: { value: "{}" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Duplicate code")).toBeTruthy();
    } finally {
      api.restore();
    }
  });

  it("renders localized Chinese copy for labels, buttons, aria-labels, validation, confirm and empty state", async () => {
    localStorage.setItem("lang", "zh");
    const api = mockPluginApi(routes());
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" />
        </TestHarness>,
      );
      expect(await screen.findByText("Acme")).toBeTruthy();
      expect(screen.getByRole("button", { name: "新建Customer" })).toBeTruthy();
      expect(screen.queryByRole("button", { name: "New Customer" })).toBeNull();
      expect(screen.getByText("操作")).toBeTruthy();
      expect(screen.queryByText("Actions")).toBeNull();
      expect(screen.getByText("是")).toBeTruthy();
      expect(screen.getByLabelText("搜索")).toBeTruthy();
      expect(screen.getByLabelText("按Name排序")).toBeTruthy();
      expect(screen.getByLabelText("按Seats筛选")).toBeTruthy();
      expect(screen.getByLabelText("全选记录")).toBeTruthy();
      expect(screen.getByLabelText("选择 c1")).toBeTruthy();
      expect(screen.getByRole("button", { name: "编辑" })).toBeTruthy();

      fireEvent.click(screen.getByRole("button", { name: "新建Customer" }));
      fireEvent.click(await screen.findByRole("button", { name: "保存" }));
      expect(await screen.findByText("Name为必填项。")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "取消" }));

      const row = screen.getByText("Acme").closest("tr") as HTMLTableRowElement;
      fireEvent.click(within(row).getByRole("button", { name: "删除" }));
      expect(await screen.findByText("删除Customer？")).toBeTruthy();
      expect(screen.getByText("此记录将被永久删除。")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "取消" }));

      fireEvent.click(screen.getByLabelText("选择 c1"));
      expect(await screen.findByText("已选 1 项")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "删除所选" }));
      expect(await screen.findByText("删除这 1 条记录？")).toBeTruthy();
      expect(screen.getByText("所选记录将被永久删除。")).toBeTruthy();
    } finally {
      api.restore();
    }

    cleanup();
    const emptyApi = mockPluginApi([
      { path: "/api/resources/customers/schema", body: { resource: schema } },
      { path: /^\/api\/resources\/customers(\?.*)?$/, body: { items: [], total: 0, page: 1, pageSize: 20 } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" />
        </TestHarness>,
      );
      expect(await screen.findByText("未找到customers")).toBeTruthy();
      expect(screen.getByText("请调整搜索或筛选条件，或创建第一条记录。")).toBeTruthy();
    } finally {
      emptyApi.restore();
    }
  });

  it("allows host resources to override built-in resource defaults while preserving other defaults", async () => {
    const api = mockPluginApi(routes());
    try {
      render(
        <TestHarness resources={{ en: { resource: { new: "Add {{label}}", actions: "Manage" } } }}>
          <ResourcePage resource="customers" />
        </TestHarness>,
      );
      expect(await screen.findByText("Acme")).toBeTruthy();
      expect(screen.getByRole("button", { name: "Add Customer" })).toBeTruthy();
      expect(screen.queryByRole("button", { name: "New Customer" })).toBeNull();
      expect(screen.getByText("Manage")).toBeTruthy();
      expect(screen.getByRole("button", { name: "Edit" })).toBeTruthy();
      expect(screen.getByRole("button", { name: "Delete" })).toBeTruthy();
    } finally {
      api.restore();
    }
  });

  it("provides complete built-in resource translations across all five languages", () => {
    const flattenKeys = (obj: Record<string, unknown>, prefix = ""): string[] => {
      const keys: string[] = [];
      for (const [k, v] of Object.entries(obj)) {
        const next = prefix ? `${prefix}.${k}` : k;
        if (v != null && typeof v === "object") {
          keys.push(...flattenKeys(v as Record<string, unknown>, next));
        } else {
          keys.push(next);
        }
      }
      return keys;
    };

    const enKeys = flattenKeys(RESOURCE_DEFAULT_I18N.en as unknown as Record<string, unknown>);
    expect(enKeys.length).toBeGreaterThan(0);

    const vars = { label: "Item", plural: "Items", field: "Name", id: "1", count: 2 };
    for (const { code } of LANGS) {
      const langKeys = flattenKeys(RESOURCE_DEFAULT_I18N[code] as unknown as Record<string, unknown>);
      expect(langKeys).toEqual(enKeys);

      localStorage.setItem("lang", code);
      const rendered: Record<string, string> = {};
      function Probe() {
        const { t } = useI18n();
        for (const key of enKeys) {
          rendered[key] = t(key, vars);
        }
        return null;
      }
      render(
        <I18nProvider>
          <Probe />
        </I18nProvider>,
      );
      for (const key of enKeys) {
        expect(rendered[key]).toBeTruthy();
        expect(rendered[key]).not.toBe(key);
        expect(rendered[key]).not.toMatch(/\{\{\w+\}\}/);
      }
      cleanup();
    }
  });

  it("loads relation field options and submits the chosen record id", async () => {
    const ticketSchema: ResourceSchema = {
      slug: "tickets",
      label: "Ticket",
      pluralLabel: "Tickets",
      fields: [
        { name: "subject", type: "string", label: "Subject", required: true, listColumn: true },
        {
          name: "customer_id",
          type: "string",
          label: "Customer",
          required: true,
          listColumn: true,
          relation: { resource: "customers", labelField: "name" },
        },
      ],
    };
    const api = mockPluginApi([
      { path: "/api/resources/tickets/schema", body: { resource: ticketSchema } },
      { path: /^\/api\/resources\/tickets(\?.*)?$/, body: { items: [{ id: "t1", subject: "Login bug", customer_id: "c-legacy" }], total: 1, page: 1, pageSize: 20 } },
      { path: /^\/api\/resources\/customers(\?.*)?$/, body: { items: [{ id: "c1", name: "Acme Corp" }, { id: "c2", name: "Beta LLC" }], total: 2, page: 1, pageSize: 200 } },
      { method: "POST", path: "/api/resources/tickets", body: { item: { id: "t2", subject: "Billing", customer_id: "c2" } } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="tickets" />
        </TestHarness>,
      );
      expect(await screen.findByText("Login bug")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "New Ticket" }));
      fireEvent.change(await screen.findByLabelText("Subject"), { target: { value: "Billing" } });
      await waitFor(() => expect(api.calls.some((call) => call.url.includes("/api/resources/customers?pageSize=200"))).toBe(true));
      fireEvent.click(screen.getByLabelText("Customer"));
      const option = await screen.findByRole("option", { name: "Beta LLC" });
      fireEvent.pointerDown(option);
      fireEvent.click(option);
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await waitFor(() =>
        expect(api.calls.find((call) => call.method === "POST" && call.url === "/api/resources/tickets")?.body).toMatchObject({
          subject: "Billing",
          customer_id: "c2",
        }),
      );
    } finally {
      api.restore();
    }
  });

  it("executes custom actions, gates confirm actions, shows errors, and filters readOnly actions", async () => {
    const successSpy = vi.spyOn(toast, "success").mockImplementation(() => "1");
    const errorSpy = vi.spyOn(toast, "error").mockImplementation(() => "2");
    const actionSchema: ResourceSchema = {
      ...schema,
      actions: [
        { name: "close", label: "Close", variant: "outline", roles: ["owner", "admin", "member"] },
        { name: "purge", label: "Purge", variant: "destructive", confirm: "Permanently purge this record?", roles: ["owner", "admin"] },
        { name: "sync", label: "Sync", variant: "default" },
      ],
    };
    const api = mockPluginApi([
      { path: "/api/resources/customers/schema", body: { resource: actionSchema } },
      { path: /^\/api\/resources\/customers(\?.*)?$/, body: { items: [record], total: 1, page: 1, pageSize: 20 } },
      { method: "POST", path: "/api/resources/customers/actions/close", body: { result: { status: "resolved" } } },
      { method: "POST", path: "/api/resources/customers/actions/purge", body: { result: { purged: true } } },
      { method: "POST", path: "/api/resources/customers/actions/sync", status: 422, body: { message: "Sync blocked" } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" />
        </TestHarness>,
      );
      expect(await screen.findByText("Acme")).toBeTruthy();
      const listCallsBefore = api.calls.filter((call) => call.method === "GET" && call.url.startsWith("/api/resources/customers?")).length;
      const row = screen.getByText("Acme").closest("tr") as HTMLTableRowElement;

      fireEvent.click(within(row).getByRole("button", { name: "Close" }));
      await waitFor(() =>
        expect(api.calls.find((call) => call.url === "/api/resources/customers/actions/close")?.body).toEqual({ id: "c1" }),
      );
      await waitFor(() => expect(successSpy).toHaveBeenCalledWith("Close completed"));
      await waitFor(() =>
        expect(api.calls.filter((call) => call.method === "GET" && call.url.startsWith("/api/resources/customers?")).length).toBeGreaterThan(listCallsBefore),
      );

      fireEvent.click(within(row).getByRole("button", { name: "Purge" }));
      expect(await screen.findByText("Permanently purge this record?")).toBeTruthy();
      expect(api.calls.some((call) => call.url === "/api/resources/customers/actions/purge")).toBe(false);
      const forms = Array.from(document.querySelectorAll("form"));
      fireEvent.click(within(forms[forms.length - 1]).getByRole("button", { name: "Purge" }));
      await waitFor(() =>
        expect(api.calls.find((call) => call.url === "/api/resources/customers/actions/purge")?.body).toEqual({ id: "c1" }),
      );

      fireEvent.click(within(row).getByRole("button", { name: "Sync" }));
      expect(await screen.findByText("Sync blocked")).toBeTruthy();
      expect(errorSpy).toHaveBeenCalledWith("Sync blocked");
    } finally {
      api.restore();
    }

    cleanup();
    const roApi = mockPluginApi([
      { path: "/api/resources/customers/schema", body: { resource: actionSchema } },
      { path: /^\/api\/resources\/customers(\?.*)?$/, body: { items: [record], total: 1, page: 1, pageSize: 20 } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" readOnly />
        </TestHarness>,
      );
      expect(await screen.findByText("Acme")).toBeTruthy();
      expect(screen.getByRole("button", { name: "Close" })).toBeTruthy();
      expect(screen.queryByRole("button", { name: "Purge" })).toBeNull();
      expect(screen.queryByRole("button", { name: "Sync" })).toBeNull();
      expect(screen.queryByRole("button", { name: "Edit" })).toBeNull();
    } finally {
      roApi.restore();
    }
  });

  it("renders file and rich-text fields safely, uploads files, surfaces upload errors, and previews sanitized rich-text", async () => {
    const errorSpy = vi.spyOn(toast, "error").mockImplementation(() => "err-1");
    const mediaSchema: ResourceSchema = {
      slug: "articles",
      label: "Article",
      pluralLabel: "Articles",
      fields: [
        { name: "title", type: "string", label: "Title", required: true, listColumn: true },
        { name: "cover", type: "file", label: "Cover", widget: "upload", required: true, listColumn: true },
        { name: "body", type: "rich-text", label: "Body", widget: "rich-text", required: true, listColumn: true },
      ],
    };
    const articleRecord = {
      id: "a1",
      title: "Launch",
      cover: "42",
      body: "<p>Hello <strong>world</strong> from Octarq</p>",
    };
    const api = mockPluginApi([
      { path: "/api/resources/articles/schema", body: { resource: mediaSchema } },
      { path: /^\/api\/resources\/articles(\?.*)?$/, body: { items: [articleRecord], total: 1, page: 1, pageSize: 20 } },
      { method: "POST", path: "/api/files/upload", body: { file: { id: 99, name: "banner.png", size: 512, contentType: "image/png" } } },
      { method: "PATCH", path: "/api/resources/articles", body: { item: { ...articleRecord, cover: "99" } } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="articles" />
        </TestHarness>,
      );
      expect(await screen.findByText("Launch")).toBeTruthy();
      const fileCellLink = screen.getByRole("link", { name: "#42" }) as HTMLAnchorElement;
      expect(fileCellLink.getAttribute("href")).toBe("/api/files/42/download");
      const richCell = screen.getByText("Hello world from Octarq");
      expect(richCell.querySelector("strong")).toBeNull();

      fireEvent.click(screen.getByRole("button", { name: "Edit" }));
      const preview = await screen.findByTestId("rich-text-preview-body");
      expect(preview.querySelector("strong")?.textContent).toBe("world");
      expect(screen.getAllByText("#42").length).toBeGreaterThanOrEqual(2);

      const fileInput = screen.getByLabelText("Cover") as HTMLInputElement;
      const sampleFile = new File(["png-bytes"], "banner.png", { type: "image/png" });
      fireEvent.change(fileInput, { target: { files: [sampleFile] } });

      expect(await screen.findByText("banner.png")).toBeTruthy();
      const downloadLink = screen.getByRole("link", { name: "Download" }) as HTMLAnchorElement;
      expect(downloadLink.getAttribute("href")).toBe("/api/files/99/download");

      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await waitFor(() =>
        expect(api.calls.find((call) => call.method === "PATCH" && call.url === "/api/resources/articles")?.body).toMatchObject({
          id: "a1",
          cover: "99",
        }),
      );

      fireEvent.click(screen.getByRole("button", { name: "Edit" }));
      const clearBtn = await screen.findByRole("button", { name: "Clear" });
      fireEvent.click(clearBtn);
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Cover is required.")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    } finally {
      api.restore();
    }

    cleanup();
    const failApi = mockPluginApi([
      { path: "/api/resources/articles/schema", body: { resource: mediaSchema } },
      { path: /^\/api\/resources\/articles(\?.*)?$/, body: { items: [articleRecord], total: 1, page: 1, pageSize: 20 } },
      { method: "POST", path: "/api/files/upload", status: 413, body: { detail: "File too large" } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="articles" />
        </TestHarness>,
      );
      expect(await screen.findByText("Launch")).toBeTruthy();
      fireEvent.click(screen.getByRole("button", { name: "New Article" }));
      const fileInput = (await screen.findByLabelText("Cover")) as HTMLInputElement;
      fireEvent.change(fileInput, { target: { files: [new File(["big"], "huge.bin", { type: "application/octet-stream" })] } });
      expect(await screen.findByText("File too large")).toBeTruthy();
      expect(errorSpy).toHaveBeenCalledWith("File too large");
    } finally {
      failApi.restore();
    }
  });

  it("renders email, url, date, color, and tags controls, validates tags, handles optional color/tag clearing, and formats table previews", async () => {
    const siteUrl = ["https", "/" + "/acme.test/portal"].join(":");
    const updatedUrl = ["https", "/" + "/beta.test/home"].join(":");
    const advancedSchema: ResourceSchema = {
      slug: "profiles",
      label: "Profile",
      pluralLabel: "Profiles",
      fields: [
        { name: "email", type: "email", label: "Email", widget: "email", required: true, listColumn: true },
        { name: "website", type: "url", label: "Website", widget: "url", listColumn: true },
        { name: "due_date", type: "date", label: "Due date", widget: "date", listColumn: true },
        { name: "accent", type: "color", label: "Accent", widget: "color", listColumn: true },
        { name: "tags", type: "tags", label: "Tags", widget: "tags", required: true, listColumn: true },
        { name: "extra_tags", type: "tags", label: "Extra tags", widget: "tags", listColumn: true },
      ],
    };
    const existingRecord = {
      id: "p1",
      email: "ops@acme.test",
      website: siteUrl,
      due_date: "2026-06-15",
      accent: "#1a2b3c",
      tags: ["vip", "enterprise"],
      extra_tags: ["legacy", "north"],
    };
    const api = mockPluginApi([
      { path: "/api/resources/profiles/schema", body: { resource: advancedSchema } },
      { path: /^\/api\/resources\/profiles(\?.*)?$/, body: { items: [existingRecord], total: 1, page: 1, pageSize: 20 } },
      { method: "POST", path: "/api/resources/profiles", body: { item: { ...existingRecord, id: "p2" } } },
      { method: "PATCH", path: "/api/resources/profiles", body: { item: { ...existingRecord, accent: "", extra_tags: [] } } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="profiles" />
        </TestHarness>,
      );

      expect(await screen.findByText("ops@acme.test")).toBeTruthy();
      const siteLink = screen.getByRole("link", { name: siteUrl }) as HTMLAnchorElement;
      expect(siteLink.getAttribute("href")).toBe(siteUrl);
      expect(screen.getByText("2026-06-15")).toBeTruthy();
      expect(screen.getByText("#1a2b3c")).toBeTruthy();
      expect(screen.getByText("vip, enterprise")).toBeTruthy();
      expect(screen.getByText("legacy, north")).toBeTruthy();

      fireEvent.click(screen.getByRole("button", { name: "New Profile" }));
      const emailInput = (await screen.findByLabelText("Email")) as HTMLInputElement;
      const urlInput = screen.getByLabelText("Website") as HTMLInputElement;
      const dateInput = screen.getByLabelText("Due date") as HTMLInputElement;
      const colorInput = screen.getByLabelText("Accent") as HTMLInputElement;
      const tagsInput = screen.getByLabelText("Tags") as HTMLInputElement;

      expect(emailInput.type).toBe("email");
      expect(urlInput.type).toBe("url");
      expect(dateInput.type).toBe("date");
      expect(colorInput.type).toBe("color");
      expect(colorInput.value).toBe("#000000");
      expect(screen.getByTestId("color-value-accent").textContent).toBe("—");

      fireEvent.change(emailInput, { target: { value: "new@beta.test" } });
      fireEvent.change(urlInput, { target: { value: updatedUrl } });
      fireEvent.change(dateInput, { target: { value: "2026-07-20" } });

      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Tags is required.")).toBeTruthy();

      fireEvent.change(tagsInput, { target: { value: "bug,  bug " } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Tags cannot contain duplicate tags.")).toBeTruthy();

      const tooMany = Array.from({ length: 33 }, (_, i) => `t${i}`).join(", ");
      fireEvent.change(tagsInput, { target: { value: tooMany } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Tags can contain at most 32 tags.")).toBeTruthy();

      fireEvent.change(tagsInput, { target: { value: "a".repeat(51) } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Each tag in Tags can contain at most 50 characters.")).toBeTruthy();

      fireEvent.change(tagsInput, { target: { value: "  alpha , , beta , " } });
      const preview = screen.getByTestId("tags-preview-tags");
      expect(within(preview).getByText("alpha")).toBeTruthy();
      expect(within(preview).getByText("beta")).toBeTruthy();

      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await waitFor(() => {
        const postCall = api.calls.find((call) => call.method === "POST" && call.url === "/api/resources/profiles");
        expect(postCall?.body).toEqual({
          email: "new@beta.test",
          website: updatedUrl,
          due_date: "2026-07-20",
          tags: ["alpha", "beta"],
        });
      });

      fireEvent.click(screen.getByRole("button", { name: "Edit" }));
      const editTags = (await screen.findByLabelText("Tags")) as HTMLInputElement;
      const editExtraTags = screen.getByLabelText("Extra tags") as HTMLInputElement;
      expect(editTags.value).toBe("vip, enterprise");
      expect(editExtraTags.value).toBe("legacy, north");
      expect(screen.getByTestId("color-value-accent").textContent).toBe("#1a2b3c");

      fireEvent.click(screen.getByRole("button", { name: "Clear" }));
      expect(screen.getByTestId("color-value-accent").textContent).toBe("—");
      fireEvent.change(editExtraTags, { target: { value: "  ,  " } });

      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await waitFor(() => {
        const patchCall = api.calls.find((call) => call.method === "PATCH" && call.url === "/api/resources/profiles");
        expect(patchCall?.body).toMatchObject({
          id: "p1",
          accent: "",
          tags: ["vip", "enterprise"],
          extra_tags: [],
        });
      });
    } finally {
      api.restore();
    }
  });

  it("renders multiselect, time, decimal, and many-relation controls with validation, canonicalization, clearing, and table formatting", async () => {
    const invoiceSchema: ResourceSchema = {
      slug: "invoices",
      label: "Invoice",
      pluralLabel: "Invoices",
      fields: [
        { name: "title", type: "string", label: "Title", required: true, listColumn: true },
        {
          name: "channels",
          type: "multiselect",
          label: "Channels",
          widget: "multiselect",
          options: ["email", "slack", "sms"],
          required: true,
          listColumn: true,
        },
        {
          name: "extra_channels",
          type: "multiselect",
          label: "Extra channels",
          widget: "multiselect",
          options: ["webhook", "pager"],
        },
        { name: "cutoff_time", type: "time", label: "Cutoff time", widget: "time", required: true, listColumn: true },
        { name: "amount", type: "decimal", label: "Amount", widget: "decimal", required: true, listColumn: true },
        {
          name: "customer_ids",
          type: "string",
          label: "Customers",
          required: true,
          listColumn: true,
          relation: { resource: "customers", labelField: "name", many: true },
        },
        {
          name: "cc_customer_ids",
          type: "string",
          label: "CC customers",
          relation: { resource: "customers", labelField: "name", many: true },
        },
      ],
    };
    const existingInvoice = {
      id: "inv-1",
      title: "May Retainer",
      channels: ["email", "slack"],
      extra_channels: ["webhook"],
      cutoff_time: "09:30:15",
      amount: "123456789012345678.123456",
      customer_ids: ["c1", "c2"],
      cc_customer_ids: ["c1"],
    };
    const api = mockPluginApi([
      { path: "/api/resources/invoices/schema", body: { resource: invoiceSchema } },
      { path: /^\/api\/resources\/invoices(\?.*)?$/, body: { items: [existingInvoice], total: 1, page: 1, pageSize: 20 } },
      {
        path: /^\/api\/resources\/customers(\?.*)?$/,
        body: {
          items: [
            { id: "c1", name: "Acme Corp" },
            { id: "c2", name: "Beta LLC" },
            { id: "c3", name: "Gamma Inc" },
          ],
          total: 3,
          page: 1,
          pageSize: 200,
        },
      },
      { method: "POST", path: "/api/resources/invoices", body: { item: { ...existingInvoice, id: "inv-2" } } },
      { method: "PATCH", path: "/api/resources/invoices", body: { item: { ...existingInvoice, extra_channels: [], cc_customer_ids: [] } } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="invoices" />
        </TestHarness>,
      );

      expect(await screen.findByText("May Retainer")).toBeTruthy();
      expect(screen.getByText("email, slack")).toBeTruthy();
      expect(screen.getByText("09:30:15")).toBeTruthy();
      expect(screen.getByText("123456789012345678.123456")).toBeTruthy();
      expect(await screen.findByText("Acme Corp, Beta LLC")).toBeTruthy();

      fireEvent.click(screen.getByRole("button", { name: "New Invoice" }));
      fireEvent.change(await screen.findByLabelText("Title"), { target: { value: "June Retainer" } });

      const timeInput = screen.getByLabelText("Cutoff time") as HTMLInputElement;
      const amountInput = screen.getByLabelText("Amount") as HTMLInputElement;
      expect(timeInput.type).toBe("time");
      expect(amountInput.type).toBe("text");
      expect(amountInput.inputMode).toBe("decimal");

      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Channels is required.")).toBeTruthy();

      const channelsGroup = screen.getByRole("group", { name: "Channels" });
      fireEvent.click(within(channelsGroup).getByLabelText("email"));
      fireEvent.click(within(channelsGroup).getByLabelText("sms"));

      fireEvent.change(timeInput, { target: { value: "25:00" } });
      expect(timeInput.value).toBe("");
      fireEvent.change(amountInput, { target: { value: "10.00" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Cutoff time is required.")).toBeTruthy();

      fireEvent.change(timeInput, { target: { value: "14:45:30" } });

      fireEvent.change(amountInput, { target: { value: "1e5" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Amount must be a decimal with up to 18 integer digits and 6 fractional digits.")).toBeTruthy();

      fireEvent.change(amountInput, { target: { value: "1234567890123456789" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Amount must be a decimal with up to 18 integer digits and 6 fractional digits.")).toBeTruthy();

      fireEvent.change(amountInput, { target: { value: "1.1234567" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Amount must be a decimal with up to 18 integer digits and 6 fractional digits.")).toBeTruthy();

      fireEvent.change(amountInput, { target: { value: "+0012.3400" } });
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      expect(await screen.findByText("Customers is required.")).toBeTruthy();

      const customersGroup = screen.getByRole("group", { name: "Customers" });
      await within(customersGroup).findByLabelText("Acme Corp");
      fireEvent.click(within(customersGroup).getByLabelText("Acme Corp"));
      fireEvent.click(within(customersGroup).getByLabelText("Gamma Inc"));

      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await waitFor(() => {
        const postCall = api.calls.find((call) => call.method === "POST" && call.url === "/api/resources/invoices");
        expect(postCall?.body).toEqual({
          title: "June Retainer",
          channels: ["email", "sms"],
          cutoff_time: "14:45:30",
          amount: "12.34",
          customer_ids: ["c1", "c3"],
        });
      });

      fireEvent.click(screen.getByRole("button", { name: "Edit" }));
      const editAmount = (await screen.findByLabelText("Amount")) as HTMLInputElement;
      expect(editAmount.value).toBe("123456789012345678.123456");
      fireEvent.change(editAmount, { target: { value: "-0.00" } });

      const editExtraChannels = screen.getByRole("group", { name: "Extra channels" });
      fireEvent.click(within(editExtraChannels).getByLabelText("webhook"));

      const editCcCustomers = screen.getByRole("group", { name: "CC customers" });
      await within(editCcCustomers).findByLabelText("Acme Corp");
      fireEvent.click(within(editCcCustomers).getByLabelText("Acme Corp"));

      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await waitFor(() => {
        const patchCall = api.calls.find((call) => call.method === "PATCH" && call.url === "/api/resources/invoices");
        expect(patchCall?.body).toMatchObject({
          id: "inv-1",
          channels: ["email", "slack"],
          extra_channels: [],
          cutoff_time: "09:30:15",
          amount: "0",
          customer_ids: ["c1", "c2"],
          cc_customer_ids: [],
        });
      });
    } finally {
      api.restore();
    }
  });

  it("resolves single and many relation labels in table cells via batched id.in queries", async () => {
    const orderSchema: ResourceSchema = {
      slug: "orders",
      label: "Order",
      pluralLabel: "Orders",
      fields: [
        { name: "title", type: "string", label: "Title", required: true, listColumn: true },
        {
          name: "customer_id",
          type: "string",
          label: "Customer",
          listColumn: true,
          relation: { resource: "customers", labelField: "name" },
        },
        {
          name: "watcher_ids",
          type: "string",
          label: "Watchers",
          listColumn: true,
          relation: { resource: "customers", labelField: "name", many: true },
        },
        {
          name: "owner_id",
          type: "string",
          label: "Owner",
          listColumn: false,
          relation: { resource: "users", labelField: "full_name" },
        },
      ],
    };
    const api = mockPluginApi([
      { path: "/api/resources/orders/schema", body: { resource: orderSchema } },
      {
        path: /^\/api\/resources\/orders(\?.*)?$/,
        body: {
          items: [
            { id: "o1", title: "Order 1", customer_id: "c1", watcher_ids: ["c2", "c1"], owner_id: "u1" },
            { id: "o2", title: "Order 2", customer_id: "c1", watcher_ids: [], owner_id: "u2" },
          ],
          total: 2,
          page: 1,
          pageSize: 20,
        },
      },
      {
        path: /^\/api\/resources\/customers(\?.*)?$/,
        body: {
          items: [
            { id: "c1", name: "Acme Corp" },
            { id: "c2", name: "Beta LLC" },
          ],
          total: 2,
          page: 1,
          pageSize: 2,
        },
      },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="orders" />
        </TestHarness>,
      );
      expect(await screen.findByText("Order 1")).toBeTruthy();
      expect(await screen.findByText("Beta LLC, Acme Corp")).toBeTruthy();
      expect(screen.getAllByText("Acme Corp")).toHaveLength(2);
      const row2 = screen.getByText("Order 2").closest("tr") as HTMLTableRowElement;
      expect(within(row2).getByText("—")).toBeTruthy();

      const customerCalls = api.calls.filter((call) => call.method === "GET" && call.url.startsWith("/api/resources/customers"));
      expect(customerCalls).toHaveLength(1);
      const searchParams = new URLSearchParams(customerCalls[0].url.split("?")[1] ?? "");
      expect(searchParams.get("pageSize")).toBe("2");
      expect(JSON.parse(searchParams.get("filter") ?? "{}")).toEqual({ id: { in: ["c1", "c2"] } });
      expect(api.calls.some((call) => call.url.startsWith("/api/resources/users"))).toBe(false);
    } finally {
      api.restore();
    }
  });

  it("falls back to raw IDs when relation labels are missing, empty, or lookup fails without showing an error alert", async () => {
    const ticketSchema: ResourceSchema = {
      slug: "tickets",
      label: "Ticket",
      pluralLabel: "Tickets",
      fields: [
        { name: "subject", type: "string", label: "Subject", required: true, listColumn: true },
        {
          name: "customer_id",
          type: "string",
          label: "Customer",
          listColumn: true,
          relation: { resource: "customers", labelField: "name" },
        },
        {
          name: "cc_ids",
          type: "string",
          label: "CC",
          listColumn: true,
          relation: { resource: "customers", labelField: "name", many: true },
        },
      ],
    };
    const api = mockPluginApi([
      { path: "/api/resources/tickets/schema", body: { resource: ticketSchema } },
      {
        path: /^\/api\/resources\/tickets(\?.*)?$/,
        body: {
          items: [{ id: "t1", subject: "Edge case", customer_id: "c3", cc_ids: ["c1", "c2", "c3"] }],
          total: 1,
          page: 1,
          pageSize: 20,
        },
      },
      {
        path: /^\/api\/resources\/customers(\?.*)?$/,
        body: {
          items: [
            { id: "c1", name: "Acme Corp" },
            { id: "c2", name: "   " },
          ],
          total: 2,
          page: 1,
          pageSize: 3,
        },
      },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="tickets" />
        </TestHarness>,
      );
      expect(await screen.findByText("Edge case")).toBeTruthy();
      expect(await screen.findByText("Acme Corp, c2, c3")).toBeTruthy();
      expect(screen.getByText("c3")).toBeTruthy();
      expect(screen.queryByRole("alert")).toBeNull();
    } finally {
      api.restore();
    }

    cleanup();
    const failApi = mockPluginApi([
      { path: "/api/resources/tickets/schema", body: { resource: ticketSchema } },
      {
        path: /^\/api\/resources\/tickets(\?.*)?$/,
        body: {
          items: [{ id: "t1", subject: "Fallback row", customer_id: "c1", cc_ids: ["c1", "c2"] }],
          total: 1,
          page: 1,
          pageSize: 20,
        },
      },
      { path: /^\/api\/resources\/customers(\?.*)?$/, status: 500, body: { message: "Customers down" } },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="tickets" />
        </TestHarness>,
      );
      expect(await screen.findByText("Fallback row")).toBeTruthy();
      await waitFor(() =>
        expect(failApi.calls.some((call) => call.url.startsWith("/api/resources/customers"))).toBe(true),
      );
      expect(screen.getByText("c1")).toBeTruthy();
      expect(screen.getByText("c1, c2")).toBeTruthy();
      expect(screen.queryByRole("alert")).toBeNull();
    } finally {
      failApi.restore();
    }
  });

  it("skips relation label lookups when there are no relation columns or no referenced IDs", async () => {
    const plainApi = mockPluginApi(routes());
    try {
      render(
        <TestHarness>
          <ResourcePage resource="customers" />
        </TestHarness>,
      );
      expect(await screen.findByText("Acme")).toBeTruthy();
      expect(plainApi.calls.filter((call) => call.url.includes("filter="))).toHaveLength(0);
    } finally {
      plainApi.restore();
    }

    cleanup();
    const emptyRelSchema: ResourceSchema = {
      slug: "tickets",
      label: "Ticket",
      pluralLabel: "Tickets",
      fields: [
        { name: "subject", type: "string", label: "Subject", required: true, listColumn: true },
        {
          name: "customer_id",
          type: "string",
          label: "Customer",
          listColumn: true,
          relation: { resource: "customers", labelField: "name" },
        },
      ],
    };
    const emptyRelApi = mockPluginApi([
      { path: "/api/resources/tickets/schema", body: { resource: emptyRelSchema } },
      {
        path: /^\/api\/resources\/tickets(\?.*)?$/,
        body: {
          items: [
            { id: "t1", subject: "Unassigned 1", customer_id: null },
            { id: "t2", subject: "Unassigned 2", customer_id: "" },
          ],
          total: 2,
          page: 1,
          pageSize: 20,
        },
      },
    ]);
    try {
      render(
        <TestHarness>
          <ResourcePage resource="tickets" />
        </TestHarness>,
      );
      expect(await screen.findByText("Unassigned 1")).toBeTruthy();
      expect(screen.getAllByText("—")).toHaveLength(2);
      expect(emptyRelApi.calls.some((call) => call.url.startsWith("/api/resources/customers"))).toBe(false);
    } finally {
      emptyRelApi.restore();
    }
  });
});

describe("resourceApi", () => {
  it("builds list queries and maps failures", async () => {
    expect(buildListQuery()).toBe("");
    expect(buildListQuery({ page: 2, pageSize: 50, sort: "-name", q: "x", filter: { status: "active" } })).toBe(
      "?page=2&pageSize=50&sort=-name&q=x&filter=%7B%22status%22%3A%22active%22%7D",
    );
    const api = mockPluginApi([
      { path: "/api/resources/customers/get?id=c1", body: { item: record } },
      { path: "/api/resources/customers/bulk", method: "POST", body: { action: "delete", affected: 1 } },
      { path: "/api/resources/customers/actions/close", method: "POST", body: { result: { status: "resolved" } } },
      { path: "/api/resources/customers", method: "PATCH", status: 422, body: { detail: "Bad fields" } },
    ]);
    try {
      expect((await resourceApi.get("customers", "c1")).item.name).toBe("Acme");
      expect(await resourceApi.bulk("customers", { action: "delete", ids: ["c1"] })).toEqual({ action: "delete", affected: 1 });
      expect(await resourceApi.action("customers", "close", "c1", { reason: "done" })).toEqual({ result: { status: "resolved" } });
      expect(api.calls.find((call) => call.url === "/api/resources/customers/actions/close")?.body).toEqual({ id: "c1", input: { reason: "done" } });
      await expect(resourceApi.update("customers", "c1", { name: "x" })).rejects.toBeInstanceOf(ResourceApiError);
      await expect(resourceApi.update("customers", "c1", { name: "x" })).rejects.toThrow("Bad fields");
    } finally {
      api.restore();
    }
    expect(resourceErrorMessage(new Error("plain"))).toBe("plain");
    expect(resourceErrorMessage("bad")).toBe("The request failed. Try again.");
  });
});
