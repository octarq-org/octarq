# Module Engineering Specification: `server/plugin`

## 1. Scope & System Role

`server/plugin` defines the public, compile-time SPI (Service Provider Interface) contract that all official and third-party extensions implement to extend Octarq without modifying core files.

Key responsibilities:
- **Plugin Lifecycle Orchestration**: Models declaration, atomic database migration, synchronous mounting, and asynchronous daemon startup.
- **Service Registry**: Inter-plugin decoupled service provision and dependency lookup via type-safe generics (`LookupAs[T]`).
- **Context Capability Injection**: Controlled, tenant-aware access to database, routing (`Huma`), authentication, notification, audit, and storage.
- **Event Bus (`TypedBus`)**: In-memory strongly-typed publish/subscribe messaging with panic recovery and operational logging.
- **Documentation Contract (`HelpDocsFS`)**: Declarative in-app documentation provider conventions.

---

## 2. Plugin Lifecycle State Machine

```mermaid
stateDiagram-v2
    [*] --> Discovered: Binary / Package Initialization
    Discovered --> Registered: app.Use(Plugin)
    Registered --> Migrated: app.Run() gathers Models() & AutoMigrates Union
    Migrated --> Mounted: Plugin.Mount(ctx) in Registration Order
    Mounted --> Started: Plugin.Start(ctx) in Dedicated Goroutines
    Started --> Running: Serving HTTP, MCP Tools & Background Queues
    Running --> Stopped: Graceful Shutdown (SIGINT/SIGTERM)
    Stopped --> [*]
```

### 2.1 Lifecycle Constraints
1. **AutoMigrate Isolation**: Plugins must NEVER invoke `db.AutoMigrate()` directly. All models are returned by `Models()` and migrated atomically by `app.Run()` after registration finishes.
2. **Mount Phase Execution**: `Mount(ctx)` runs strictly once on a single goroutine in `app.Use()` order. `ctx.Provide()` is valid only during `Mount`. Duplicate service registration is a startup fatal error (**Fail-Closed**).
3. **Start Phase Execution**: Plugins implementing `Starter` have their `Start(ctx)` methods spawned in isolated goroutines after all plugins have successfully mounted.
4. **Compile-Time Assertions**: Every plugin must include compile-time assertions for all implemented interfaces:
   ```go
   var (
       _ plugin.Plugin                = (*Plugin)(nil)
       _ plugin.Starter               = (*Plugin)(nil)
       _ plugin.MenuProvider          = (*Plugin)(nil)
       _ plugin.EncryptedDataReporter = (*Plugin)(nil)
   )
   ```
5. **Encrypted Data Reporting**: A plugin that stores ciphertext only the envelope DEK can read implements `EncryptedDataReporter`. The app asks `HasEncryptedData()` after Mount when the boot had to generate a fresh DEK, and stops the boot if the answer is `true`: the key that sealed those values is gone, and serving would fail on every later read. Table names, columns, and queries stay inside the plugin.

### 2.2 Plugin Migration Contract

A plugin that needs a one-time data change returns an ordered `[]plugin.Migration` from `Migrations()`. Core plugins, application modules, and third-party plugins all use the same contract. Each entry has an `ID` of the form `<plugin.Name()>/<lowercase-slug>`, an `Up(ctx, tx)` function, and an optional `Irreversible` marker. The app runs pending entries in plugin registration order, inside one transaction per entry, and records the full ID in `plugin_migrations`.

- A migration ID must carry the plugin name as its prefix. Invalid, duplicate, or empty IDs fail startup before any migration runs.
- A recorded ID that the current build no longer declares fails startup when that plugin is present. Rows for plugins absent from this build are ignored, so their data and history stay.
- Migrations run after core schema migration, after the pre-migration backup (`backups/octarq-premigrate-*.db` or `.sql` when the database already has user tables), and before plugins mount. A failing migration rolls back its transaction and stops startup.
- Migrations marked `Irreversible: true` refuse to run unless the operator passes `--allow-irreversible` to `db migrate up`. Startup never passes that flag, so irreversible migrations stay in the operator's hands.
- Schema is never migrated from HTTP handlers, cron jobs, or background goroutines. Use `octarq db migrate status` to inspect the pending plan and `octarq db migrate up` to apply it. Standalone applications expose the same commands through their own server binary (`./<app> db migrate status|up`).
- `db migrate status` lists applied and pending migrations with `[irreversible]` markers and fails closed when the database is newer than the binary.
- `db migrate up --dry-run` prints the schema upgrade and pending migrations without writing to the database or creating a backup.
- A plugin that provides demo or end-to-end data implements `plugin.Seeder` (`Seed(ctx, tx) error`). `octarq db seed` refuses to run until the schema and plugin migrations are current, runs every seeder in plugin registration order inside one transaction, rolls back when any seeder fails, and prints one `seeded <plugin>` line per plugin. Seeders must be idempotent because the command may run repeatedly.

---

