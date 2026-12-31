import React, { useCallback, useEffect, useRef, useState } from "react";
import { create } from "zustand";
import { useInRouterContext, useLocation, useNavigate } from "react-router-dom";
import {
  Activity,
  AlertCircle,
  ArrowUpRight,
  Check,
  CheckCircle2,
  Copy,
  RefreshCw,
  ScrollText,
  Send,
  Server,
  Sparkles,
  Square,
  Trash2,
  X,
} from "lucide-react";
import { Button, StatusBadge, cn, confirmDialog, uiRoutes } from "@octarq/plugin-sdk";
import { api } from "../api";
import { useTranslation } from "../i18n";
import { ThinkingCollapsible } from "./command/ThinkingCollapsible";
import { newChatRunId, newChatThreadId, streamChatResponse } from "./command/streamChat";
import type { ChatContextEntry, ChatMessage, ToolPayload } from "./command/types";
import { A2UIRenderer, ToolCallPill, type A2UIWidget } from "../components/a2ui";
import { resolveAgentFailure, type AgentFailureAction } from "./agentFailureText";

export interface AICopilotUIState {
  isOpen: boolean;
  threadId: string;
  messages: ChatMessage[];
  input: string;
  isStreaming: boolean;
  error: string | null;
  errorActions: AgentFailureAction[];
  pendingPrompt: string | null;

  openDrawer: () => void;
  closeDrawer: () => void;
  toggleDrawer: () => void;
  setInput: (input: string) => void;
  setMessages: (messages: ChatMessage[] | ((prev: ChatMessage[]) => ChatMessage[])) => void;
  addMessage: (msg: ChatMessage) => void;
  updateLastMessage: (updater: Partial<ChatMessage> | ((prev: ChatMessage) => ChatMessage)) => void;
  setIsStreaming: (isStreaming: boolean) => void;
  setError: (error: string | null) => void;
  setErrorInfo: (error: string | null, actions?: AgentFailureAction[]) => void;
  submitPrompt: (prompt: string) => void;
  consumePendingPrompt: () => string | null;
  clearMessages: () => void;
  resetDrawer: () => void;
}

export const useAICopilotStore = create<AICopilotUIState>((set, get) => ({
  isOpen: false,
  threadId: newChatThreadId(),
  messages: [],
  input: "",
  isStreaming: false,
  error: null,
  errorActions: [],
  pendingPrompt: null,

  openDrawer: () => set({ isOpen: true }),
  closeDrawer: () => set({ isOpen: false }),
  toggleDrawer: () => set((state) => ({ isOpen: !state.isOpen })),
  setInput: (input) => set({ input }),

  setMessages: (messages) =>
    set((state) => ({
      messages: typeof messages === "function" ? messages(state.messages) : messages,
    })),

  addMessage: (msg) =>
    set((state) => ({
      messages: [...state.messages, msg],
    })),

  updateLastMessage: (updater) =>
    set((state) => {
      if (state.messages.length === 0) return state;
      const lastIdx = state.messages.length - 1;
      const last = state.messages[lastIdx];
      const updated = typeof updater === "function" ? updater(last) : { ...last, ...updater };
      const next = [...state.messages];
      next[lastIdx] = updated;
      return { messages: next };
    }),

  setIsStreaming: (isStreaming) => set({ isStreaming }),
  setError: (error) =>
    set((state) => ({
      error,
      errorActions: error === null ? [] : state.errorActions,
    })),
  setErrorInfo: (error, actions = []) => set({ error, errorActions: actions }),
  submitPrompt: (prompt) => {
    const trimmed = prompt.trim();
    if (trimmed) {
      set({ isOpen: true, pendingPrompt: trimmed });
    } else {
      set({ isOpen: true });
    }
  },
  consumePendingPrompt: () => {
    const next = get().pendingPrompt;
    if (next !== null) set({ pendingPrompt: null });
    return next;
  },
  clearMessages: () =>
    set({
      messages: [],
      input: "",
      error: null,
      errorActions: [],
      pendingPrompt: null,
      threadId: newChatThreadId(),
    }),
  resetDrawer: () =>
    set({
      isOpen: false,
      messages: [],
      input: "",
      isStreaming: false,
      error: null,
      errorActions: [],
      pendingPrompt: null,
      threadId: newChatThreadId(),
    }),
}));

interface RouterBridgeValue {
  pathname: string;
  navigate: (to: string) => void;
}

