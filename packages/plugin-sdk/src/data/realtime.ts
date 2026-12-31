import { useEffect, useRef, useState } from "react";
import { pluginURL } from "./request";

export interface RealtimeEvent<T = unknown> {
  id: string;
  orgId: number;
  key: string;
  entityKey?: string;
  payload: T;
  occurredAt?: string;
}

export interface RealtimeEventOptions<T = unknown> {
  topic: string;
  onEvent: (event: RealtimeEvent<T>) => void;
  enabled?: boolean;
  onError?: (error: Event) => void;
}

export interface RealtimeEventHandle {
  connected: boolean;
}

export function parseRealtimeEnvelope<T = unknown>(raw: string): RealtimeEvent<T> | null {
  if (!raw) return null;
  let value: unknown;
  try {
    value = JSON.parse(raw);
  } catch {
    return null;
  }
  if (!value || typeof value !== "object") return null;
  const record = value as Record<string, unknown>;
  if (typeof record.id !== "string" || typeof record.key !== "string" || typeof record.orgId !== "number") {
    return null;
  }
  return {
    id: record.id,
    orgId: record.orgId,
    key: record.key,
    entityKey: typeof record.entityKey === "string" ? record.entityKey : undefined,
    payload: record.payload as T,
    occurredAt: typeof record.occurredAt === "string" ? record.occurredAt : undefined,
  };
}

export function useRealtimeEvent<T = unknown>(options: RealtimeEventOptions<T>): RealtimeEventHandle {
  const { topic, enabled = true } = options;
  const handlers = useRef(options);
  handlers.current = options;
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    if (!enabled || !topic || typeof EventSource === "undefined") {
      setConnected(false);
      return;
    }
    const url = pluginURL(`/api/realtime/stream?events=${encodeURIComponent(topic)}`);
    const source = new EventSource(url, { withCredentials: true });
    const handleOpen = () => setConnected(true);
    const handleError = (error: Event) => {
      setConnected(false);
      handlers.current.onError?.(error);
    };
    const handleTopic = (event: Event) => {
      const data = (event as MessageEvent<string>).data;
      const parsed = parseRealtimeEnvelope<T>(typeof data === "string" ? data : "");
      if (parsed) handlers.current.onEvent(parsed);
    };
    source.addEventListener("open", handleOpen);
    source.addEventListener("error", handleError);
    source.addEventListener(topic, handleTopic);
    return () => {
      source.removeEventListener("open", handleOpen);
      source.removeEventListener("error", handleError);
      source.removeEventListener(topic, handleTopic);
      source.close();
      setConnected(false);
    };
  }, [topic, enabled]);

  return { connected };
}
