// @vitest-environment happy-dom
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { I18nProvider } from "../i18n";
import { CommandPalette, ThinkingCollapsible } from "./CommandPalette";
import { AICopilotDrawer, useAICopilotStore } from "./AICopilotDrawer";
import { Area } from "./areas";
import { Action } from "../api";

describe("CommandPalette", () => {
  const dummyAreas: Area[] = [
    {
      id: "operations",
      title: "Operations",
      subtitle: "Daily traffic",
      Icon: () => null,
      groups: [
        {
          label: "Marketing",
          items: [
            { id: "links", label: "Links", path: "/links", Icon: () => null },
          ],
        },
      ],
    },
  ];

  const dummySettingsArea: Area = {
    id: "settings",
    title: "Settings",
    subtitle: "Configurations",
    Icon: () => null,
    groups: [
      {
        label: "Account",
        items: [
          { id: "profile", label: "Profile", path: "/settings/profile", Icon: () => null },
        ],
      },
    ],
  };

  const dummyActions: Action[] = [
    {
      id: "create-link",
      label: "New Link",
      path: "/links?create=1",
      icon: "link-2",
      category: "Marketing",
    },
  ];

  const createMockSSEStream = (chunks: string[]) => {
    const encoder = new TextEncoder();
    return new ReadableStream({
      start(controller) {
        for (const chunk of chunks) {
          controller.enqueue(encoder.encode(chunk));
        }
        controller.close();
      },
    });
  };

  beforeEach(() => {
    useAICopilotStore.getState().resetDrawer();
    vi.restoreAllMocks();
  });

  afterEach(() => {
    cleanup();
    useAICopilotStore.getState().resetDrawer();
    vi.restoreAllMocks();
  });

  it("1. renders search mode with commands and performs navigation", () => {
    const onNavigate = vi.fn();
    const onClose = vi.fn();

    render(
      <I18nProvider>
        <CommandPalette
          open={true}
          onClose={onClose}
          areas={dummyAreas}
          settingsArea={dummySettingsArea}
          onNavigate={onNavigate}
          actions={dummyActions}
        />
      </I18nProvider>,
    );

    expect(screen.getByPlaceholderText("Search pages…")).not.toBeNull();
    expect(screen.getByText("Links")).not.toBeNull();

    fireEvent.click(screen.getByText("Links"));
    expect(onNavigate).toHaveBeenCalledWith("/links");
  });

  it("2. hands off to AICopilotDrawer store when search input begins with / or ?", () => {
    const onNavigate = vi.fn();
    const onClose = vi.fn();

    render(
      <I18nProvider>
        <CommandPalette
          open={true}
          onClose={onClose}
          areas={dummyAreas}
          settingsArea={dummySettingsArea}
          onNavigate={onNavigate}
          actions={dummyActions}
        />
      </I18nProvider>,
    );

    const input = screen.getByPlaceholderText("Search pages…");
    fireEvent.change(input, { target: { value: "/help me configure DNS" } });

    expect(onClose).toHaveBeenCalled();
    expect(useAICopilotStore.getState().isOpen).toBe(true);
    expect(useAICopilotStore.getState().input).toBe("help me configure DNS");
  });

  it("3. hands off to AICopilotDrawer via Ask AI button", () => {
    const onNavigate = vi.fn();
    const onClose = vi.fn();

    render(
      <I18nProvider>
        <CommandPalette
          open={true}
          onClose={onClose}
          areas={dummyAreas}
          settingsArea={dummySettingsArea}
          onNavigate={onNavigate}
          actions={dummyActions}
        />
      </I18nProvider>,
    );

    const input = screen.getByPlaceholderText("Search pages…");
    fireEvent.change(input, { target: { value: "Show link stats" } });

    const askAiBtn = screen.getByRole("button", { name: "Ask AI" });
    fireEvent.click(askAiBtn);

    expect(onClose).toHaveBeenCalled();
    expect(useAICopilotStore.getState().isOpen).toBe(true);
    expect(useAICopilotStore.getState().pendingPrompt).toBe("Show link stats");
  });

  it("4. Ask AI entry hands off prompt to AICopilotDrawer, streams SSE, and renders A2UI widget", async () => {
    const onNavigate = vi.fn();
    const onClose = vi.fn();

    const chartContent = JSON.stringify({
      a2ui: {
        kind: "chart",
        title: "Visit Stats",
        data: {
          labels: ["Mon", "Tue"],
          series: [{ name: "Visits", values: [120, 250] }],
        },
      },
    });

    const streamChunks = [
      'data: {"type":"THINKING_TEXT_MESSAGE_CONTENT","delta":"Analyzing traffic data..."}\n\n',
      'data: {"type":"TEXT_MESSAGE_CONTENT","messageId":"m1","delta":"Here is the summary of link visits:"}\n\n',
      'data: {"type":"TOOL_CALL_START","toolCallId":"c1","toolCallName":"render_chart"}\n\n',
      'data: {"type":"TOOL_CALL_ARGS","toolCallId":"c1","delta":"{}"}\n\n',
      `data: ${JSON.stringify({ type: "TOOL_CALL_RESULT", messageId: "m1", toolCallId: "c1", content: chartContent })}\n\n`,
      'data: {"type":"RUN_FINISHED","threadId":"t1","runId":"r1"}\n\n',
    ];

    const mockFetch = vi.fn().mockImplementation(async (url: string) => {
      if (url === "/api/ai/assist/status") {
        return new Response(JSON.stringify({ configured: true, provider: "openai" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      return {
        ok: true,
        status: 200,
        statusText: "OK",
        body: createMockSSEStream(streamChunks),
      };
    });
    global.fetch = mockFetch as unknown as typeof fetch;

    render(
      <I18nProvider>
        <CommandPalette
          open={true}
          onClose={onClose}
          areas={dummyAreas}
          settingsArea={dummySettingsArea}
          onNavigate={onNavigate}
          actions={dummyActions}
        />
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const input = screen.getByPlaceholderText("Search pages…");
    fireEvent.change(input, { target: { value: "Show link stats" } });
    fireEvent.click(screen.getByText(/Ask AI: “Show link stats”/));

    expect(onClose).toHaveBeenCalled();

    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalledWith(
        "/api/ai/chat/stream",
        expect.objectContaining({
          method: "POST",
          headers: expect.objectContaining({ "Content-Type": "application/json" }),
          body: expect.any(String),
        }),
      );
    });

    await waitFor(() => {
      expect(screen.getByText("Here is the summary of link visits:")).not.toBeNull();
      expect(screen.getByText("Visit Stats")).not.toBeNull();
      expect(screen.getByText("Mon")).not.toBeNull();
      expect(screen.getByText("Tue")).not.toBeNull();
    });
  });

  it("5. executes actionHandler on Enter for quick action items and closes dialog without calling onNavigate", () => {
    const onNavigate = vi.fn();
    const onClose = vi.fn();

    const exportSpy = vi.fn();
    const customListener = () => exportSpy();
    window.addEventListener("octarq:export-data", customListener);

    render(
      <I18nProvider>
        <CommandPalette
          open={true}
          onClose={onClose}
          areas={dummyAreas}
          settingsArea={dummySettingsArea}
          onNavigate={onNavigate}
          actions={dummyActions}
        />
      </I18nProvider>,
    );

    const input = screen.getByPlaceholderText("Search pages…");
    fireEvent.change(input, { target: { value: "Export workspace data" } });

    fireEvent.keyDown(input, { key: "Enter" });

    expect(exportSpy).toHaveBeenCalled();
    expect(onClose).toHaveBeenCalled();

    window.removeEventListener("octarq:export-data", customListener);
  });

  it("6. executes actionHandler on click for quick action items", () => {
    const onNavigate = vi.fn();
    const onClose = vi.fn();

    const exportSpy = vi.fn();
    const customListener = () => exportSpy();
    window.addEventListener("octarq:export-data", customListener);

    render(
      <I18nProvider>
        <CommandPalette
          open={true}
          onClose={onClose}
          areas={dummyAreas}
          settingsArea={dummySettingsArea}
          onNavigate={onNavigate}
          actions={dummyActions}
        />
      </I18nProvider>,
    );

    const input = screen.getByPlaceholderText("Search pages…");
    fireEvent.change(input, { target: { value: "Export workspace data" } });

    const itemBtn = screen.getByText("Export workspace data");
    fireEvent.click(itemBtn);

    expect(exportSpy).toHaveBeenCalled();
    expect(onClose).toHaveBeenCalled();

    window.removeEventListener("octarq:export-data", customListener);
  });

  it("7. triggers open-copilot event when action.ask_copilot is executed", () => {
    const onNavigate = vi.fn();
    const onClose = vi.fn();

    const copilotSpy = vi.fn();
    const customListener = () => copilotSpy();
    window.addEventListener("octarq:open-copilot", customListener);

    render(
      <I18nProvider>
        <CommandPalette
          open={true}
          onClose={onClose}
          areas={dummyAreas}
          settingsArea={dummySettingsArea}
          onNavigate={onNavigate}
          actions={dummyActions}
        />
      </I18nProvider>,
    );

    const input = screen.getByPlaceholderText("Search pages…");
    fireEvent.change(input, { target: { value: "Open AI Copilot" } });

    fireEvent.keyDown(input, { key: "Enter" });

    expect(copilotSpy).toHaveBeenCalled();
    expect(onClose).toHaveBeenCalled();

    window.removeEventListener("octarq:open-copilot", customListener);
  });

  it("8. renders indented collapsible groups, skips collapsed groups on ArrowDown, and auto-expands on search", () => {
    const onNavigate = vi.fn();
    const onClose = vi.fn();

    render(
      <I18nProvider>
        <CommandPalette
          open={true}
          onClose={onClose}
          areas={dummyAreas}
          settingsArea={dummySettingsArea}
          onNavigate={onNavigate}
          actions={dummyActions}
        />
      </I18nProvider>,
    );

    const quickGroup = screen.getByRole("button", { name: /Quick Actions/ });
    const opsGroup = screen.getByRole("button", { name: /Operations/ });
    const settingsGroup = screen.getByRole("button", { name: /Settings/ });

    expect(quickGroup.getAttribute("aria-expanded")).toBe("true");
    expect(opsGroup.getAttribute("aria-expanded")).toBe("true");
    expect(settingsGroup.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("Links")).not.toBeNull();
    expect(screen.getByText("My profile")).not.toBeNull();

    fireEvent.click(quickGroup);
    fireEvent.click(opsGroup);
    expect(quickGroup.getAttribute("aria-expanded")).toBe("false");
    expect(opsGroup.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("Links")).toBeNull();
    expect(screen.queryByText("Export workspace data")).toBeNull();
    expect(screen.getByText("My profile")).not.toBeNull();

    const input = screen.getByPlaceholderText("Search pages…");
    fireEvent.keyDown(input, { key: "Enter" });
    expect(onNavigate).toHaveBeenCalledWith("/settings/profile");

    fireEvent.change(input, { target: { value: "Links" } });
    expect(opsGroup.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("Links")).not.toBeNull();

    fireEvent.change(input, { target: { value: "" } });
    expect(opsGroup.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("Links")).toBeNull();
  });
});

describe("ThinkingCollapsible", () => {
  afterEach(() => {
    cleanup();
  });

  it("is collapsed by default and expands upon click or Enter key", () => {
    render(
      <I18nProvider>
        <ThinkingCollapsible thinking="Detailed internal reasoning step 1, 2, 3" tokens={128} />
      </I18nProvider>,
    );

    expect(screen.getByText("Thinking")).not.toBeNull();
    expect(screen.getByText("(128 tokens)")).not.toBeNull();

    expect(screen.queryByText("Detailed internal reasoning step 1, 2, 3")).toBeNull();

    const trigger = screen.getByRole("button", { name: /Thinking/ });
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(trigger);

    expect(trigger.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("Detailed internal reasoning step 1, 2, 3")).not.toBeNull();

    fireEvent.keyDown(trigger, { key: "Enter" });
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("Detailed internal reasoning step 1, 2, 3")).toBeNull();
  });
});