function RouterBridge({ bridgeRef }: { bridgeRef: React.MutableRefObject<RouterBridgeValue | null> }) {
  const location = useLocation();
  const navigate = useNavigate();
  bridgeRef.current = { pathname: location.pathname, navigate };
  return null;
}

function isSafeLink(href: string): boolean {
  if (href.startsWith("/") && !href.startsWith("//") && !href.startsWith("/\\")) return true;
  return href.startsWith("https://") || href.startsWith("http://");
}

function renderInlineMarkdown(
  text: string,
  onNavigate: (to: string) => void,
  keyPrefix: string,
): React.ReactNode[] {
  const pattern = /(`[^`]+`|\*\*[^*]+\*\*|\*[^*]+\*|\[[^\]]+\]\([^)]+\))/g;
  const parts: React.ReactNode[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  let tokenIndex = 0;

  while ((match = pattern.exec(text)) !== null) {
    if (match.index > lastIndex) {
      parts.push(text.slice(lastIndex, match.index));
    }
    const token = match[0];
    const key = `${keyPrefix}-${tokenIndex++}`;

    if (token.startsWith("`") && token.endsWith("`")) {
      parts.push(
        <code
          key={key}
          className="rounded border border-border bg-well px-1 py-0.5 font-mono text-[11px] text-foreground"
        >
          {token.slice(1, -1)}
        </code>,
      );
    } else if (token.startsWith("**") && token.endsWith("**")) {
      parts.push(
        <strong key={key} className="font-semibold text-foreground">
          {token.slice(2, -2)}
        </strong>,
      );
    } else if (token.startsWith("*") && token.endsWith("*")) {
      parts.push(
        <em key={key} className="italic">
          {token.slice(1, -1)}
        </em>,
      );
    } else if (token.startsWith("[")) {
      const linkMatch = /^\[([^\]]+)\]\(([^)]+)\)$/.exec(token);
      if (linkMatch) {
        const [, label, href] = linkMatch;
        if (isSafeLink(href)) {
          if (href.startsWith("/")) {
            parts.push(
              <button
                key={key}
                type="button"
                onClick={() => onNavigate(href)}
                className="cursor-pointer font-medium text-accent-fg underline underline-offset-2 hover:opacity-80"
              >
                {label}
              </button>,
            );
          } else {
            parts.push(
              <a
                key={key}
                href={href}
                target="_blank"
                rel="noopener noreferrer"
                className="font-medium text-accent-fg underline underline-offset-2 hover:opacity-80"
              >
                {label}
              </a>,
            );
          }
        } else {
          parts.push(label);
        }
      } else {
        parts.push(token);
      }
    }
    lastIndex = pattern.lastIndex;
  }

  if (lastIndex < text.length) {
    parts.push(text.slice(lastIndex));
  }
  return parts;
}

function CodeBlock({ language, code }: { language: string; code: string }) {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);

  const handleCopy = () => {
    navigator.clipboard?.writeText(code).catch(() => {});
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  return (
    <div className="my-2 overflow-hidden rounded-lg border border-border bg-well">
      <div className="flex items-center justify-between border-b border-border bg-card px-2.5 py-1">
        <span className="font-mono text-[10px] font-semibold uppercase tracking-[0.06em] text-accent-fg">
          {language || t("copilot.codeFallback", "code")}
        </span>
        <button
          type="button"
          onClick={handleCopy}
          aria-label={t("vault.copyCode", "Copy code")}
          className="inline-flex cursor-pointer items-center gap-1 rounded px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
        >
          {copied ? (
            <>
              <Check className="h-3 w-3 text-success-fg" aria-hidden="true" />
              <span className="text-success-fg">{t("uiCommon.copied", "copied ✓")}</span>
            </>
          ) : (
            <>
              <Copy className="h-3 w-3" aria-hidden="true" />
              <span>{t("vault.copyCode", "Copy code")}</span>
            </>
          )}
        </button>
      </div>
      <pre className="overflow-x-auto p-2.5 font-mono text-[11px] leading-relaxed text-foreground">
        <code>{code}</code>
      </pre>
    </div>
  );
}

type MarkdownSegment =
  | { type: "text"; content: string }
  | { type: "code"; language: string; code: string };

function splitCodeFences(content: string): MarkdownSegment[] {
  const segments: MarkdownSegment[] = [];
  const lines = content.split(/\r?\n/);
  let textLines: string[] = [];
  let inFence = false;
  let fenceLang = "";
  let codeLines: string[] = [];

  for (const line of lines) {
    const fenceMatch = /^```([^\s`]*)\s*$/.exec(line);
    if (!inFence && fenceMatch) {
      if (textLines.length > 0) {
        segments.push({ type: "text", content: textLines.join("\n") });
        textLines = [];
      }
      inFence = true;
      fenceLang = fenceMatch[1] ?? "";
      codeLines = [];
      continue;
    }
    if (inFence && /^```\s*$/.test(line)) {
      segments.push({ type: "code", language: fenceLang, code: codeLines.join("\n") });
      inFence = false;
      fenceLang = "";
      codeLines = [];
      continue;
    }
    if (inFence) {
      codeLines.push(line);
    } else {
      textLines.push(line);
    }
  }

  if (inFence) {
    segments.push({ type: "code", language: fenceLang, code: codeLines.join("\n") });
  } else if (textLines.length > 0) {
    segments.push({ type: "text", content: textLines.join("\n") });
  }
  return segments;
}

