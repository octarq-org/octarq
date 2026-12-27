import { Alert, Button, ExtensionSlot, PageCard, PageHeader, PageShell, Skeleton } from "@octarq/plugin-sdk";
import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api, fetchOverview, Overview } from "../api";
import { useTranslation } from "../i18n";
import { SetupStep, SetupChecklistProvider, useSetupChecklist } from "@octarq/plugin-sdk";
import { AlertCircle, Sparkles, X } from "lucide-react";
import { HealthOverview } from "./dashboard/components/HealthOverview";
import { ActivityFeed } from "./dashboard/components/ActivityFeed";

function OverviewChecklistSection({
  dismissed,
  dismiss,
  twoFAEnabled,
  tokenCount,
  llmConfigured,
  nav,
  t,
}: {
  dismissed: boolean;
  dismiss: () => void;
  twoFAEnabled: boolean | null;
  tokenCount: number | null;
  llmConfigured: boolean | null;
  nav: (path: string) => void;
  t: (key: string) => string;
}) {
  const { totalCount, progressPercent, allCompleted } = useSetupChecklist();

  if (dismissed) return null;

  const steps = [
    ...(twoFAEnabled === null
      ? []
      : [
          {
            id: "2fa",
            title: t("overview.step2FATitle"),
            description: t("overview.step2FADesc"),
            completed: twoFAEnabled === true,
            path: "/settings/security",
          },
        ]),
    ...(tokenCount === null
      ? []
      : [
          {
            id: "mcp",
            title: t("overview.stepMcpTitle"),
            description: t("overview.stepMcpDesc"),
            completed: tokenCount > 0,
            path: "/settings/tokens",
          },
        ]),
    ...(llmConfigured === null
      ? []
      : [
          {
            id: "gateway",
            title: t("overview.stepGatewayTitle"),
            description: t("overview.stepGatewayDesc"),
            completed: llmConfigured === true,
            path: "/settings/gateway",
          },
        ]),
  ];

  return (
    <PageCard className={`relative mb-6 overflow-hidden p-5 sm:p-6 ${totalCount === 0 ? "hidden" : ""}`}>
      <button
        onClick={dismiss}
        className="absolute top-4 right-4 p-1 rounded-md text-muted-foreground hover:text-foreground hover:bg-surface-hover transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        aria-label={t("overview.dismissChecklist")}
        title={t("overview.dismissChecklist")}
      >
        <X size={16} aria-hidden="true" />
      </button>

      <div className="mb-6 flex flex-col justify-between gap-4 md:flex-row md:items-end">
        <div>
          <div className={`flex items-center gap-1.5 text-xs font-medium ${allCompleted ? "text-success-fg" : "text-accent-fg"}`}>
            <Sparkles size={14} aria-hidden="true" />
            <span>{t("overview.gettingStarted")}</span>
          </div>
          <h2 className="mt-1.5 text-lg font-semibold tracking-tight text-foreground">
            {allCompleted ? t("overview.allSetTitle") : t("overview.setupTitle")}
          </h2>
          <p className="mt-1 max-w-xl text-xs leading-relaxed text-muted-foreground">
            {allCompleted ? t("overview.allSetDesc") : t("overview.gettingStartedDesc")}
          </p>
        </div>

        <div className="w-full shrink-0 sm:w-56">
          <div className="flex items-baseline justify-between gap-3">
            <span className="text-xs text-muted-foreground">{t("overview.setupProgress")}</span>
            <span className={`tnum text-base font-semibold leading-none ${allCompleted ? "text-success-fg" : "text-accent-fg"}`}>{progressPercent}%</span>
          </div>
          <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-border">
            <div
              className={`h-full rounded-full transition-all duration-[var(--dur-slow)] ease-[var(--ease-out)] ${
                allCompleted ? "bg-success-fg" : "bg-primary"
              }`}
              style={{ width: `${progressPercent}%` }}
            />
          </div>
        </div>
      </div>

      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {steps.map((step) => (
          <SetupStep
            key={step.id}
            title={step.title}
            description={step.description}
            completed={step.completed}
            onClick={() => nav(step.path)}
          />
        ))}
        <ExtensionSlot name="home-setup-steps" />
      </div>
    </PageCard>
  );
}

