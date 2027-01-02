import { FormEvent, useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Button, PageShell, ResourcePage, useRealtimeEvent } from "@octarq/plugin-sdk";

type ResourceTab = "customers" | "projects" | "contracts" | "invoices";

interface SummaryData {
  appName: string;
  customers: number;
  projects: number;
  contracts: number;
  openInvoices: number;
  paidInvoices: number;
  voidInvoices: number;
}

interface InvoiceOption {
  id: string;
  number: string;
  status?: string;
  amount?: string;
}

interface InvoiceReminderPayload {
  type?: string;
  id?: string;
  number?: string;
  status?: string;
  amount?: string;
  note?: string;
  sentAt?: string;
}

interface LiveActivityEntry {
  id: string;
  number: string;
  note?: string;
  occurredAt?: string;
}

const TABS: { id: ResourceTab; label: string; title: string; description: string }[] = [
  {
    id: "customers",
    label: "Customers",
    title: "Customers",
    description: "Tenant-scoped B2B accounts with billing tier, onboarding time, and credit limits.",
  },
  {
    id: "projects",
    label: "Projects",
    title: "Projects",
    description: "Delivery projects linked to a customer with budget, service mix, and go-live schedule.",
  },
  {
    id: "contracts",
    label: "Contracts",
    title: "Contracts",
    description: "Commercial agreements with multi-project links, billing cadence, and sanitized terms.",
  },
  {
    id: "invoices",
    label: "Invoices",
    title: "Invoices",
    description: "Customer invoices with payment settlement and four-eyes approval-gated voiding.",
  },
];

function readCSRFCookie(): string {
  if (typeof document === "undefined" || !document.cookie) return "";
  for (const part of document.cookie.split(";")) {
    const [k, ...rest] = part.trim().split("=");
    if (k === "octarq_csrf") {
      return decodeURIComponent(rest.join("="));
    }
  }
  return "";
}

async function fetchSummary(): Promise<SummaryData> {
  const res = await fetch("/api/b2b/summary", { credentials: "include" });
  if (!res.ok) {
    throw new Error(`Summary request failed (${res.status})`);
  }
  return (await res.json()) as SummaryData;
}

async function fetchRecentInvoices(): Promise<InvoiceOption[]> {
  const res = await fetch("/api/resources/invoices?pageSize=5", { credentials: "include" });
  if (!res.ok) {
    return [];
  }
  const body = (await res.json()) as { items?: InvoiceOption[] };
  return Array.isArray(body.items) ? body.items : [];
}

