# Building B2B SaaS modules on Octarq

Octarq applications compose tenant-safe CRUD, quotas, approvals, spend, realtime, and public portals from one plugin contract. Every reference below uses the public `server/plugin`, `server/resource`, and `@octarq/plugin-sdk` APIs.

## Workspaces and role checks

Put `RequireAuth: true` on every endpoint and declare the roles allowed to call it with `RequireRole`. Handlers read the tenant and actor from the request context and never accept an organization id from input.

```go
plugin.EndpointSpec[CreateInvoiceInput, InvoiceOutput]{
    Name: "invoices_create", Method: "POST", Path: "/api/invoices",
    RequireAuth: true, RequireRole: []string{"owner", "admin", "finance"},
    RiskLevel: plugin.RiskLevelWrite, ExposeMCP: true,
    Handler: p.createInvoice,
}
```

`plugin.OrgIDFromContext(ctx)`, `plugin.UserIDFromContext(ctx)`, and `plugin.RoleFromContext(ctx)` carry the verified actor. Scope queries through `plugin.NewTenantDB(db, orgID)` or `tdb.TableScoped(table, "org_id")`. Reject missing tenant context with `401`; never fall back to a bootstrap workspace.

For standard entities, `server/resource` generates the HTTP and MCP endpoints, audit rows, pagination, filters, sorting, search, bulk operations, tenant-validated single and multi-select relations (`Field.Relation`, including `Relation.Many`), workspace-scoped `file` fields (uploaded via `POST /api/files/upload` and verified against `models.File` by `owner_id = OrgID`), server-sanitized `rich-text` fields (allowlist HTML sanitizer stripping scripts, event handlers, and unsafe links while preserving allowed markup and safe `rel="noopener noreferrer"` anchors), validated semantic fields (`email`, `url`, `date`, `time`, `decimal`, `color` with filtering/sorting/search support and canonicalization, plus JSON-array `tags` and `multiselect`), declarative per-record actions (`Schema.Actions` at `POST /api/resources/<slug>/actions/<name>`), transactional lifecycle hooks (`Schema.Hooks`), and automatic post-commit resource events (`resource.<slug>.created|updated|deleted|action.<name>`) registered on `Host.Events()` for outbound webhooks and SSE. Set `ReadRoles` and `WriteRoles` per schema (actions inherit `WriteRoles` unless `Action.Roles` is set) and render the same schema with `<ResourcePage resource="invoices" />`.

## Plans, quotas, and usage

A plan module owns limits and registers `plugin.ServiceQuotaChecker` (`quota.checker`, implementing `plugin.QuotaChecker`). Its `Check(ctx, orgID, metric, n)` accepts the usage increase or returns `plugin.ErrQuotaExceeded` or `plugin.ErrQuotaUnavailable`. Quota evaluation is fail-closed: without a registered `quota.checker` service (or if the resolved checker is nil), `plugin.CheckQuota` returns `plugin.ErrQuotaUnavailable`.

```go
if err := plugin.CheckQuota(p.ctx, ctx, orgID, "customers", 1); err != nil {
    return nil, plugin.NewAgentError(http.StatusPaymentRequired, "quota_exceeded", err.Error(), "", false)
}
p.ctx.RecordUsage(orgID, "customers", 1)
```

Gate plan-only endpoints with `EndpointSpec.Tier` (for example `EndpointSpec{..., Tier: "pro"}`). Core HTTP enforces `EndpointSpec.Tier` via a Huma middleware installed after authentication: without a configured gate, any tiered route fails closed with `402 Payment Required`. Wire your plan decision on `*app.App` with `WithHTTPTierGate(plugin.HTTPTierGate)` before startup, reading the verified workspace from `plugin.OrgIDFromContext(ctx)`:

```go
a.WithHTTPTierGate(func(ctx context.Context, requiredTier string) bool {
    orgID := plugin.OrgIDFromContext(ctx)
    return plans.OrgCoversTier(orgID, requiredTier)
})
```

In `octarq-pro`, `configureApp` wires `a.WithHTTPTierGate(platform.NewEntitlementGate(lic, orgEnt).Allows)` so both the instance license tier and per-workspace cloud entitlements satisfy the Core HTTP tier gate. Feature checks inside handlers use `ctx.FeatureActive(orgID, key)`.

Standalone applications start through `boot.Run` and pass the gates in `boot.Options`:

```go
boot.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, boot.Options{
    Name:         "my-saas",
    Plugins:      plugins,
    HTTPTierGate: plans.OrgCoversTier,
    MCPTierGate:  plans.InstanceCoversTier,
})
```

`boot.Run` installs `HTTPTierGate` on the HTTP app and passes `MCPTierGate` to the MCP server for both the default and `server` commands, as well as `mcp`. Leaving `HTTPTierGate` nil keeps tiered HTTP routes fail-closed with `402`. `MCPTierGate` filters which tiered MCP tools are registered for the instance.

## Spend and metered billing

Register `contracts.SpendLedger` under `contracts.ServiceSpendLedger` and `contracts.ModelPricing` under `contracts.ServiceModelPricing` from `github.com/octarq-org/octarq-plugins/contracts`. Plugins resolve the contracts lazily with `plugin.LookupServiceAs`; a binary without a ledger fails closed with `contracts.ErrSpendUnavailable`.

- `AuthorizeTurn` gates a billable operation before work starts; unknown, paused, unpriced, or over-budget accounts are rejected.
- `RecordSpend` writes the ledger row and accrues the monthly budget, refusing replayed turn ids with `ErrSpendReplayed`.
- For subscriptions, store provider customer and price ids in a tenant-scoped table, verify signed webhook payloads before trusting them, and replay idempotently by provider event id inside a database transaction. Subscription state maps to the workspace plan, which drives `QuotaChecker`, `Tier`, and feature keys.

