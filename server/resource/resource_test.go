package resource_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/glebarez/sqlite"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/ontology"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/plugins/approval"
	"github.com/octarq-org/octarq/server/resource"
	"gorm.io/gorm"
)

func strptr(s string) *string { return &s }

func customerSchema() resource.Schema {
	return resource.Schema{
		Slug:         "customers",
		Label:        "Customer",
		PluralLabel:  "Customers",
		Description:  "B2B accounts",
		SearchFields: []string{"name", "code"},
		ReadRoles:    []string{"owner", "admin", "member"},
		WriteRoles:   []string{"owner", "admin"},
		Fields: []resource.Field{
			{Name: "name", Type: "string", Required: true, ListColumn: true, Filterable: true, Sortable: true},
			{Name: "code", Type: "string", Unique: true, Required: true, Filterable: true, Sortable: true},
			{Name: "status", Type: "string", ListColumn: true, Filterable: true, Sortable: true, Default: strptr("active"), Options: []string{"active", "paused"}},
			{Name: "seats", Type: "integer", Filterable: true, Sortable: true},
			{Name: "score", Type: "number", Filterable: true, Sortable: true},
			{Name: "vip", Type: "boolean", Filterable: true, Sortable: true},
			{Name: "notes", Type: "text", Filterable: true},
			{Name: "metadata", Type: "json"},
			{Name: "created_by", Type: "string", ReadOnly: true},
		},
	}
}

func ticketSchema() resource.Schema {
	return resource.Schema{
		Slug:        "tickets",
		Label:       "Ticket",
		PluralLabel: "Tickets",
		Fields: []resource.Field{
			{Name: "title", Type: "string", Required: true, ListColumn: true},
			{Name: "priority", Type: "integer", Filterable: true},
		},
	}
}

type fixture struct {
	db       *gorm.DB
	ctx      *plugin.Context
	specs    []plugin.Endpoint
	mux      *http.ServeMux
	api      huma.API
	schema   resource.Schema
	plugin   *resource.Plugin
	approval *approval.Plugin
}

func newFixture(t *testing.T, schemas ...resource.Schema) *fixture {
	t.Helper()
	return newFixtureWithHost(t, nil, schemas...)
}

func newFixtureWithHost(t *testing.T, host plugin.Host, schemas ...resource.Schema) *fixture {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	ap := approval.New()
	migrateModels := append([]any{&models.AuditLog{}, &models.File{}, &ontology.AppliedSpec{}}, ap.Models()...)
	if err := gdb.AutoMigrate(migrateModels...); err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := gdb.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	if len(schemas) == 0 {
		schemas = []resource.Schema{customerSchema(), ticketSchema()}
	}
	rp := resource.NewPlugin("crm", schemas...)
	if rp.Name() != "crm" || rp.Describe().EnabledByDefault != true || len(rp.Models()) != 1 {
		t.Fatalf("plugin metadata mismatch")
	}
	if len(resource.Models()) != 1 {
		t.Fatal("missing resource models")
	}
	reg := plugin.NewRegistry()
	var approvalSpecs []plugin.Endpoint
	f := &fixture{db: gdb, schema: schemas[0], plugin: rp, approval: ap}
	f.ctx = &plugin.Context{
		DB:      gdb,
		Host:    host,
		Provide: reg.Provide,
		Lookup:  reg.Lookup,
		RegisterEndpoint: func(spec any) error {
			ep, ok := spec.(plugin.Endpoint)
			if !ok {
				t.Fatalf("registered spec is not an endpoint: %T", spec)
			}
			f.specs = append(f.specs, ep)
			return nil
		},
	}
	apCtx := *f.ctx
	apCtx.RegisterEndpoint = func(spec any) error {
		ep, ok := spec.(plugin.Endpoint)
		if !ok {
			t.Fatalf("registered approval spec is not an endpoint: %T", spec)
		}
		approvalSpecs = append(approvalSpecs, ep)
		return nil
	}
	ap.Mount(nil, &apCtx)
	rp.Mount(nil, f.ctx)
	if err := rp.Validate(context.Background(), nil); err != nil {
		t.Fatalf("validate: %v", err)
	}
	f.mux = http.NewServeMux()
	f.api = humago.New(f.mux, huma.DefaultConfig("Resource API", "1.0.0"))
	f.api.UseMiddleware(func(hctx huma.Context, next func(huma.Context)) {
		ctx := plugin.WithApprovalGate(hctx.Context(), ap)
		if tok := hctx.Header(plugin.ApprovalTokenHeader); tok != "" {
			ctx = plugin.WithApprovalToken(ctx, tok)
		}
		next(huma.WithContext(hctx, ctx))
	})
	httpOpts := plugin.HTTPOptions{
		RequireAuth: func(ctx context.Context) (uint, error) {
			if plugin.OrgIDFromContext(ctx) == 0 {
				return 0, huma.Error401Unauthorized("Authentication required.")
			}
			return plugin.OrgIDFromContext(ctx), nil
		},
	}
	for _, ep := range append(approvalSpecs, f.specs...) {
		if err := ep.(plugin.HTTPRegistrar).RegisterHTTP(f.api, httpOpts); err != nil {
			t.Fatalf("register http %s: %v", ep.EndpointName(), err)
		}
	}
	return f
}

