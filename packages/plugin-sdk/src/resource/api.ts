import type {
  ResourceBulkPayload,
  ResourceBulkResult,
  ResourceListParams,
  ResourceListResult,
  ResourceRecord,
  ResourceSchema,
} from "./types";

export class ResourceApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ResourceApiError";
    this.status = status;
  }
}

async function parseError(response: Response): Promise<ResourceApiError> {
  let message = `Request failed (${response.status})`;
  try {
    const body = (await response.json()) as { message?: unknown; detail?: unknown };
    if (typeof body.message === "string" && body.message.trim() !== "") {
      message = body.message;
    } else if (typeof body.detail === "string" && body.detail.trim() !== "") {
      message = body.detail;
    }
  } catch {
    return new ResourceApiError(response.status, message);
  }
  return new ResourceApiError(response.status, message);
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await fetch(url, { credentials: "include", ...init });
  if (!response.ok) {
    throw await parseError(response);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

function base(slug: string): string {
  return `/api/resources/${encodeURIComponent(slug)}`;
}

export function buildListQuery(params: ResourceListParams = {}): string {
  const query = new URLSearchParams();
  if (params.page !== undefined) query.set("page", String(params.page));
  if (params.pageSize !== undefined) query.set("pageSize", String(params.pageSize));
  if (params.sort !== undefined && params.sort.trim() !== "") query.set("sort", params.sort);
  if (params.q !== undefined && params.q.trim() !== "") query.set("q", params.q);
  if (params.filter !== undefined && Object.keys(params.filter).length > 0) {
    query.set("filter", JSON.stringify(params.filter));
  }
  const encoded = query.toString();
  return encoded === "" ? "" : `?${encoded}`;
}

export const resourceApi = {
  schema(slug: string): Promise<{ resource: ResourceSchema }> {
    return request(`${base(slug)}/schema`);
  },
  list(slug: string, params?: ResourceListParams): Promise<ResourceListResult> {
    return request(`${base(slug)}${buildListQuery(params)}`);
  },
  get(slug: string, id: string): Promise<{ item: ResourceRecord }> {
    return request(`${base(slug)}/get?id=${encodeURIComponent(id)}`);
  },
  create(slug: string, values: Record<string, unknown>): Promise<{ item: ResourceRecord }> {
    return request(base(slug), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(values),
    });
  },
  update(slug: string, id: string, values: Record<string, unknown>): Promise<{ item: ResourceRecord }> {
    return request(base(slug), {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ id, ...values }),
    });
  },
  remove(slug: string, id: string): Promise<{ ok: boolean; id: string }> {
    return request(`${base(slug)}/delete?id=${encodeURIComponent(id)}`, { method: "DELETE" });
  },
  bulk(slug: string, payload: ResourceBulkPayload): Promise<ResourceBulkResult> {
    return request(`${base(slug)}/bulk`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
  },
  action(slug: string, name: string, id: string, input?: Record<string, unknown>): Promise<{ result: unknown }> {
    return request(`${base(slug)}/actions/${encodeURIComponent(name)}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input === undefined ? { id } : { id, input }),
    });
  },
};

export function resourceErrorMessage(error: unknown): string {
  if (error instanceof ResourceApiError) return error.message;
  if (error instanceof Error && error.message.trim() !== "") return error.message;
  return "The request failed. Try again.";
}
