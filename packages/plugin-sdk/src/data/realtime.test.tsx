// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { parseRealtimeEnvelope, useRealtimeEvent } from "./realtime";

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
    for (const listener of this.listeners.get(type) ?? []) listener(event);
  }
  close() {
    this.closed = true;
  }
}

afterEach(() => {
  cleanup();
  FakeEventSource.instances = [];
  vi.unstubAllGlobals();
});

describe("parseRealtimeEnvelope", () => {
  it("parses a server envelope and rejects malformed data", () => {
    const parsed = parseRealtimeEnvelope<{ n: number }>(
      JSON.stringify({ id: "evt-1", orgId: 3, key: "job.progress", payload: { n: 40 }, occurredAt: "2027-01-01T00:00:00Z" }),
    );
    expect(parsed).toEqual({
      id: "evt-1",
      orgId: 3,
      key: "job.progress",
      entityKey: undefined,
      payload: { n: 40 },
      occurredAt: "2027-01-01T00:00:00Z",
    });
    expect(parseRealtimeEnvelope("")).toBeNull();
    expect(parseRealtimeEnvelope("not json")).toBeNull();
    expect(parseRealtimeEnvelope("null")).toBeNull();
    expect(parseRealtimeEnvelope(JSON.stringify({ id: 1, orgId: 3, key: "x" }))).toBeNull();
    expect(parseRealtimeEnvelope(JSON.stringify({ id: "e", orgId: 3 }))).toBeNull();
  });
});

describe("useRealtimeEvent", () => {
  it("subscribes to the topic and delivers events with connection state", () => {
    vi.stubGlobal("EventSource", FakeEventSource);
    const events: unknown[] = [];
    const errors: Event[] = [];
    function Probe() {
      const { connected } = useRealtimeEvent<{ n: number }>({
        topic: "job.progress",
        onEvent: (event) => events.push(event),
        onError: (error) => errors.push(error),
      });
      return <div data-testid="state">{connected ? "connected" : "idle"}</div>;
    }
    render(<Probe />);
    const source = FakeEventSource.latest();
    expect(source.url).toBe("/api/realtime/stream?events=job.progress");
    expect(source.withCredentials).toBe(true);
    expect(screen.getByTestId("state").textContent).toBe("idle");

    act(() => {
      source.emit("open", new Event("open"));
    });
    expect(screen.getByTestId("state").textContent).toBe("connected");

    act(() => {
      source.emit(
        "job.progress",
        new MessageEvent("job.progress", {
          data: JSON.stringify({ id: "evt-1", orgId: 3, key: "job.progress", payload: { n: 40 } }),
        }),
      );
      source.emit("job.progress", new MessageEvent("job.progress", { data: "broken" }));
    });
    expect(events).toEqual([
      { id: "evt-1", orgId: 3, key: "job.progress", entityKey: undefined, payload: { n: 40 }, occurredAt: undefined },
    ]);

    act(() => {
      source.emit("error", new Event("error"));
    });
    expect(screen.getByTestId("state").textContent).toBe("idle");
    expect(errors.length).toBe(1);
  });

  it("closes the stream on unmount and does nothing when disabled", () => {
    vi.stubGlobal("EventSource", FakeEventSource);
    const onEvent = vi.fn();
    const first = render(
      <Probe topic="ticket.updated" onEvent={onEvent} />,
    );
    const source = FakeEventSource.latest();
    first.unmount();
    expect(source.closed).toBe(true);

    render(<Probe topic="ticket.updated" onEvent={onEvent} enabled={false} />);
    expect(FakeEventSource.instances.length).toBe(1);
  });
});

function Probe({ topic, onEvent, enabled }: { topic: string; onEvent: (event: unknown) => void; enabled?: boolean }) {
  useRealtimeEvent({ topic, onEvent, enabled });
  return null;
}