func (f *fixture) requestWithToken(t *testing.T, method, path, org, user, body, approvalToken string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if approvalToken != "" {
		req.Header.Set(plugin.ApprovalTokenHeader, approvalToken)
	}
	ctx := req.Context()
	if org != "" {
		var id uint
		for _, ch := range org {
			id = id*10 + uint(ch-'0')
		}
		ctx = plugin.WithOrgID(ctx, id)
		ctx = plugin.WithUserID(ctx, 77)
		ctx = plugin.WithTokenRole(ctx, "owner")
	}
	if user != "" {
		var id uint
		for _, ch := range user {
			id = id*10 + uint(ch-'0')
		}
		ctx = plugin.WithUserID(ctx, id)
	}
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, req)
	return w
}

func (f *fixture) request(t *testing.T, method, path, org, user, body string) *httptest.ResponseRecorder {
	t.Helper()
	return f.requestWithToken(t, method, path, org, user, body, "")
}

func (f *fixture) approvedRequest(t *testing.T, method, path, org, user, body string) *httptest.ResponseRecorder {
	t.Helper()
	w1 := f.request(t, method, path, org, user, body)
	if w1.Code != http.StatusConflict {
		t.Fatalf("expected 409 approval required for %s %s, got %d body=%s", method, path, w1.Code, w1.Body.String())
	}
	wList := f.request(t, http.MethodGet, "/api/approvals?status=pending", org, user, "")
	if wList.Code != http.StatusOK {
		t.Fatalf("list approvals = %d body=%s", wList.Code, wList.Body.String())
	}
	var listOut approval.ListApprovalsOutput
	if err := json.Unmarshal(wList.Body.Bytes(), &listOut); err != nil || len(listOut.Requests) == 0 {
		t.Fatalf("decode approvals err=%v out=%+v", err, listOut)
	}
	reqID := listOut.Requests[0].ID
	approver := "999"
	if user == "999" {
		approver = "998"
	}
	wApprove := f.request(t, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), org, approver, "")
	if wApprove.Code != http.StatusOK {
		t.Fatalf("approve %d = %d body=%s", reqID, wApprove.Code, wApprove.Body.String())
	}
	var approved approval.ApproveApprovalOutput
	if err := json.Unmarshal(wApprove.Body.Bytes(), &approved); err != nil || approved.Token == "" {
		t.Fatalf("decode approve err=%v out=%+v", err, approved)
	}
	return f.requestWithToken(t, method, path, org, user, body, approved.Token)
}

func decodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %q: %v", w.Body.String(), err)
	}
	return out
}

func (f *fixture) create(t *testing.T, org, body string) map[string]any {
	t.Helper()
	w := f.request(t, http.MethodPost, "/api/resources/customers", org, "", body)
	if w.Code != http.StatusOK {
		t.Fatalf("create status %d body %s", w.Code, w.Body.String())
	}
	item, _ := decodeBody(t, w)["item"].(map[string]any)
	return item
}

