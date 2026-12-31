// @vitest-environment happy-dom
import React from "react";
import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";
import { render, screen, fireEvent, waitFor, cleanup } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import * as ui from "@octarq/plugin-sdk";
import { I18nProvider } from "../i18n";
import { ApprovalCard, ToolCallPill } from "../components/a2ui";
import {
  AICopilotButton,
  AICopilotDrawer,
  useAICopilotStore,
} from "./AICopilotDrawer";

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

describe("AICopilotButton", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders the trigger button with shortcut indicator and toggles drawer on click", () => {
    render(
      <I18nProvider>
        <AICopilotButton />
      </I18nProvider>,
    );

    const btn = screen.getByTestId("ai-copilot-trigger-btn");
    expect(btn).not.toBeNull();
    expect(btn.className).toContain("whitespace-nowrap");
    expect(btn.getAttribute("aria-pressed")).toBe("false");
    expect(screen.getByText("⌘J")).not.toBeNull();

    fireEvent.click(btn);
    expect(useAICopilotStore.getState().isOpen).toBe(true);
    expect(btn.getAttribute("aria-pressed")).toBe("true");

    fireEvent.click(btn);
    expect(useAICopilotStore.getState().isOpen).toBe(false);
  });
});

describe("AICopilotDrawer", () => {
  beforeEach(() => {
    useAICopilotStore.getState().resetDrawer();
    vi.restoreAllMocks();
  });

  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("1. does not render when closed, renders accessible dialog when open", () => {
    const { rerender } = render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    expect(screen.queryByRole("dialog")).toBeNull();

    useAICopilotStore.getState().openDrawer();
    rerender(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const dialog = screen.getByRole("dialog");
    expect(dialog).not.toBeNull();
    expect(dialog.getAttribute("aria-modal")).toBe("true");
    expect(screen.getAllByText("AI Copilot").length).toBeGreaterThan(0);
  });

  it("2. renders empty state with quick prompt cards", () => {
    useAICopilotStore.getState().openDrawer();

    render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    expect(screen.getByTestId("copilot-empty-state")).not.toBeNull();
    expect(screen.getByText(/Review pending approvals/)).not.toBeNull();
    expect(screen.getByText(/Summarize recent activity/)).not.toBeNull();
    expect(screen.getByText(/Check workspace health/)).not.toBeNull();
  });

  it("3. clicking a prompt card immediately sends the message and streams response", async () => {
    const streamChunks = [
      'data: {"type":"TEXT_MESSAGE_CONTENT","messageId":"m1","delta":"DNS records are currently healthy across all edge locations."}\n\n',
      'data: {"type":"RUN_FINISHED","threadId":"t1","runId":"r1"}\n\n',
    ];

    const mockFetch = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      statusText: "OK",
      body: createMockSSEStream(streamChunks),
    });
    global.fetch = mockFetch;

    useAICopilotStore.getState().openDrawer();

    render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const dnsPill = screen.getByText(/Check workspace health/);
    fireEvent.click(dnsPill);

    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalledWith(
        "/api/ai/chat/stream",
        expect.objectContaining({
          method: "POST",
          headers: expect.objectContaining({ "Content-Type": "application/json" }),
        }),
      );
    });

    await waitFor(() => {
      expect(
        screen.getByText("DNS records are currently healthy across all edge locations."),
      ).not.toBeNull();
    });
  });

  it("4. supports manual input, Enter to send, Shift+Enter for newline", async () => {
    const streamChunks = [
      'data: {"type":"THINKING_TEXT_MESSAGE_CONTENT","delta":"Analyzing query..."}\n\n',
      'data: {"type":"TEXT_MESSAGE_CONTENT","messageId":"m1","delta":"Here is the response."}\n\n',
      'data: {"type":"RUN_FINISHED","threadId":"t1","runId":"r1"}\n\n',
    ];

    const mockFetch = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      statusText: "OK",
      body: createMockSSEStream(streamChunks),
    });
    global.fetch = mockFetch;

    useAICopilotStore.getState().openDrawer();

    render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const textarea = screen.getByPlaceholderText(/Ask anything about your workspace/);

    fireEvent.change(textarea, { target: { value: "Line 1" } });
    fireEvent.keyDown(textarea, { key: "Enter", shiftKey: true });
    expect(mockFetch.mock.calls.filter(([url]) => url === "/api/ai/chat/stream")).toHaveLength(0);

    fireEvent.keyDown(textarea, { key: "Enter", shiftKey: false });
    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalledWith("/api/ai/chat/stream", expect.anything());
    });

    await waitFor(() => {
      expect(screen.getByText("Line 1")).not.toBeNull();
      expect(screen.getByText("Here is the response.")).not.toBeNull();
    });
  });

  it("5. closes on Escape key, backdrop click, and close button click", () => {
    useAICopilotStore.getState().openDrawer();

    const { rerender } = render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const closeBtn = screen.getByRole("button", { name: "Close" });
    fireEvent.click(closeBtn);
    expect(useAICopilotStore.getState().isOpen).toBe(false);

    useAICopilotStore.getState().openDrawer();
    rerender(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );
    const backdrop = screen.getByTestId("copilot-backdrop");
    fireEvent.click(backdrop);
    expect(useAICopilotStore.getState().isOpen).toBe(false);

    useAICopilotStore.getState().openDrawer();
    rerender(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );
    const textarea = screen.getByPlaceholderText(/Ask anything about your workspace/);
    fireEvent.keyDown(textarea, { key: "Escape" });
    expect(useAICopilotStore.getState().isOpen).toBe(false);
  });

  it("6. responds to octarq:open-copilot event and Mod+J / Mod+/ global shortcuts", () => {
    render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    expect(useAICopilotStore.getState().isOpen).toBe(false);

    window.dispatchEvent(new CustomEvent("octarq:open-copilot"));
    expect(useAICopilotStore.getState().isOpen).toBe(true);

    fireEvent.keyDown(window, { key: "j", metaKey: true });
    expect(useAICopilotStore.getState().isOpen).toBe(false);

    fireEvent.keyDown(window, { key: "j", metaKey: true });
    expect(useAICopilotStore.getState().isOpen).toBe(true);

    fireEvent.keyDown(window, { key: "/", metaKey: true });
    expect(useAICopilotStore.getState().isOpen).toBe(false);
  });

  it("7. handles stream error gracefully, removes empty assistant bubble, and supports Retry", async () => {
    let attempts = 0;
    const mockFetch = vi.fn().mockImplementation(async (url: string) => {
      if (url === "/api/ai/assist/status") {
        return new Response(JSON.stringify({ configured: true, provider: "openai" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      attempts += 1;
      if (attempts === 1) {
        return {
          ok: false,
          status: 503,
          statusText: "Service Unavailable",
        };
      }
      return {
        ok: true,
        status: 200,
        statusText: "OK",
        body: createMockSSEStream([
          'data: {"type":"TEXT_MESSAGE_CONTENT","delta":"Recovered answer"}\n\n',
          'data: {"type":"RUN_FINISHED"}\n\n',
        ]),
      };
    });
    global.fetch = mockFetch as unknown as typeof fetch;

    useAICopilotStore.getState().openDrawer();

    render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const textarea = screen.getByPlaceholderText(/Ask anything about your workspace/);
    fireEvent.change(textarea, { target: { value: "Cause error" } });
    fireEvent.keyDown(textarea, { key: "Enter", shiftKey: false });

    await waitFor(() => {
      const alert = screen.getByRole("alert");
      expect(alert).not.toBeNull();
      expect(screen.getByText(/503/)).not.toBeNull();
    });

    expect(useAICopilotStore.getState().messages).toHaveLength(1);
    expect(useAICopilotStore.getState().messages[0].role).toBe("user");

    fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    await waitFor(() => {
      expect(screen.getByText("Recovered answer")).not.toBeNull();
    });
    expect(useAICopilotStore.getState().messages).toHaveLength(2);
  });

  it("8. confirms before clearing chat and respects cancel", async () => {
    const confirmSpy = vi
      .spyOn(ui, "confirmDialog")
      .mockResolvedValueOnce(false)
      .mockResolvedValueOnce(true);

    useAICopilotStore.getState().openDrawer();
    useAICopilotStore.getState().addMessage({
      id: "m-1",
      role: "user",
      content: "Hello AI",
    });

    render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const clearBtn = screen.getByRole("button", { name: "Clear chat" });
    fireEvent.click(clearBtn);

    await waitFor(() => {
      expect(confirmSpy).toHaveBeenCalledTimes(1);
    });
    expect(useAICopilotStore.getState().messages).toHaveLength(1);

    fireEvent.click(clearBtn);
    await waitFor(() => {
      expect(useAICopilotStore.getState().messages).toHaveLength(0);
    });
    expect(screen.getByTestId("copilot-empty-state")).not.toBeNull();
  });

  it("9. probes /api/ai/assist/status and shows Setup Required CTA to /settings/gateway when unconfigured", async () => {
    ui.registerUIPlugin({
      name: "llmgateway",
      routes: [{ path: "/settings/gateway", Component: () => null }],
    } as unknown as ui.UIPlugin);
    const mockFetch = vi.fn().mockImplementation(async (url: string) => {
      if (url === "/api/ai/assist/status") {
        return new Response(JSON.stringify({ configured: false, provider: "" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      return new Response("{}", { status: 404 });
    });
    global.fetch = mockFetch as unknown as typeof fetch;

    useAICopilotStore.getState().openDrawer();

    render(
      <I18nProvider>
        <MemoryRouter initialEntries={["/links"]}>
          <Routes>
            <Route path="/links" element={<AICopilotDrawer />} />
            <Route path="/settings/gateway" element={<div data-testid="gateway-route">Gateway</div>} />
          </Routes>
        </MemoryRouter>
      </I18nProvider>,
    );

    await waitFor(() => {
      expect(screen.getByTestId("copilot-setup-banner")).not.toBeNull();
    });
    expect(screen.queryByText("Ready")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: /Open Model Gateway/ }));
    await waitFor(() => {
      expect(screen.getByTestId("gateway-route")).not.toBeNull();
    });
    expect(useAICopilotStore.getState().isOpen).toBe(false);
    ui.resetRegistry();
  });

  it("9b. shows neutral setup copy without a gateway link when no gateway route is registered", async () => {
    const mockFetch = vi.fn().mockImplementation(async (url: string) => {
      if (url === "/api/ai/assist/status") {
        return new Response(JSON.stringify({ configured: false, provider: "" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      return new Response("{}", { status: 404 });
    });
    global.fetch = mockFetch as unknown as typeof fetch;

    useAICopilotStore.getState().openDrawer();

    render(
      <I18nProvider>
        <MemoryRouter initialEntries={["/links"]}>
          <Routes>
            <Route path="/links" element={<AICopilotDrawer />} />
          </Routes>
        </MemoryRouter>
      </I18nProvider>,
    );

    await waitFor(() => {
      expect(screen.getByTestId("copilot-setup-banner")).not.toBeNull();
    });
    expect(
      screen.getByText("AI is not configured. Install an LLM gateway plugin to use AI Copilot."),
    ).not.toBeNull();
    expect(screen.queryByRole("button", { name: /Open Model Gateway/ })).toBeNull();
    ui.resetRegistry();
  });

  it("10. does not abort in-flight stream on drawer close, only on Stop or unmount", async () => {
    let streamSignal: AbortSignal | undefined;
    const mockFetch = vi.fn().mockImplementation((url: string, opts?: RequestInit) => {
      if (url === "/api/ai/assist/status") {
        return Promise.resolve(
          new Response(JSON.stringify({ configured: true, provider: "openai" }), {
            status: 200,
            headers: { "Content-Type": "application/json" },
          }),
        );
      }
      streamSignal = opts?.signal ?? undefined;
      return new Promise(() => {});
    });
    global.fetch = mockFetch as unknown as typeof fetch;

    useAICopilotStore.getState().openDrawer();

    const { unmount } = render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const textarea = screen.getByPlaceholderText(/Ask anything about your workspace/);
    fireEvent.change(textarea, { target: { value: "Long running query" } });
    fireEvent.keyDown(textarea, { key: "Enter", shiftKey: false });

    await waitFor(() => {
      expect(streamSignal).toBeDefined();
    });
    expect(streamSignal?.aborted).toBe(false);

    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(useAICopilotStore.getState().isOpen).toBe(false);
    expect(streamSignal?.aborted).toBe(false);

    useAICopilotStore.getState().openDrawer();
    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Stop" })).not.toBeNull();
    });
    fireEvent.click(screen.getByRole("button", { name: "Stop" }));
    expect(streamSignal?.aborted).toBe(true);

    unmount();
  });

  it("11. sends route context and renders ToolCallPill for normal tools and A2UIRenderer for a2ui tools", async () => {
    document.title = "Links · Octarq";
    const capturedBodies: Array<Record<string, unknown>> = [];

    const chartResult = JSON.stringify({
      a2ui: {
        kind: "chart",
        title: "Daily Clicks",
        data: { labels: ["Mon"], series: [{ name: "Clicks", values: [42] }] },
      },
    });

    const streamChunks = [
      'data: {"type":"TOOL_CALL_START","toolCallId":"t1","toolCallName":"fetch_links"}\n\n',
      'data: {"type":"TOOL_CALL_ARGS","toolCallId":"t1","delta":"{\\"limit\\":10}"}\n\n',
      'data: {"type":"TOOL_CALL_RESULT","toolCallId":"t1","content":"{\\"count\\":3}"}\n\n',
      'data: {"type":"TOOL_CALL_START","toolCallId":"t2","toolCallName":"render_chart"}\n\n',
      `data: ${JSON.stringify({ type: "TOOL_CALL_RESULT", toolCallId: "t2", content: chartResult })}\n\n`,
      'data: {"type":"RUN_FINISHED"}\n\n',
    ];

    const mockFetch = vi.fn().mockImplementation(async (url: string, opts?: RequestInit) => {
      if (url === "/api/ai/assist/status") {
        return new Response(JSON.stringify({ configured: true, provider: "openai" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      capturedBodies.push(JSON.parse(String(opts?.body)) as Record<string, unknown>);
      return {
        ok: true,
        status: 200,
        statusText: "OK",
        body: createMockSSEStream(streamChunks),
      };
    });
    global.fetch = mockFetch as unknown as typeof fetch;

    useAICopilotStore.getState().openDrawer();

    render(
      <I18nProvider>
        <MemoryRouter initialEntries={["/links"]}>
          <AICopilotDrawer />
        </MemoryRouter>
      </I18nProvider>,
    );

    const textarea = screen.getByPlaceholderText(/Ask anything about your workspace/);
    fireEvent.change(textarea, { target: { value: "Inspect links" } });
    fireEvent.keyDown(textarea, { key: "Enter", shiftKey: false });

    await waitFor(() => {
      expect(screen.getByTestId("tool-call-pill")).not.toBeNull();
    });

    expect(capturedBodies[0]?.context).toEqual([
      { description: "Current route path", value: "/links" },
      { description: "Current page title", value: "Links · Octarq" },
    ]);
    expect(screen.queryByText(/Unsupported widget/)).toBeNull();
    expect(screen.getByText("fetch_links")).not.toBeNull();
    expect(screen.getByText("Daily Clicks")).not.toBeNull();

    const pillToggle = screen.getByRole("button", { name: /fetch_links/ });
    fireEvent.click(pillToggle);
    expect(screen.getByText(/"limit": 10/)).not.toBeNull();
    expect(screen.getByText(/"count": 3/)).not.toBeNull();
  });

  it("12. renders safe Markdown with copyable code block and escapes raw HTML", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    });

    const md = [
      "## Summary",
      "",
      "- Check `octarq.yml`",
      "- <script>alert(1)</script>",
      "",
      "```bash",
      "pnpm test",
      "```",
    ].join("\n");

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
        body: createMockSSEStream([
          `data: ${JSON.stringify({ type: "TEXT_MESSAGE_CONTENT", delta: md })}\n\n`,
          'data: {"type":"RUN_FINISHED"}\n\n',
        ]),
      };
    });
    global.fetch = mockFetch as unknown as typeof fetch;

    useAICopilotStore.getState().openDrawer();
    render(
      <I18nProvider>
        <AICopilotDrawer />
      </I18nProvider>,
    );

    const textarea = screen.getByPlaceholderText(/Ask anything about your workspace/);
    fireEvent.change(textarea, { target: { value: "Format response" } });
    fireEvent.keyDown(textarea, { key: "Enter", shiftKey: false });

    await waitFor(() => {
      expect(screen.getByText("Summary")).not.toBeNull();
    });
    expect(screen.getByText("octarq.yml")).not.toBeNull();
    expect(screen.getByText("<script>alert(1)</script>")).not.toBeNull();
    expect(document.querySelector("script")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Copy code" }));
    expect(writeText).toHaveBeenCalledWith("pnpm test");
  });
});

describe("ApprovalCard", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("sends X-CSRF-Token header and credentials on approval POST", async () => {
    document.cookie = "octarq_csrf=csrf-abc-123; path=/";
    const mockFetch = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({ ok: true }),
    });
    global.fetch = mockFetch as unknown as typeof fetch;

    render(
      <I18nProvider>
        <ApprovalCard
          widget={{
            kind: "approval",
            approvalId: "apr-42",
            tool: "delete_link",
            args: { id: "lnk_1" },
          }}
        />
      </I18nProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Approve" }));

    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalledWith(
        "/api/ai/approvals/apr-42/approve",
        expect.objectContaining({
          method: "POST",
          credentials: "same-origin",
          headers: expect.objectContaining({
            "Content-Type": "application/json",
            "X-CSRF-Token": "csrf-abc-123",
          }),
        }),
      );
    });

    await waitFor(() => {
      expect(screen.getByText("Approved")).not.toBeNull();
    });
  });

  it("surfaces clear 409, 410, and 500 error messages", async () => {
    const mockFetch = vi
      .fn()
      .mockResolvedValueOnce({
        ok: false,
        status: 409,
        json: async () => ({ detail: "Already approved by admin." }),
      })
      .mockResolvedValueOnce({
        ok: false,
        status: 410,
        json: async () => ({}),
      })
      .mockResolvedValueOnce({
        ok: false,
        status: 500,
        json: async () => ({ detail: "Database unavailable." }),
      });
    global.fetch = mockFetch as unknown as typeof fetch;

    const { rerender } = render(
      <I18nProvider>
        <ApprovalCard widget={{ kind: "approval", approvalId: "apr-1", tool: "t1" }} />
      </I18nProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    await waitFor(() => {
      expect(screen.getByRole("alert").textContent).toContain("This approval is already resolved.");
    });

    rerender(
      <I18nProvider>
        <ApprovalCard key="two" widget={{ kind: "approval", approvalId: "apr-2", tool: "t2" }} />
      </I18nProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    await waitFor(() => {
      expect(screen.getByRole("alert").textContent).toContain("This approval has expired.");
      expect(screen.getByText("Expired")).not.toBeNull();
    });

    rerender(
      <I18nProvider>
        <ApprovalCard key="three" widget={{ kind: "approval", approvalId: "apr-3", tool: "t3" }} />
      </I18nProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Reject" }));
    await waitFor(() => {
      expect(screen.getByRole("alert").textContent).toContain(
        "The server failed to process this approval. Try again.",
      );
    });
  });

  it("surfaces dedicated 402 Elite-license error messages without resolving", async () => {
    const mockFetch = vi
      .fn()
      .mockResolvedValueOnce({
        ok: false,
        status: 402,
        json: async () => ({}),
      })
      .mockResolvedValueOnce({
        ok: false,
        status: 402,
        json: async () => ({ detail: "Upgrade workspace to Elite." }),
      });
    global.fetch = mockFetch as unknown as typeof fetch;

    const { rerender } = render(
      <I18nProvider>
        <ApprovalCard widget={{ kind: "approval", approvalId: "apr-402-a", tool: "t1" }} />
      </I18nProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    await waitFor(() => {
      expect(screen.getByRole("alert").textContent).toContain(
        "Action approvals require an Elite license.",
      );
    });
    expect(screen.getByRole("button", { name: "Approve" })).not.toBeNull();
    expect(screen.getByRole("button", { name: "Reject" })).not.toBeNull();

    rerender(
      <I18nProvider>
        <ApprovalCard key="two" widget={{ kind: "approval", approvalId: "apr-402-b", tool: "t2" }} />
      </I18nProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    await waitFor(() => {
      const text = screen.getByRole("alert").textContent ?? "";
      expect(text).toContain("Action approvals require an Elite license.");
      expect(text).toContain("Upgrade workspace to Elite.");
    });
  });
});

describe("ToolCallPill", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders running, error, and fallback labels via i18n", () => {
    render(
      <I18nProvider>
        <ToolCallPill tool={{ status: "running" }} defaultOpen />
        <ToolCallPill
          tool={{ name: "fail_tool", status: "error", args: { id: 1 }, result: { ok: false } }}
          defaultOpen
        />
      </I18nProvider>,
    );

    expect(screen.getByText("tool")).not.toBeNull();
    expect(screen.getByText("Running")).not.toBeNull();
    expect(screen.getByText("Waiting for result…")).not.toBeNull();
    expect(screen.getByText("fail_tool")).not.toBeNull();
    expect(screen.getByText("Failed")).not.toBeNull();
    expect(screen.getByText("Arguments")).not.toBeNull();
    expect(screen.getByText("Result")).not.toBeNull();
  });
});
