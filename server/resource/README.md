# Resources

`github.com/octarq-org/octarq/server/resource` turns one schema into a tenant-scoped table, HTTP API, MCP tools, audit rows, and the metadata an admin UI renders.

## Define a resource

```go
plugin := resource.NewPlugin("crm", resource.Schema{
    Slug:        "customers",
    Label:       "Customer",
    PluralLabel: "Customers",
    Fields: []resource.Field{
        {Name: "name", Type: "string", Required: true, ListColumn: true},
        {Name: "email", Type: "string", ListColumn: true},
        {Name: "status", Type: "string", Default: ptr("active"), Options: []string{"active", "archived"}, ListColumn: true, Filterable: true},
        {Name: "seats", Type: "integer", Sortable: true},
    },
    SearchFields: []string{"name", "email"},
})
```

Add `plugin` to `boot.Options.Plugins` or pass the schema to `resource.Register(ctx, owner, schemas...)` from another plugin's `Mount`. `Models()` returns the bookkeeping model the app migrates before mount; the resource applies its own tables through `ontology.Apply`.

## Generated endpoints

Every resource exposes these routes and matching MCP tools:

| Route | Method | Purpose |
| --- | --- | --- |
| `/api/resources/<slug>` | `GET` | List with `page`, `pageSize`, `sort`, `filter`, and `q` |
| `/api/resources/<slug>` | `POST` | Create a record |
| `/api/resources/<slug>` | `PATCH` | Update a record by `id` |
| `/api/resources/<slug>/get?id=` | `GET` | Read one record |
| `/api/resources/<slug>/delete?id=` | `DELETE` | Delete one record |
| `/api/resources/<slug>/bulk` | `POST` | Bulk `delete` or `update` up to 200 IDs |
| `/api/resources/<slug>/schema` | `GET` | Read the schema the UI renders |
| `/api/resources/<slug>/actions/<name>` | `POST` | Run a declared custom action on one record by `id` |

`filter` is a JSON object such as `{"status":"active"}` with `eq`, `ne`, `in`, `gte`, `lte`, `contains`, and `startsWith` operators. `in` accepts a non-empty array of up to 100 scalar values coerced per field (for example `{"status":{"in":["active","paused"]}}`). Built-in record `id` is also filterable with `eq`, `ne`, and `in` (for example `{"id":"<uuid>"}` or `{"id":{"in":["<uuid-1>","<uuid-2>"]}}`), always scoped to the current workspace. `sort` is a comma list with a `-` prefix for descending order. Every record, query, and audit row is scoped to the workspace in the request; missing workspace scope returns 401, cross-workspace IDs return 404, and denied roles return 403.

Write endpoints require `owner` or `admin` by default. Destructive endpoints are marked `RequireApproval` so the agent approval flow covers them. Create, update, delete, and bulk actions write `resource.<slug>.<verb>` rows to the audit log.

## Relation fields and custom actions

Declare `Relation` on `string` or `uuid` fields to point at another resource (or the same resource) in the same `NewPlugin` call. `LabelField` must name a non-read-only `string` or `text` field on the target resource. Set `Many: true` on `Relation` to store a JSON array of unique target record IDs (`ontology.TypeJSON`); `Many: true` relations forbid `Options`, `Default`, `Unique`, `Indexed`, and `SearchFields`, and force `Filterable` and `Sortable` off. On every write path (`create`, `update`, `bulk` update, and action `UpdateRecord`), all non-empty single or multi-relation IDs are verified against the target resource's tenant-scoped table (`org_id = currentOrgID`); missing, invalid, duplicate, or cross-workspace IDs are rejected with `422`. Deleting a target record later does not retroactively invalidate existing records. The schema endpoint includes the relation metadata and `ResourcePage` renders a dropdown (or a multi-select checkbox group when `many: true`) populated from the target resource's list endpoint.

Declare `Actions` on a `Schema` to register tenant-scoped record actions at `POST /api/resources/<slug>/actions/<name>` (`resource_<slug>_action_<name>`):

```go
{Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "name"}}
{Name: "impacted_customer_ids", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "name", Many: true}}
```