function AssistantMarkdown({
  content,
  onNavigate,
}: {
  content: string;
  onNavigate: (to: string) => void;
}) {
  const segments = splitCodeFences(content);

  return (
    <div className="space-y-2 font-sans text-xs leading-relaxed text-foreground">
      {segments.map((seg, segIdx) => {
        if (seg.type === "code") {
          return <CodeBlock key={`code-${segIdx}`} language={seg.language} code={seg.code} />;
        }

        const blocks: React.ReactNode[] = [];
        const lines = seg.content.split(/\r?\n/);
        let idx = 0;

        while (idx < lines.length) {
          const line = lines[idx];
          if (!line.trim()) {
            idx++;
            continue;
          }

          const headingMatch = /^(#{1,4})\s+(.+)$/.exec(line);
          if (headingMatch) {
            const level = headingMatch[1].length;
            const headingText = renderInlineMarkdown(headingMatch[2], onNavigate, `h-${segIdx}-${idx}`);
            const sizeClass =
              level === 1
                ? "text-sm font-semibold text-foreground"
                : level === 2
                  ? "text-[13px] font-semibold text-foreground"
                  : "text-xs font-semibold text-foreground";
            blocks.push(
              <div key={`h-${segIdx}-${idx}`} className={sizeClass}>
                {headingText}
              </div>,
            );
            idx++;
            continue;
          }

          if (/^\s*[-*+]\s+/.test(line)) {
            const items: string[] = [];
            while (idx < lines.length && /^\s*[-*+]\s+/.test(lines[idx])) {
              items.push(lines[idx].replace(/^\s*[-*+]\s+/, ""));
              idx++;
            }
            blocks.push(
              <ul key={`ul-${segIdx}-${idx}`} className="list-disc space-y-1 pl-4">
                {items.map((item, itemIdx) => (
                  <li key={itemIdx}>{renderInlineMarkdown(item, onNavigate, `uli-${segIdx}-${idx}-${itemIdx}`)}</li>
                ))}
              </ul>,
            );
            continue;
          }

          if (/^\s*\d+\.\s+/.test(line)) {
            const items: string[] = [];
            while (idx < lines.length && /^\s*\d+\.\s+/.test(lines[idx])) {
              items.push(lines[idx].replace(/^\s*\d+\.\s+/, ""));
              idx++;
            }
            blocks.push(
              <ol key={`ol-${segIdx}-${idx}`} className="list-decimal space-y-1 pl-4">
                {items.map((item, itemIdx) => (
                  <li key={itemIdx}>{renderInlineMarkdown(item, onNavigate, `oli-${segIdx}-${idx}-${itemIdx}`)}</li>
                ))}
              </ol>,
            );
            continue;
          }

          const paraLines: string[] = [];
          while (
            idx < lines.length &&
            lines[idx].trim() &&
            !/^(#{1,4})\s+/.test(lines[idx]) &&
            !/^\s*[-*+]\s+/.test(lines[idx]) &&
            !/^\s*\d+\.\s+/.test(lines[idx])
          ) {
            paraLines.push(lines[idx]);
            idx++;
          }
          blocks.push(
            <p key={`p-${segIdx}-${idx}`} className="leading-relaxed">
              {paraLines.map((pLine, pIdx) => (
                <React.Fragment key={pIdx}>
                  {pIdx > 0 && <br />}
                  {renderInlineMarkdown(pLine, onNavigate, `pl-${segIdx}-${idx}-${pIdx}`)}
                </React.Fragment>
              ))}
            </p>,
          );
        }

        return <React.Fragment key={`txt-${segIdx}`}>{blocks}</React.Fragment>;
      })}
    </div>
  );
}

export function AICopilotButton({ className }: { className?: string }) {
  const { t } = useTranslation();
  const isOpen = useAICopilotStore((s) => s.isOpen);
  const toggleDrawer = useAICopilotStore((s) => s.toggleDrawer);

  return (
    <button
      type="button"
      onClick={toggleDrawer}
      aria-label={t("copilot.drawerTitle", "AI Copilot")}
      title={`${t("copilot.drawerTitle", "AI Copilot")} (${t("copilot.shortcutKey", "⌘J")})`}
      aria-pressed={isOpen}
      className={cn(
        "group tap-expand relative flex h-9 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-xl border px-2.5 text-xs font-semibold transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-border",
        isOpen
          ? "border-primary/40 bg-accent-soft text-accent-fg ring-1 ring-accent-border/30"
          : "border-border bg-surface-hover/50 hover:bg-surface-hover hover:border-border-strong text-muted-foreground hover:text-foreground",
        className,
      )}
      data-testid="ai-copilot-trigger-btn"
    >
      <div className="relative flex items-center justify-center">
        <Sparkles className="h-4 w-4 text-accent-fg transition-transform group-hover:scale-110" aria-hidden="true" />
      </div>
      <span className="hidden whitespace-nowrap font-medium group-hover:text-foreground sm:inline">
        {t("copilot.drawerTitle", "AI Copilot")}
      </span>
      <kbd className="hidden rounded-md border border-border bg-muted px-1 py-0.5 text-[10px] font-mono font-medium text-muted-foreground md:block">
        {t("copilot.shortcutKey", "⌘J")}
      </kbd>
    </button>
  );
}

function upsertToolCall(existing: ToolPayload[] | undefined, nextTool: ToolPayload): ToolPayload[] {
  const list = existing ? [...existing] : [];
  if (nextTool.id) {
    const idx = list.findIndex((item) => item.id === nextTool.id);
    if (idx >= 0) {
      list[idx] = nextTool;
      return list;
    }
  }
  list.push(nextTool);
  return list;
}

function isA2UIToolPayload(tc: ToolPayload): tc is ToolPayload & { a2ui: A2UIWidget } {
  return Boolean(
    tc &&
      typeof tc === "object" &&
      "a2ui" in tc &&
      tc.a2ui &&
      typeof tc.a2ui === "object" &&
      typeof tc.a2ui.kind === "string" &&
      tc.a2ui.kind.length > 0,
  );
}

export function AICopilotDrawer() {
  const { t } = useTranslation();
  const inRouter = useInRouterContext();
  const routerRef = useRef<RouterBridgeValue | null>(null);

  const {
    isOpen,
    closeDrawer,
    toggleDrawer,
    openDrawer,
    threadId,
    messages,
    setMessages,
    input,
    setInput,
    isStreaming,
    setIsStreaming,
    error,
    errorActions,
    setError,
    setErrorInfo,
    pendingPrompt,
    consumePendingPrompt,
    clearMessages,
  } = useAICopilotStore();

  const [assistStatus, setAssistStatus] = useState<"unknown" | "configured" | "unconfigured">("unknown");

  const scrollRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLTextAreaElement>(null);
  const abortControllerRef = useRef<AbortController | null>(null);
  const lastRunIdRef = useRef<string | null>(null);
  const lastPromptRef = useRef<string | null>(null);

  const navigateTo = useCallback(
    (path: string) => {
      closeDrawer();
      if (inRouter && routerRef.current) {
        routerRef.current.navigate(path);
        return;
      }
      if (typeof window !== "undefined") {
        window.history.pushState({}, "", path);
        window.dispatchEvent(new PopStateEvent("popstate"));
      }
    },
    [closeDrawer, inRouter],
  );

  const buildRouteContext = useCallback((): ChatContextEntry[] => {
    const entries: ChatContextEntry[] = [];
    const pathname =
      inRouter && routerRef.current
        ? routerRef.current.pathname
        : typeof window !== "undefined"
          ? window.location.pathname
          : "";
    if (pathname) {
      entries.push({ description: "Current route path", value: pathname });
    }
    const title = typeof document !== "undefined" ? document.title.trim() : "";
    if (title) {
      entries.push({ description: "Current page title", value: title });
    }
    return entries;
  }, [inRouter]);

  useEffect(() => {
    const handleGlobalKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && (e.key === "j" || e.key === "J" || e.key === "/")) {
        e.preventDefault();
        toggleDrawer();
      }
    };

    const handleOpenEvent = () => {
      openDrawer();
    };

    window.addEventListener("keydown", handleGlobalKeyDown);
    window.addEventListener("octarq:open-copilot", handleOpenEvent);
    return () => {
      window.removeEventListener("keydown", handleGlobalKeyDown);
      window.removeEventListener("octarq:open-copilot", handleOpenEvent);
    };
  }, [toggleDrawer, openDrawer]);

  useEffect(() => {
    if (!isOpen) return;
    setTimeout(() => inputRef.current?.focus(), 100);
    let active = true;
    api
      .aiAssistStatus()
      .then((res) => {
        if (!active) return;
        if (res && typeof res.configured === "boolean") {
          setAssistStatus(res.configured ? "configured" : "unconfigured");
        }
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [isOpen]);

  useEffect(() => {
    return () => {
      abortControllerRef.current?.abort();
    };
  }, []);

  useEffect(() => {
    if (isOpen) {
      scrollRef.current?.scrollTo({
        top: scrollRef.current.scrollHeight,
        behavior: "smooth",
      });
    }
  }, [messages, isStreaming, isOpen]);

  const handleStop = useCallback(() => {
    abortControllerRef.current?.abort();
    setIsStreaming(false);
  }, [setIsStreaming]);

  const handleClearChat = useCallback(async () => {
    const ok = await confirmDialog({
      title: t("copilot.clearChat", "Clear chat"),
      message: t("copilot.clearChatConfirm", "Clear all messages in this chat? This cannot be undone."),
      confirmLabel: t("copilot.clearChat", "Clear chat"),
      cancelLabel: t("common.cancel", "Cancel"),
      danger: true,
    });
    if (!ok) return;
    abortControllerRef.current?.abort();
    setIsStreaming(false);
    clearMessages();
  }, [clearMessages, setIsStreaming, t]);

  const runStream = useCallback(
    async (history: ChatMessage[], runId: string) => {
      lastRunIdRef.current = runId;
      const asstMsgId = `asst-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
      const asstMsg: ChatMessage = {
        id: asstMsgId,
        role: "assistant",
        content: "",
        thinking: "",
        toolCalls: [],
      };

      setError(null);
      setMessages([...history, asstMsg]);

      abortControllerRef.current?.abort();
      const controller = new AbortController();
      abortControllerRef.current = controller;
      setIsStreaming(true);

      const outboundMessages = history.map((m) => ({
        role: m.role,
        content: m.content,
      }));
      const context = buildRouteContext();

      await streamChatResponse({
        messages: outboundMessages,
        threadId,
        runId,
        context,
        signal: controller.signal,
        onThinking: (delta, tokens) => {
          setMessages((prev) =>
            prev.map((m) =>
              m.id === asstMsgId
                ? {
                    ...m,
                    thinking: (m.thinking || "") + delta,
                    tokens: tokens !== undefined ? tokens : m.tokens,
                  }
                : m,
            ),
          );
        },
        onText: (delta) => {
          setMessages((prev) =>
            prev.map((m) => (m.id === asstMsgId ? { ...m, content: m.content + delta } : m)),
          );
        },
        onToolStart: (toolPayload) => {
          setMessages((prev) =>
            prev.map((m) =>
              m.id === asstMsgId
                ? { ...m, toolCalls: upsertToolCall(m.toolCalls, toolPayload) }
                : m,
            ),
          );
        },
        onTool: (toolPayload) => {
          setMessages((prev) =>
            prev.map((m) =>
              m.id === asstMsgId
                ? { ...m, toolCalls: upsertToolCall(m.toolCalls, toolPayload) }
                : m,
            ),
          );
        },
        onError: (err, failure) => {
          const info = resolveAgentFailure(t, failure, err);
          setErrorInfo(info.message, info.actions);
          setMessages((prev) =>
            prev.flatMap((m) => {
              if (m.id !== asstMsgId) return [m];
              const hasOutput =
                m.content.trim().length > 0 ||
                (m.thinking || "").trim().length > 0 ||
                (m.toolCalls && m.toolCalls.length > 0);
              if (!hasOutput) return [];
              const updatedTools = m.toolCalls?.map((tc) =>
                tc.status === "running" ? { ...tc, status: "error" as const } : tc,
              );
              return [{ ...m, toolCalls: updatedTools }];
            }),
          );
          setIsStreaming(false);
        },
        onDone: () => {
          setIsStreaming(false);
        },
      });
    },
    [buildRouteContext, setError, setErrorInfo, setIsStreaming, setMessages, t, threadId],
  );

  const handleSend = useCallback(
    async (promptOverride?: string) => {
      const prompt = (promptOverride !== undefined ? promptOverride : input).trim();
      if (!prompt || isStreaming) return;

      lastPromptRef.current = prompt;
      setInput("");

      const userMsg: ChatMessage = {
        id: `user-${Date.now()}`,
        role: "user",
        content: prompt,
      };

      const newHistory = [...messages, userMsg];
      await runStream(newHistory, newChatRunId());
    },
    [input, isStreaming, messages, runStream, setInput],
  );

  const handleRetry = useCallback(() => {
    if (isStreaming) return;
    if (messages.length > 0 && messages[messages.length - 1].role === "user") {
      void runStream(messages, lastRunIdRef.current ?? newChatRunId());
      return;
    }
    if (lastPromptRef.current) {
      void handleSend(lastPromptRef.current);
    }
  }, [handleSend, isStreaming, messages, runStream]);

  useEffect(() => {
    if (!isOpen || !pendingPrompt || isStreaming) return;
    const prompt = consumePendingPrompt();
    if (prompt) {
      void handleSend(prompt);
    }
  }, [consumePendingPrompt, handleSend, isOpen, isStreaming, pendingPrompt]);

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Escape") {
      e.preventDefault();
      closeDrawer();
      return;
    }
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      void handleSend();
    }
  };

  if (!isOpen) {
    return inRouter ? <RouterBridge bridgeRef={routerRef} /> : null;
  }

  return (
    <div className="fixed inset-0 z-50 flex justify-end">
      {inRouter && <RouterBridge bridgeRef={routerRef} />}
      <div
        className="fixed inset-0 bg-black/40 backdrop-blur-xs transition-opacity animate-in fade-in"
        onClick={closeDrawer}
        aria-hidden="true"
        data-testid="copilot-backdrop"
      />

      <div
        role="dialog"
        aria-modal="true"
        aria-label={t("copilot.drawerTitle", "AI Copilot")}
        className="relative z-50 flex h-full w-full max-w-md flex-col border-l border-border bg-background shadow-lg transition-opacity duration-150"
      >
        <div className="flex items-center justify-between border-b border-border px-4 py-3.5">
          <div className="flex items-center gap-2">
            <div className="flex h-7 w-7 items-center justify-center rounded-lg brand-gradient text-white shadow-xs">
              <Sparkles className="h-4 w-4" />
            </div>
            <div>
              <h2 className="flex items-center gap-2 font-display text-[15px] font-semibold tracking-[-0.01em] text-foreground">
                {t("copilot.drawerTitle", "AI Copilot")}
                {isStreaming ? (
                  <StatusBadge tone="running">{t("copilot.streaming", "Streaming")}</StatusBadge>
                ) : assistStatus === "unconfigured" ? (
                  <StatusBadge tone="warning">{t("copilot.setupRequired", "Setup Required")}</StatusBadge>
                ) : (
                  <StatusBadge tone="success">{t("copilot.ready", "Ready")}</StatusBadge>
                )}
              </h2>
            </div>
          </div>

          <div className="flex items-center gap-1">
            {messages.length > 0 && (
              <button
                type="button"
                onClick={handleClearChat}
                aria-label={t("copilot.clearChat", "Clear chat")}
                title={t("copilot.clearChat", "Clear chat")}
                className="rounded-lg p-1.5 text-muted-foreground hover:bg-surface-hover hover:text-foreground transition-colors cursor-pointer"
              >
                <Trash2 className="h-4 w-4" />
              </button>
            )}
            <button
              type="button"
              onClick={closeDrawer}
              aria-label={t("common.close", "Close")}
              className="rounded-lg p-1.5 text-muted-foreground hover:bg-surface-hover hover:text-foreground transition-colors cursor-pointer"
            >
              <X className="h-4 w-4" />
            </button>
          </div>
        </div>

        <div
          ref={scrollRef}
          className="min-h-0 flex-1 overflow-y-auto p-4 space-y-4 scrollbar-thin"
        >
          {assistStatus === "unconfigured" && (
            <div
              data-testid="copilot-setup-banner"
              className="rounded-xl border border-warning-border bg-warning-bg/30 p-3.5 text-left space-y-2"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-semibold text-foreground">{t("copilot.setupRequired", "Setup Required")}</span>
              </div>
              <p className="text-xs leading-relaxed text-muted-foreground">{uiRoutes().some((r) => r.path === "/settings/gateway") ? t("copilot.setupDesc", "Add an LLM provider in Model Gateway to use AI Copilot.") : t("copilot.llmUnconfigured", "AI is not configured. Install an LLM gateway plugin to use AI Copilot.")}</p>
              {uiRoutes().some((r) => r.path === "/settings/gateway") && (
                <Button
                  variant="primary"
                  className="text-xs py-1 px-2.5"
                  onClick={() => navigateTo("/settings/gateway")}
                >
                  <span>{t("copilot.openGateway", "Open Model Gateway")}</span>
                  <ArrowUpRight className="h-3.5 w-3.5" aria-hidden="true" />
                </Button>
              )}
            </div>
          )}

          {messages.length === 0 ? (
            <div data-testid="copilot-empty-state" className="flex flex-col items-center justify-center gap-5 py-8 text-center">
              <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-accent-soft text-accent-fg shadow-[var(--shadow-card)] ring-1 ring-accent-border">
                <Sparkles className="h-5 w-5" />
              </div>
              <div className="max-w-xs space-y-1.5">
                <h3 className="font-display text-[15px] font-semibold tracking-[-0.01em] text-foreground">
                  {t("copilot.drawerTitle", "AI Copilot")}
                </h3>
                <p className="text-xs leading-relaxed text-muted-foreground">
                  {t("copilot.placeholder", "Ask anything about your workspace...")}
                </p>
              </div>

              <div className="w-full space-y-2 pt-1 text-left">
                {[
                  {
                    id: "p0",
                    icon: <CheckCircle2 className="h-3.5 w-3.5" />,
                    text: t("copilot.quickPrompt0", "Review pending approvals"),
                  },
                  {
                    id: "p1",
                    icon: <Activity className="h-3.5 w-3.5" />,
                    text: t("copilot.quickPrompt1", "Summarize recent activity"),
                  },
                  {
                    id: "p2",
                    icon: <Server className="h-3.5 w-3.5" />,
                    text: t("copilot.quickPrompt2", "Check workspace health"),
                  },
                  {
                    id: "p3",
                    icon: <ScrollText className="h-3.5 w-3.5" />,
                    text: t("copilot.quickPrompt3", "Show recent audit events"),
                  },
                ].map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => handleSend(item.text)}
                    className="group flex w-full cursor-pointer items-start gap-2.5 rounded-xl border border-border bg-card p-2.5 text-left text-xs text-foreground transition-colors duration-[var(--dur-fast)] ease-[var(--ease-out)] hover:border-border-strong hover:bg-surface-hover"
                  >
                    <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-accent-fg">
                      {item.icon}
                    </span>
                    <span className="flex-1 font-medium leading-relaxed transition-colors group-hover:text-foreground">
                      {item.text}
                    </span>
                  </button>
                ))}
              </div>
            </div>
          ) : (
            messages.map((msg) => (
              <div
                key={msg.id}
                className={cn(
                  "flex flex-col space-y-1",
                  msg.role === "user" ? "items-end" : "items-start",
                )}
              >
                <div className="px-1 font-mono text-[10px] uppercase tracking-[0.08em] text-muted-foreground">
                  {msg.role === "user" ? t("copilot.userLabel", "You") : t("copilot.assistantName", "Octarq Copilot")}
                </div>
                <div
                  className={cn(
                    "max-w-[88%] rounded-2xl p-3 text-xs leading-relaxed transition-colors",
                    msg.role === "user"
                      ? "rounded-2xl rounded-tr-md bg-primary-solid px-3 py-2 text-xs font-medium leading-relaxed text-primary-foreground"
                      : "rounded-2xl rounded-tl-md border border-border bg-card px-3 py-2 text-xs leading-relaxed text-foreground",
                  )}
                >
                  {msg.role === "assistant" && msg.thinking && (
                    <ThinkingCollapsible
                      thinking={msg.thinking}
                      tokens={msg.tokens}
                      defaultOpen={isStreaming && !msg.content}
                    />
                  )}
                  {msg.content ? (
                    msg.role === "assistant" ? (
                      <AssistantMarkdown content={msg.content} onNavigate={navigateTo} />
                    ) : (
                      <div className="whitespace-pre-wrap font-sans">{msg.content}</div>
                    )
                  ) : msg.role === "assistant" && isStreaming && !msg.thinking ? (
                    <div className="flex items-center gap-1.5 py-1 text-muted-foreground">
                      <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-primary" />
                      <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-primary [animation-delay:0.2s]" />
                      <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-primary [animation-delay:0.4s]" />
                    </div>
                  ) : null}
                  {msg.toolCalls && msg.toolCalls.length > 0 && (
                    <div className="mt-2 space-y-1.5 pt-2 border-t border-border">
                      {msg.toolCalls.map((tc, tcIdx) =>
                        isA2UIToolPayload(tc) ? (
                          <A2UIRenderer key={tc.id || tcIdx} widget={tc.a2ui} />
                        ) : (
                          <ToolCallPill key={tc.id || tcIdx} tool={tc} />
                        ),
                      )}
                    </div>
                  )}
                </div>
              </div>
            ))
          )}

          {error && (
            <div
              role="alert"
              className="flex items-start gap-2 rounded-xl border border-danger-border bg-danger-bg p-3 text-xs text-danger-fg"
            >
              <AlertCircle className="h-4 w-4 shrink-0 mt-0.5" />
              <div className="flex-1 space-y-2">
                <div>
                  <p className="font-semibold">{t("copilot.errorLabel", "Request Error")}</p>
                  <p className="mt-0.5 text-muted-foreground/90">{error}</p>
                </div>
                {errorActions.length > 0 && (
                  <div className="flex flex-wrap items-center gap-1.5">
                    {errorActions.map((act, idx) =>
                      act.kind === "navigate" ? (
                        <Button
                          key={idx}
                          variant="subtle"
                          className="h-7 px-2.5 text-[11px]"
                          onClick={() => navigateTo(act.to)}
                        >
                          <span>{act.label}</span>
                          <ArrowUpRight className="h-3 w-3" aria-hidden="true" />
                        </Button>
                      ) : (
                        <Button
                          key={idx}
                          variant="subtle"
                          className="h-7 px-2.5 text-[11px]"
                          onClick={handleRetry}
                        >
                          <RefreshCw className="h-3 w-3" aria-hidden="true" />
                          <span>{act.label}</span>
                        </Button>
                      ),
                    )}
                  </div>
                )}
              </div>
            </div>
          )}
        </div>

        <div className="border-t border-border bg-background p-3 space-y-2">
          <div className="relative flex items-center rounded-xl border border-input bg-card p-1 shadow-[inset_0_1px_1px_rgb(0_0_0/0.02)] transition-[border-color,box-shadow] duration-[var(--dur-fast)] ease-[var(--ease-out)] focus-within:border-accent-border focus-within:ring-2 focus-within:ring-accent-soft">
            <textarea
              ref={inputRef}
              rows={2}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={handleKeyDown}
              aria-label={t("copilot.placeholder", "Ask anything about your workspace...")}
              placeholder={t("copilot.placeholder", "Ask anything about your workspace...")}
              className="w-full resize-none bg-transparent px-2.5 py-1.5 text-[13px] leading-5 text-foreground placeholder:text-muted-foreground focus:outline-none"
            />
            <div className="flex items-center gap-1 self-end pr-1 pb-1">
              {isStreaming ? (
                <button
                  type="button"
                  onClick={handleStop}
                  className="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg bg-danger-solid text-danger-solid-fg transition-colors hover:brightness-110"
                  title={t("copilot.stopGenerating", "Stop")}
                  aria-label={t("copilot.stopGenerating", "Stop")}
                >
                  <Square className="h-3.5 w-3.5 fill-current" />
                </button>
              ) : (
                <button
                  type="button"
                  onClick={() => handleSend()}
                  disabled={!input.trim()}
                  className="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg bg-primary-solid text-primary-foreground shadow-[var(--shadow-accent)] transition-colors hover:bg-primary-solid-hover disabled:pointer-events-none disabled:opacity-40"
                  title={t("copilot.send", "Send")}
                  aria-label={t("copilot.send", "Send")}
                >
                  <Send className="h-3.5 w-3.5" />
                </button>
              )}
            </div>
          </div>
          <div className="flex items-center justify-between px-1 text-[10px] text-muted-foreground/70 font-mono">
            <span>{t("copilot.shortcutHint", "Shift + Enter for new line · Enter to send · ⌘J to toggle")}</span>
          </div>
        </div>
      </div>
    </div>
  );
}
