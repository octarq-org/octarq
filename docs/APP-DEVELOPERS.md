# Application developer guide

Octarq is a full-stack framework for multi-tenant B2B SaaS and AI-native back-office applications. One Go binary serves the HTTP API, the MCP server, and the embedded React application.

## Create an application

```bash
go install github.com/octarq-org/octarq/server@latest
mv "$(go env GOPATH)/bin/server" "$(go env GOPATH)/bin/octarq"
octarq new my-saas
cd my-saas
go mod tidy
(cd web && pnpm install)
octarq dev
```

Prebuilt release binaries `octarq-linux-amd64` and `octarq-linux-arm64` are attached to GitHub Releases with `checksums.txt` and `openapi.json`. They are Linux-only; macOS and Windows developers use `go install` and rename the `server` binary to `octarq` as shown above.

`octarq new` generates a standalone repository:

- `cmd/server/main.go` is the composition root. It passes your plugins to `boot.Run`.
- `modules/` holds local Go plugins. The sample `tickets` module registers an `EndpointSpec`, exposes it through HTTP and MCP, and mounts the React build with `ctx.HandleStatic("/app", webassets.Dist())`.
- `web/` is a Vite, React, and Tailwind SPA that uses `@octarq/plugin-sdk`. Production assets live in `web/dist` and are embedded into the Go binary by `web/embed.go`.
- `octarq.yaml` configures code generation. `Dockerfile` builds a distroless image with both the Go server and the embedded UI.

The generated module requires the published `github.com/octarq-org/octarq/server` module. Use `--octarq-version` to pin another released version.

## Develop

```bash
octarq dev
```

`octarq dev` checks for `air`, `pnpm`, and `octarq.yaml` before starting anything. It runs the Go server through Air, starts Vite for the app UI, proxies the `/app` static mount to Vite through `OCTARQ_DEV_MOUNT_PROXY`, and reruns `octarq codegen` when Go files under `cmd/` or `modules/`, or `octarq.yaml`, change.

- Backend and embedded application: `http://localhost:8680/admin/` and `http://localhost:8680/app/`
- Vite HMR: `http://localhost:5173/app/`
- Flags: `--dir`, `--port`, `--web-port`

## Type-safe API client

`octarq codegen` reads the application OpenAPI document and writes typed TypeScript into `web/src/api/generated`:

- `types.ts` and `schemas.ts` contain request and response types plus Zod validators.
- `client.ts` contains a typed fetch client and `OctarqApiError`.
- `hooks.ts` contains TanStack Query `useQuery` and `useMutation` hooks named after each operation.

Configure it through `octarq.yaml` or flags:

```bash
octarq codegen --spec openapi.json --out web/src/api/generated
octarq codegen --config octarq.yaml
```

Each plugin endpoint registered through `plugin.RegisterEndpoint` gets an `operationId` equal to its endpoint `Name`, so names such as `tickets_list` become `useTicketsList`.

## Declarative resources

`server/resource` turns one `resource.Schema` into a tenant-scoped table plus list, get, create, update, delete, bulk, schema, and custom action endpoints. Register the plugin from the composition root:

```go
plugins := []plugin.Plugin{
    resource.NewPlugin("crm", resource.Schema{
        Slug:  "tickets",
        Label: "Ticket",
        Fields: []resource.Field{
            {Name: "subject", Type: "string", Required: true},
            {Name: "status", Type: "string", Options: []string{"open", "resolved"}},
            {Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
        },
        Actions: []resource.Action{
            {
                Name:      "close",
                Label:     "Close",
                Variant:   "outline",
                ExposeMCP: true,
                Handler: func(ctx context.Context, ac resource.ActionContext) (any, error) {
                    if _, err := ac.UpdateRecord(map[string]any{"status": "resolved"}); err != nil {
                        return nil, err
                    }
                    return map[string]any{"status": "resolved"}, nil
                },
            },
        },
    }),
}
```

