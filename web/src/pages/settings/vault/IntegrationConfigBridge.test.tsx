// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { useLocation } from "react-router-dom";
import * as ui from "@octarq/plugin-sdk";
import { openIntegrationConfig, type IntegrationConfigResult } from "@octarq/plugin-sdk";
import { api } from "../../../api";
import type {
  VaultCategorySchema,
  VaultCollection,
  VaultItemMeta,
} from "../../../api/types";
import { renderWithProviders } from "../../../test/render";
import { IntegrationConfigBridge } from "./IntegrationConfigBridge";

const mockSchemas: VaultCategorySchema[] = [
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
        testable: false,
        fields: [
          { key: "botToken", label: "Bot Token", kind: "secret", required: true, secret: true },
        ],
      },
    ],
  },
];

const mockCollections: VaultCollection[] = [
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

const slackOlder: VaultItemMeta = {
  id: 10,
  secretId: "sec-slack-1",
  orgId: 1,
  scope: "org",
  collectionId: 1,
  collectionSlug: "integrations",
  environment: "default",
  folderPath: "/",
  itemType: "integration",
  providerType: "communication",
  provider: "slack",
  keyName: "SLACK_OLD",
  name: "Legacy Slack",
  isDefault: false,
  currentVersion: 1,
  configured: true,
  fieldKeys: ["webhookUrl"],
  ref: "vault://integrations/default/SLACK_OLD",
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

const slackDefault: VaultItemMeta = {
  id: 11,
  secretId: "sec-slack-2",
  orgId: 1,
  scope: "org",
  collectionId: 1,
  collectionSlug: "integrations",
  environment: "default",
  folderPath: "/",
  itemType: "integration",
  providerType: "communication",
  provider: "slack",
  keyName: "SLACK_MAIN",
  name: "Primary Slack",
  isDefault: true,
  currentVersion: 1,
  configured: true,
  fieldKeys: ["webhookUrl"],
  ref: "vault://integrations/default/SLACK_MAIN",
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-01T00:00:00Z",
};

function LocationProbe() {
  const loc = useLocation();
  return <div data-testid="location">{`${loc.pathname}${loc.search}`}</div>;
}

function renderBridge() {
  return renderWithProviders(
    <IntegrationConfigBridge>
      <LocationProbe />
    </IntegrationConfigBridge>,
    { route: "/settings/notifications", router: true },
  );
}

describe("IntegrationConfigBridge", () => {
  beforeEach(() => {
    vi.spyOn(api, "vaultSchemas").mockResolvedValue(mockSchemas);
    vi.spyOn(api, "vaultCollections").mockResolvedValue(mockCollections);
    vi.spyOn(api, "vaultItems").mockResolvedValue([slackOlder, slackDefault]);
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("edits default matching item, supports in-modal connection test, and resolves saved item", async () => {
    const testSpy = vi.spyOn(api, "testVaultItem").mockResolvedValue({
      ok: true,
      message: "Slack webhook verified.",
    });
    const updateSpy = vi.spyOn(api, "updateVaultItem").mockResolvedValue({
      ...slackDefault,
      name: "Primary Slack Updated",
    });

    renderBridge();

    const promise: Promise<IntegrationConfigResult> = openIntegrationConfig({
      category: "communication",
      provider: "slack",
      title: "Configure Slack",
    });

    expect(await screen.findByText("Configure Slack")).toBeTruthy();
    expect(screen.getByDisplayValue("Primary Slack")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Test Connection" }));
    await waitFor(() => expect(testSpy).toHaveBeenCalledWith(11));
    expect(await screen.findByText("Slack webhook verified.")).toBeTruthy();

    fireEvent.change(screen.getByDisplayValue("Primary Slack"), {
      target: { value: "Primary Slack Updated" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    const res = await promise;
    expect(updateSpy).toHaveBeenCalledWith(
      11,
      expect.objectContaining({ name: "Primary Slack Updated" }),
    );
    expect(res).toEqual({
      saved: true,
      itemId: 11,
      provider: "slack",
      name: "Primary Slack Updated",
    });
  });

  it("opens create mode when mode is create even if matching items exist", async () => {
    const createSpy = vi.spyOn(api, "createVaultItem").mockResolvedValue({
      ...slackOlder,
      id: 99,
      name: "New Alerts Slack",
    });

    renderBridge();

    const promise = openIntegrationConfig({
      category: "communication",
      provider: "slack",
      mode: "create",
    });

    expect(await screen.findByText("Add vault item")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Test Connection" })).toBeNull();

    fireEvent.change(screen.getByPlaceholderText("e.g. Production OpenAI"), {
      target: { value: "New Alerts Slack" },
    });
    const passwordInput = document.querySelector('input[type="password"]') as HTMLInputElement;
    fireEvent.change(passwordInput, { target: { value: "https://hooks.slack.com/services/T/B/X" } });
    fireEvent.click(screen.getByRole("button", { name: "Create" }));

    const res = await promise;
    expect(createSpy).toHaveBeenCalledWith(
      expect.objectContaining({
        providerType: "communication",
        provider: "slack",
        name: "New Alerts Slack",
      }),
    );
    expect(res).toEqual({
      saved: true,
      itemId: 99,
      provider: "slack",
      name: "New Alerts Slack",
    });
  });

  it("falls back to highest id when no default exists in edit-or-create mode", async () => {
    const itemA: VaultItemMeta = { ...slackOlder, id: 20, name: "Slack A", isDefault: false };
    const itemB: VaultItemMeta = { ...slackOlder, id: 25, name: "Slack B", isDefault: false };
    vi.spyOn(api, "vaultItems").mockResolvedValue([itemA, itemB]);

    renderBridge();

    const promise = openIntegrationConfig({
      category: "communication",
      provider: "slack",
    });

    expect(await screen.findByDisplayValue("Slack B")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(await promise).toEqual({ saved: false });
  });

  it("resolves saved false and shows error toast when itemId is not found", async () => {
    const errorSpy = vi.spyOn(ui.toast, "error");

    renderBridge();

    const res = await openIntegrationConfig({
      category: "communication",
      itemId: 999,
    });

    expect(res).toEqual({ saved: false });
    expect(errorSpy).toHaveBeenCalledWith("Integration item not found.");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("navigates to Integrations Hub and resolves saved false when clicking Manage all", async () => {
    renderBridge();

    const promise = openIntegrationConfig({
      category: "communication",
      provider: "slack",
    });

    const manageBtn = await screen.findByRole("button", {
      name: /Manage all in Integrations Hub/i,
    });
    fireEvent.click(manageBtn);

    expect(await promise).toEqual({ saved: false });
    await waitFor(() => {
      expect(screen.getByTestId("location").textContent).toBe(
        "/settings/integrations?category=communication",
      );
    });
  });

  it("fails closed with error toast when loading vault data fails", async () => {
    vi.spyOn(api, "vaultItems").mockRejectedValue(new Error("Vault unavailable"));
    const errorSpy = vi.spyOn(ui.toast, "error");

    renderBridge();

    const res = await openIntegrationConfig({
      category: "communication",
      provider: "slack",
    });

    expect(res).toEqual({ saved: false });
    expect(errorSpy).toHaveBeenCalledWith("Vault unavailable");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("hides Test Connection for non-testable providers", async () => {
    const tgItem: VaultItemMeta = {
      ...slackOlder,
      id: 30,
      provider: "telegram",
      name: "Ops TG",
      isDefault: true,
    };
    vi.spyOn(api, "vaultItems").mockResolvedValue([tgItem]);

    renderBridge();

    const promise = openIntegrationConfig({
      category: "communication",
      itemId: 30,
    });

    expect(await screen.findByDisplayValue("Ops TG")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Test Connection" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(await promise).toEqual({ saved: false });
  });
});