func TestNewPluginValidatesSchemas(t *testing.T) {
	cases := []struct {
		name    string
		owner   string
		schemas []resource.Schema
	}{
		{"missing owner", "", []resource.Schema{customerSchema()}},
		{"bad owner", "Bad", []resource.Schema{customerSchema()}},
		{"no schemas", "crm", nil},
		{"missing label", "crm", []resource.Schema{{Slug: "a", Fields: []resource.Field{{Name: "x", Type: "string"}}}}},
		{"no fields", "crm", []resource.Schema{{Slug: "a", Label: "A"}}},
		{"duplicate field", "crm", []resource.Schema{{Slug: "a", Label: "A", Fields: []resource.Field{{Name: "x", Type: "string"}, {Name: "x", Type: "string"}}}}},
		{"invalid slug", "crm", []resource.Schema{{Slug: "A!", Label: "A", Fields: []resource.Field{{Name: "x", Type: "string"}}}}},
		{"duplicate slug", "crm", []resource.Schema{ticketSchema(), ticketSchema()}},
		{"bad type", "crm", []resource.Schema{{Slug: "a", Label: "A", Fields: []resource.Field{{Name: "x", Type: "blob"}}}}},
		{"bad role", "crm", []resource.Schema{{Slug: "a", Label: "A", ReadRoles: []string{"root"}, Fields: []resource.Field{{Name: "x", Type: "string"}}}}},
		{"options on number", "crm", []resource.Schema{{Slug: "a", Label: "A", Fields: []resource.Field{{Name: "x", Type: "integer", Options: []string{"1"}}}}}},
		{"blank option", "crm", []resource.Schema{{Slug: "a", Label: "A", Fields: []resource.Field{{Name: "x", Type: "string", Options: []string{" "}}}}}},
		{"duplicate option", "crm", []resource.Schema{{Slug: "a", Label: "A", Fields: []resource.Field{{Name: "x", Type: "string", Options: []string{"a", "a"}}}}}},
		{"read only options", "crm", []resource.Schema{{Slug: "a", Label: "A", Fields: []resource.Field{{Name: "x", Type: "string", ReadOnly: true, Options: []string{"a"}}}}}},
		{"read only required", "crm", []resource.Schema{{Slug: "a", Label: "A", Fields: []resource.Field{{Name: "x", Type: "string", ReadOnly: true, Required: true}}}}},
		{"search unknown", "crm", []resource.Schema{{Slug: "a", Label: "A", SearchFields: []string{"nope"}, Fields: []resource.Field{{Name: "x", Type: "string"}}}}},
		{"search number", "crm", []resource.Schema{{Slug: "a", Label: "A", SearchFields: []string{"x"}, Fields: []resource.Field{{Name: "x", Type: "integer"}}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := resource.NewPlugin(tc.owner, tc.schemas...)
			if err := p.Validate(context.Background(), nil); err == nil {
				t.Fatal("expected validation error")
			}
			p.Mount(nil, &plugin.Context{DB: &gorm.DB{}})
		})
	}
}

func TestMountAndRegistrationFailures(t *testing.T) {
	p := resource.NewPlugin("crm", customerSchema())
	if err := resource.Register(nil, "crm", customerSchema()); err == nil {
		t.Fatal("expected nil context error")
	}
	ctx := &plugin.Context{}
	p.Mount(nil, ctx)
	if err := p.Validate(context.Background(), nil); !errors.Is(err, resource.ErrNoDatabase) {
		t.Fatalf("nil db validate = %v", err)
	}
	gdb, err := gorm.Open(sqlite.Open("file:mountfail?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	p = resource.NewPlugin("crm", customerSchema())
	p.Mount(nil, &plugin.Context{DB: gdb})
	if err := p.Validate(context.Background(), nil); !errors.Is(err, ontology.ErrBookkeepingMissing) {
		t.Fatalf("missing bookkeeping validate = %v", err)
	}
	if err := gdb.AutoMigrate(&ontology.AppliedSpec{}); err != nil {
		t.Fatal(err)
	}
	p = resource.NewPlugin("crm", customerSchema())
	p.Mount(nil, &plugin.Context{DB: gdb})
	if err := p.Validate(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "endpoint registration") {
		t.Fatalf("missing registrar validate = %v", err)
	}
	if err := resource.Register(&plugin.Context{DB: gdb, RegisterEndpoint: func(any) error { return errors.New("boom") }}, "crm", customerSchema()); err == nil {
		t.Fatal("expected registration error")
	}
	if err := resource.Register(&plugin.Context{DB: gdb}, "crm", customerSchema()); err == nil {
		t.Fatal("expected unavailable registration error")
	}
}

func TestCRUDListFilterSortSearchAndAudit(t *testing.T) {
	f := newFixture(t)
	a := f.create(t, "7", `{"name":"Acme","code":"A-1","seats":12,"score":8.5,"vip":true,"notes":"Alpha","metadata":{"tier":1}}`)
	if a["name"] != "Acme" || a["status"] != "active" || a["seats"].(float64) != 12 {
		t.Fatalf("unexpected created record: %v", a)
	}
	if a["created_at"] == nil || a["created_by"] != nil {
		t.Fatalf("system columns wrong: %v", a)
	}
	f.create(t, "7", `{"name":"Beta","code":"B-2","status":"paused","seats":3,"score":2,"vip":false,"notes":"beta"}`)
	f.create(t, "7", `{"name":"Gamma","code":"G-3","seats":50,"score":9,"vip":true}`)
	f.create(t, "8", `{"name":"Other tenant","code":"O-4"}`)

	w := f.request(t, http.MethodGet, "/api/resources/customers?page=1&pageSize=2&sort=-seats", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("list status %d body %s", w.Code, w.Body.String())
	}
	body := decodeBody(t, w)
	if body["total"].(float64) != 3 || len(body["items"].([]any)) != 2 {
		t.Fatalf("pagination wrong: %v", body)
	}
	first := body["items"].([]any)[0].(map[string]any)
	if first["name"] != "Gamma" {
		t.Fatalf("sort wrong: %v", first)
	}
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"filter=" + encodeQuery(`{"status":"paused"}`), 1},
		{"filter=" + encodeQuery(`{"seats":{"gte":10}}`), 2},
		{"filter=" + encodeQuery(`{"seats":{"lte":10}}`), 1},
		{"filter=" + encodeQuery(`{"name":{"contains":"ac"}}`), 1},
		{"filter=" + encodeQuery(`{"name":{"startsWith":"Ga"}}`), 1},
		{"filter=" + encodeQuery(`{"status":{"ne":"paused"}}`), 2},
		{"filter=" + encodeQuery(`{"vip":true}`), 2},
		{"filter=" + encodeQuery(`{"notes":null}`), 1},
		{"q=bet", 1},
		{"q=%25", 0},
	} {
		w := f.request(t, http.MethodGet, "/api/resources/customers?"+tc.query, "7", "", "")
		if w.Code != http.StatusOK {
			t.Fatalf("%s status %d body %s", tc.query, w.Code, w.Body.String())
		}
		out := decodeBody(t, w)
		if int(out["total"].(float64)) != tc.want {
			t.Fatalf("%s total = %v want %d body %v", tc.query, out["total"], tc.want, out)
		}
	}
	if got := f.request(t, http.MethodGet, "/api/resources/customers?filter="+encodeQuery(`{"notes":{"contains":"bet"}}`)+"&sort=code", "7", "", ""); got.Code != http.StatusOK {
		t.Fatal(got.Body.String())
	}
	id := a["id"].(string)
	w = f.request(t, http.MethodGet, "/api/resources/customers/get?id="+id, "7", "", "")
	if w.Code != http.StatusOK || decodeBody(t, w)["item"].(map[string]any)["code"] != "A-1" {
		t.Fatalf("get = %d %s", w.Code, w.Body.String())
	}
	if w := f.request(t, http.MethodGet, "/api/resources/customers/get?id="+id, "8", "", ""); w.Code != http.StatusNotFound {
		t.Fatalf("cross tenant get = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodPatch, "/api/resources/customers", "7", "", `{"id":"`+id+`","name":"Acme 2","score":9.25}`)
	if w.Code != http.StatusOK {
		t.Fatalf("patch status %d body %s", w.Code, w.Body.String())
	}
	updated := decodeBody(t, w)["item"].(map[string]any)
	if updated["name"] != "Acme 2" || updated["score"].(float64) != 9.25 || updated["code"] != "A-1" {
		t.Fatalf("updated = %v", updated)
	}
	w = f.request(t, http.MethodPatch, "/api/resources/customers", "7", "", `{"id":"`+id+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("empty patch = %d %s", w.Code, w.Body.String())
	}
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/customers/bulk", "7", "", `{"action":"update","ids":["`+id+`"],"patch":{"status":"paused"}}`)
	if w.Code != http.StatusOK || decodeBody(t, w)["affected"].(float64) != 1 {
		t.Fatalf("bulk update = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodGet, "/api/resources/customers/schema", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("schema = %d %s", w.Code, w.Body.String())
	}
	schema := decodeBody(t, w)["resource"].(map[string]any)
	if schema["slug"] != "customers" || len(schema["fields"].([]any)) != 9 {
		t.Fatalf("schema body = %v", schema)
	}
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/customers/bulk", "7", "", `{"action":"delete","ids":["`+id+`","missing"]}`)
	if w.Code != http.StatusOK || decodeBody(t, w)["affected"].(float64) != 1 {
		t.Fatalf("bulk delete = %d %s", w.Code, w.Body.String())
	}
	if w := f.request(t, http.MethodGet, "/api/resources/customers/get?id="+id, "7", "", ""); w.Code != http.StatusNotFound {
		t.Fatalf("deleted get = %d", w.Code)
	}
	var audits []models.AuditLog
	if err := f.db.Where("org_id = ?", 7).Order("id").Find(&audits).Error; err != nil {
		t.Fatal(err)
	}
	if len(audits) < 5 {
		t.Fatalf("expected audit rows, got %d", len(audits))
	}
	actions := []string{}
	for _, a := range audits {
		actions = append(actions, a.Action)
		if a.ActorID != 77 || a.TargetType != "resource" {
			t.Fatalf("audit metadata = %+v", a)
		}
	}
	joined := strings.Join(actions, ",")
	for _, want := range []string{"resource.customers.create", "resource.customers.update", "resource.customers.bulk_update", "resource.customers.bulk_delete"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing audit %s in %s", want, joined)
		}
	}
	if w := f.approvedRequest(t, http.MethodDelete, "/api/resources/customers/delete?id=missing", "7", "", ""); w.Code != http.StatusNotFound {
		t.Fatalf("delete missing = %d", w.Code)
	}
	b2 := f.create(t, "7", `{"name":"Delete me","code":"D-9"}`)
	if w := f.request(t, http.MethodDelete, "/api/resources/customers/delete?id="+b2["id"].(string), "7", "", ""); w.Code != http.StatusConflict {
		t.Fatalf("unapproved delete = %d, want 409", w.Code)
	}
	w = f.approvedRequest(t, http.MethodDelete, "/api/resources/customers/delete?id="+b2["id"].(string), "7", "", "")
	if w.Code != http.StatusOK || decodeBody(t, w)["ok"] != true {
		t.Fatalf("delete = %d %s", w.Code, w.Body.String())
	}
}

func encodeQuery(v string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(v, "%", "%25"), "{", "%7B"), "}", "%7D"), `"`, "%22")
}

