# Helpdesk SaaS

Official Octarq reference application for building a multi-tenant AI-native B2B SaaS on Octarq.

## What it shows

- Declarative resources defined once with `server/resource`: tenant-scoped tables, HTTP CRUD, MCP tools, audit rows, RBAC, and schema metadata.
- A standalone application composition root in `cmd/server/main.go` using `server/boot`.
- A React SPA served at `/app/` with `@octarq/plugin-sdk` `ResourcePage`.
- Production packaging with a multi-stage Dockerfile and Kubernetes manifests in `k8s/`.

## Run locally

```bash
go mod tidy
go run ./cmd/server db migrate status
go run ./cmd/server db migrate up
OCTARQ_ADMIN_PASSWORD=change-me OCTARQ_SECRET_KEY=0123456789abcdef0123456789abcdef go run ./cmd/server
```

Sign in at `http://localhost:8080/admin/` and open the application shell at `http://localhost:8080/app/`. Start the MCP server with `go run ./cmd/server mcp`.

## Develop with hot reload

```bash
octarq dev
```

`octarq dev` runs Air, Vite, and regenerates the OpenAPI client when Go modules or `octarq.yaml` change.

## Build and deploy

From the repository root:

```bash
docker build -f examples/helpdesk-saas/Dockerfile -t helpdesk-saas:v1.0.0 .
kubectl apply -f examples/helpdesk-saas/k8s/
```

Create the `helpdesk-saas-env` Secret with `database-dsn`, `secret-key`, `admin-password`, and `redis-url` keys before applying the manifests. Two replicas share sessions and realtime events through Redis, and the deployment defaults to PostgreSQL.

## Resource model

Customers, tickets, and messages are declared in `cmd/server/main.go`. Each resource exposes `/api/resources/<slug>` HTTP endpoints and matching MCP tools, and destructive calls require approval.

