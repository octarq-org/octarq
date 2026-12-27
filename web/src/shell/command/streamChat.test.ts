import { describe, expect, it, vi, afterEach } from "vitest";
import { streamChatResponse } from "./streamChat";

const frame = (ev: Record<string, unknown>) => `data: ${JSON.stringify(ev)}\n\n`;

function stubFetch(body: string) {
  return vi.fn<(input: RequestInfo | URL, init?: RequestInit) => Promise<Response>>(
    async () =>
      new Response(
        new ReadableStream<Uint8Array>({
          start(controller) {
            controller.enqueue(new TextEncoder().encode(body));
            controller.close();
          },
        }),
        { status: 200, headers: { "Content-Type": "text/event-stream" } },
      ),
  );
}

function run(onDone: () => void, onError: (err: string) => void) {
  return streamChatResponse({
    messages: [{ role: "user", content: "hi" }],
    onThinking: vi.fn(),
    onText: vi.fn(),
    onTool: vi.fn(),
    onError,
    onDone,
  });
}

describe("streamChatResponse terminal events", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("calls onDone once on RUN_FINISHED", async () => {
    vi.stubGlobal("fetch", stubFetch(frame({ type: "RUN_FINISHED" })));
    const onDone = vi.fn();
    await run(onDone, vi.fn());
    expect(onDone).toHaveBeenCalledTimes(1);
  });

  it("does not call onDone after RUN_ERROR", async () => {
    vi.stubGlobal("fetch", stubFetch(frame({ type: "RUN_ERROR", message: "boom", code: "x" })));
    const onDone = vi.fn();
    const onError = vi.fn();
    await run(onDone, onError);
    expect(onError).toHaveBeenCalledWith("boom", { status: 0, code: "x" });
    expect(onDone).not.toHaveBeenCalled();
  });

  it("omits context when empty or absent and includes it when non-empty", async () => {
    const fetchMock = stubFetch(frame({ type: "RUN_FINISHED" }));
    vi.stubGlobal("fetch", fetchMock);

    await streamChatResponse({
      messages: [{ role: "user", content: "hi" }],
      context: [],
      onThinking: vi.fn(),
      onText: vi.fn(),
      onTool: vi.fn(),
      onError: vi.fn(),
      onDone: vi.fn(),
    });

    const firstBody = JSON.parse(String(fetchMock.mock.calls[0][1]?.body));
    expect(firstBody).not.toHaveProperty("context");

    await streamChatResponse({
      messages: [{ role: "user", content: "hi" }],
      context: [{ description: "Current route path", value: "/links" }],
      onThinking: vi.fn(),
      onText: vi.fn(),
      onTool: vi.fn(),
      onError: vi.fn(),
      onDone: vi.fn(),
    });

    const secondBody = JSON.parse(String(fetchMock.mock.calls[1][1]?.body));
    expect(secondBody.context).toEqual([{ description: "Current route path", value: "/links" }]);
  });

  it("fires onToolStart on TOOL_CALL_START and captures result on TOOL_CALL_RESULT", async () => {
    const body =
      frame({ type: "TOOL_CALL_START", toolCallId: "tc-1", toolCallName: "list_links" }) +
      frame({ type: "TOOL_CALL_ARGS", toolCallId: "tc-1", delta: '{"limit":5}' }) +
      frame({ type: "TOOL_CALL_RESULT", toolCallId: "tc-1", content: '{"total":2}' }) +
      frame({ type: "RUN_FINISHED" });

    vi.stubGlobal("fetch", stubFetch(body));
    const onToolStart = vi.fn();
    const onTool = vi.fn();

    await streamChatResponse({
      messages: [{ role: "user", content: "list links" }],
      onThinking: vi.fn(),
      onText: vi.fn(),
      onToolStart,
      onTool,
      onError: vi.fn(),
      onDone: vi.fn(),
    });

    expect(onToolStart).toHaveBeenCalledWith({
      id: "tc-1",
      name: "list_links",
      status: "running",
    });
    expect(onTool).toHaveBeenCalledWith({
      id: "tc-1",
      name: "list_links",
      args: { limit: 5 },
      result: '{"total":2}',
      status: "done",
    });
    expect(onTool.mock.calls[0][0].a2ui).toBeUndefined();
  });

  it("attaches a2ui when TOOL_CALL_RESULT content parses to { a2ui: { kind } }", async () => {
    const widget = {
      a2ui: {
        kind: "chart",
        title: "Visits",
        data: { labels: ["Mon"], series: [{ name: "Hits", values: [10] }] },
      },
    };
    const body =
      frame({ type: "TOOL_CALL_START", toolCallId: "tc-2", toolCallName: "render_chart" }) +
      frame({ type: "TOOL_CALL_ARGS", toolCallId: "tc-2", delta: '{"range":"7d"}' }) +
      frame({ type: "TOOL_CALL_RESULT", toolCallId: "tc-2", content: JSON.stringify(widget) }) +
      frame({ type: "RUN_FINISHED" });

    vi.stubGlobal("fetch", stubFetch(body));
    const onTool = vi.fn();

    await streamChatResponse({
      messages: [{ role: "user", content: "chart" }],
      onThinking: vi.fn(),
      onText: vi.fn(),
      onTool,
      onError: vi.fn(),
      onDone: vi.fn(),
    });

    expect(onTool).toHaveBeenCalledWith({
      id: "tc-2",
      name: "render_chart",
      args: { range: "7d" },
      result: JSON.stringify(widget),
      status: "done",
      a2ui: widget.a2ui,
    });
  });
});