func TestValidationAndErrorPaths(t *testing.T) {
	f := newFixture(t)
	if w := f.request(t, http.MethodGet, "/api/resources/customers", "", "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("no auth = %d", w.Code)
	}
	if w := f.request(t, http.MethodGet, "/api/resources/customers", "7", "", "bad"); w.Code != http.StatusOK {
		t.Fatalf("GET with body = %d", w.Code)
	}
	cases := []struct {
		method   string
		path     string
		body     string
		status   int
		approved bool
	}{
		{http.MethodPost, "/api/resources/customers", `{"name":"No code"}`, 422, false},
		{http.MethodPost, "/api/resources/customers", `{"name":"A","code":"A","extra":1}`, 422, false},
		{http.MethodPost, "/api/resources/customers", `{"name":"A","code":"A","id":"x"}`, 422, false},
		{http.MethodPost, "/api/resources/customers", `{"name":"A","code":"A","status":"bad"}`, 422, false},
		{http.MethodPost, "/api/resources/customers", `{"name":"A","code":"A","seats":"abc"}`, 422, false},
		{http.MethodPost, "/api/resources/customers", `{"name":"A","code":"A","created_by":"x"}`, 422, false},
		{http.MethodPost, "/api/resources/customers", `[]`, 422, false},
		{http.MethodPost, "/api/resources/customers", ``, 400, false},
		{http.MethodPatch, "/api/resources/customers", `{"name":"x"}`, 422, false},
		{http.MethodPatch, "/api/resources/customers", `{"id":"missing","name":"x"}`, 404, false},
		{http.MethodPatch, "/api/resources/customers", `{"id":"x","status":"bad"}`, 422, false},
		{http.MethodPatch, "/api/resources/customers", `{"id":"x","created_by":"y"}`, 422, false},
		{http.MethodGet, "/api/resources/customers/get", ``, 422, false},
		{http.MethodGet, "/api/resources/customers/get?id=missing", ``, 404, false},
		{http.MethodDelete, "/api/resources/customers/delete", ``, 422, false},
		{http.MethodDelete, "/api/resources/customers/delete?id=missing", ``, 404, true},
		{http.MethodGet, "/api/resources/customers?pageSize=201", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?pageSize=0&page=0", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?sort=nope", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?sort=", ``, 200, false},
		{http.MethodGet, "/api/resources/customers?filter=notjson", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?filter=[]", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?filter=%7B%22nope%22%3A1%7D", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?filter=%7B%22metadata%22%3A1%7D", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?filter=%7B%22name%22%3A%7B%7D%7D", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?filter=%7B%22name%22%3A%7B%22bogus%22%3A1%7D%7D", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?filter=%7B%22seats%22%3A%7B%22contains%22%3A1%7D%7D", ``, 422, false},
		{http.MethodGet, "/api/resources/customers?filter=%7B%22seats%22%3A%7B%22eq%22%3A%22bad%22%7D%7D", ``, 422, false},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"nuke","ids":["a"]}`, 422, true},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"delete","ids":[]}`, 422, true},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"delete","ids":[" "]}`, 422, true},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"update","ids":["a"]}`, 422, true},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"update","ids":["a"],"patch":{}}`, 422, true},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"update","ids":["a"],"patch":{"created_by":"x"}}`, 422, true},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"update","ids":["a"],"patch":{"status":"bad"}}`, 422, true},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"update","ids":["a"],"patch":{"name":"x"}}`, 200, true},
		{http.MethodPost, "/api/resources/customers/bulk", `{"action":"delete","ids":["a","a","missing"]}`, 200, true},
	}
	for _, tc := range cases {
		body := tc.body
		if tc.status == 200 && tc.method == http.MethodGet && strings.Contains(tc.path, "filter") {
			body = ""
		}
		var w *httptest.ResponseRecorder
		if tc.approved {
			w = f.approvedRequest(t, tc.method, tc.path, "7", "", body)
		} else {
			w = f.request(t, tc.method, tc.path, "7", "", body)
		}
		if w.Code != tc.status {
			t.Fatalf("%s %s body=%q = %d want %d response=%s", tc.method, tc.path, tc.body, w.Code, tc.status, w.Body.String())
		}
	}
	first := f.create(t, "7", `{"name":"A","code":"UNIQ"}`)
	if first["id"] == "" {
		t.Fatal("missing id")
	}
	if w := f.request(t, http.MethodPost, "/api/resources/customers", "7", "", `{"name":"B","code":"UNIQ"}`); w.Code != http.StatusConflict {
		t.Fatalf("duplicate = %d %s", w.Code, w.Body.String())
	}
	longIDs := make([]string, 201)
	for i := range longIDs {
		longIDs[i] = "id"
	}
	b, _ := json.Marshal(map[string]any{"action": "delete", "ids": longIDs})
	if w := f.approvedRequest(t, http.MethodPost, "/api/resources/customers/bulk", "7", "", string(b)); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bulk max = %d", w.Code)
	}
}

