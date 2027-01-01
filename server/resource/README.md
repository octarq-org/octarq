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

`filter` is a JSON object such as `{"status":"active"}` with `eq`, `ne`, `gte`, `lte`, `contains`, and `startsWith` operators. `sort` is a comma list with a `-` prefix for descending order. Every record, query, and audit row is scoped to the workspace in the request; missing workspace scope returns 401, cross-workspace IDs return 404, and denied roles return 403.

Write endpoints require `owner` or `admin` by default. Destructive endpoints are marked `RequireApproval` so the agent approval flow covers them. Create, update, delete, and bulk actions write `resource.<slug>.<verb>` rows to the audit log.

## Relation fields and custom actions

Declare `Relation` on `string` or `uuid` fields to point at another resource (or the same resource) in the same `NewPlugin` call. `LabelField` must name a non-read-only `string` or `text` field on the target resource. The schema endpoint includes the relation metadata and `ResourcePage` renders a dropdown populated from the target resource's list endpoint.

Declare `Actions` on a `Schema` to register tenant-scoped record actions at `POST /api/resources/<slug>/actions/<name>` (`resource_<slug>_action_<name>`):

```go
{Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "name"}}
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

## Advanced field types (`file`, `rich-text`, `email`, `url`, `date`, `color`, `tags`)

Declare `Type: "file"` (optional `Widget: "upload"`) to reference workspace-owned files uploaded through `POST /api/files/upload` (`multipart/form-data` field `file`, returning `{ file: { id, name, size, contentType } }`). Values are stored as numeric string IDs (`ontology.TypeText`) and verified against `models.File` scoped to `owner_id = OrgID` on create, update, bulk update, and custom action `UpdateRecord`; invalid, nonexistent, or cross-workspace IDs are rejected with `422`. Empty strings are allowed only when `Required` is false.

Declare `Type: "rich-text"` (optional `Widget: "rich-text"`) for formatted HTML content stored as `ontology.TypeText`. All write paths sanitize input server-side with an allowlist HTML sanitizer (`p`, `br`, `strong`, `b`, `em`, `i`, `u`, `s`, `ul`, `ol`, `li`, `a`, `code`, `pre`, `blockquote`, `h1`–`h4`). Only `href` on `a` is kept (`http://`, `https://`, `mailto:`, or relative `/` excluding `//`), anchors receive `rel="noopener noreferrer"`, event handlers and `style` attributes are stripped, dangerous elements (`script`, `style`, `iframe`, `svg`, `form`, `input`, `object`, `embed`) are removed with their content, unknown tags are unwrapped with safe escaped text, and plain text is escaped safely. If a `Required` rich-text field is empty after sanitization, the write is rejected with `422`.

Declare string-backed semantic types (`email`, `url`, `date`, `color`, with matching optional widgets) for validated single values stored as `ontology.TypeString` (max 255 characters). They allow `Default` (validated at schema compile time; blank defaults allowed only when not `Required`), `Unique`, `Indexed`, `Filterable` (including `contains` and `startsWith`), `Sortable`, and `SearchFields`, while forbidding `Options` and `Relation`. All write paths trim input, allow blank optional values as `""` (rejecting blank when `Required`), and enforce:

- `email`: max 254 characters, exact `net/mail.ParseAddress` match (no display names) with `@` and a non-empty domain.
- `url`: max 255 characters, `http` or `https` scheme (normalized to lowercase) with a non-empty host, and no whitespace, control characters, or userinfo.
- `date`: exact `YYYY-MM-DD` calendar date via `time.Parse("2006-01-02", s)`.
- `color`: `#RGB` or `#RRGGBB` hex string canonicalized to lowercase `#rrggbb`.

Declare `Type: "tags"` (optional `Widget: "tags"`) for a JSON array of strings stored as `ontology.TypeJSON`. All write paths require a JSON array of strings only, trim each tag, preserve order, reject blank tags, duplicate tags after trim, more than 32 tags, or any tag longer than 50 runes, and reject empty arrays when `Required` (optional empty arrays store `[]`).

`file`, `rich-text`, and `tags` forbid `Options`, `Relation`, `Default`, `Unique`, `Indexed`, and inclusion in `SearchFields`, and force `Filterable` and `Sortable` off while preserving the declared `type` and `widget` in the public schema JSON.

## Render it in React

```tsx
import { ResourcePage } from "@octarq/plugin-sdk";

export function CustomersPage() {
  return <ResourcePage resource="customers" />;
}
```

`ResourcePage` reads the schema, renders a paginated table with search, filters, sorting, row selection, relation dropdowns, file upload controls (`POST /api/files/upload` with download links `/api/files/<id>/download` and clear), rich-text editors with server-sanitized HTML previews (and plain-text previews in tables), `email`/`url`/`date`/`color` (with swatch and optional clear) inputs, comma-separated `tags` editors with chip previews and array payloads, custom action buttons with optional confirmation dialogs, create and edit dialogs, delete confirmation, bulk delete, read-only mode, and loading, empty, and error states. The plugin under `web/` wraps it in a `UIPlugin` route or a standalone SPA mounts it under the host providers.
