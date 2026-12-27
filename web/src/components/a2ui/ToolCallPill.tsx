import { useState } from "react";
import { AlertCircle, CheckCircle2, ChevronDown, Loader2 } from "lucide-react";
import { StatusBadge, cn } from "@octarq/plugin-sdk";
import { useTranslation } from "../../i18n";

export interface ToolCallPillData {
  id?: string;
  name?: string;
  args?: unknown;
  result?: unknown;
  status?: "running" | "done" | "error";
}

export interface ToolCallPillProps {
  tool: ToolCallPillData;
  defaultOpen?: boolean;
}

function formatPayload(value: unknown): string {
  if (typeof value === "string") {
    const trimmed = value.trim();
    if (trimmed.startsWith("{") || trimmed.startsWith("[")) {
      try {
        const parsed: unknown = JSON.parse(trimmed);
        if (parsed !== null && typeof parsed === "object") {
          return JSON.stringify(parsed, null, 2);
        }
      } catch {
      }
    }
    return value;
  }
  try {
    return JSON.stringify(value, null, 2) ?? String(value);
  } catch {
    return String(value);
  }
}

function hasNonEmptyArgs(args: unknown): boolean {
  if (args === undefined || args === null || args === "") return false;
  if (typeof args === "object" && !Array.isArray(args)) {
    return Object.keys(args as Record<string, unknown>).length > 0;
  }
  return true;
}

export function ToolCallPill({ tool, defaultOpen = false }: ToolCallPillProps) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(defaultOpen);

  const status = tool.status ?? "done";
  const showArgs = hasNonEmptyArgs(tool.args);
  const showResult = tool.result !== undefined && tool.result !== "";

  return (
    <div
      data-testid="tool-call-pill"
      className="rounded-lg border border-border bg-well overflow-hidden text-xs"
    >
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen((prev) => !prev)}
        className="flex w-full cursor-pointer items-center justify-between gap-2 px-2.5 py-1.5 text-left transition-colors hover:bg-surface-hover"
      >
        <span className="flex min-w-0 items-center gap-1.5">
          {status === "running" ? (
            <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin text-info-fg" aria-hidden="true" />
          ) : status === "error" ? (
            <AlertCircle className="h-3.5 w-3.5 shrink-0 text-danger-fg" aria-hidden="true" />
          ) : (
            <CheckCircle2 className="h-3.5 w-3.5 shrink-0 text-success-fg" aria-hidden="true" />
          )}
          <span className="truncate font-mono text-[11px] font-medium text-foreground">
            {tool.name || t("copilot.toolFallback", "tool")}
          </span>
        </span>
        <span className="flex shrink-0 items-center gap-1.5">
          {status === "running" ? (
            <StatusBadge tone="running">{t("copilot.toolRunning", "Running")}</StatusBadge>
          ) : status === "error" ? (
            <StatusBadge tone="error">{t("copilot.toolFailed", "Failed")}</StatusBadge>
          ) : (
            <StatusBadge tone="done">{t("common.done", "Done")}</StatusBadge>
          )}
          <ChevronDown
            className={cn(
              "h-3.5 w-3.5 text-muted-foreground transition-transform duration-150",
              open && "rotate-180",
            )}
            aria-hidden="true"
          />
        </span>
      </button>

      {open && (
        <div className="border-t border-border bg-card p-2.5 space-y-2">
          {showArgs && (
            <div className="space-y-1">
              <div className="font-mono text-[10px] uppercase tracking-[0.06em] text-muted-foreground">
                {t("copilot.toolArgs", "Arguments")}
              </div>
              <pre className="max-h-40 overflow-x-auto rounded-md border border-border bg-well p-2 font-mono text-[11px] text-foreground whitespace-pre-wrap break-words">
                {formatPayload(tool.args)}
              </pre>
            </div>
          )}
          {showResult && (
            <div className="space-y-1">
              <div className="font-mono text-[10px] uppercase tracking-[0.06em] text-muted-foreground">
                {t("copilot.toolResult", "Result")}
              </div>
              <pre className="max-h-48 overflow-x-auto rounded-md border border-border bg-well p-2 font-mono text-[11px] text-foreground whitespace-pre-wrap break-words">
                {formatPayload(tool.result)}
              </pre>
            </div>
          )}
          {!showResult && status === "running" && (
            <div className="text-[11px] text-muted-foreground">{t("copilot.toolWaiting", "Waiting for result…")}</div>
          )}
        </div>
      )}
    </div>
  );
}
