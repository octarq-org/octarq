export interface ListOutput {
  items: Ticket[];
}

export interface Ticket {
  id: string;
  status: string;
  title: string;
}

export type TicketsListOutput = ListOutput;