Resources include filters (`eq`, `ne`, `in` up to 100 values, `gte`, `lte`, `contains`, `startsWith`, plus tenant-scoped built-in `id` filtering with `eq`/`ne`/`in`), sorting, search, tenant-validated single and multi-select (`Relation.Many`) relations, advanced field types (`file`, `rich-text`, `email`, `url`, `date`, `time`, `decimal`, `color`, `tags`, `multiselect`), custom actions (`POST /api/resources/<slug>/actions/<name>`), role checks (actions default to `WriteRoles` and destructive variants require approval), audit logs (`resource.<slug>.<verb>` and `resource.<slug>.action.<name>`), and MCP tools. `file` fields store workspace-scoped file IDs uploaded via `POST /api/files/upload` (`FormData` field `file`) and verified against `models.File` (`owner_id = OrgID`) on every write path; `rich-text` fields are sanitized server-side with an allowlist HTML sanitizer (stripping scripts, styles, event handlers, and unsafe `href` schemes, adding `rel="noopener noreferrer"` on allowed links, and rejecting empty sanitized values when `Required`). `email`, `url`, `date`, `time`, `decimal`, and `color` are string-backed (`ontology.TypeString`) with server-side validation and canonicalization across create, update, bulk update, and action `UpdateRecord`, supporting `Default`, `Unique`, `Indexed`, `Filterable`, `Sortable`, and `SearchFields` while forbidding `Options` and `Relation`. `tags` (trimmed, unique, max 32 tags, max 50 runes each), `multiselect` (unique values strictly matching declared `Options`), and `Relation.Many` (unique tenant-verified target record IDs) store validated JSON arrays as `ontology.TypeJSON` and, like `file` and `rich-text`, forbid `Default`, `Unique`, `Indexed`, and `SearchFields`, forcing `Filterable`/`Sortable` off. All single and many relation writes verify referenced IDs exist in the current workspace's target table and reject missing or cross-workspace IDs with `422`. On the frontend, render a resource with:

```tsx
import { ResourcePage } from "@octarq/plugin-sdk";

export function Customers() {
  return <ResourcePage resource="customers" title="Customers" />;
}
```

Resources also support transactional lifecycle hooks (`Schema.Hooks`: `BeforeCreate`, `AfterCreate`, `BeforeUpdate`, `AfterUpdate`, `BeforeDelete`, `AfterDelete`, omitted from public schema JSON) and automatic post-commit domain events (`resource.<slug>.created`, `resource.<slug>.updated`, `resource.<slug>.deleted`, and `resource.<slug>.action.<name>`). Hook errors roll back the write and audit row (including per-record atomic rollbacks on bulk operations) and suppress events. Mounted resources automatically register these event definitions on `Host.Events()` so they appear in `/api/webhooks/events` and stream over SSE (`GET /api/realtime/stream?events=<name>`).

See [server/resource/README.md](../server/resource/README.md) for the schema reference.

## Migrations and seed data

Plugins can implement `plugin.Migrator` with module-prefixed migration IDs. Startup applies pending migrations and writes a pre-migration backup before changing an existing database. Irreversible migrations are never applied automatically.

```bash
./server db migrate status
./server db migrate up --dry-run
./server db migrate up
./server db migrate up --allow-irreversible
./server db seed
```

Any plugin can implement `plugin.Seeder` to seed demonstration or end-to-end data. Seeders run in one transaction after the schema is current. See [docs/UPGRADING.md](UPGRADING.md) and [server/plugin/SPEC.md](../server/plugin/SPEC.md).

## Testing an application

`server/testkit` provides an in-memory SQLite environment, tenant contexts, and helpers for asserting role and cross-tenant denials:

```go
env := testkit.New(t)
env.AutoMigrate(&Widget{})
rec := env.DoJSON(handler, testkit.Actor{OrgID: 1, UserID: 7, Role: "member"}, http.MethodGet, "/api/resources/widgets", nil)
env.AssertRoleDenied(t, handler, actor, http.MethodPost, "/api/resources/widgets", body)
env.AssertCrossTenantDenied(t, handler, actor, http.MethodGet, "/api/resources/widgets/get?id=1", nil)
```

Frontend tests use `TestHarness` and `mockPluginApi` from `@octarq/plugin-sdk/testing`. See [server/testkit/README.md](../server/testkit/README.md).

## SaaS building blocks

