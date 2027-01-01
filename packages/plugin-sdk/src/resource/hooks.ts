import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { resourceApi } from "./api";
import type {
  ResourceBulkPayload,
  ResourceListParams,
  ResourceRecord,
} from "./types";

function resourceKey(slug: string) {
  return ["octarq-resource", slug] as const;
}

export function useResourceSchema(slug: string) {
  return useQuery({
    queryKey: [...resourceKey(slug), "schema"] as const,
    queryFn: () => resourceApi.schema(slug).then((response) => response.resource),
    enabled: slug.trim() !== "",
  });
}

export function useResourceList(slug: string, params: ResourceListParams = {}) {
  return useQuery({
    queryKey: [...resourceKey(slug), "list", params] as const,
    queryFn: () => resourceApi.list(slug, params),
    placeholderData: keepPreviousData,
    enabled: slug.trim() !== "",
  });
}

function useInvalidateResource(slug: string) {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: resourceKey(slug) });
}

export function useResourceCreate(slug: string) {
  const invalidate = useInvalidateResource(slug);
  return useMutation({
    mutationFn: (values: Record<string, unknown>) => resourceApi.create(slug, values).then((r) => r.item),
    onSuccess: () => invalidate(),
  });
}

export function useResourceUpdate(slug: string) {
  const invalidate = useInvalidateResource(slug);
  return useMutation({
    mutationFn: ({ id, values }: { id: string; values: Record<string, unknown> }) =>
      resourceApi.update(slug, id, values).then((r) => r.item),
    onSuccess: () => invalidate(),
  });
}

export function useResourceDelete(slug: string) {
  const invalidate = useInvalidateResource(slug);
  return useMutation({
    mutationFn: (id: string) => resourceApi.remove(slug, id),
    onSuccess: () => invalidate(),
  });
}

export function useResourceBulk(slug: string) {
  const invalidate = useInvalidateResource(slug);
  return useMutation({
    mutationFn: (payload: ResourceBulkPayload) => resourceApi.bulk(slug, payload),
    onSuccess: () => invalidate(),
  });
}

export function useResourceAction(slug: string) {
  const invalidate = useInvalidateResource(slug);
  return useMutation({
    mutationFn: ({ name, id, input }: { name: string; id: string; input?: Record<string, unknown> }) =>
      resourceApi.action(slug, name, id, input),
    onSuccess: () => invalidate(),
  });
}

export type { ResourceRecord };
