import { useQuery, type UseQueryOptions } from "@tanstack/react-query";
import {
  type OctarqApiError,
  type RequestOptions,
  ticketsList,
} from "./client";
import type {
  TicketsListOutput,
} from "./types";

export type TicketsListQueryOptions = Omit<UseQueryOptions<TicketsListOutput, OctarqApiError, TicketsListOutput, readonly unknown[]>, "queryKey" | "queryFn"> & { request?: RequestOptions };

export function useTicketsList(options?: TicketsListQueryOptions) {
  const { request, ...queryOptions } = options ?? {};
  const queryKey: readonly unknown[] = ["octarq", "GET", "/api/tickets/list", null];
  return useQuery({
    ...queryOptions,
    queryKey,
    queryFn: ({ signal }) => ticketsList({ ...request, signal: request?.signal ?? signal }),
  });
}
