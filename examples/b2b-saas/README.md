# B2B SaaS Reference App (`examples/b2b-saas`)

A multi-tenant B2B agency / account-management reference application built on Octarq. It demonstrates how an application developer composes Octarq's core server, declarative resources, four-eyes approval governance, realtime SSE events, MCP tooling, and an embedded React SPA without modifying Octarq core.

## What This Reference App Shows

- **Declarative resource modeling (`cmd/server/main.go`)**: Four tenant-scoped resources (`customers`, `projects`, `contracts`, `invoices`) registered via `resource.NewPlugin("b2b", ...)` and started with `boot.Run`.
- **Advanced field & relation coverage**: `email`, `url`, `date`, `time`, `decimal`, `tags`, `multiselect`, `rich-text`, `file`, `json`, `timestamp`, single `Relation`, and multi-relation `Relation{Many: true}` (`contracts.project_ids`).
- **Four-eyes destructive approvals**: `invoices.mark_paid` executes immediately, while `invoices.void` sets `Destructive: true` so execution requires an approval ticket approved by a second tenant member (`X-Octarq-Approval-Token`).
- **Custom Go module (`modules/console`)**: Serves the embedded React SPA at `/app`, exposes `GET /api/b2b/summary` (tenant-scoped counts via `TenantDBFor`), and `POST /api/b2b/invoices/{id}/remind` (tenant-verified invoice check + realtime publish on topic `invoices`; fails with `503` when the database or realtime broker is unavailable).
- **Embedded React SPA (`web/`)**: Built with Vite, React, TypeScript, Tailwind CSS, and `@octarq/plugin-sdk` (`ResourcePage`, `useRealtimeEvent`, `PageShell`, `Button`, `I18nProvider`).
- **Audit, Realtime SSE & MCP**: Full integration test suite in `cmd/server/integration_test.go` covering tenant isolation, resource audit rows, approval lifecycle (`approve`, self-approval denial, single-use token, `cancel`, `revoke`), SSE event streaming, and MCP streamable HTTP resource, action, and app tools.

## Resource Model

| Resource | Key Fields | Relations & Actions |
| --- | --- | --- |
| `customers` | `name`, `email` (`email`), `website` (`url`), `status`, `tier`, `tags` (`tags`), `onboarding_time` (`time`), `credit_limit` (`decimal`), `notes` (`text`) | Target of `projects`, `contracts`, `invoices` |
| `projects` | `name`, `customer_id`, `status`, `budget` (`decimal`), `start_date` (`date`), `go_live_time` (`time`), `services` (`multiselect`), `members` (`tags`) | `customer_id` → `customers` |
| `contracts` | `title`, `customer_id`, `project_ids`, `status`, `value` (`decimal`), `billing_frequency`, `signed_date` (`date`), `renewal_time` (`time`), `terms` (`rich-text`), `document_id` (`file`) | `customer_id` → `customers`; `project_ids` (`Many: true`) → `projects` |
| `invoices` | `number` (unique), `customer_id`, `contract_id`, `project_id`, `status`, `amount` (`decimal`), `due_date` (`date`), `line_items` (`json`), `tags` (`tags`), `paid_at` (`timestamp`) | `customer_id` → `customers`; `contract_id` → `contracts`; `project_id` → `projects`; actions: `mark_paid`, `void` (`Destructive: true`) |

## Run Locally

Build the frontend (first time or after UI edits):

```bash
cd examples/b2b-saas/web
pnpm install
pnpm build
```

Start the server:

```bash
cd examples/b2b-saas
export OCTARQ_ADMIN_PASSWORD="change-me-admin-password"
export OCTARQ_SECRET_KEY="$(openssl rand -hex 32)"
go run ./cmd/server
```

Open `http://localhost:8680/app/` for the B2B Console SPA (or `http://localhost:8680/admin/` for the Octarq admin shell).

## Dev Workflow

Run with live reload using the Octarq CLI and `octarq.yaml`:

```bash
cd examples/b2b-saas
octarq dev
```

This runs the Go server via `.air.toml` and the Vite dev server in `web/` with `/app/` proxied from the Go server and `/api` proxied to the backend.

## Four-Eyes Approval Flow & Audit

1. Calling `POST /api/resources/invoices/actions/void` with `{"id": "<invoice_id>"}` and no approval token returns `409 Conflict` (`APPROVAL_REQUIRED`) with an `approval_id`.
2. A second member of the same organization (self-approval returns `403 APPROVAL_SELF_APPROVAL`) approves the request via `POST /api/approvals/{approval_id}/approve` (or in the Octarq UI under **Settings → Approvals**), receiving a single-use `token`.
3. Re-calling `POST /api/resources/invoices/actions/void` with `{"id": "<invoice_id>"}` and header `X-Octarq-Approval-Token: <token>` voids the invoice (`status = "void"`). Reusing the token returns `403`.
4. Pending approvals can be cancelled (`POST /api/approvals/{id}/cancel`), and approved unused tokens can be revoked (`POST /api/approvals/{id}/revoke`).
5. Resource mutations and resource actions write tenant-scoped audit rows (`GET /api/audit`, owner/admin) such as `resource.invoices.action.void`; approval request state is available from `GET /api/approvals`.

## Realtime Invoice Reminders

- `POST /api/b2b/invoices/{id}/remind?note=Follow+up` verifies the invoice belongs to the caller's tenant and publishes an `invoice.reminder` event on topic `invoices` scoped to that tenant.
- Clients subscribe to `GET /api/realtime/stream?events=invoices` (wired in `web/src/App.tsx` via `useRealtimeEvent({ topic: "invoices", onEvent })`). Events are strictly isolated per organization.

## MCP Integration

Stdio MCP server:

```bash
cd examples/b2b-saas
go run ./cmd/server mcp
```

Streamable HTTP MCP endpoint:

```bash
curl -X POST "http://localhost:8680/api/mcp/stream?token=<oct_token>" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"curl","version":"1.0"}}}'
```

## Build & Deploy

Docker (run from repo root so `server` and `packages/plugin-sdk` build contexts are available):

```bash
docker build -f examples/b2b-saas/Dockerfile -t b2b-saas:latest .
```

Kubernetes manifests are provided in `k8s/deployment.yaml` and `k8s/service.yaml`:

```bash
kubectl apply -f examples/b2b-saas/k8s/
```

## Tests

Backend unit and full SQLite/HTTP/SSE/MCP integration tests:

```bash
cd examples/b2b-saas
go test -race ./...
```

Frontend unit tests and typecheck/build:

```bash
cd examples/b2b-saas/web
pnpm install --frozen-lockfile
pnpm test
pnpm build
```