func TestMCPToolsAndPlainTextSchema(t *testing.T) {
	f := newFixture(t, resource.Schema{
		Slug: "notes", Label: "Note",
		Fields: []resource.Field{{Name: "body", Type: "text", Required: true}},
	})
	names := map[string]bool{}
	for _, ep := range f.specs {
		if !ep.EndpointExposeMCP() {
			t.Fatalf("%s is not exposed to MCP", ep.EndpointName())
		}
		names[ep.EndpointName()] = true
		if len(ep.EndpointRequireRole()) == 0 {
			t.Fatalf("%s has no roles", ep.EndpointName())
		}
	}
	for _, want := range []string{"resource_notes_list", "resource_notes_get", "resource_notes_create", "resource_notes_update", "resource_notes_delete", "resource_notes_bulk", "resource_notes_schema"} {
		if !names[want] {
			t.Fatalf("missing endpoint %s in %v", want, names)
		}
	}
	ctx := plugin.WithUserID(plugin.WithOrgID(context.Background(), 7), 9)
	var listEP plugin.Endpoint
	for _, ep := range f.specs {
		if ep.EndpointName() == "resource_notes_list" {
			listEP = ep
		}
	}
	res, err := listEP.ExecuteAgentJSON(ctx, `{"page":1,"pageSize":5}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.(*resource.ListOutput); !ok {
		t.Fatalf("unexpected mcp result %T", res)
	}
	if w := f.request(t, http.MethodGet, "/api/resources/notes?q=x", "7", "", ""); w.Code != http.StatusOK {
		t.Fatalf("q search on text = %d %s", w.Code, w.Body.String())
	}
	if w := f.request(t, http.MethodGet, "/api/resources/notes/schema", "7", "", ""); w.Code != http.StatusOK {
		t.Fatalf("schema = %d", w.Code)
	}
	if w := f.request(t, http.MethodPost, "/api/resources/notes", "7", "", `{"body":"hello"}`); w.Code != http.StatusOK {
		t.Fatalf("create note = %d %s", w.Code, w.Body.String())
	}
	_ = time.Now
}
