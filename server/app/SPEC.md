# Module Specification: App Composition Root (`server/app`)

## 1. Architectural Overview & Role
`server/app` is the public composition root of Octarq (Core-as-Library). It orchestrates configuration, database connections, cryptographic envelopes, authentication, background task queues, telemetry, cron schedulers, health collectors, and the unified HTTP / MCP servers.
It defines and provisions the Host SPI (`plugin.Host`) that enables external extensions and Pro modules to mount into Octarq without forking.

- **Package**: `app` (`server/app`)
- **Key Responsibilities**:
  - Composition root: `New()` opens configuration and database without migrating; `Run()` and `RunMCP()` execute unified migrations and launch runtimes.
  - Preflight validations: verifies no name collisions (`preflightNameCollisions`), missing dependencies (`preflightDependencies`), or table conflicts (`preflightTableCollisions`) prior to execution.
  - Unified plugin context creation (`buildPluginContext`): injects `plugin.Host`, `TenantDB`, `Guard`, `Cache`, `Crypto`, `EventSpine`, and logging into every mounted plugin.
  - Fail-closed route gating (`pluginGate`, `gatedMux`, `gatedAPI`): returns 404 Fail-Closed when a tenant workspace does not have an optional plugin enabled.
  - MCP Server lifecycle (`RunMCP`): provisions the same plugin dependencies over standard I/O for AI agent tooling.
- **Entitlement Tier**: Core OSS Infrastructure.
- **Binary Embedding Guarantee**: Co-located at `server/app/SPEC.md`. Strictly excluded from binary embedding.

---

## 2. Exact Go Types, Structs & Interface Assertions

### 2.1 Host SPI Implementations (`server/app/host_runtime.go` & `server/app/host_services.go`)
```go
var _ plugin.Host = (*hostRuntime)(nil)
var _ plugin.HostSession = (*hostSession)(nil)
var _ plugin.CryptoVault = (*hostCryptoVault)(nil)
var _ plugin.CryptoVault = (*hostSubjectVault)(nil)
var _ plugin.SettingsStore = (*hostSettingsStore)(nil)
var _ plugin.EventSpine = (*hostEventSpine)(nil)
```

### 2.2 Core Structures
- **App**:
  ```go
  type App struct {
      cfg             *config.Config
      gdb             *gorm.DB
      cipher          *crypto.Cipher
      auth            *auth.Manager
      geo             *geo.Resolver
      plugins         []plugin.Plugin
      services        *plugin.Registry
      healthCollector atomic.Pointer[monitor.Collector]
      webFS           fs.FS
      telemetry       *telemetry.Telemetry
      mcpTierGate     plugin.TierGate
      httpTierGate    plugin.HTTPTierGate
  }
  ```

- **Tier Gates (`WithHTTPTierGate`, `WithMCPTierGate`)**:
  - `WithHTTPTierGate(g plugin.HTTPTierGate) *App` installs the host callback evaluated by Core's Huma tier middleware after authentication. Callers read the authenticated workspace via `plugin.OrgIDFromContext(ctx)`. Tiered operations (`Metadata[plugin.MetadataTier]` non-empty) fail closed with HTTP `402 Payment Required` when no gate is configured or the gate returns `false`.
  - `WithMCPTierGate(g plugin.TierGate) *App` filters MCP tool registration by tier.
- **HTTP Approval Gate Middleware (`installHTTPApprovalGate`)**:
  - Registered on Huma immediately after authentication and tier-gate middleware.
  - Resolves `plugin.ApprovalGate` from `a.services` via `plugin.ServiceApprovalGate` (`approval.gate`), attaches `plugin.WithApprovalGate` when found, and extracts `X-Octarq-Approval-Token` (`plugin.ApprovalTokenHeader`) via `plugin.WithApprovalToken`.
  - Non-`RequireApproval` endpoints are unaffected when no approval gate is registered; `RequireApproval` endpoints fail closed with `503 Service Unavailable` without a gate, `409 Conflict` when a pending request is created or reused, and `403 Forbidden` when a token is invalid, expired, mismatched, or already consumed.
  - `builtin.Default()` includes the Core `approval` plugin (`server/plugins/approval`), which provides `ServiceApprovalGate`, persists `approval_requests` (`pending | approved | denied | consumed | cancelled | revoked`), enforces four-eyes (requesters cannot approve or deny their own requests, returning `403 APPROVAL_SELF_APPROVAL`), and exposes `GET /api/approvals`, `POST /api/approvals/{id}/approve`, `POST /api/approvals/{id}/deny`, `POST /api/approvals/{id}/cancel`, and `POST /api/approvals/{id}/revoke`.

---

## 3. Lifecycle & State Machine

1. **Instantiation (`New`)**:
   - Loads environment and file configuration.
   - Opens SQL database connection (`db.Open`).
   - Configures AES-GCM cipher and decryptor hooks.
   - Initializes GeoIP resolver and OpenTelemetry tracing.
2. **Registration (`Use`)**:
   - Registers external plugins into `a.plugins`.
3. **Execution (`Run` / `RunMCP`)**:
   - Preflight collision and dependency validation.
   - Schema AutoMigrate pass with both core models and all plugin models.
   - Ordered core migrations run next (`db.ApplyCoreMigrations`). AutoMigrate is the version 1 baseline; data migrations from version 2 onward run once and record their version.
   - Pending plugin migrations run in registration order (`db.ApplyPluginMigrations`), one transaction per migration, then the core schema version is recorded.
   - The pre-migration backup is taken when the recorded core version is older or a plugin migration is pending.
   - Cipher envelope mode activation (`EnableEnvelope`).
   - Unified plugin context construction (`buildPluginContext`).
   - Route and huma API registration through `routeRegistry` conflict checking.
   - Reactor startup (`eventbus.StartReactors`).
   - HTTP server bind and graceful shutdown handling.

---

## 4. Fail-Closed Invariants & Non-Functional Requirements

- **Hard Line Ceiling**: Every production and test file in `app/` strictly < 500 LOC.
- **Fail-Closed Gate**: Plugin routes return HTTP 404 immediately when disabled for the target workspace.
- **Table Collision Fail-Closed**: Any two plugins claiming the same GORM table fail startup immediately.
- **Route Collision Fail-Closed**: Any overlapping route registrations fail startup immediately.
- **Webhook Listener Isolation**: When `OCTARQ_WEBHOOK_LISTEN` is set, a dedicated HTTP listener starts. It only accepts `POST /api/connectors/webhook` and `GET /api/health`. All other paths return HTTP 404 Fail-Closed.
- **Webhook Listener Conflict Guard**: Startup fails immediately if `OCTARQ_WEBHOOK_LISTEN` equals `OCTARQ_LISTEN`, specifies an invalid address, or encounters an occupied port.
- **Dual-Serving Continuity**: The primary listener continues to serve webhook routes to preserve existing deployments without disruption.
- **Concurrency Safety**: Verified with `-race` across entire test suite.
