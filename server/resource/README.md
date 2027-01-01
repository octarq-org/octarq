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

## Render it in React

```tsx
import { ResourcePage } from "@octarq/plugin-sdk";

export function CustomersPage() {
  return <ResourcePage resource="customers" />;
}
```

`ResourcePage` reads the schema, renders a paginated table with search, filters, sorting, row selection, relation dropdowns, custom action buttons with optional confirmation dialogs, create and edit dialogs, delete confirmation, bulk delete, read-only mode, and loading, empty, and error states. The plugin under `web/` wraps it in a `UIPlugin` route or a standalone SPA mounts it under the host providers.
