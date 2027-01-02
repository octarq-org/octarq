<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.png">
    <img src="assets/banner-light.png" alt="Octarq" width="620">
  </picture>
</p>

<p align="center">
  <b>Build multi-tenant, AI-native B2B SaaS as one Go binary. Generate typed React clients, declare audited resources, and expose every module as an MCP tool.</b>
</p>

<p align="center">
  <a href="https://github.com/octarq-org/octarq/actions/workflows/ci.yml"><img src="https://github.com/octarq-org/octarq/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/octarq-org/octarq/actions/workflows/ci.yml"><img src="https://img.shields.io/badge/coverage-≥90%25-brightgreen.svg" alt="Coverage: ≥90%"></a>
  <a href="server/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/octarq-org/octarq?filename=server%2Fgo.mod&logo=go&label=Go" alt="Go version"></a>
  <a href="https://pkg.go.dev/github.com/octarq-org/octarq/server"><img src="https://pkg.go.dev/badge/github.com/octarq-org/octarq/server.svg" alt="Go Reference"></a>
  <a href="https://modelcontextprotocol.io"><img src="https://img.shields.io/badge/MCP-enabled-8b5cf6.svg" alt="MCP enabled"></a>
</p>

<p align="center">
  <a href="https://octarq.org">Website</a> ·
  <a href="https://docs.octarq.org">Docs</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#extend-it-write-a-plugin">Write a plugin</a> ·
  <a href="https://github.com/octarq-org/octarq-plugins">Plugins</a> ·
  <a href="README_ZH.md">简体中文</a>
</p>

<p align="center">
  <img src="assets/screenshot-overview.png" alt="Octarq dashboard. The sidebar lists Overview, Inbox, Mail, Links and Abuse Reports." width="880">
</p>

---

## What is Octarq?

Octarq is a **vertical full-stack framework for B2B SaaS and AI-native back-office applications**. It combines the conventions of Laravel, Filament, and PocketBase with a built-in Model Context Protocol server, and ships as a single Go binary with no CGO.

**What the framework provides:**

| Layer | What you get |
| --- | --- |
| App development | `octarq new <app>`, `octarq codegen` for typed TS clients, Zod schemas, and TanStack Query hooks, and `octarq dev` with Air, Vite, and live type refresh |
| Identity and tenancy | Sign-in, passkeys and TOTP, API tokens, workspaces, roles, permissions, signed sessions, and tenant-scoped data access |
| Data | `server/resource` declarative CRUD with HTTP and MCP endpoints, filtering, sorting, search, bulk actions, audit logs, versioned plugin migrations, and transactional seeders |
| Business contracts | Quota and usage checks, approval-gated destructive actions, shared spend and pricing contracts, workspace branding, public portals, and tenant-scoped realtime events over SSE or Redis Pub/Sub |
| Agent | MCP server, per-tool risk levels, approval gates, read-only tenant SQL, and tier gating |
| Platform | Go host SPI, `@octarq/plugin-sdk` for React UI and testing, embedded dashboard, OpenAPI generation, and production diagnostics with `octarq doctor` |

Start with the scaffold, then grow into official plugins or reference applications:

