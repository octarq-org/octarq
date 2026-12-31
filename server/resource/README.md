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

`filter` is a JSON object such as `{"status":"active"}` with `eq`, `ne`, `gte`, `lte`, `contains`, and `startsWith` operators. `sort` is a comma list with a `-` prefix for descending order. Every record, query, and audit row is scoped to the workspace in the request; missing workspace scope returns 401, cross-workspace IDs return 404, and denied roles return 403.

Write endpoints require `owner` or `admin` by default. Destructive endpoints are marked `RequireApproval` so the agent approval flow covers them. Create, update, delete, and bulk actions write `resource.<slug>.<verb>` rows to the audit log.

## Render it in React

```tsx
import { ResourcePage } from "@octarq/plugin-sdk";

export function CustomersPage() {
  return <ResourcePage resource="customers" />;
}
```

`ResourcePage` reads the schema, renders a paginated table with search, filters, sorting, row selection, create and edit dialogs, delete confirmation, bulk delete, read-only mode, and loading, empty, and error states. The plugin under `web/` wraps it in a `UIPlugin` route or a standalone SPA mounts it under the host providers.
