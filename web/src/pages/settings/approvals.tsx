import {
  Alert,
  Button,
  PageCard,
  PageEmpty,
  PageRows,
  PageSection,
  PageShell,
  Separator,
  StatusBadge,
  confirmDialog,
  timeAgo,
  toast,
} from "@octarq/plugin-sdk";
import { Fragment, useEffect, useState } from "react";
import { api, ApiError, type ApprovalRequestSummary } from "../../api";
import { useTranslation } from "../../i18n";
import { roleSatisfies, useCurrentRole } from "../../shell/role";

const FILTERS = ["pending", "approved", "denied", "consumed", "cancelled", "revoked", "all"] as const;

function statusTone(status: string): "warning" | "success" | "error" | "idle" {
  if (status === "pending") return "warning";
  if (status === "approved") return "success";
  if (status === "denied") return "error";
  if (status === "cancelled" || status === "revoked") return "idle";
  return "idle";
}

function formattedInput(input: unknown): string {
  if (input === undefined || input === null) return "";
  try {
    return JSON.stringify(input, null, 2) ?? String(input);
  } catch {
    return String(input);
  }
}

export function ApprovalSettings() {
  const { t } = useTranslation();
  const { role, isInstanceAdmin } = useCurrentRole();
  const canManage = roleSatisfies("admin", role, isInstanceAdmin);
  const [filter, setFilter] = useState<(typeof FILTERS)[number]>("pending");
  const [rows, setRows] = useState<ApprovalRequestSummary[] | null>(null);
  const [currentUserId, setCurrentUserId] = useState<number | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);
  const [busyId, setBusyId] = useState<number | null>(null);
  const [issued, setIssued] = useState<{ request: ApprovalRequestSummary; token: string; expiresAt: string } | null>(null);

  useEffect(() => {
    if (!canManage) return;
    let active = true;
    setLoading(true);
    setError("");
    api
      .approvals(filter === "all" ? undefined : filter)
      .then((res) => {
        if (active) {
          setRows(res.requests ?? []);
          setCurrentUserId(
            typeof res.currentUserId === "number" && res.currentUserId > 0 ? res.currentUserId : null,
          );
        }
      })
      .catch((e) => {
        if (active) {
          setError(e instanceof ApiError ? e.message : t("settings.approvalsLoadFailed"));
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [canManage, filter, refreshKey, t]);

  function reload() {
    setRefreshKey((k) => k + 1);
  }

  async function approve(item: ApprovalRequestSummary) {
    const ok = await confirmDialog({
      title: t("settings.approvalsApproveTitle"),
      message: t("settings.approvalsApproveConfirm", {
        method: item.method,
        path: item.path || item.endpoint,
      }),
      confirmLabel: t("settings.approvalsApprove"),
    });
    if (!ok) return;
    setBusyId(item.id);
    try {
      const res = await api.approveApproval(item.id);
      setIssued({ request: item, token: res.token, expiresAt: res.expiresAt });
      reload();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : t("settings.approvalsActionFailed"));
    } finally {
      setBusyId(null);
    }
  }

  async function deny(item: ApprovalRequestSummary) {
    const ok = await confirmDialog({
      title: t("settings.approvalsDeny"),
      message: t("settings.approvalsDenyConfirm", {
        method: item.method,
        path: item.path || item.endpoint,
      }),
      confirmLabel: t("settings.approvalsDeny"),
      danger: true,
    });
    if (!ok) return;
    setBusyId(item.id);
    try {
      await api.denyApproval(item.id);
      toast.success(t("settings.approvalsDenied"));
      reload();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : t("settings.approvalsActionFailed"));
    } finally {
      setBusyId(null);
    }
  }

  async function cancel(item: ApprovalRequestSummary) {
    const ok = await confirmDialog({
      title: t("settings.approvalsCancel"),
      message: t("settings.approvalsCancelConfirm", {
        method: item.method,
        path: item.path || item.endpoint,
      }),
      confirmLabel: t("settings.approvalsCancel"),
      danger: true,
    });
    if (!ok) return;
    setBusyId(item.id);
    try {
      await api.cancelApproval(item.id);
      toast.success(t("settings.approvalsCancelled"));
      reload();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : t("settings.approvalsActionFailed"));
    } finally {
      setBusyId(null);
    }
  }

  async function revoke(item: ApprovalRequestSummary) {
    const ok = await confirmDialog({
      title: t("settings.approvalsRevoke"),
      message: t("settings.approvalsRevokeConfirm", {
        method: item.method,
        path: item.path || item.endpoint,
      }),
      confirmLabel: t("settings.approvalsRevoke"),
      danger: true,
    });
    if (!ok) return;
    setBusyId(item.id);
    try {
      await api.revokeApproval(item.id);
      toast.success(t("settings.approvalsRevoked"));
      reload();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : t("settings.approvalsActionFailed"));
    } finally {
      setBusyId(null);
    }
  }

  async function copyToken() {
    if (!issued) return;
    try {
      await navigator.clipboard.writeText(issued.token);
      toast.success(t("settings.approvalsTokenCopied"));
    } catch {
      toast.error(t("settings.approvalsTokenCopyFailed"));
    }
  }

  function filterLabel(key: (typeof FILTERS)[number]) {
    if (key === "pending") return t("settings.approvalsFilterPending");
    if (key === "approved") return t("settings.approvalsFilterApproved");
    if (key === "denied") return t("settings.approvalsFilterDenied");
    if (key === "consumed") return t("settings.approvalsFilterConsumed");
    if (key === "cancelled") return t("settings.approvalsFilterCancelled");
    if (key === "revoked") return t("settings.approvalsFilterRevoked");
    return t("settings.approvalsFilterAll");
  }

  function statusLabel(status: string) {
    if (status === "pending") return t("settings.approvalsStatusPending");
    if (status === "approved") return t("settings.approvalsStatusApproved");
    if (status === "denied") return t("settings.approvalsStatusDenied");
    if (status === "consumed") return t("settings.approvalsStatusConsumed");
    if (status === "cancelled") return t("settings.approvalsStatusCancelled");
    if (status === "revoked") return t("settings.approvalsStatusRevoked");
    return status;
  }

  return (
    <PageShell
      title={t("settings.approvalsTitle")}
      description={t("settings.approvalsDescription")}
      action={
        canManage ? (
          <Button variant="ghost" size="sm" onClick={reload} disabled={loading}>
            {loading ? t("settings.loadingLower") : t("settings.approvalsRefresh")}
          </Button>
        ) : undefined
      }
    >
      {!canManage ? (
        <Alert variant="warning" className="p-4 text-sm">
          {t("settings.approvalsPermissionRequired")}
        </Alert>
      ) : (
        <PageSection
          title={t("settings.approvalsTitle")}
          description={t("settings.approvalsDescription")}
        >
          <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label={t("settings.approvalsFilterLabel")}>
            {FILTERS.map((key) => (
              <Button
                key={key}
                type="button"
                size="sm"
                variant={filter === key ? "primary" : "ghost"}
                aria-pressed={filter === key}
                onClick={() => setFilter(key)}
              >
                {filterLabel(key)}
              </Button>
            ))}
          </div>

          {error && (
            <Alert variant="danger" className="mt-4 flex items-center justify-between gap-3 p-4">
              <span className="text-xs">{error}</span>
              <Button variant="ghost" size="sm" onClick={reload}>
                {t("settings.approvalsRetry")}
              </Button>
            </Alert>
          )}

          {!error && rows === null ? (
            <PageCard className="mt-4">
              <div className="py-4 text-center text-xs text-muted-foreground">
                {t("settings.loadingLower")}
              </div>
            </PageCard>
          ) : !error && rows !== null && rows.length === 0 ? (
            <PageEmpty
              className="mt-4"
              title={t("settings.approvalsEmptyTitle")}
              detail={t("settings.approvalsEmptyDetail")}
            />
          ) : !error && rows !== null ? (
            <PageRows className="mt-4">
              {rows.map((item, idx) => {
                const payload = formattedInput(item.input);
                const pending = item.status === "pending";
                const approved = item.status === "approved";
                const expired = new Date(item.expiresAt).getTime() <= Date.now();
                const isRequester = currentUserId !== null && item.requestedBy === currentUserId;
                const canDecide = pending && canManage && !isRequester && !expired;
                const canCancel = pending && !expired && (isRequester || canManage);
                const canRevoke = approved && canManage && !expired;
                return (
                  <Fragment key={item.id}>
                    {idx > 0 && <Separator />}
                    <div className="space-y-3 px-4 py-3.5">
                      <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                        <div className="min-w-0 space-y-1">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="rounded border border-border bg-well px-1.5 py-0.5 font-mono text-[10px] font-semibold text-foreground">
                              {item.method}
                            </span>
                            <span className="break-all font-mono text-xs text-foreground">
                              {item.endpoint}
                            </span>
                            <StatusBadge tone={statusTone(item.status)}>
                              {statusLabel(item.status)}
                            </StatusBadge>
                            <span className="text-[11px] text-muted-foreground">
                              #{item.id}
                            </span>
                          </div>
                          <div className="break-all font-mono text-[11px] text-muted-foreground">
                            {item.path}
                          </div>
                          <div className="flex flex-wrap items-center gap-3 text-[11px] text-muted-foreground">
                            <span>{t("settings.approvalsRequestedBy", { id: item.requestedBy })}</span>
                            <span>{t("settings.approvalsRequestedAt", { time: timeAgo(item.requestedAt) })}</span>
                            <span>{t("settings.approvalsExpiresAt", { time: new Date(item.expiresAt).toLocaleString() })}</span>
                          </div>
                          {pending && isRequester && (
                            <div className="text-[11px] text-muted-foreground">
                              {t("settings.approvalsSelfApprovalNote")}
                            </div>
                          )}
                        </div>
                        {(canDecide || canCancel || canRevoke) && (
                          <div className="flex shrink-0 flex-wrap items-center gap-2">
                            {canDecide && (
                              <>
                                <Button
                                  size="sm"
                                  variant="primary"
                                  disabled={busyId === item.id}
                                  onClick={() => approve(item)}
                                >
                                  {t("settings.approvalsApprove")}
                                </Button>
                                <Button
                                  size="sm"
                                  variant="danger"
                                  disabled={busyId === item.id}
                                  onClick={() => deny(item)}
                                >
                                  {t("settings.approvalsDeny")}
                                </Button>
                              </>
                            )}
                            {canCancel && (
                              <Button
                                size="sm"
                                variant="ghost"
                                disabled={busyId === item.id}
                                onClick={() => cancel(item)}
                              >
                                {t("settings.approvalsCancel")}
                              </Button>
                            )}
                            {canRevoke && (
                              <Button
                                size="sm"
                                variant="danger"
                                disabled={busyId === item.id}
                                onClick={() => revoke(item)}
                              >
                                {t("settings.approvalsRevoke")}
                              </Button>
                            )}
                          </div>
                        )}
                      </div>
                      {payload && (
                        <div className="space-y-1">
                          <div className="text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
                            {t("settings.approvalsInput")}
                          </div>
                          <pre className="max-h-56 overflow-auto rounded-lg border border-border bg-well p-3 font-mono text-[11px] text-foreground">
                            {payload}
                          </pre>
                        </div>
                      )}
                    </div>
                  </Fragment>
                );
              })}
            </PageRows>
          ) : null}
        </PageSection>
      )}

      {issued && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4" role="dialog" aria-modal="true" aria-label={t("settings.approvalsTokenTitle")}>
          <div className="w-full max-w-lg space-y-4 rounded-xl border border-border bg-card p-5 shadow-lg">
            <div className="space-y-1">
              <h2 className="text-base font-semibold text-foreground">{t("settings.approvalsTokenTitle")}</h2>
              <p className="text-xs text-muted-foreground">{t("settings.approvalsTokenShownOnce")}</p>
            </div>
            <div className="break-all rounded-lg border border-border bg-well p-3 font-mono text-xs text-foreground select-all">
              {issued.token}
            </div>
            <div className="flex flex-wrap items-center gap-3 text-[11px] text-muted-foreground">
              <span>{t("settings.approvalsTokenExpires", { time: new Date(issued.expiresAt).toLocaleString() })}</span>
              <Button size="sm" variant="ghost" onClick={copyToken}>
                {t("settings.approvalsTokenCopy")}
              </Button>
            </div>
            <div className="space-y-1.5 rounded-lg border border-border bg-well p-3 font-mono text-[11px] text-foreground">
              <div>{t("settings.approvalsTokenHTTP", { token: issued.token })}</div>
              <div>{t("settings.approvalsTokenMCP", { token: issued.token })}</div>
            </div>
            <div className="flex justify-end">
              <Button variant="primary" size="sm" onClick={() => setIssued(null)}>
                {t("settings.approvalsClose")}
              </Button>
            </div>
          </div>
        </div>
      )}
    </PageShell>
  );
}
