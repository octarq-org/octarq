import {
  TicketsListOutputSchema,
} from "./schemas";
import type {
  TicketsListOutput,
} from "./types";

export const OCTARQ_API_BASE_URL = "";

export interface RequestOptions {
  baseUrl?: string;
  signal?: AbortSignal;
  init?: RequestInit;
}

export class OctarqApiError extends Error {
  readonly status: number;
  readonly body: unknown;

  constructor(status: number, body: unknown, message?: string) {
    super(message ?? `Request failed with status ${status}`);
    this.name = "OctarqApiError";
    this.status = status;
    this.body = body;
  }
}

function buildURL(baseUrl: string, path: string, query?: object): string {
  const full = baseUrl + path;
  if (!query) {
    return full;
  }
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v === undefined) {
      continue;
    }
    if (Array.isArray(v)) {
      for (const item of v) {
        if (item !== undefined) {
          params.append(k, String(item));
        }
      }
      continue;
    }
    params.append(k, String(v));
  }
  const qs = params.toString();
  return qs ? `${full}?${qs}` : full;
}

async function readResponseText(response: Response): Promise<string> {
  if (response.status === 204 || response.status === 205) {
    return "";
  }
  return response.text();
}

async function parseErrorBody(response: Response): Promise<unknown> {
  const text = await readResponseText(response);
  if (!text) {
    return undefined;
  }
  const ct = response.headers.get("content-type") ?? "";
  if (ct.includes("json")) {
    try {
      return JSON.parse(text);
    } catch {
      return text;
    }
  }
  return text;
}

export async function ticketsList(options?: RequestOptions): Promise<TicketsListOutput> {
  const baseUrl = options?.baseUrl ?? OCTARQ_API_BASE_URL;
  const url = buildURL(baseUrl, "/api/tickets/list", undefined);
  const headers = new Headers(options?.init?.headers);
  const response = await fetch(url, {
    ...options?.init,
    method: "GET",
    headers,
    credentials: "include",
    signal: options?.signal ?? options?.init?.signal,
  });
  if (!response.ok) {
    throw new OctarqApiError(response.status, await parseErrorBody(response));
  }
  const text = await readResponseText(response);
  const data: unknown = text ? JSON.parse(text) : null;
  return TicketsListOutputSchema.parse(data);
}
