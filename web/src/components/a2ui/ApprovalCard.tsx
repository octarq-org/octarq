import { useState } from "react";
import { AlertCircle, CheckCircle2, Clock, ShieldAlert, XCircle } from "lucide-react";
import { Button, StatusBadge, toast } from "@octarq/plugin-sdk";
import { getAppLang } from "../../api";
import { useTranslation } from "../../i18n";
import { ApprovalWidget } from "./types";

type LocalApprovalStatus = "pending" | "approved" | "rejected" | "expired";

interface ErrorResponseBody {
  message?: string;
  detail?: string;
  error?: string;
  status?: string;
}

function readCsrfToken(): string | null {
  if (typeof document === "undefined") return null;
  const match = document.cookie.match(/(?:^|;\s*)octarq_csrf=([^;]*)/);
  return match ? decodeURIComponent(match[1]) : null;
}

function extractDetail(body: ErrorResponseBody): string {
  const raw = body.detail || body.message || body.error || "";
  return typeof raw === "string" ? raw.trim() : "";
}

export function ApprovalCard({ widget }: { widget: ApprovalWidget }) {
  const { t } = useTranslation();
  const [status, setStatus] = useState<LocalApprovalStatus>(widget.status || "pending");
  const [busy, setBusy] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const handleDecision = async (decision: "approve" | "reject") => {
    if (!widget.approvalId) {
      const msg = t("copilot.missingApprovalId", "Approval request identifier is missing.");
      setErrorMsg(msg);
      toast.error(msg);
      return;
    }

    setBusy(true);
    setErrorMsg(null);
    try {
      const headers: Record<string, string> = {
        "Content-Type": "application/json",
        "Accept-Language": getAppLang(),
      };
      const csrfToken = readCsrfToken();
      if (csrfToken) {
        headers["X-CSRF-Token"] = csrfToken;
      }

      const res = await fetch(
        `/api/ai/approvals/${encodeURIComponent(String(widget.approvalId))}/${decision}`,
        {
          method: "POST",
          headers,
          credentials: "same-origin",
        },
      );

      if (!res.ok) {
        const errData = (await res.json().catch(() => ({}))) as ErrorResponseBody;
        const detail = extractDetail(errData);

        if (res.status === 402) {
          const base = t("copilot.approvalLicenseRequired", "Action approvals require an Elite license.");
          const msg = detail && detail !== base ? `${base} ${detail}` : base;
          setErrorMsg(msg);
          toast.error(msg);
          return;
        }

        if (res.status === 409) {
          if (errData.status === "approved" || errData.status === "rejected") {
            setStatus(errData.status);
          }
          const base = t("copilot.approvalConflict", "This approval is already resolved.");
          const msg = detail && detail !== base ? `${base} ${detail}` : base;
          setErrorMsg(msg);
          toast.error(msg);
          return;
        }

        if (res.status === 410) {
          setStatus("expired");
          const base = t("copilot.approvalExpired", "This approval has expired.");
          const msg = detail && detail !== base ? `${base} ${detail}` : base;
          setErrorMsg(msg);
          toast.error(msg);
          return;
        }

        if (res.status >= 500) {
          const base = t("copilot.approvalServerError", "The server failed to process this approval. Try again.");
          const msg = detail && detail !== base ? `${base} ${detail}` : base;
          setErrorMsg(msg);
          toast.error(msg);
          return;
        }

        const msg = detail || t("copilot.decisionFailed", "Approval request could not be completed. Try again.");
        setErrorMsg(msg);
        toast.error(msg);
        return;
      }

      setStatus(decision === "approve" ? "approved" : "rejected");
      toast.success(
        decision === "approve"
          ? t("copilot.cardApprovedDesc", "Action approved. The change executed successfully.")
          : t("copilot.cardRejectedDesc", "Action rejected. The system made no changes."),
      );
    } catch (err: unknown) {
      const msg =
        err instanceof Error && err.message
          ? err.message
          : t("copilot.decisionFailed", "Approval request could not be completed. Try again.");
      setErrorMsg(msg);
      toast.error(msg);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div
      role="region"
      aria-label={widget.title || t("copilot.operatorAuthorizationGate", "Operator Authorization Gate")}
      className="my-2 rounded-xl border border-warning-border bg-warning-bg/20 p-3.5 text-xs space-y-2.5"
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-1.5 font-semibold text-foreground">
          <ShieldAlert className="h-4 w-4 text-warning-fg shrink-0" />
          <span>{widget.title || t("copilot.operatorAuthorizationGate", "Operator Authorization Gate")}</span>
        </div>
        <span className="font-mono text-[10px] px-2 py-0.5 rounded-full bg-surface-hover text-foreground font-medium">
          {widget.tool}
        </span>
      </div>

      {widget.args && Object.keys(widget.args).length > 0 && (
        <pre className="font-mono text-[11px] p-2 rounded-lg bg-card border border-border text-foreground overflow-x-auto max-h-36">
          {JSON.stringify(widget.args, null, 2)}
        </pre>
      )}

      {errorMsg && (
        <div
          role="alert"
          className="flex items-start gap-1.5 rounded-lg border border-danger-border bg-danger-bg px-2.5 py-2 text-[11px] text-danger-fg"
        >
          <AlertCircle className="h-3.5 w-3.5 shrink-0 mt-0.5" aria-hidden="true" />
          <span>{errorMsg}</span>
        </div>
      )}

      <div className="flex items-center justify-between pt-1">
        {status === "pending" ? (
          <div className="flex items-center gap-2 w-full justify-end">
            <Button
              variant="subtle"
              className="text-xs py-1 px-3 border-0 text-danger-fg hover:bg-danger-bg"
              disabled={busy}
              onClick={() => handleDecision("reject")}
            >
              {t("copilot.rejectAction", "Reject")}
            </Button>
            <Button
              variant="primary"
              className="text-xs py-1 px-3"
              disabled={busy}
              onClick={() => handleDecision("approve")}
            >
              {busy ? t("copilot.approvalsLoading", "Loading…") : t("copilot.approveAction", "Approve")}
            </Button>
          </div>
        ) : status === "approved" ? (
          <div className="flex items-center gap-1.5 text-success-fg font-medium text-xs">
            <CheckCircle2 className="h-3.5 w-3.5" />
            <span>{t("copilot.badgeApproved", "Approved")}</span>
          </div>
        ) : status === "expired" ? (
          <StatusBadge tone="warning">
            <Clock className="h-3 w-3" aria-hidden="true" />
            <span>{t("copilot.badgeExpired", "Expired")}</span>
          </StatusBadge>
        ) : (
          <div className="flex items-center gap-1.5 text-danger-fg font-medium text-xs">
            <XCircle className="h-3.5 w-3.5" />
            <span>{t("copilot.badgeRejected", "Rejected")}</span>
          </div>
        )}
      </div>
    </div>
  );
}
