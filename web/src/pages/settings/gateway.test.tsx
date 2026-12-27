// @vitest-environment happy-dom
import { beforeEach, describe, expect, it, vi, afterEach } from "vitest";
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import * as ui from "@octarq/plugin-sdk";
import { api } from "../../api";
import { GatewaySettings } from "./gateway";
import { renderWithProviders } from "../../test/render";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const provider = {
  id: 1,
  name: "Production",
  backend: "openai",
  baseUrl: "https://proxy.example/v1",
  model: "gpt-selected",
  cheapModel: "",
  isDefault: true,
  hasKey: true,
  createdAt: "",
  updatedAt: "",
};

beforeEach(() => {
  vi.spyOn(api, "llmProviders").mockResolvedValue([]);
  vi.spyOn(api, "modelPrices").mockResolvedValue([]);
  vi.spyOn(api, "llmBackends").mockResolvedValue(["openai"]);
});

function renderGateway() {
  return renderWithProviders(<GatewaySettings />);
}

describe("GatewaySettings", () => {
  it("offers the agent endpoint and the workspace models", async () => {
    vi.spyOn(api, "llmProviders").mockResolvedValue([provider]);
    vi.spyOn(api, "modelPrices").mockResolvedValue([
      { model: "qwen-flash", displayName: "Qwen Flash", providerId: "alibaba-qwen", input: 0.05, output: 0.4, reasoning: 0.4, cacheRead: 0.01, cacheWrite: 0.02 },
    ]);
    vi.spyOn(api, "llmBackends").mockResolvedValue(["openai", "ollama"]);

    renderGateway();

    expect(await screen.findByText("Production")).toBeTruthy();
    expect(screen.getByText("Coding agents")).toBeTruthy();
    expect(screen.getByText(`${window.location.origin}/v1`)).toBeTruthy();
    expect(screen.getByText("GET /v1/models")).toBeTruthy();
    expect(screen.getByText("POST /v1/messages")).toBeTruthy();
    expect(screen.getByText("GET /v1beta/models")).toBeTruthy();
    expect(screen.getByText("POST /v1beta/models/{model}:generateContent")).toBeTruthy();
  });

  it("lists the bundled prices and offers no editor", async () => {
    vi.spyOn(api, "modelPrices").mockResolvedValue([
      { model: "qwen-flash", displayName: "Qwen Flash", providerId: "alibaba-qwen", input: 0.05, output: 0.4, reasoning: 0.4, cacheRead: 0.01, cacheWrite: 0.02 },
    ]);

    renderGateway();

    expect(await screen.findByText("alibaba-qwen/qwen-flash")).toBeTruthy();
    expect(screen.getByText("Qwen Flash")).toBeTruthy();
    expect(screen.getByRole("columnheader", { name: "Model" })).toBeTruthy();
    expect(screen.getByRole("columnheader", { name: "Cache read" })).toBeTruthy();
    expect(screen.getByRole("columnheader", { name: "Cache write" })).toBeTruthy();
    expect(screen.getByText("0.05")).toBeTruthy();
    expect(screen.getAllByText("0.4")).toHaveLength(2);
    expect(screen.queryByRole("button", { name: "Add price" })).toBeNull();
    expect(screen.queryByRole("button", { name: /price/i })).toBeNull();
  });

  it("shows the cache read and cache write prices when the catalog carries them", async () => {
    vi.spyOn(api, "modelPrices").mockResolvedValue([
      {
        model: "qwen-flash",
        displayName: "Qwen Flash",
        providerId: "alibaba-qwen",
        input: 0.05,
        output: 0.4,
        reasoning: 0.4,
        cacheRead: 0.5,
        cacheWrite: 6.25,
      },
    ]);

    renderGateway();

    expect(await screen.findByText("alibaba-qwen/qwen-flash")).toBeTruthy();
    expect(screen.getByText("0.5")).toBeTruthy();
    expect(screen.getByText("6.25")).toBeTruthy();
  });

  it("filters the price list by free text", async () => {
    vi.spyOn(api, "modelPrices").mockResolvedValue([
      { model: "qwen-flash", displayName: "Qwen Flash", providerId: "alibaba-qwen", input: 0.05, output: 0.4, reasoning: 0.4, cacheRead: 0.01, cacheWrite: 0.02 },
      { model: "gpt-4o", displayName: "GPT-4o", providerId: "openai", input: 2.5, output: 10, reasoning: 10, cacheRead: 1.25, cacheWrite: 5 },
    ]);

    renderGateway();

    expect(await screen.findByText("alibaba-qwen/qwen-flash")).toBeTruthy();
    expect(screen.getByText("openai/gpt-4o")).toBeTruthy();

    fireEvent.change(screen.getByLabelText("Search models"), { target: { value: "gpt" } });
    await waitFor(() => expect(screen.queryByText("alibaba-qwen/qwen-flash")).toBeNull());
    expect(screen.getByText("openai/gpt-4o")).toBeTruthy();
    expect(screen.getByText("1 of 2 models")).toBeTruthy();
    expect(screen.getByLabelText("Provider")).toBeTruthy();

    fireEvent.change(screen.getByLabelText("Search models"), { target: { value: "nothing-matches" } });
    expect(await screen.findByText("No model matches the filter.")).toBeTruthy();
  });

  it("paginates the price list", async () => {
    const rows = Array.from({ length: 25 }, (_, i) => ({
      model: `model-${String(i + 1).padStart(2, "0")}`,
      displayName: "",
      providerId: "openai",
      input: 1,
      output: 2,
      reasoning: 2,
      cacheRead: 0.5,
      cacheWrite: 1,
    }));
    vi.spyOn(api, "modelPrices").mockResolvedValue(rows);

    renderGateway();

    expect(await screen.findByText("openai/model-01")).toBeTruthy();
    expect(screen.queryByText("openai/model-21")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "2" }));
    expect(await screen.findByText("openai/model-21")).toBeTruthy();
    expect(screen.queryByText("openai/model-01")).toBeNull();
  });

  it("reads the model list from the provider when the form opens", async () => {
    vi.spyOn(api, "llmProviders").mockResolvedValue([provider]);
    vi.spyOn(api, "llmBackends").mockResolvedValue(["openai", "ollama"]);
    const discover = vi
      .spyOn(api, "discoverModels")
      .mockResolvedValue([{ id: "gpt-selected" }, { id: "gpt-other" }]);

    renderGateway();
    fireEvent.click(await screen.findByRole("button", { name: "Edit" }));

    await waitFor(() => expect(discover).toHaveBeenCalled());
    expect(discover.mock.calls[0][0]).toEqual({
      providerId: 1,
      backend: "openai",
      baseUrl: "https://proxy.example/v1",
    });
    expect(await screen.findByText("gpt-selected")).toBeTruthy();
  });

  it("states the failure when the provider lists nothing", async () => {
    vi.spyOn(api, "llmProviders").mockResolvedValue([provider]);
    vi.spyOn(api, "discoverModels").mockRejectedValue(new Error("upstream"));

    renderGateway();
    fireEvent.click(await screen.findByRole("button", { name: "Edit" }));

    expect(
      await screen.findByText(
        "The provider did not list its models. Check the backend, the base URL and the API key.",
      ),
    ).toBeTruthy();
  });

  it("cannot load models before a backend is chosen", async () => {

    renderGateway();
    fireEvent.click(await screen.findByRole("button", { name: "Add provider" }));

    const load = screen.getByRole("button", { name: "Load models" }) as HTMLButtonElement;
    expect(load.disabled).toBe(true);
  });

  it("renders list skeletons during the initial load", () => {
    vi.spyOn(api, "llmProviders").mockReturnValue(new Promise(() => {}));
    vi.spyOn(api, "modelPrices").mockReturnValue(new Promise(() => {}));
    vi.spyOn(api, "llmBackends").mockReturnValue(new Promise(() => {}));

    renderGateway();

    const statuses = screen.getAllByRole("status");
    expect(statuses.length).toBe(2);
    expect(statuses.every((el) => el.getAttribute("aria-busy") === "true")).toBe(true);
  });

  it("gates provider deletion behind confirmDialog", async () => {
    vi.spyOn(api, "llmProviders").mockResolvedValue([provider]);
    const deleteSpy = vi.spyOn(api, "deleteLLMProvider").mockResolvedValue({ ok: true });
    const confirmSpy = vi.spyOn(ui, "confirmDialog").mockResolvedValueOnce(false).mockResolvedValueOnce(true);

    renderGateway();

    const deleteBtn = await screen.findByRole("button", { name: "Delete" });
    fireEvent.click(deleteBtn);

    await waitFor(() => expect(confirmSpy).toHaveBeenCalledTimes(1));
    expect(deleteSpy).not.toHaveBeenCalled();

    fireEvent.click(deleteBtn);
    await waitFor(() => expect(deleteSpy).toHaveBeenCalledWith(1));
  });

  it("disables the Test button and shows a loading label while testing a provider", async () => {
    vi.spyOn(api, "llmProviders").mockResolvedValue([provider]);
    let resolveTest!: (v: { ok: boolean; model: string }) => void;
    vi.spyOn(api, "testLLMProvider").mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveTest = resolve;
        }),
    );

    renderGateway();

    const testBtn = (await screen.findByRole("button", { name: "Test" })) as HTMLButtonElement;
    fireEvent.click(testBtn);

    await waitFor(() => {
      const testingBtn = screen.getByRole("button", { name: "Testing…" }) as HTMLButtonElement;
      expect(testingBtn.disabled).toBe(true);
    });

    resolveTest({ ok: true, model: "gpt-selected" });

    await waitFor(() => {
      const readyBtn = screen.getByRole("button", { name: "Test" }) as HTMLButtonElement;
      expect(readyBtn.disabled).toBe(false);
    });
  });

  it("shows title tooltips, all price columns, and formatted prices for long model labels", async () => {
    const longModel = "very-long-model-identifier-for-desktop-viewport-fitting";
    const longDisplayName = "Very Long Model Display Name For Viewport Fitting";
    vi.spyOn(api, "modelPrices").mockResolvedValue([
      {
        model: longModel,
        displayName: longDisplayName,
        providerId: "anthropic",
        input: 3,
        output: 15,
        reasoning: 15,
        cacheRead: 0.3,
        cacheWrite: 3.75,
      },
      {
        model: "short-model",
        displayName: "",
        providerId: "openai",
        input: 1,
        output: 2,
        reasoning: 2,
        cacheRead: 0.5,
        cacheWrite: 1,
      },
    ]);

    renderGateway();

    const longIdCell = await screen.findByText(`anthropic/${longModel}`);
    expect(longIdCell.getAttribute("title")).toBe(`anthropic/${longModel}`);

    expect(screen.getAllByRole("columnheader").map((header) => header.textContent)).toEqual([
      "Model",
      "Name",
      "Input",
      "Cache read",
      "Cache write",
      "Output",
      "Reasoning",
    ]);

    const longNameCell = screen.getByText(longDisplayName);
    expect(longNameCell.getAttribute("title")).toBe(longDisplayName);

    const shortIdCell = screen.getByText("openai/short-model");
    expect(shortIdCell.getAttribute("title")).toBe("openai/short-model");

    const emptyNameCell = screen.getByText("—");
    expect(emptyNameCell.getAttribute("title")).toBeNull();

    const longRow = longIdCell.closest("tr");
    expect(longRow).not.toBeNull();
    expect(within(longRow!).getAllByRole("cell").map((cell) => cell.textContent)).toEqual([
      `anthropic/${longModel}`,
      longDisplayName,
      "3",
      "0.3",
      "3.75",
      "15",
      "15",
    ]);

    const shortRow = shortIdCell.closest("tr");
    expect(shortRow).not.toBeNull();
    expect(within(shortRow!).getAllByRole("cell").map((cell) => cell.textContent)).toEqual([
      "openai/short-model",
      "—",
      "1",
      "0.5",
      "1",
      "2",
      "2",
    ]);
  });
});
