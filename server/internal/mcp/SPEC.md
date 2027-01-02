# Module Specification: Model Context Protocol Provider (`server/internal/mcp`)

## 1. Architectural Overview & Role
The `internal/mcp` package implements Octarq's Model Context Protocol (MCP) provider. It serves LLM agent integrations via two distinct transport lifecycles:
1. **Local CLI Transport (`octarq mcp`)**: Runs over stdio for the single local machine operator, scoped to bootstrap workspace `stdioOrgID = 1`.
2. **Networked Remote Transports (HTTP / SSE)**: Multi-tenant server instances constructed per connection via `NewNetworkedServerInstance`.

### Key Responsibilities & Invariants:
- **Tenant Scope Enforcement**: All tool and resource calls are strictly bound to a tenant org ID via `plugin.OrgIDFromContext(ctx)`. Absent workspace IDs in networked context immediately fail with `errNoOrgInContext` ("no workspace in this request").
- **Zero General-Purpose Raw-SQL Invariant**: General raw SELECT queries are deliberately forbidden. Raw queries cannot safely enforce `owner_id` predicates across join boundaries or tables lacking tenant columns (`emails`).
- **Networked Mount Isolation**: Plugins are mounted once at bootstrap. Networked MCP instances **never re-mount plugins**; re-mounting per connection would overwrite process-wide resolvers and leak cross-tenant context.
- **Tier-Gated Tools**: A plugin declares the license tier its MCP tools require with `MCPTier()`; an `EndpointSpec` declares it with `Tier`. The composition consults the injected `plugin.TierGate` and never registers a tool whose tier the instance does not cover. An empty tier is free and always registered. HTTP applies the same declaration: `RegisterHTTP` publishes it as `plugin.MetadataTier`, which the platform gate reads.
- **Stdio Mount Contract**: `NewServerInstance` mounts plugins with no HTTP surface: `ctx.Huma` is nil, the mux is nil, and `ctx.Guard` is nil, because this transport serves no HTTP. Plugins **must skip HTTP registration** when that surface is absent, and keep their MCP tool registration (`RegisterMCP`) unconditional. A plugin that registers routes unconditionally panics the stdio server at startup.
- **Resource Ownership**: Core registers no business resources. Each plugin publishes its own resources through `RegisterMCP`; resource URIs, payload shapes, and subscriptions belong to that plugin.
- **Binary Embedding Guarantee**: Co-located at `server/internal/mcp/SPEC.md`. Strictly excluded from binary embedding.

---

## 2. Go API & Interface Contracts

### 2.1 Constructors
```go
// Single-operator stdio construction (mounts plugins locally). gate is the
// operator's tier judge; nil means this build has no tier model.
func NewServerInstance(gdb *gorm.DB, orgID uint, plugins []plugin.Plugin, gate plugin.TierGate) *mcp.Server

// Multi-tenant networked construction (consumes shared registry, does NOT re-mount)
func NewNetworkedServerInstance(gdb *gorm.DB, orgID uint, plugins []plugin.Plugin, lookup func(string) (any, bool)) *mcp.Server

// CLI stdio runner
func Run(ctx context.Context) error
func RunWithPlugins(ctx context.Context, plugins []plugin.Plugin, gate plugin.TierGate) error
```

### 2.2 Plugin Capability Assertion
Plugins offering custom MCP tools implement `plugin.MCPProvider`:
```go
type MCPProvider interface {
    RegisterMCP(srv *mcp.Server)
}
```

---

## 3. Resource Ownership

Core advertises no business resources and runs no SQL against business tables. Plugins own their resources:

- A plugin registers resources and templates inside `RegisterMCP(srv)`.
- A plugin declares exportable data with `plugin.MCPExporter` under `plugin.MCPExportServiceName(resource)`.
- `octarq_infra__export_data` resolves one resource by that service name. For `all` and `zip_url` it builds the summary from `plugin.ExportFunc` registrations (`plugin.ExportServiceName(pluginName)`) without naming any business table.

Absence of plugins is not an error for `all`; the summary stays empty and no counts are invented.

---

## 4. Multi-Tenant Safety & Fail-Closed Guardrails

1. **Resolver Precedence**:
   - Primary: `plugin.OrgIDFromContext(ctx)` (extracted from authenticated API token).
   - Fallback: Instance `server.orgID` (valid only for Stdio operator).
   - Fail-Closed: If resolved `orgID == 0`, tool execution is aborted with `errNoOrgInContext`.
2. **Subscription Isolation**:
   - `subscriptionTracker` maintains thread-safe sets of active watcher URIs.
   - Resource updates are published strictly to subscribed sessions watching exact tenant URIs.
3. **Agent Service Account Tool Whitelist (Fail-Closed)**:
   - When an authenticated request arrives with an Agent service account token (`auth.IsAgentFromContext(ctx) == true`), tool invocation is strictly checked against the token's allowed tools (`auth.AllowedToolsFromContext(ctx)`).
   - If the requested tool name is not present in the whitelist, the execution is immediately rejected with a 403 `FORBIDDEN_AGENT_TOOL_DISALLOWED` AgentError and logged with `slog.Warn`. The underlying tool handler is never called.
   - Non-agent tokens (`IsAgent == false`) bypass this whitelist check and are governed by standard role-based access control.
4. **Destructive Tool Approval Gate (Fail-Closed)**:
   - After mounting plugins in `buildServerInstance`, Core resolves `plugin.ApprovalGate` (`plugin.ServiceApprovalGate`) from the service lookup/registry (for both stdio and networked instances) and attaches an `mcp.Server.AddReceivingMiddleware` wrapper that injects `plugin.WithApprovalGate` into the request context.
   - Endpoints marked `RequireApproval: true` read the single-use approval token from `req.Params.Meta["octarq/approvalToken"]` (`plugin.MCPApprovalTokenMetaKey`) and call `plugin.CheckApproval` before executing the handler.
   - Missing gate fails closed with `503 APPROVAL_UNAVAILABLE`; missing token creates or reuses a pending `approval_requests` row and returns `409 APPROVAL_REQUIRED`; invalid, expired, mismatched, revoked, or already-consumed tokens return `403 APPROVAL_INVALID`. Workspace owners/admins (other than the requester, under four-eyes enforcement) approve or deny requests via HTTP (`GET /api/approvals`, `POST /api/approvals/{id}/approve`, `POST /api/approvals/{id}/deny`), requesters or owners/admins can cancel pending requests (`POST /api/approvals/{id}/cancel`), owners/admins can revoke unexpired approved requests (`POST /api/approvals/{id}/revoke`), and valid tokens are atomically marked `consumed` on first use.
