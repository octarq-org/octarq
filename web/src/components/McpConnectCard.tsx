import { PageCard, Badge, Button, toast } from "@octarq/plugin-sdk";
import { useEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { api, Token } from "../api";
import { useTranslation } from "../i18n";
import { Bot, Copy, Check, Terminal, Code2, ExternalLink, Sparkles, KeyRound, Loader2 } from "lucide-react";

export type McpClientType = "cursor" | "claude-desktop" | "claude-code" | "http";

export interface McpConnectCardProps {
  tokens?: Token[];
  className?: string;
}

export function McpConnectCard({ className = "" }: McpConnectCardProps) {
  const { t } = useTranslation();
  const [selectedClient, setSelectedClient] = useState<McpClientType>("cursor");
  const [mintedToken, setMintedToken] = useState<string | null>(null);
  const [creatingToken, setCreatingToken] = useState(false);
  const [copied, setCopied] = useState(false);
  const mountedRef = useRef(true);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      setMintedToken(null);
    };
  }, []);

  const origin = typeof window !== "undefined" ? window.location.origin : "http://localhost:8080";
  const tokenPlaceholder = mintedToken ?? t("personal.mcpPlaceholderToken");

  const configSnippet = useMemo(() => {
    const sseUrl = `${origin}/api/mcp/sse`;

    switch (selectedClient) {
      case "cursor":
        return JSON.stringify(
          {
            mcpServers: {
              octarq: {
                url: sseUrl,
                headers: {
                  Authorization: `Bearer ${tokenPlaceholder}`,
                },
              },
            },
          },
          null,
          2
        );

      case "claude-desktop":
        return JSON.stringify(
          {
            mcpServers: {
              octarq: {
                command: "octarq",
                args: ["mcp"],
                env: {
                  OCTARQ_DB_DSN: "/path/to/octarq.db",
                },
              },
            },
          },
          null,
          2
        );

      case "claude-code":
        return `claude mcp add --transport sse octarq ${sseUrl} --header "Authorization: Bearer ${tokenPlaceholder}"`;

      case "http":
        return `# Remote SSE Endpoint:\ncurl -N -H "Authorization: Bearer ${tokenPlaceholder}" ${sseUrl}`;
    }
  }, [selectedClient, origin, tokenPlaceholder]);

  async function handleCreateMcpToken() {
    if (creatingToken) return;
    setCreatingToken(true);
    try {
      const res = await api.createToken({
        name: `mcp-${new Date().toISOString().slice(0, 10)}`,
        note: t("personal.mcpTokenNote"),
        role: "member",
      });
      if (!mountedRef.current) return;
      setMintedToken(res.token);
      toast.success(t("personal.mcpTokenCreated"));
    } catch (err) {
      if (!mountedRef.current) return;
      toast.error(err instanceof Error ? err.message : t("personal.mcpTokenCreateFailed"));
    } finally {
      if (mountedRef.current) {
        setCreatingToken(false);
      }
    }
  }

  async function copyConfig() {
    try {
      await navigator.clipboard.writeText(configSnippet);
      setCopied(true);
      toast.success(t("personal.mcpCopied"));
      setTimeout(() => setCopied(false), 2000);
    } catch {
      toast.error(t("personal.mcpCopyFailed"));
    }
  }

  async function copyPrompt(prompt: string) {
    try {
      await navigator.clipboard.writeText(prompt);
      toast.success(t("personal.mcpPromptCopied"));
    } catch {
      toast.error(t("personal.mcpCopyFailed"));
    }
  }

  const sampleQueries = [
    t("personal.mcpQuery1"),
    t("personal.mcpQuery2"),
    t("personal.mcpQuery3"),
  ];

  return (
    <PageCard className={`mt-0 p-6 space-y-6 ${className}`}>
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <div className="p-2 rounded-lg bg-accent-soft text-accent-fg">
            <Bot className="h-5 w-5" />
          </div>
          <div>
            <div className="flex items-center gap-2">
              <h3 className="font-bold text-base text-foreground">{t("personal.mcpTitle")}</h3>
              <Badge>{t("personal.mcpBadge")}</Badge>
            </div>
            <p className="text-xs text-muted-foreground mt-0.5 max-w-xl leading-relaxed">
              {t("personal.mcpDesc")}
            </p>
          </div>
        </div>

        <Link
          to="/help/settings/mcp"
          className="inline-flex min-h-8 shrink-0 items-center gap-1 text-xs text-accent-fg hover:underline"
        >
          {t("personal.mcpViewDocs")}
          <ExternalLink className="h-3.5 w-3.5" />
        </Link>
      </div>

      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-2 border-t border-border">
        <div className="flex flex-wrap items-center gap-1.5 p-1 rounded-xl bg-well border border-border">
          {(
            [
              { id: "cursor", label: t("personal.mcpTabCursor"), icon: Code2 },
              { id: "claude-desktop", label: t("personal.mcpTabClaudeDesktop"), icon: Bot },
              { id: "claude-code", label: t("personal.mcpTabClaudeCode"), icon: Terminal },
              { id: "http", label: t("personal.mcpTabHttp"), icon: Code2 },
            ] as const
          ).map((tab) => {
            const Icon = tab.icon;
            const active = selectedClient === tab.id;
            return (
              <button
                key={tab.id}
                type="button"
                onClick={() => setSelectedClient(tab.id)}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all ${
                  active
                    ? "bg-card text-foreground shadow-xs"
                    : "text-muted-foreground hover:text-foreground hover:bg-well"
                }`}
              >
                <Icon className="h-3.5 w-3.5" />
                {tab.label}
              </button>
            );
          })}
        </div>

        {selectedClient !== "claude-desktop" && (
          <div className="flex flex-wrap items-center gap-2 text-xs">
            {mintedToken && <Badge tone="success">{t("personal.mcpTokenInjected")}</Badge>}
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={creatingToken}
              onClick={() => void handleCreateMcpToken()}
              className="gap-1.5"
            >
              {creatingToken ? (
                <>
                  <Loader2 className="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
                  {t("personal.mcpCreatingToken")}
                </>
              ) : (
                <>
                  <KeyRound className="h-3.5 w-3.5" aria-hidden="true" />
                  {t("personal.mcpCreateToken")}
                </>
              )}
            </Button>
          </div>
        )}
      </div>

      <div className="relative rounded-xl bg-well border border-border overflow-hidden">
        <div className="flex items-center justify-between px-4 py-2 bg-well border-b border-border text-[11px] text-muted-foreground">
          <span className="font-mono">
            {selectedClient === "cursor" && t("personal.mcpHeaderCursor")}
            {selectedClient === "claude-desktop" && t("personal.mcpHeaderClaudeDesktop")}
            {selectedClient === "claude-code" && t("personal.mcpHeaderClaudeCode")}
            {selectedClient === "http" && t("personal.mcpHeaderHttp")}
          </span>
          <Button
            variant="secondary"
            onClick={copyConfig}
            className="text-xs py-1 px-2.5 h-auto min-h-0 gap-1 border-0"
          >
            {copied ? <Check className="h-3.5 w-3.5 text-success-fg" /> : <Copy className="h-3.5 w-3.5" />}
            {copied ? t("personal.mcpCopiedShort") : t("personal.mcpCopyConfig")}
          </Button>
        </div>
        <pre className="p-4 font-mono text-xs text-foreground overflow-x-auto select-all leading-relaxed whitespace-pre-wrap">
          {configSnippet}
        </pre>
      </div>

      <div className="space-y-2 pt-2">
        <div className="flex items-center gap-1.5 text-xs font-semibold text-foreground">
          <Sparkles className="h-3.5 w-3.5 text-accent-fg" />
          <span>{t("personal.mcpExampleQueries")}</span>
        </div>
        <div className="grid gap-2 sm:grid-cols-3">
          {sampleQueries.map((query, i) => (
            <button
              key={i}
              type="button"
              onClick={() => copyPrompt(query)}
              className="flex items-center justify-between p-2.5 rounded-lg text-left text-xs bg-well border border-border hover:bg-well hover:border-accent-border transition-all text-muted-foreground group"
            >
              <span className="truncate pr-2">"{query}"</span>
              <Copy className="h-3 w-3 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity text-accent-fg" />
            </button>
          ))}
        </div>
      </div>
    </PageCard>
  );
}