export default function OverviewPage() {
  const [o, setO] = useState<Overview | null>(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [twoFAEnabled, setTwoFAEnabled] = useState<boolean | null>(null);
  const [tokenCount, setTokenCount] = useState<number | null>(null);
  const [llmConfigured, setLlmConfigured] = useState<boolean | null>(null);
  const [dismissed, setDismissed] = useState(() => localStorage.getItem("dismiss_onboarding") === "true");
  const nav = useNavigate();
  const { t } = useTranslation();

  function loadOverview() {
    setLoadFailed(false);
    fetchOverview()
      .then((data) => setO(data))
      .catch(() => setLoadFailed(true));
  }

  useEffect(() => {
    loadOverview();
    api.twoFAStatus().then(r => setTwoFAEnabled(r.enabled)).catch(() => {});
    api.tokens().then(toks => setTokenCount(toks.length)).catch(() => {});
    api.aiAssistStatus().then((r) => {
      if (r && typeof r.configured === "boolean") {
        setLlmConfigured(r.configured);
      }
    }).catch(() => {});
    api.getUserSettings().then(s => {
      if (s?.onboarding_dismissed === "true") {
        setDismissed(true);
      }
    }).catch(() => {});
  }, []);

  const dismiss = () => {
    localStorage.setItem("dismiss_onboarding", "true");
    api.updateUserSettings("onboarding_dismissed", "true").catch(() => {});
    setDismissed(true);
  };

  if (loadFailed) {
    return (
      <PageShell title={t("overview.title")} description={t("overview.description")}>
        <Alert
          variant="danger"
          icon={<AlertCircle className="h-4 w-4" />}
          actions={
            <Button variant="outline" size="sm" onClick={loadOverview}>
              {t("proTable.retry")}
            </Button>
          }
        >
          {t("overview.loadFailed")}
        </Alert>
      </PageShell>
    );
  }

  if (!o) return (
    <div className="animate-in fade-in duration-150" aria-busy="true" aria-label={t("overview.loading")}>
      <div className="mb-6 space-y-2">
        <Skeleton className="h-7 w-48" />
        <Skeleton className="h-4 w-72" />
      </div>
      <div className="mb-8 grid grid-cols-2 gap-4 lg:grid-cols-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <div key={i} className="rounded-lg border border-border bg-card p-5">
            <Skeleton className="mb-3 h-3 w-20" />
            <Skeleton className="h-7 w-16" />
          </div>
        ))}
      </div>
      <div className="rounded-lg border border-border bg-card p-6">
        <Skeleton className="mb-4 h-4 w-32" />
        <Skeleton className="h-48 w-full" />
      </div>
    </div>
  );

  return (
    <PageShell title={t("overview.title")} description={t("overview.description")}>
      <SetupChecklistProvider>
        <OverviewChecklistSection
          dismissed={dismissed}
          dismiss={dismiss}
          twoFAEnabled={twoFAEnabled}
          tokenCount={tokenCount}
          llmConfigured={llmConfigured}
          nav={nav}
          t={t}
        />
      </SetupChecklistProvider>

      <HealthOverview />

      <ActivityFeed />

      <ExtensionSlot
        name="home-overview"
        wrapper={(children) => <div className="mb-6 grid grid-cols-2 gap-4 sm:grid-cols-4">{children}</div>}
      />

      <ExtensionSlot name="home-chart" />

      <ExtensionSlot
        name="home-panels"
        wrapper={(children) => <div className="grid gap-6 lg:grid-cols-3">{children}</div>}
      />

      <ExtensionSlot
        name="home-rows"
        wrapper={(children) => <div className="mt-6 space-y-6">{children}</div>}
      />
    </PageShell>
  );
}
