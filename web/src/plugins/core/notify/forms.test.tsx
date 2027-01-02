// @vitest-environment happy-dom
import { useState } from "react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { cleanup, screen, waitFor, fireEvent } from "@testing-library/react";
import { ConfirmBridge } from "../../../ConfirmBridge";
import { IntegrationConfigBridge } from "../../../pages/settings/vault/IntegrationConfigBridge";
import { renderWithProviders as renderShared } from "../../../test/render";
import { registerUIPlugin, resetRegistry, NotificationChannelFormContext } from "@octarq/plugin-sdk";
import notifyPlugin from "./index";
import TelegramForm from "./TelegramForm";
import SlackForm from "./SlackForm";
import WebhookForm from "./WebhookForm";
import EmailForm from "./EmailForm";
import { NotificationChannels } from "../../../pages/settings/notifications";
import { NotificationChannelType, NotificationChannel } from "../../../api";

function jsonResponse(body: unknown, status = 200) {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
    headers: { get: (name: string) => (name === "content-type" ? "application/json" : null) },
  };
}

const mockChannelTypes: NotificationChannelType[] = [
  {
    type: "telegram",
    title: "Telegram Bot",
    description: "Send alerts to a Telegram chat or channel",
    icon: "telegram",
  },
  {
    type: "webhook",
    title: "HTTP Webhook",
    description: "Post JSON payload to an external HTTP URL",
    icon: "webhook",
  },
];

const mockChannels: NotificationChannel[] = [
  {
    id: 1,
    name: "Dev Team Telegram",
    type: "telegram",
    config: JSON.stringify({ integrationId: 10, chatId: "-100123456789" }),
    enabled: true,
    createdAt: "2026-01-01T00:00:00Z",
  },
  {
    id: 2,
    name: "Incident Webhook",
    type: "webhook",
    config: JSON.stringify({ url: "https://alerts.acme.internal/hook" }),
    enabled: false,
    createdAt: "2026-02-01T00:00:00Z",
  },
];

const mockIntegrations = [
  { id: 10, name: "Ops Telegram Bot", provider: "telegram", providerType: "communication" },
  { id: 20, name: "Alerts Slack Webhook", provider: "slack", providerType: "communication" },
];

const mockVaultSchemas = [
  {
    key: "communication",
    label: "Communication Channels",
    itemType: "integration",
    providers: [
      {
        id: "slack",
        label: "Slack Webhook",
        itemType: "integration",
        providerType: "communication",
        testable: true,
        fields: [
          { key: "webhookUrl", label: "Webhook URL", kind: "secret", required: true, secret: true },
        ],
      },
      {
        id: "telegram",
        label: "Telegram Bot",
        itemType: "integration",
        providerType: "communication",
        testable: true,
        fields: [
          { key: "botToken", label: "Bot Token", kind: "secret", required: true, secret: true },
        ],
      },
    ],
  },
];

const mockVaultCollections = [
  {
    id: 1,
    orgId: 1,
    scope: "org",
    slug: "integrations",
    name: "Service Integrations",
    kind: "integration",
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
  },
];

function renderWithProviders(ui: React.ReactElement) {
  return renderShared(
    <ConfirmBridge>
      <IntegrationConfigBridge>{ui}</IntegrationConfigBridge>
    </ConfirmBridge>,
    {
      router: true,
      role: { role: "admin", isInstanceAdmin: true },
    },
  );
}