```go
Actions: []resource.Action{
    {
        Name:      "close",
        Label:     "Close",
        Variant:   "outline",
        Confirm:   "Mark this ticket as resolved?",
        ExposeMCP: true,
        Handler: func(ctx context.Context, ac resource.ActionContext) (any, error) {
            if _, err := ac.UpdateRecord(map[string]any{"status": "resolved"}); err != nil {
                return nil, err
            }
            return map[string]any{"status": "resolved"}, nil
        },
    },
}
```

Actions default to the resource's `WriteRoles` (`owner`, `admin`) unless `Roles` is set explicitly. Setting `Variant: "destructive"` marks the endpoint as `plugin.RiskLevelDestructive` with `RequireApproval: true`; other variants use `plugin.RiskLevelWrite`. `ac.UpdateRecord` runs through the standard tenant-scoped update validation and audit path, and every successful action writes a `resource.<slug>.action.<name>` audit row. The public schema JSON omits handlers.

## Advanced field types (`file`, `rich-text`, `email`, `url`, `date`, `time`, `decimal`, `color`, `tags`, `multiselect`)

Declare `Type: "file"` (optional `Widget: "upload"`) to reference workspace-owned files uploaded through `POST /api/files/upload` (`multipart/form-data` field `file`, returning `{ file: { id, name, size, contentType } }`). Values are stored as numeric string IDs (`ontology.TypeText`) and verified against `models.File` scoped to `owner_id = OrgID` on create, update, bulk update, and custom action `UpdateRecord`; invalid, nonexistent, or cross-workspace IDs are rejected with `422`. Empty strings are allowed only when `Required` is false.

Declare `Type: "rich-text"` (optional `Widget: "rich-text"`) for formatted HTML content stored as `ontology.TypeText`. All write paths sanitize input server-side with an allowlist HTML sanitizer (`p`, `br`, `strong`, `b`, `em`, `i`, `u`, `s`, `ul`, `ol`, `li`, `a`, `code`, `pre`, `blockquote`, `h1`–`h4`). Only `href` on `a` is kept (`http://`, `https://`, `mailto:`, or relative `/` excluding `//`), anchors receive `rel="noopener noreferrer"`, event handlers and `style` attributes are stripped, dangerous elements (`script`, `style`, `iframe`, `svg`, `form`, `input`, `object`, `embed`) are removed with their content, unknown tags are unwrapped with safe escaped text, and plain text is escaped safely. If a `Required` rich-text field is empty after sanitization, the write is rejected with `422`.

Declare string-backed semantic types (`email`, `url`, `date`, `time`, `decimal`, `color`, with matching optional widgets) for validated single values stored as `ontology.TypeString` (max 255 characters). They allow `Default` (validated and canonicalized at schema compile time; blank defaults allowed only when not `Required`), `Unique`, `Indexed`, `Filterable` (including `contains` and `startsWith`), `Sortable`, and `SearchFields`, while forbidding `Options` and `Relation`. All write paths trim input, allow blank optional values as `""` (rejecting blank when `Required`), and enforce:

- `email`: max 254 characters, exact `net/mail.ParseAddress` match (no display names) with `@` and a non-empty domain.
- `url`: max 255 characters, `http` or `https` scheme (normalized to lowercase) with a non-empty host, and no whitespace, control characters, or userinfo.
- `date`: exact `YYYY-MM-DD` calendar date via `time.Parse("2006-01-02", s)`.
- `time`: 24-hour `HH:MM` (`00`–`23`, `00`–`59`) or `HH:MM:SS` (`00`–`59`), trimmed.
- `decimal`: exact string-encoded decimal (JSON numbers are rejected to preserve precision); optional `+`/`-`, 1–18 integer digits, optional `.` and 1–6 fractional digits, no exponent or `NaN`/`Inf`; canonicalized by stripping `+`, leading integer zeros (preserving `0`), trailing fractional zeros (and trailing `.`), and normalizing `-0`/`-0.0` to `"0"`.
- `color`: `#RGB` or `#RRGGBB` hex string canonicalized to lowercase `#rrggbb`.

Declare `Type: "tags"` (optional `Widget: "tags"`) for a JSON array of strings stored as `ontology.TypeJSON`. All write paths require a JSON array of strings only, trim each tag, preserve order, reject blank tags, duplicate tags after trim, more than 32 tags, or any tag longer than 50 runes, and reject empty arrays when `Required` (optional empty arrays store `[]`).

