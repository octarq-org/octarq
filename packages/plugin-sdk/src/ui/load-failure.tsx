import { forwardRef, type ReactNode } from "react";
import { cn } from "./cn";
import { useTranslation, type TFunc } from "../i18n";
import { TableError, errorStatus } from "./primitives/table-error";
import { LockedFeature } from "./locked";

export type RouteGateState = "unlicensed" | "denied" | "unavailable" | "disabled";

export const ROUTE_GATE_TEST_ID: Record<RouteGateState, string> = {
  unlicensed: "octarq-gate-unlicensed",
  denied: "octarq-gate-denied",
  unavailable: "octarq-gate-unavailable",
  disabled: "octarq-gate-disabled",
};

export interface RouteGateCardProps {
  state: RouteGateState;
  feature?: string;
  pluginName?: string;
  description?: string;
  perks?: string[];
  icon?: ReactNode;
  tier?: "pro" | "elite";
  pricingHref?: string;
  upgradeHref?: string;
  onUpgrade?: () => void;
  canEnablePlugin?: boolean;
  backHref?: string;
  backLabel?: string;
  titleOverride?: string;
  bodyOverride?: string;
  className?: string;
}

const APP_PREFIXES = ["/admin", "/instance", "/status"];

export function routerBasename(pathname?: string): string {
  const current = pathname ?? (typeof window === "undefined" ? "/admin" : window.location.pathname);
  if (current === "/status" || current.startsWith("/status/")) return "/";
  if (current.startsWith("/instance")) return "/instance";
  return "/admin";
}

export function appHref(path: string): string {
  if (!path.startsWith("/")) return path;
  if (APP_PREFIXES.some((prefix) => path === prefix || path.startsWith(`${prefix}/`))) return path;
  const base = routerBasename();
  return `${base === "/" ? "" : base}${path}`;
}

export const RouteGateCard = forwardRef<HTMLDivElement, RouteGateCardProps>(function RouteGateCard(
  {
    state,
    feature,
    pluginName,
    description,
    perks,
    icon,
    tier = "pro",
    pricingHref,
    upgradeHref,
    onUpgrade,
    canEnablePlugin,
    backHref,
    backLabel,
    titleOverride,
    bodyOverride,
    className,
  },
  ref,
) {
  const { t } = useTranslation();

  if (state === "unlicensed") {
    return (
      <LockedFeature
        ref={ref}
        status={402}
        tier={tier}
        feature={feature ?? pluginName ?? ""}
        description={description}
        perks={perks}
        icon={icon}
        pricingHref={pricingHref}
        upgradeHref={upgradeHref}
        onUpgrade={onUpgrade}
        className={className}
      />
    );
  }

  const title = titleOverride ?? gateTitle(t, state);
  const body = bodyOverride ?? gateBody(t, state, Boolean(canEnablePlugin));
  const action = gateAction(t, state, canEnablePlugin, backHref, backLabel);

  return (
    <div
      ref={ref}
      data-testid={ROUTE_GATE_TEST_ID[state]}
      className={cn(
        "mx-auto mt-10 flex max-w-xl flex-col items-center gap-3 rounded-lg border border-border bg-card px-6 py-14 text-center",
        className,
      )}
    >
      <div className="flex h-12 w-12 items-center justify-center rounded-lg border border-border bg-well text-muted-foreground [&_svg]:h-5 [&_svg]:w-5">
        {icon ?? <GateGlyph state={state} />}
      </div>
      <h1 className="font-display text-[17px] font-semibold leading-tight tracking-[-0.01em] text-foreground">
        {title}
      </h1>
      <p className="max-w-sm text-[13px] leading-relaxed text-muted-foreground">{body}</p>
      {pluginName && (
        <p className="mt-1 font-mono text-[11px] uppercase tracking-[0.08em] text-muted-foreground">
          {t("uiCommon.pluginId", "Plugin")}: <span className="text-foreground">{pluginName}</span>
        </p>
      )}
      {action && (
        <div className="mt-2">
          <a
            href={action.href}
            className="inline-flex h-9 items-center justify-center rounded-[var(--radius)] border border-border bg-well px-4 text-[13px] font-medium text-foreground transition-colors hover:bg-surface-hover"
          >
            {action.label}
          </a>
        </div>
      )}
    </div>
  );
});
RouteGateCard.displayName = "RouteGateCard";

function gateTitle(t: TFunc, state: Exclude<RouteGateState, "unlicensed">): string {
  if (state === "denied") return t("uiCommon.accessDeniedTitle", "Access denied");
  if (state === "disabled") return t("uiCommon.pluginDisabledTitle", "Plugin disabled");
  return t("uiCommon.routeUnavailableTitle", "Not part of this build");
}

function gateBody(t: TFunc, state: Exclude<RouteGateState, "unlicensed">, canEnablePlugin: boolean): string {
  if (state === "denied") {
    return t(
      "uiCommon.accessDeniedBody",
      "You don’t have permission to view this page. Ask a workspace owner or admin for access.",
    );
  }
  if (state === "disabled") {
    return canEnablePlugin
      ? t("uiCommon.pluginDisabledAdminBody", "This plugin is disabled in this workspace.")
      : t(
          "uiCommon.pluginDisabledBody",
          "This plugin is disabled in this workspace. Ask a workspace owner or admin to enable it.",
        );
  }
  return t("uiCommon.routeUnavailableBody", "This installation does not include this plugin.");
}