describe("Notify & Alerts Forms", () => {
  let fetchMock: ReturnType<typeof vi.fn>;
  let integrationsResponse: any[];

  beforeEach(() => {
    cleanup();
    resetRegistry();
    registerUIPlugin(notifyPlugin);
    integrationsResponse = [...mockIntegrations];

    fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const method = (init?.method ?? "GET").toUpperCase();
      const rawUrl = typeof input === "string" ? input : input instanceof URL ? input.toString() : (input as Request).url;
      const urlObj = new URL(rawUrl, "http://localhost");
      const path = urlObj.pathname;

      if (method === "GET" && path === "/api/notification-channel-types") {
        return jsonResponse(mockChannelTypes);
      }
      if (method === "GET" && path === "/api/notification-channels") {
        return jsonResponse(mockChannels);
      }
      if (
        method === "GET" &&
        path === "/api/vault/items" &&
        urlObj.searchParams.get("provider_type") === "communication"
      ) {
        return jsonResponse(integrationsResponse);
      }
      if (method === "GET" && path === "/api/vault/schemas") {
        return jsonResponse(mockVaultSchemas);
      }
      if (method === "GET" && path === "/api/vault/collections") {
        return jsonResponse(mockVaultCollections);
      }
      if (method === "GET" && path === "/api/vault/items") {
        return jsonResponse(integrationsResponse);
      }
      if (method === "POST" && path === "/api/vault/items") {
        const body = init?.body ? JSON.parse(init.body as string) : {};
        const created = {
          id: 99,
          secretId: "sec-99",
          orgId: 1,
          scope: "org",
          collectionId: 1,
          collectionSlug: body.collectionSlug ?? "integrations",
          environment: body.environment ?? "default",
          folderPath: "/",
          itemType: body.itemType ?? "integration",
          providerType: body.providerType ?? "communication",
          provider: body.provider,
          name: body.name,
          isDefault: Boolean(body.isDefault),
          currentVersion: 1,
          configured: true,
          fieldKeys: Object.keys(body.payload ?? {}),
          ref: "vault://id/99",
          createdAt: "2026-01-01T00:00:00Z",
          updatedAt: "2026-01-01T00:00:00Z",
        };
        integrationsResponse = [...integrationsResponse, created];
        return jsonResponse(created);
      }
      if (method === "POST" && path === "/api/notification-channels") {
        const body = init?.body ? JSON.parse(init.body as string) : {};
        return jsonResponse({ id: 3, ...body, createdAt: new Date().toISOString() });
      }
      if (method === "PUT" && path.startsWith("/api/notification-channels/")) {
        const body = init?.body ? JSON.parse(init.body as string) : {};
        return jsonResponse({ id: 1, ...body });
      }
      if (method === "DELETE" && path.startsWith("/api/notification-channels/")) {
        return jsonResponse({ ok: true });
      }
      if (method === "POST" && path.endsWith("/test") && path.startsWith("/api/notification-channels/")) {
        return jsonResponse({ ok: true });
      }

      throw new Error(`Unhandled fetch in Notify test: ${method} ${rawUrl}`);
    });
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  describe("TelegramForm standalone", () => {
    it("renders Telegram integration selection and updates config", async () => {
      const updateConfig = vi.fn();
      const setConfig = vi.fn();

      renderWithProviders(
        <NotificationChannelFormContext.Provider
          value={{
            config: { integrationId: 10, chatId: "initial_chat" },
            setConfig,
            updateConfig,
          }}
        >
          <TelegramForm />
        </NotificationChannelFormContext.Provider>
      );

      await waitFor(() => {
        expect(screen.getByText("Ops Telegram Bot (Telegram)")).toBeDefined();
      });

      const chatIdInput = screen.getByDisplayValue("initial_chat");
      fireEvent.change(chatIdInput, { target: { value: "-100999888" } });
      expect(updateConfig).toHaveBeenCalledWith("chatId", "-100999888");

      expect(screen.queryByText("Direct Bot Token")).toBeNull();
      expect(screen.queryByPlaceholderText(/bot token/i)).toBeNull();
    });

    it("displays fail-closed callout when no Telegram integrations exist", async () => {
      integrationsResponse = [];
      const updateConfig = vi.fn();
      const setConfig = vi.fn();

      renderWithProviders(
        <NotificationChannelFormContext.Provider
          value={{
            config: {},
            setConfig,
            updateConfig,
          }}
        >
          <TelegramForm />
        </NotificationChannelFormContext.Provider>
      );

      await waitFor(() => {
        expect(screen.getByText("No Telegram integration found")).toBeDefined();
        expect(
          screen.getByText(
            "No Telegram integration found in workspace. Add credentials in Integrations Hub first."
          )
        ).toBeDefined();
      });

      const link = screen.getByRole("link", { name: /Integrations Hub/i });
      expect(link.getAttribute("href")).toBe("/settings/integrations?category=communication");
      expect(screen.queryByLabelText(/Telegram Chat ID/i)).toBeNull();
    });

    it("adds a Telegram integration in-place via global modal, refreshes, and selects it", async () => {
      integrationsResponse = [];
      const updateConfig = vi.fn();

      function StatefulForm() {
        const [config, setConfig] = useState<Record<string, unknown>>({});
        return (
          <NotificationChannelFormContext.Provider
            value={{
              config,
              setConfig,
              updateConfig: (key, val) => {
                updateConfig(key, val);
                setConfig((prev) => ({ ...prev, [key]: val }));
              },
            }}
          >
            <TelegramForm />
          </NotificationChannelFormContext.Provider>
        );
      }

      renderWithProviders(<StatefulForm />);

      fireEvent.click(await screen.findByRole("button", { name: "Add Telegram integration" }));
      expect(await screen.findByText("Add vault item")).toBeDefined();

      fireEvent.change(screen.getByPlaceholderText("e.g. Production OpenAI"), {
        target: { value: "New Ops Bot" },
      });
      const tokenInput = document.querySelector('input[type="password"]') as HTMLInputElement;
      fireEvent.change(tokenInput, { target: { value: "123456:ABC" } });
      fireEvent.click(screen.getByRole("button", { name: "Create" }));

      await waitFor(() => {
        expect(screen.getByText("New Ops Bot (Telegram)")).toBeDefined();
        expect(updateConfig).toHaveBeenCalledWith("integrationId", 99);
      });
    });
  });

  describe("SlackForm standalone", () => {
    it("renders Slack integration and updates config", async () => {
      const updateConfig = vi.fn();
      const setConfig = vi.fn();

      renderWithProviders(
        <NotificationChannelFormContext.Provider
          value={{
            config: { integrationId: 20 },
            setConfig,
            updateConfig,
          }}
        >
          <SlackForm />
        </NotificationChannelFormContext.Provider>
      );

      await waitFor(() => {
        expect(screen.getByText("Alerts Slack Webhook (Slack)")).toBeDefined();
      });

      expect(screen.queryByText("Direct Webhook URL")).toBeNull();
      expect(screen.queryByPlaceholderText(/hooks\.slack\.com/i)).toBeNull();
    });

    it("displays fail-closed callout when no Slack integrations exist", async () => {
      integrationsResponse = [
        { id: 10, name: "Ops Telegram Bot", provider: "telegram", providerType: "communication" },
      ];
      const updateConfig = vi.fn();
      const setConfig = vi.fn();

      renderWithProviders(
        <NotificationChannelFormContext.Provider
          value={{
            config: {},
            setConfig,
            updateConfig,
          }}
        >
          <SlackForm />
        </NotificationChannelFormContext.Provider>
      );

      await waitFor(() => {
        expect(screen.getByText("No Slack integration found")).toBeDefined();
        expect(
          screen.getByText(
            "No Slack integration found in workspace. Add credentials in Integrations Hub first."
          )
        ).toBeDefined();
      });

      const link = screen.getByRole("link", { name: /Integrations Hub/i });
      expect(link.getAttribute("href")).toBe("/settings/integrations?category=communication");
    });

    it("adds a Slack integration in-place via global modal, refreshes, and selects it", async () => {
      integrationsResponse = [];
      const updateConfig = vi.fn();

      function StatefulForm() {
        const [config, setConfig] = useState<Record<string, unknown>>({});
        return (
          <NotificationChannelFormContext.Provider
            value={{
              config,
              setConfig,
              updateConfig: (key, val) => {
                updateConfig(key, val);
                setConfig((prev) => ({ ...prev, [key]: val }));
              },
            }}
          >
            <SlackForm />
          </NotificationChannelFormContext.Provider>
        );
      }

      renderWithProviders(<StatefulForm />);

      fireEvent.click(await screen.findByRole("button", { name: "Add Slack integration" }));
      expect(await screen.findByText("Add vault item")).toBeDefined();

      fireEvent.change(screen.getByPlaceholderText("e.g. Production OpenAI"), {
        target: { value: "New Slack Hook" },
      });
      const urlInput = document.querySelector('input[type="password"]') as HTMLInputElement;
      fireEvent.change(urlInput, { target: { value: "https://hooks.slack.com/services/T/B/X" } });
      fireEvent.click(screen.getByRole("button", { name: "Create" }));

      await waitFor(() => {
        expect(screen.getByText("New Slack Hook (Slack)")).toBeDefined();
        expect(updateConfig).toHaveBeenCalledWith("integrationId", 99);
      });
    });
  });

  describe("WebhookForm standalone", () => {
    it("renders Webhook URL field and updates config", () => {
      const updateConfig = vi.fn();
      const setConfig = vi.fn();

      renderWithProviders(
        <NotificationChannelFormContext.Provider
          value={{
            config: { url: "https://my-webhook.com/alerts" },
            setConfig,
            updateConfig,
          }}
        >
          <WebhookForm />
        </NotificationChannelFormContext.Provider>
      );

      const urlInput = screen.getByPlaceholderText("https://my-webhook.com/alerts");
      expect((urlInput as HTMLInputElement).value).toBe("https://my-webhook.com/alerts");

      fireEvent.change(urlInput, { target: { value: "https://new-webhook.org/hook" } });
      expect(updateConfig).toHaveBeenCalledWith("url", "https://new-webhook.org/hook");
    });
  });

  describe("EmailForm standalone", () => {
    it("renders Email destination field and updates config", () => {
      const updateConfig = vi.fn();
      const setConfig = vi.fn();

      renderWithProviders(
        <NotificationChannelFormContext.Provider
          value={{
            config: { email: "alerts@example.com" },
            setConfig,
            updateConfig,
          }}
        >
          <EmailForm />
        </NotificationChannelFormContext.Provider>
      );

      const emailInput = screen.getByPlaceholderText("alerts@example.com");
      expect((emailInput as HTMLInputElement).value).toBe("alerts@example.com");

      fireEvent.change(emailInput, { target: { value: "ops@company.org" } });
      expect(updateConfig).toHaveBeenCalledWith("email", "ops@company.org");
    });
  });

  describe("NotificationChannels page integration", () => {
    it("renders channels list, expands accordion, tests channel, and toggles status", async () => {
      renderWithProviders(<NotificationChannels />);

      await waitFor(() => {
        expect(screen.getByText("Telegram Bot")).toBeDefined();
        expect(screen.getByText("HTTP Webhook")).toBeDefined();
      });

      fireEvent.click(screen.getByText("Telegram Bot"));

      await waitFor(() => {
        expect(screen.getByText("Dev Team Telegram")).toBeDefined();
      });

      const testBtn = screen.getByRole("button", { name: /Test/i });
      fireEvent.click(testBtn);

      await waitFor(() => {
        const testCall = fetchMock.mock.calls.find(c => {
          const url = typeof c[0] === "string" ? c[0] : (c[0] as Request).url;
          return url.includes("/api/notification-channels/1/test");
        });
        expect(testCall).toBeDefined();
      });

      const disableBtn = screen.getByRole("button", { name: "Disable" });
      fireEvent.click(disableBtn);

      await waitFor(() => {
        const putCall = fetchMock.mock.calls.find(c => {
          const url = typeof c[0] === "string" ? c[0] : (c[0] as Request).url;
          return url.includes("/api/notification-channels/1") && c[1]?.method === "PUT";
        });
        expect(putCall).toBeDefined();
      });
    });

    it("opens create channel modal, fills plugin slot form, and submits new channel", async () => {
      renderWithProviders(<NotificationChannels />);

      await waitFor(() => {
        expect(screen.getByText("Telegram Bot")).toBeDefined();
      });

      fireEvent.click(screen.getByText("Telegram Bot"));

      const addBtn = screen.getByRole("button", { name: /Add channel/i });
      fireEvent.click(addBtn);

      await waitFor(() => {
        expect(screen.getByPlaceholderText("My Dev Team Telegram")).toBeDefined();
      });

      fireEvent.change(screen.getByPlaceholderText("My Dev Team Telegram"), {
        target: { value: "Production Ops Alerts" },
      });

      await waitFor(() => {
        expect(screen.getByText("Ops Telegram Bot (Telegram)")).toBeDefined();
      });

      const emptyInputs = screen.getAllByDisplayValue("");
      fireEvent.change(emptyInputs[0], { target: { value: "-100555666" } });

      const saveBtn = screen.getByRole("button", { name: "Save Channel" });
      fireEvent.click(saveBtn);

      await waitFor(() => {
        const postCall = fetchMock.mock.calls.find(c => {
          const url = typeof c[0] === "string" ? c[0] : (c[0] as Request).url;
          return url.includes("/api/notification-channels") && c[1]?.method === "POST";
        });
        expect(postCall).toBeDefined();
        const payload = JSON.parse(postCall![1]?.body as string);
        expect(payload).toMatchObject({
          name: "Production Ops Alerts",
          type: "telegram",
          config: JSON.stringify({ integrationId: 10, chatId: "-100555666" }),
          enabled: true,
        });
      });
    });

    it("opens edit channel modal and deletes channel with confirmation", async () => {
      renderWithProviders(<NotificationChannels />);

      await waitFor(() => {
        expect(screen.getByText("Telegram Bot")).toBeDefined();
      });

      fireEvent.click(screen.getByText("Telegram Bot"));

      await waitFor(() => {
        expect(screen.getByText("Dev Team Telegram")).toBeDefined();
      });

      const delBtn = document.querySelector('button.text-danger-fg') as HTMLButtonElement;
      expect(delBtn).toBeDefined();
      fireEvent.click(delBtn);

      await waitFor(() => {
        expect(screen.getByText("Delete this alert channel?")).toBeDefined();
      });

      const confirmBtn = screen.getByRole("button", { name: "Confirm" });
      fireEvent.click(confirmBtn);

      await waitFor(() => {
        expect(screen.queryByText("Delete this alert channel?")).toBeNull();
      });
    });
  });
});
