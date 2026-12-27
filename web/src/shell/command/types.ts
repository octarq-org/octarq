import type { A2UIWidget } from "../../components/a2ui";

export interface ChatContextEntry {
  description: string;
  value: string;
}

export interface ToolPayload {
  id?: string;
  name?: string;
  args?: unknown;
  result?: unknown;
  status?: "running" | "done" | "error";
  a2ui?: A2UIWidget;
  [key: string]: unknown;
}

export interface ChatMessage {
  id: string;
  role: "user" | "assistant" | "tool";
  content: string;
  thinking?: string;
  tokens?: number;
  toolCalls?: Array<ToolPayload>;
}