1. **Create an app** — install the CLI, run `octarq new my-saas`, and start `octarq dev`.
2. **Study a reference app** — [examples/helpdesk-saas](examples/helpdesk-saas), [examples/agent-ops](examples/agent-ops), and [examples/b2b-saas](examples/b2b-saas) show multi-tenant resources, four-eyes approvals, realtime events, MCP tools, and Kubernetes packaging.
3. **Add official plugins** — links, mail, DNS, passkey, model gateway, and other modules live in [octarq-plugins](https://github.com/octarq-org/octarq-plugins).

See [docs/APP-DEVELOPERS.md](docs/APP-DEVELOPERS.md) for the application developer guide, [docs/API-STABILITY.md](docs/API-STABILITY.md) for the SemVer contract, [docs/B2B-SAAS.md](docs/B2B-SAAS.md) for SaaS building blocks, and [docs/UPGRADING.md](docs/UPGRADING.md) for upgrade and rollback procedures.

---

## Quick start

### Create a standalone application

```bash
go install github.com/octarq-org/octarq/server@latest
mv "$(go env GOPATH)/bin/server" "$(go env GOPATH)/bin/octarq"
octarq new my-saas
cd my-saas
go mod tidy
(cd web && pnpm install)
octarq dev
```

Open `http://localhost:8680/admin/`, `http://localhost:8680/app/`, and the Vite HMR server at `http://localhost:5173/app/`. The generated app includes a Go composition root, a sample module with an HTTP endpoint and MCP tool, a React SPA embedded into the binary, `octarq.yaml`, and a Dockerfile.

Generate typed API clients after changing endpoints:

```bash
octarq codegen
```

Build and run the single binary:

```bash
cd web && pnpm install && pnpm build
cd .. && go build ./cmd/server
OCTARQ_SECRET_KEY=… OCTARQ_ADMIN_PASSWORD=… ./server
```

Database migrations and seeders are part of the app binary:

```bash
./server db migrate status
./server db migrate up
./server db seed
```

### Evaluate the platform demo

A local demo with the official Links, Mail, and DNS plugins, seed data, and a public demo password:

```bash
git clone https://github.com/octarq-org/octarq && cd octarq
docker compose -f docker-compose.demo.yml up -d --build
deploy/demo/seed.sh
```

Open `http://localhost:18080/admin/` and sign in as `admin` with `octarq-demo-admin`. The demo is for evaluation only: no TLS, no backups, no outbound email. See [deploy/demo/README.md](deploy/demo/README.md).

### Self-host the platform build

Octarq publishes no container image: a useful build carries the plugins you pick, so you build one. The infrastructure-only build:

```bash
docker compose up -d --build
```

Without environment variables, Octarq generates a secret key and an initial `admin` password on first boot. Both live in the `/data` volume. Read the password out of the container:

```bash
docker compose cp octarq:/data/octarq-admin-password.txt .
cat octarq-admin-password.txt
```

Open `http://localhost:8080` and sign in. Or build the binary without Docker:

```bash
make release
OCTARQ_SECRET_KEY=… OCTARQ_ADMIN_PASSWORD=… ./octarq
```

The default build contains infrastructure only. Add business plugins from [octarq-plugins](https://github.com/octarq-org/octarq-plugins) with `OCTARQ_PLUGINS='[...]' make plugin-build`, or write your own module with `octarq plugin new`. A minimal image that copies a finished binary lives in [`deploy/Dockerfile.binary`](deploy/Dockerfile.binary).

---

## Why Octarq

- **One binary, one afternoon.** Build it, run it and extend it. You install no runtime and wire no services. The build has no CGO.
- **Core is infrastructure.** Auth, workspaces, audit log, notifications, webhooks, job queue, MCP — the parts every back office needs, and nothing you would replace.
- **Business features are modules and resources.** Declare a resource once to get HTTP CRUD, MCP tools, audit rows, and a React admin page, or add official plugins from [octarq-plugins](https://github.com/octarq-org/octarq-plugins) at build time.
- **Agent-native by construction.** Every plugin's capabilities reach your AI agent over MCP without extra plumbing.
- **Yours.** Your server, your database, your domain, MIT-licensed.

---

## How it compares

| | Octarq | PocketBase | Supabase | Appwrite | NocoDB |
| --- | --- | --- | --- | --- | --- |
| What runs | one Go binary | one Go binary | hosted platform; Docker stack to self-host | Docker stack | Docker or Node service |
| Back office | built in, and it hosts your business features | admin UI for its collections | SQL editor and dashboards | console for its own services | no-code grids over an SQL database |
| Add a business feature | Go interface + React page, composed into the build | Go or JS hooks | SQL, RLS and Edge Functions | Functions | views and automations |
| AI agent access | built-in MCP server with tenant-scoped tools | add-on | MCP server or client | add-on | add-on |
| Default database | SQLite (Postgres supported) | SQLite | Postgres | MariaDB | your existing SQL database |
| License | MIT | MIT | Apache-2.0 | BSD-3-Clause | AGPL-3.0 |

Octarq is smaller than these projects and gives you less out of the box on purpose: the core is infrastructure, and every business feature is a plugin you can read.

---

## Business plugins

Install these from [octarq-plugins](https://github.com/octarq-org/octarq-plugins):

| Plugin      | What you get                                                                                                                                                                                                                   |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **🔗 Links** | Custom/random slugs, geo/device/OS/language routing, expiration & click limits, expired-URL fallbacks, time-series analytics with bot detection, UTM builder, QR codes, tags (optional MaxMind GeoIP).                         |
| **✉️ Mail**  | Serverless inbound mail via Cloudflare Email Routing (no port 25, no spam daemons), catch-all auto-provisioning, a full client (read/reply/send over your SMTP relays, download raw `.eml`), on-demand AI summaries (BYO key). |
| **🌐 DNS**   | Cloudflare & DNSPod CRUD, subdomain presets for short-link + email auth (MX/SPF/DKIM), native comment/notes mapping.                                                                                                           |
| **🔐 2FA vault** | TOTP codes for shared infrastructure accounts (cloud, registrars, GitHub), encrypted at rest with AES-256-GCM, with an audit trail and MCP tools.                                                                           |
| **🧩 Mail Links** | The "look what a plugin can do" demo: an email arrives, Octarq shortens the first link in it, your agent picks the link up over MCP.                                                                                     |

<p align="center">
  <img src="assets/screenshot-links.png" alt="Links plugin — the short link list with destinations and click counts" width="880">
  <br><br>
  <img src="assets/screenshot-mail.png" alt="Mail plugin — mailbox tabs, folders and the empty inbox of hello@demo.example.com" width="880">
  <br><br>
  <img src="assets/screenshot-domains.png" alt="DNS plugin — domain list with provider tag and link and mail switches" width="880">
</p>

Auth, orgs, audit log, notifications, job queue, webhooks and backups are core, and available to every plugin you write.

---

## Agent-native: your plugin is an MCP tool

Octarq ships a built-in **MCP server** (`octarq mcp` over stdio; SSE and Streamable HTTP on the server at `/api/mcp/sse` and `/api/mcp/stream`) so assistants like Claude Code can read and query your instance. Core exposes `octarq_infra__describe_tenant_schema`, `octarq_infra__query_db_readonly`, `octarq_infra__export_data` and `octarq_infra__notify`. Installed plugins add their own namespaced tools, such as `octarq_network__list_links`. Every tool is scoped to the caller's own workspace with `org_id` isolation; SQL access is SELECT-only with sensitive columns redacted, and duplicate tool registrations fail closed instead of silently overwriting.

A plugin that implements the optional `MCPProvider` interface exposes its own tools to every connected agent. You write the plugin. Your agent drives it.

```
📬 New OTP email arrives ──▶ your 10-line plugin (OnEmail hook)
                              ├─ generates a short link (links service)
                              └─ exposes it as an MCP tool ──▶ Claude Code consumes it
```

<p align="center">
  <img src="assets/octarq-demo.gif" alt="Octarq agent-native demo — drive every plugin over MCP from your terminal" width="720">
</p>

<details>
<summary>Claude Desktop MCP config</summary>

```json
{ "mcpServers": { "octarq": {
  "command": "/path/to/octarq", "args": ["mcp"],
  "env": { "OCTARQ_DB_DSN": "/path/to/octarq.db" }
}}}
```
</details>

---

## Extend it (write a plugin)

A plugin is one repo with two mirror halves, composed **at build time** (like `xcaddy` — pick your plugins, build a binary). The public `plugin` package is the whole contract: nothing else in core is meant to be imported.

```go
// backend: implement a 3-method interface, get DB/auth/audit/DNS/mail/cache for free
func (Plugin) Name() string          { return "hello" }
func (Plugin) Models() []any         { return nil }
func (Plugin) Mount(mux plugin.Mux, ctx *plugin.Context) {
    mux.Handle("GET /api/hello/ping", ctx.Guard(http.HandlerFunc(pong)))
}
```

```ts
// frontend: a React page from the shared SDK — matches the app, a11y for free
export const helloPlugin: UIPlugin = {
  name: "hello",
  routes: [{ path: "/hello", Component: lazy(() => import("./Page")) }],
};
```

- **Never fork, never import `internal/*`** — everything is on `plugin.Context` (DB, Guard, Encrypt, Audit, Notify, SendMail, OnEmail, DNS, cache, geo, webhooks, job queue…), evolved additive-only.
- **Routes auto-gate** (404 when disabled), **plugins talk via a service registry** (no cross-imports), **models auto-migrate**.
- **Compose a custom binary without editing code** — the xcaddy model:
  ```bash
  OCTARQ_PLUGINS='[{"go":"github.com/you/octarq-plugin-foo","npm":"@you/octarq-plugin-foo"}]' make plugin-build
  ```

**Scaffold one in seconds** — `octarq plugin new <name>` writes a buildable Go + web skeleton to start from.

**Official plugins & starter template** → [octarq-plugins](https://github.com/octarq-org/octarq-plugins) (links, mail, DNS, 2FA vault, the agent-native Mail Links demo, and a `_template` to copy) · **Guide** → [Writing a plugin](https://docs.octarq.org/writing-a-plugin/)

*Octarq's own Pro edition is just another set of plugins built against this same public interface — nothing the community can't do.*

---

## Setup guides

- **Email via Cloudflare Worker** — install the mail plugin, deploy [`deploy/cloudflare-email-worker.js`](deploy/cloudflare-email-worker.js), set a catch-all route, enable *Accept email*.
- **GeoIP analytics** — install the links plugin and set `OCTARQ_GEOIP_DB` to a GeoLite2-City `.mmdb` path. Behind a trusted proxy, Octarq also reads the `CF-IPCountry` header. See [`deploy/GEOIP.md`](deploy/GEOIP.md).
- **MCP in Claude Desktop** — point `claude_desktop_config.json` at `octarq mcp` (config above).
- **Backup & restore** — `octarq backup` / `octarq restore` back up the database. Back up the whole `/data` directory (database **plus** the generated `octarq.secret` / `octarq-admin-password.txt` key files), and note Postgres backup needs host-side `pg_dump`. See [Backup & restore](https://docs.octarq.org/backup-restore/).

---

## Development

```bash
make dev                                                  # backend (Air hot reload) + Vite frontend
# or run individually:
(cd server && OCTARQ_SECRET_KEY=dev OCTARQ_ADMIN_PASSWORD=dev-admin-password go run .)
(cd server && go test ./... -race)
```

Contributions welcome — see [CONTRIBUTING.md](CONTRIBUTING.md).

---

## License

[MIT](LICENSE).
