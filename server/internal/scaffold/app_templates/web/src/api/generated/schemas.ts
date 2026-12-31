import { z } from "zod";
import type {
  ListOutput,
  Ticket,
  TicketsListOutput,
} from "./types";

export const ListOutputSchema: z.ZodType<ListOutput> = z.object({
  items: z.array(z.lazy(() => TicketSchema)),
});

export const TicketSchema: z.ZodType<Ticket> = z.object({
  id: z.string(),
  status: z.string(),
  title: z.string(),
});

export const TicketsListOutputSchema: z.ZodType<TicketsListOutput> = z.lazy(() => ListOutputSchema);