## 3. Capability Architecture & Service Registry

### 3.1 Service Registration & Resolution
- **Provider**: Calls `ctx.Provide("<pluginName>.<service>", serviceImpl)` during `Mount()`.
- **Consumer**: Calls `plugin.LookupAs[Interface](ctx, "<pluginName>.<service>")`.
- **Resolution Timing**: Because registration order is an application wiring detail, cross-plugin service lookups must resolve lazily in `Start()` or on a per-request basis.

### 3.2 Context & Multi-Tenant Boundary
- All tenant database interactions must obtain a tenant-isolated handle via `tenantsql.TenantDB(ctx.DB, orgID)` or context-derived helper `ctx.TenantDB(orgID)`.
- Context propagation:
  - `WithOrgID(ctx, orgID)` & `OrgIDFromContext(ctx)`
  - `WithUserID(ctx, uid)` & `UserIDFromContext(ctx)`
- HTTP tier gating (`EndpointSpec.Tier`, `MetadataTier`, `HTTPTierGate`):
  - Endpoints declaring a non-empty `EndpointSpec.Tier` publish `Metadata[MetadataTier]` on the Huma operation.
  - Core HTTP evaluates `HTTPTierGate` (`func(ctx context.Context, requiredTier string) bool`) after auth middleware populates the request context; gates read the active workspace via `plugin.OrgIDFromContext(ctx)`. Without a configured gate, tiered HTTP routes fail closed with `402`.
- Quota enforcement (`ServiceQuotaChecker`, `QuotaChecker`, `CheckQuota`):
  - `plugin.CheckQuota(ctx, rctx, orgID, metric, n)` resolves `plugin.ServiceQuotaChecker` (`quota.checker`) on every call and is **fail-closed**: when `ctx` is nil, the lookup fails, or the resolved checker is nil (including a typed nil), `CheckQuota` returns `plugin.ErrQuotaUnavailable`. Otherwise it returns the checker's error unchanged.
- Approval enforcement (`ServiceApprovalGate`, `ApprovalGate`, `CheckApproval`, `EndpointSpec.RequireApproval`):
  - `EndpointSpec.RequireApproval` is enforced on both HTTP (`RegisterHTTP`) and MCP (`RegisterMCP`) after authentication and role checks and before the handler runs.
  - `plugin.CheckApproval(ctx, endpoint, method, path, input)` resolves the `ApprovalGate` from context (fail-closed with `plugin.ErrApprovalUnavailable` when absent), marshals `input` to deterministic JSON, hashes it with SHA-256 (lowercase hex), and invokes `gate.Authorize` with `OrgID`, `ActorID`, `Endpoint`, `Method`, `Path`, `InputHash`, and the approval token from context.
  - HTTP callers pass single-use approval tokens in the `X-Octarq-Approval-Token` header (`plugin.ApprovalTokenHeader`). Errors map to `409 Conflict` (`*plugin.ApprovalRequiredError` with `approval required: request <id>`), `403 Forbidden` (`plugin.ErrApprovalTokenInvalid`), `503 Service Unavailable` (`plugin.ErrApprovalUnavailable`), or `500` for other errors.
  - MCP callers pass single-use approval tokens in `_meta["octarq/approvalToken"]` (`plugin.MCPApprovalTokenMetaKey`). Errors map through `plugin.NewAgentError` to `409 APPROVAL_REQUIRED`, `403 APPROVAL_INVALID`, `503 APPROVAL_UNAVAILABLE`, or propagate unchanged.
  - Core ships the builtin `approval` plugin (`server/plugins/approval`), which registers `plugin.ServiceApprovalGate`, stores requests in `approval_requests` with statuses `pending | approved | denied | consumed | cancelled | revoked`, the canonical request input JSON for reviewer inspection, and only SHA-256 token hashes (never raw tokens), enforces four-eyes (requesters cannot approve or deny their own requests, returning `403 APPROVAL_SELF_APPROVAL`), and exposes `GET /api/approvals`, `POST /api/approvals/{id}/approve`, `POST /api/approvals/{id}/deny`, `POST /api/approvals/{id}/revoke` (workspace `owner`/`admin`), and `POST /api/approvals/{id}/cancel` (requester or workspace `owner`/`admin`).
- MCP Tools contributed by plugins must extract `org_id` dynamically from context via `plugin.OrgIDFromContext(ctx)`. Caching `org_id` during `Mount` is strictly forbidden.

### 3.3 Spend and Pricing Contracts (`octarq-plugins/contracts`)

A plugin that runs turns reports to the ledger instead of keeping its own
budget counter. Two ledgers disagree the first time one
of them misses a turn, and the operator's monthly budget is the number that has to
be right.

The contracts live in `github.com/octarq-org/octarq-plugins/contracts`. Core
imports the interfaces but ships no implementation. The plugin that owns spend
registers `contracts.SpendLedger` under `contracts.ServiceSpendLedger`, and the
pricing owner registers `contracts.ModelPricing` under
`contracts.ServiceModelPricing`. The published-harness store registers
`plugin.HarnessSpecProvider` under `plugin.ServiceHarnessSpec`. Consumers resolve
these services through `plugin.LookupServiceAs` on each call, so mount order does
not matter and core never imports the feature plugin.

