# Testkit

`github.com/octarq-org/octarq/server/testkit` starts an in-memory SQLite workspace database and gives tests real tenant handles and HTTP request helpers.

```go
package tickets_test

import (
	"net/http"
	"testing"

	"github.com/octarq-org/octarq/server/testkit"
)

func TestTicketScope(t *testing.T) {
	env := testkit.New(t)
	if err := env.AutoMigrate(&Ticket{}); err != nil {
		t.Fatal(err)
	}
	admin := testkit.Actor{OrgID: 1, UserID: 10, Role: "admin"}
	member := testkit.Actor{OrgID: 1, UserID: 11, Role: "member"}
	other := testkit.Actor{OrgID: 2, UserID: 12, Role: "admin"}

	env.DoJSON(handler, admin, http.MethodPost, "/api/tickets", map[string]any{"title": "First"})
	env.AssertRoleDenied(t, handler, member, http.MethodDelete, "/api/tickets?id=1", nil)
	env.AssertCrossTenantDenied(t, handler, other, http.MethodGet, "/api/tickets?id=1", nil)
}
```

`New` opens `file:octarq-testkit-<n>?mode=memory&cache=shared`, wires `Host.TenantDB` to `plugin.NewTenantDB`, and closes the database when the test finishes. `Context` attaches workspace, user, and role to a request context. `Do` and `DoJSON` call a real `http.Handler`. `AssertCrossTenantDenied` passes on 403 or 404 and fails on any other status. `AssertRoleDenied` requires 403.

Frontend tests use `@octarq/plugin-sdk/testing`: `TestHarness` provides the host providers and `mockPluginApi` answers API routes while recording calls.