export function App() {
  const queryClient = useQueryClient();
  const [active, setActive] = useState<ResourceTab>("customers");
  const [refreshKey, setRefreshKey] = useState(0);
  const [activity, setActivity] = useState<LiveActivityEntry[]>([]);
  const [selectedInvoiceId, setSelectedInvoiceId] = useState("");
  const [reminderNote, setReminderNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [reminderStatus, setReminderStatus] = useState<{ kind: "success" | "error"; text: string } | null>(null);

  const summaryQuery = useQuery({
    queryKey: ["b2b-summary"],
    queryFn: fetchSummary,
  });

  const invoicesQuery = useQuery({
    queryKey: ["b2b-reminder-invoices", refreshKey],
    queryFn: fetchRecentInvoices,
  });

  useEffect(() => {
    if (!selectedInvoiceId && invoicesQuery.data && invoicesQuery.data.length > 0) {
      setSelectedInvoiceId(invoicesQuery.data[0].id);
    }
  }, [invoicesQuery.data, selectedInvoiceId]);

  const { connected } = useRealtimeEvent<InvoiceReminderPayload>({
    topic: "invoices",
    onEvent: (event) => {
      const payload = event.payload ?? {};
      setActivity((prev) => [
        {
          id: event.id,
          number: payload.number || payload.id || "Invoice",
          note: payload.note,
          occurredAt: payload.sentAt || event.occurredAt,
        },
        ...prev.slice(0, 9),
      ]);
      setRefreshKey((k) => k + 1);
      void queryClient.invalidateQueries({ queryKey: ["b2b-summary"] });
    },
  });

  async function handleRemind(e: FormEvent) {
    e.preventDefault();
    const id = selectedInvoiceId.trim();
    if (!id) {
      setReminderStatus({ kind: "error", text: "Select or enter an invoice ID first." });
      return;
    }
    setSubmitting(true);
    setReminderStatus(null);
    try {
      const qs = reminderNote.trim() ? `?note=${encodeURIComponent(reminderNote.trim())}` : "";
      const headers: Record<string, string> = {};
      const csrf = readCSRFCookie();
      if (csrf) {
        headers["X-CSRF-Token"] = csrf;
      }
      const res = await fetch(`/api/b2b/invoices/${encodeURIComponent(id)}/remind${qs}`, {
        method: "POST",
        credentials: "include",
        headers,
      });
      const body = (await res.json().catch(() => ({}))) as { number?: string; message?: string; detail?: string };
      if (!res.ok) {
        setReminderStatus({
          kind: "error",
          text: body.message || body.detail || `Reminder failed (${res.status})`,
        });
        return;
      }
      setReminderStatus({
        kind: "success",
        text: `Reminder sent for ${body.number || id}.`,
      });
      setReminderNote("");
    } catch (err) {
      setReminderStatus({
        kind: "error",
        text: err instanceof Error ? err.message : "Could not send reminder.",
      });
    } finally {
      setSubmitting(false);
    }
  }

  const currentTab = TABS.find((t) => t.id === active) ?? TABS[0];
  const summary = summaryQuery.data;

  return (
    <PageShell
      title="B2B SaaS"
      description="Multi-tenant CRM, delivery projects, commercial contracts, and approval-gated billing."
    >
      <section aria-label="Workspace summary" className="mb-6 grid grid-cols-2 gap-3 sm:grid-cols-4">
        <div className="rounded-lg border border-border bg-card p-4">
          <div className="text-xs font-medium text-muted-foreground">Customers</div>
          <div className="mt-1 text-2xl font-semibold" data-testid="summary-customers">
            {summary ? summary.customers : "—"}
          </div>
        </div>
        <div className="rounded-lg border border-border bg-card p-4">
          <div className="text-xs font-medium text-muted-foreground">Projects</div>
          <div className="mt-1 text-2xl font-semibold" data-testid="summary-projects">
            {summary ? summary.projects : "—"}
          </div>
        </div>
        <div className="rounded-lg border border-border bg-card p-4">
          <div className="text-xs font-medium text-muted-foreground">Contracts</div>
          <div className="mt-1 text-2xl font-semibold" data-testid="summary-contracts">
            {summary ? summary.contracts : "—"}
          </div>
        </div>
        <div className="rounded-lg border border-border bg-card p-4">
          <div className="text-xs font-medium text-muted-foreground">Open invoices</div>
          <div className="mt-1 text-2xl font-semibold" data-testid="summary-open-invoices">
            {summary ? summary.openInvoices : "—"}
          </div>
          {summary ? (
            <div className="mt-1 text-xs text-muted-foreground">
              {summary.paidInvoices} paid · {summary.voidInvoices} void
            </div>
          ) : null}
        </div>
      </section>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-4">
        <div className="lg:col-span-3">
          <div className="mb-4 flex flex-wrap gap-2" role="tablist" aria-label="B2B resources">
            {TABS.map((tab) => (
              <Button
                key={tab.id}
                variant={active === tab.id ? "primary" : "secondary"}
                onClick={() => setActive(tab.id)}
              >
                {tab.label}
              </Button>
            ))}
          </div>
          <ResourcePage
            key={`${currentTab.id}-${refreshKey}`}
            resource={currentTab.id}
            title={currentTab.title}
            description={currentTab.description}
          />
        </div>

        <aside aria-label="Invoice live activity" className="rounded-lg border border-border bg-card p-4">
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-sm font-semibold">Invoice live activity</h2>
            <span
              data-testid="realtime-status"
              className="rounded-full border border-border px-2 py-0.5 text-xs font-medium"
            >
              {connected ? "Live" : "Connecting"}
            </span>
          </div>

          <form className="mt-4 space-y-2" onSubmit={handleRemind}>
            <label className="block text-xs font-medium text-muted-foreground" htmlFor="reminder-invoice">
              Invoice
            </label>
            {invoicesQuery.data && invoicesQuery.data.length > 0 ? (
              <select
                id="reminder-invoice"
                aria-label="Invoice"
                value={selectedInvoiceId}
                onChange={(e) => setSelectedInvoiceId(e.target.value)}
                className="w-full rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
              >
                {invoicesQuery.data.map((inv) => (
                  <option key={inv.id} value={inv.id}>
                    {inv.number} ({inv.status || "draft"})
                  </option>
                ))}
              </select>
            ) : (
              <input
                id="reminder-invoice"
                aria-label="Invoice"
                type="text"
                value={selectedInvoiceId}
                onChange={(e) => setSelectedInvoiceId(e.target.value)}
                placeholder="Invoice ID"
                className="w-full rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
              />
            )}

            <label className="block text-xs font-medium text-muted-foreground" htmlFor="reminder-note">
              Reminder note
            </label>
            <input
              id="reminder-note"
              aria-label="Reminder note"
              type="text"
              value={reminderNote}
              onChange={(e) => setReminderNote(e.target.value)}
              placeholder="Optional note"
              className="w-full rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
            />

            <Button type="submit" variant="primary" disabled={submitting}>
              {submitting ? "Sending..." : "Send reminder"}
            </Button>

            {reminderStatus ? (
              <p
                role={reminderStatus.kind === "error" ? "alert" : "status"}
                className={
                  reminderStatus.kind === "error"
                    ? "text-xs text-danger-fg"
                    : "text-xs text-success-fg"
                }
              >
                {reminderStatus.text}
              </p>
            ) : null}
          </form>

          <div className="mt-4 border-t border-border pt-3">
            <h3 className="text-xs font-medium text-muted-foreground">Recent events</h3>
            {activity.length === 0 ? (
              <p className="mt-2 text-xs text-muted-foreground">
                Waiting for invoice events on topic invoices.
              </p>
            ) : (
              <ul className="mt-2 space-y-2" aria-label="Invoice events">
                {activity.map((entry) => (
                  <li key={entry.id} className="rounded-md border border-border bg-muted/40 p-2 text-xs">
                    <div className="font-medium">{entry.number}</div>
                    {entry.note ? <div className="text-muted-foreground">{entry.note}</div> : null}
                  </li>
                ))}
              </ul>
            )}
          </div>
        </aside>
      </div>
    </PageShell>
  );
}