function gateAction(
  t: TFunc,
  state: Exclude<RouteGateState, "unlicensed">,
  canEnablePlugin: boolean | undefined,
  backHref: string | undefined,
  backLabel: string | undefined,
): { href: string; label: string } | null {
  if (state === "denied") {
    if (backHref && backLabel) {
      return { href: appHref(backHref), label: backLabel };
    }
    return null;
  }
  if (state === "disabled" && canEnablePlugin) {
    return { href: appHref("/settings/plugins"), label: t("uiCommon.pluginDisabledAdminLink", "Open Settings → Features") };
  }
  return null;
}

export interface AccessDeniedProps {
  title?: string;
  body?: string;
  icon?: ReactNode;
  backHref?: string;
  backLabel?: string;
  className?: string;
}

export const AccessDenied = forwardRef<HTMLDivElement, AccessDeniedProps>(
  ({ title, body, icon, backHref, backLabel, className }, ref) => (
    <RouteGateCard
      ref={ref}
      state="denied"
      titleOverride={title}
      bodyOverride={body}
      icon={icon}
      backHref={backHref}
      backLabel={backLabel}
      className={className}
    />
  ),
);
AccessDenied.displayName = "AccessDenied";

export interface LoadFailureProps {
  error?: unknown;
  status?: number;
  state?: RouteGateState;
  feature: string;
  description?: string;
  perks?: string[];
  icon?: ReactNode;
  tier?: "pro" | "elite";
  pricingHref?: string;
  upgradeHref?: string;
  onUpgrade?: () => void;
  canEnablePlugin?: boolean;
  header?: ReactNode;
  onRetry?: () => void;
  errorText?: ReactNode;
  deniedTitle?: string;
  deniedBody?: string;
  className?: string;
}

function errorDetail(error: unknown): string | undefined {
  if (typeof error === "string") return error || undefined;
  if (error instanceof Error) return error.message || undefined;
  if (error && typeof error === "object") {
    const record = error as Record<string, unknown>;
    for (const key of ["detail", "message"] as const) {
      const value = record[key];
      if (typeof value === "string" && value) return value;
    }
  }
  return undefined;
}

function gateStateFor(status: number, state?: RouteGateState): RouteGateState | null {
  if (status === 402) return "unlicensed";
  if (status === 403) return "denied";
  if (status === 404) return state === "disabled" ? "disabled" : "unavailable";
  return null;
}

function statusCopy(t: TFunc, status: number): string | undefined {
  if (status === 401) return t("uiCommon.errStatus401", "Your session has expired or is not signed in. Sign in again.");
  if (status === 429) return t("uiCommon.errStatus429", "Too many requests. Wait a moment and try again.");
  if (status >= 500) {
    return t("uiCommon.errStatus500", "The server encountered an error. Refresh the page or try again.");
  }
  return undefined;
}

export function LoadFailure({
  error,
  status,
  state,
  feature,
  description,
  perks,
  icon,
  tier = "pro",
  pricingHref,
  upgradeHref,
  onUpgrade,
  canEnablePlugin,
  header,
  onRetry,
  errorText,
  deniedTitle,
  deniedBody,
  className,
}: LoadFailureProps) {
  const { t } = useTranslation();
  const resolved = status ?? errorStatus(error);
  const gate = gateStateFor(resolved, state);

  if (gate === "unlicensed") {
    return (
      <RouteGateCard
        state="unlicensed"
        feature={feature}
        description={description}
        perks={perks}
        icon={icon}
        tier={tier}
        pricingHref={pricingHref}
        upgradeHref={upgradeHref}
        onUpgrade={onUpgrade}
        className={className}
      />
    );
  }

  if (gate) {
    return (
      <>
        {header}
        <RouteGateCard
          state={gate}
          feature={feature}
          description={description}
          perks={perks}
          icon={icon}
          tier={tier}
          pricingHref={pricingHref}
          canEnablePlugin={canEnablePlugin}
          titleOverride={gate === "denied" ? deniedTitle : undefined}
          bodyOverride={gate === "denied" ? deniedBody : undefined}
          className={className}
        />
      </>
    );
  }

  return (
    <>
      {header}
      <TableError
        error={error}
        errorText={errorText ?? errorDetail(error) ?? statusCopy(t, resolved)}
        onRetry={onRetry}
        className={className}
      />
    </>
  );
}

function GateGlyph({ state }: { state: Exclude<RouteGateState, "unlicensed"> }) {
  if (state === "denied") return <ShieldGlyph className="h-5 w-5" />;
  if (state === "disabled") return <PowerGlyph className="h-5 w-5" />;
  return <PackageGlyph className="h-5 w-5" />;
}

function ShieldGlyph({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z" />
      <path d="M12 8v4" />
      <path d="M12 16h.01" />
    </svg>
  );
}

function PowerGlyph({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M12 2v10" />
      <path d="M18.4 6.6a9 9 0 1 1-12.77.04" />
    </svg>
  );
}

function PackageGlyph({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="m7.5 4.27 9 5.15" />
      <path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z" />
      <path d="m3.3 7 8.7 5 8.7-5" />
      <path d="M12 22V12" />
      <path d="m9 12 6-6" />
    </svg>
  );
}