Declare `Type: "multiselect"` (optional `Widget: "multiselect"`) for a JSON array of allowed option values stored as `ontology.TypeJSON`. Requires a non-empty, deduplicated, non-blank `Options` slice. All write paths require a JSON array of unique strings strictly matching `Options`, preserve order, and reject empty arrays when `Required` (optional empty arrays store `[]`).

`file`, `rich-text`, `tags`, `multiselect`, and `Relation.Many` forbid `Default`, `Unique`, `Indexed`, and inclusion in `SearchFields`, and force `Filterable` and `Sortable` off while preserving the declared `type`, `widget`, and `relation` metadata in the public schema JSON (`file`, `rich-text`, `tags`, and `Relation.Many` also forbid `Options`; `multiselect` forbids `Relation`).

## Lifecycle hooks and events

Attach optional per-resource callbacks through `Schema.Hooks` (`*resource.Hooks`, omitted from public schema JSON):

```go
Hooks: &resource.Hooks{
    BeforeCreate: func(ctx context.Context, h resource.HookContext) error {
        if seats, _ := h.Record["seats"].(int64); seats > 500 {
            return plugin.NewAgentError(http.StatusConflict, "SEAT_LIMIT", "Seat limit exceeded.", "", false)
        }
        return nil
    },
    AfterUpdate: func(ctx context.Context, h resource.HookContext) error {
        return nil
    },
},
```

Every callback receives `resource.HookContext` (`OrgID`, `ActorID`, `Resource`, `ID`, `Record`, and `Previous` on updates) with API-shaped records (`ontology.FromRow`). Hooks run after input decoding, read-only, option, advanced-field, and relation validation succeed, and inside the same database transaction as the write and audit log: returning any error aborts the write, rolls back both the data change and audit row, and suppresses event publishing (`plugin.AgentError` passes through with its HTTP status, `ErrInvalidPayload` maps to 422, and other errors map to 500). `BeforeCreate` receives the generated `ID` and proposed record including defaults; `AfterCreate` receives the persisted record. `BeforeUpdate` and `AfterUpdate` receive `Previous` and the proposed or persisted record (empty no-op patches skip hooks, writes, audits, and events). `BeforeDelete` and `AfterDelete` receive the deleted record. For `bulk` update and delete, hooks run per matched record inside one atomic transaction—any hook error rolls back the entire batch while keeping the single `bulk_update` or `bulk_delete` audit row. Custom actions calling `ac.UpdateRecord` automatically invoke update hooks through the standard update path.

Every mounted resource registers webhook event definitions on `Host.Events()` (listed by `/api/webhooks/events`, grouped under `PluralLabel` or `Label`) and publishes post-commit domain events through the host event spine (delivering to subscribed outbound webhooks and the SSE stream at `GET /api/realtime/stream?events=<name>`):

| Event | Trigger | Payload keys |
| --- | --- | --- |
| `resource.<slug>.created` | Record created | `resource`, `id`, `record`, `actorId` |
| `resource.<slug>.updated` | Record updated (single, bulk per record, or `ac.UpdateRecord`) | `resource`, `id`, `record`, `previous`, `actorId` |
| `resource.<slug>.deleted` | Record deleted (single or bulk per record) | `resource`, `id`, `record`, `actorId` |
| `resource.<slug>.action.<name>` | Custom action completed | `resource`, `id`, `action`, `record` (pre-action), `actorId` |

Events are published only after the database transaction commits. Reads, no-op updates, validation failures, unique conflicts, hook rejections, and failed writes emit no events.

## Render it in React

```tsx
import { ResourcePage } from "@octarq/plugin-sdk";

export function CustomersPage() {
  return <ResourcePage resource="customers" />;
}
```

`ResourcePage` reads the schema, renders a paginated table with search, filters, sorting, row selection, single and multi-select (`many: true`) relation controls, file upload controls (`POST /api/files/upload` with download links `/api/files/<id>/download` and clear), rich-text editors with server-sanitized HTML previews (and plain-text previews in tables), `email`/`url`/`date`/`time`/`decimal` (string-preserving canonical input)/`color` (with swatch and optional clear) inputs, `multiselect` checkbox groups, comma-separated `tags` editors with chip previews and array payloads, custom action buttons with optional confirmation dialogs, create and edit dialogs, delete confirmation, bulk delete, read-only mode, and loading, empty, and error states. The plugin under `web/` wraps it in a `UIPlugin` route or a standalone SPA mounts it under the host providers.