| Method | Contract |
|---|---|
| `AuthorizeTurn` | Refuses an unknown account, a paused account, an unpriced model, and an exhausted budget. A model without a price is refused because a cost ceiling over it could never trip. |
| `TurnCost` | Returns the price function a plugin's own ceiling uses. It is the same price `RecordSpend` charges, so a turn that stops at its ceiling stops at the number the ledger would have billed. |
| `RecordSpend` | Prices the turn, appends the ledger row, and accrues the account's monthly budget. A runtime turn must carry `TurnID`; a replay is refused with `ErrSpendReplayed`. |
| `ResolveVirtualKey` | Resolves a virtual API key (`sk-octarq-...`) to its spend account authorization (`SpendAccountAuth`). |

- Prices come from `contracts.ModelPricing` (`llmgateway.pricing`). The ledger has no
  price table of its own, so a ceiling and a charge over the same model are the
  same number.
- Every outcome a caller branches on is a `ErrSpend*` sentinel, so a plugin
  never parses a store error message.
- A build with no ledger plugin registered has no ledger: the core handler's
  fail-closed ledger returns `ErrSpendUnavailable` on every call. A turn
  nobody can bill must not start on a zero-cost answer.

---

### 3.4 Realtime Channel

A plugin pushes tenant-scoped progress or state changes to connected browsers through `ctx.Realtime().Publish(orgID, topic, payload)`. The broker validates that `orgID` is non-zero, `topic` matches `^[A-Za-z0-9][A-Za-z0-9._:-]{0,119}$`, and `payload` marshals to JSON; a refused publish returns an error and delivers nothing.

- The topic is the SSE event name. Browsers subscribe with `useRealtimeEvent({ topic, onEvent })` from `@octarq/plugin-sdk`, which opens `/api/realtime/stream?events=<topic>` with credentials and reconnects through `EventSource`.
- The stream is authenticated and filtered to the caller's active workspace, so an event published for one workspace never reaches another workspace's stream.
- Without `OCTARQ_REDIS_URL`, delivery stays inside the process. With `OCTARQ_REDIS_URL`, the broker publishes each event to the `octarq:realtime` Redis channel before local delivery so every replica serves the event to its own streams. A Redis connection, authentication, or publish failure fails closed: the publish returns an error and the event is not delivered locally. Startup fails when the configured Redis URL is invalid or unreachable.
- Core events published through `plugin.PublishEvent` and reactors stay on the in-process bus; only `ctx.Realtime().Publish` traverses Redis.

### 3.5 Public and Portal Layouts

A plugin can own independent public or customer-facing layouts without touching `/admin`:

- `ctx.HandleRoot(handler)` registers the root fallback for tenant-serving hosts. On such hosts `/admin/*` stays closed, `/` and unmatched root paths reach the handler, and `dashboardAllowed` host routing stays unchanged. Only the last registered root handler takes effect; keep root ownership in one plugin per binary.
- `ctx.HandleStatic(prefix, fs)` mounts an SPA or static site at a clean prefix such as `/portal` or `/app`. The prefix must start with `/`, omit any trailing slash, stay unique, and avoid host-reserved prefixes (`/api`, `/auth`, `/admin`, `/status`, `/instance`, `/login`, `/signup`, `/robots.txt`, `/docs`, `/schemas`, OpenAPI documents). The filesystem must contain `index.html`; unmatched paths under the prefix return that index for client-side routing. Invalid mounts fail startup.
- Workspace branding tokens reach every surface through `GET /api/auth/config`, resolved from the signed-in workspace or the request host (`appName`, `logoUrl`, `brandColor`, `brandColor2`). `useWorkspaceBrand` in `@octarq/plugin-sdk` loads those tokens; `brandAccentStyle` turns the two colors into `--primary` and `--accent-violet` CSS variables, and `BrandGlyph` renders the logo or initial.

---

## 4. Failure Modes & Invariant Rules

| Invariant Rule | Violation Behavior | Required Remediation |
|---|---|---|
| **Pre-v1.0 Zero-Fallback** | Silent degradation to unauthenticated or raw DB mode | Reject operation immediately; throw error (**Fail-Closed**). |
| **Duplicate Service Registration** | Overwriting existing service in registry | Startup failure; register error in `Registry.Err()` to block boot. |
| **TypedBus Async Panic** | Silent process termination or swallowed error | Catch via `recover()`, record panic details & stack trace in server logs. |
| **Storage Path Traversal** | Accessing files outside configured base directory | Path clean & prefix check; return `os.ErrPermission` immediately. |
| **HelpDoc Missing Category** | Unknown frontmatter category | Normalize to taxonomy whitelist; log warning fallback to `"start"`. |