- **Tenancy and permissions**: every request carries an organization context. Use `plugin.TenantDB` or `resource` for scoped data and `EndpointSpec.RequireRole` for role gates.
- **Quotas, tiers, and usage**: check `plugin.ServiceQuotaChecker` (`quota.checker`) via `plugin.CheckQuota` before expensive work (fail-closed with `plugin.ErrQuotaUnavailable` unless a `quota.checker` service is registered), record usage through the usage service, and gate plan-only endpoints with `EndpointSpec.Tier` plus `app.WithHTTPTierGate` (which fails closed with `402` unless a host gate allows the request using `plugin.OrgIDFromContext(ctx)`). Standalone apps pass `boot.Options.HTTPTierGate` and `boot.Options.MCPTierGate` to `boot.Run` instead of calling `WithHTTPTierGate` directly; a nil HTTP gate stays fail-closed with `402`.
- **Billing contracts**: spend and model pricing interfaces live in `octarq-plugins/contracts`.
- **Approvals and audit**: destructive endpoints declare `RequireApproval: true` and are enforced on both HTTP and MCP (fail-closed with `503` when no `plugin.ServiceApprovalGate` is registered). Calling without a token returns `409` (`APPROVAL_REQUIRED` on MCP) and records a pending row in `approval_requests` (`pending | approved | denied | consumed | cancelled | revoked`). The builtin `approval` plugin (`server/plugins/approval`) exposes `GET /api/approvals`, `POST /api/approvals/{id}/approve` (returning a single-use token stored only as a SHA-256 hash), `POST /api/approvals/{id}/deny`, `POST /api/approvals/{id}/revoke` for workspace `owner`/`admin` roles, and `POST /api/approvals/{id}/cancel` for the requester or workspace `owner`/`admin` roles. Four-eyes enforcement blocks requesters from approving or denying their own requests (`403 APPROVAL_SELF_APPROVAL`). Callers retry with `X-Octarq-Approval-Token` (HTTP) or `_meta["octarq/approvalToken"]` (MCP), and invalid, expired, revoked, or reused tokens fail with `403`. Workspace owners and admins review requests in the dashboard at Settings → Approvals (`/settings/approvals`), including each request's canonical input JSON, cancel/revoke controls, and the one-time token shown after approval. The AI agent harness also routes approval-gated tools through `plugin.ServiceApprovalProposer`, and resource mutations write `models.AuditLog` rows.
- **Realtime**: call `ctx.Realtime().Publish(orgID, topic, payload)` and subscribe on the client with `useRealtimeEvent({ topic, onEvent })`. With `OCTARQ_REDIS_URL` configured, events bridge across replicas; without it they stay in-process.
- **Public pages and portals**: plugins mount independent SPAs with `ctx.HandleStatic("/portal", fs)` and provide a tenant root page with `ctx.HandleRoot(handler)`. Workspace branding is read with `useWorkspaceBrand()` and applied with `brandAccentStyle()`.
- **Authentication extensions**: register an auth method with `plugin.RegisterAuthMethod` and issue sessions through `ctx.LoginVerified` after verifying your own credential.

See [docs/B2B-SAAS.md](B2B-SAAS.md) for a walkthrough of these contracts.

## Reference applications

- [examples/helpdesk-saas](../examples/helpdesk-saas): ticket desk with customers, tickets, messages, a custom console endpoint, embedded React UI, and Kubernetes manifests.
- [examples/agent-ops](../examples/agent-ops): agent operations console with agents, runs, approvals, a usage ledger, and the same deployment path.
- [examples/b2b-saas](../examples/b2b-saas): multi-tenant B2B agency console with customers, projects, contracts, and invoices exercising advanced resource fields, `Relation.Many`, four-eyes destructive approvals, realtime SSE events, and MCP.

All reference apps build from the repository root:

```bash
docker build -f examples/helpdesk-saas/Dockerfile -t helpdesk-saas:v1.0.0 .
```

## Stability and production

- [docs/API-STABILITY.md](API-STABILITY.md): SemVer policy and frozen Go and TypeScript API baselines.
- [docs/UPGRADING.md](UPGRADING.md): migration, backup, rollback, and upgrade verification.
- `octarq doctor --live`: checks secrets, cookies, CORS, backups, TLS proxy settings, database connectivity, and Redis health.
- `scripts/verify-upgrade.sh`: automated upgrade and rollback drill for an existing installation.