## Approvals and audit

Destructive actions must declare `RiskLevel: plugin.RiskLevelDestructive` and `RequireApproval: true`; registration rejects destructive endpoints without approval. In `server/resource`, custom actions with `Variant: "destructive"` automatically register with `RiskLevelDestructive` and `RequireApproval: true`, while other variants use `RiskLevelWrite`.

`RequireApproval` is enforced on both direct HTTP calls and MCP tool calls after authentication and role checks:
- **Fail-closed**: if no `plugin.ServiceApprovalGate` (`approval.gate`) is registered, `RequireApproval` endpoints return `503` (`APPROVAL_UNAVAILABLE` on MCP) while non-approval endpoints continue normally.
- **Pending & decision workflow**: the builtin `approval` plugin (`server/plugins/approval`) persists requests in `approval_requests` with statuses `pending`, `approved`, `denied`, `consumed`, `cancelled`, and `revoked`. Calling without a token creates or reuses a pending request (30-minute TTL) and returns `409` (`approval required: request <id>` / MCP `APPROVAL_REQUIRED`). Workspace `owner` and `admin` users list requests at `GET /api/approvals`, approve at `POST /api/approvals/{id}/approve` (issuing a 5-minute single-use token returned once and stored only as its SHA-256 hash), or deny at `POST /api/approvals/{id}/deny`. Four-eyes enforcement rejects self-approval or self-denial (`403 APPROVAL_SELF_APPROVAL`). Requesters or workspace `owner`/`admin` users can cancel unexpired pending requests at `POST /api/approvals/{id}/cancel`, and `owner`/`admin` users can revoke unexpired, unconsumed approvals at `POST /api/approvals/{id}/revoke` (clearing the token hash immediately).
- **Single-use execution**: callers retry the exact original request with the `X-Octarq-Approval-Token` HTTP header or MCP `_meta["octarq/approvalToken"]`. The gate validates workspace, actor, endpoint, method, path, SHA-256 input hash, and expiry, atomically transitions the row to `consumed`, and rejects invalid, mismatched, expired, or reused tokens with `403` (`APPROVAL_INVALID` on MCP).
- **Dashboard review**: workspace `owner` and `admin` users open **Settings → Approvals** (`/settings/approvals`) to filter requests by status (`pending`, `approved`, `denied`, `consumed`, `cancelled`, `revoked`), inspect the canonical input JSON, approve or deny with confirmation, cancel pending requests, revoke approved tokens before use, and copy the one-time HTTP or MCP token right after approval.

The AI agent harness also routes approval-gated tools through `plugin.ServiceApprovalProposer`. `ctx.Audit(r, action, targetType, targetID, meta)` writes audit rows for sensitive writes, and resource endpoints audit `resource.<slug>.<verb>` and `resource.<slug>.action.<name>` alongside the `approval_requests` decision trail (`RequestedAt`, `DecidedBy`, `DecidedAt`, `Status`).

## Schema upgrades and demo data

Modules implement `plugin.Migrator` for versioned, prefixed migrations (`<plugin>/<slug>`) and `plugin.Seeder` for idempotent fixtures. `octarq db migrate status` shows applied and pending entries; `octarq db migrate up` backs up existing user tables and applies migrations; mark breaking cleanups `Irreversible: true` so only `--allow-irreversible` runs them. `octarq db seed` runs seeders in one transaction after the schema is current.

## Enterprise SSO and login methods

`ctx.RegisterAuthMethod(plugin.AuthMethod{...})` advertises an external provider on the login screen. After verifying the IdP assertion, call `ctx.LoginByIdentity(w, r, plugin.ExternalIdentity{Provider, Issuer, Subject, Email, OrgID, AllowJIT, JITRole})`; it enforces issuer matching, registration policy, and JIT membership before creating a session. Use `ctx.BindIdentity` for signed-in account linking and `ctx.LoginVerified` when the plugin completed its own credential verification and wants Core to apply email, workspace, two-factor, audit, and session policy.

## Realtime progress and approvals

Publish tenant-scoped events from long-running work with `p.ctx.Realtime().Publish(orgID, "ticket.updated", payload)`. Clients subscribe with `useRealtimeEvent({ topic: "ticket.updated", onEvent })`. With `OCTARQ_REDIS_URL`, events cross replicas; without it, delivery stays in-process. Always include the verified workspace id and keep payloads free of secrets.

## Public portals and workspace branding

- Register a customer portal or landing page with `ctx.HandleStatic("/portal", fsys)`; the filesystem must contain `index.html`, and the prefix must be clean, unique, and outside reserved host paths (`/api`, `/auth`, `/admin`, `/status`, `/instance`, `/login`, `/signup`, `/docs`, `/schemas`).
- On a tenant-serving custom domain, `ctx.HandleRoot(handler)` owns `/` and unmatched paths while `/admin/*` stays closed. Dashboard hosts keep `/` → `/admin/`.
- Read `appName`, `logoUrl`, `brandColor`, and `brandColor2` from `GET /api/auth/config`; it resolves workspace settings first and the request host second. In React use `useWorkspaceBrand()`, `brandAccentStyle(brand)`, and `<BrandGlyph>` from `@octarq/plugin-sdk`.

## Testing and seeding

Use `server/testkit` for in-memory tenant tests: `env := testkit.New(t)`, migrate your models, call `env.DoJSON(handler, actor, "POST", "/api/...", body)`, and assert cross-workspace attempts with `env.AssertCrossTenantDenied` or role attempts with `env.AssertRoleDenied`. Frontend tests mount pages through `TestHarness` and `mockPluginApi` from `@octarq/plugin-sdk/testing`.
