package resource_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/ontology"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/resource"
	"gorm.io/gorm"
)

type recordedEvent struct {
	orgID uint
	event string
	data  map[string]any
}

type eventRecorder struct {
	published []recordedEvent
	defs      []plugin.WebhookEventDef
}

func newEventRecorder() (*eventRecorder, plugin.Host) {
	rec := &eventRecorder{}
	host := &plugin.TestHost{
		EventsMock: &plugin.TestEvents{
			PublishEventFn: func(orgID uint, event string, data any) {
				m, _ := data.(map[string]any)
				rec.published = append(rec.published, recordedEvent{
					orgID: orgID,
					event: event,
					data:  m,
				})
			},
			RegisterWebhookEventFn: func(def plugin.WebhookEventDef) {
				rec.defs = append(rec.defs, def)
			},
		},
	}
	return rec, host
}

func countAudits(t *testing.T, gdb *gorm.DB, orgID uint, action string) int64 {
	t.Helper()
	var n int64
	q := gdb.Model(&models.AuditLog{}).Where("org_id = ?", orgID)
	if action != "" {
		q = q.Where("action = ?", action)
	}
	if err := q.Count(&n).Error; err != nil {
		t.Fatalf("count audits: %v", err)
	}
	return n
}

func TestLifecycleHooksContextAndEvents(t *testing.T) {
	rec, host := newEventRecorder()
	var eventsAtBeforeCreate, eventsAtAfterCreate int
	var eventsAtBeforeUpdate, eventsAtAfterUpdate int
	var eventsAtBeforeDelete, eventsAtAfterDelete int
	var bcCtx, acCtx, buCtx, auCtx, bdCtx, adCtx resource.HookContext

	schema := customerSchema()
	for i := range schema.Fields {
		if schema.Fields[i].Name == "score" {
			schema.Fields[i].Default = strptr("1.5")
		}
	}
	schema.Hooks = &resource.Hooks{
		BeforeCreate: func(_ context.Context, h resource.HookContext) error {
			eventsAtBeforeCreate = len(rec.published)
			bcCtx = h
			return nil
		},
		AfterCreate: func(_ context.Context, h resource.HookContext) error {
			eventsAtAfterCreate = len(rec.published)
			acCtx = h
			return nil
		},
		BeforeUpdate: func(_ context.Context, h resource.HookContext) error {
			eventsAtBeforeUpdate = len(rec.published)
			buCtx = h
			return nil
		},
		AfterUpdate: func(_ context.Context, h resource.HookContext) error {
			eventsAtAfterUpdate = len(rec.published)
			auCtx = h
			return nil
		},
		BeforeDelete: func(_ context.Context, h resource.HookContext) error {
			eventsAtBeforeDelete = len(rec.published)
			bdCtx = h
			return nil
		},
		AfterDelete: func(_ context.Context, h resource.HookContext) error {
			eventsAtAfterDelete = len(rec.published)
			adCtx = h
			return nil
		},
	}

	f := newFixtureWithHost(t, host, schema)

	w := f.request(t, http.MethodPost, "/api/resources/customers", "7", "42", `{"name":"Acme","code":"A-1","seats":5,"metadata":{"tier":2}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	created := decodeBody(t, w)["item"].(map[string]any)
	id := created["id"].(string)

	if eventsAtBeforeCreate != 0 || eventsAtAfterCreate != 0 {
		t.Fatalf("events published inside create tx: before=%d after=%d", eventsAtBeforeCreate, eventsAtAfterCreate)
	}
	if bcCtx.OrgID != 7 || bcCtx.ActorID != 42 || bcCtx.Resource != "customers" || bcCtx.ID != id || bcCtx.Previous != nil {
		t.Fatalf("BeforeCreate ctx mismatch: %+v", bcCtx)
	}
	if bcCtx.Record["id"] != id || bcCtx.Record["name"] != "Acme" || bcCtx.Record["status"] != "active" || bcCtx.Record["score"] != float64(1.5) {
		t.Fatalf("BeforeCreate record mismatch: %#v", bcCtx.Record)
	}
	if _, ok := bcCtx.Record["metadata"].(json.RawMessage); !ok {
		t.Fatalf("BeforeCreate metadata not json.RawMessage: %T", bcCtx.Record["metadata"])
	}
	if bcCtx.Record["created_at"] == "" || bcCtx.Record["updated_at"] == "" {
		t.Fatalf("BeforeCreate timestamps missing: %#v", bcCtx.Record)
	}
	if acCtx.OrgID != 7 || acCtx.ActorID != 42 || acCtx.Resource != "customers" || acCtx.ID != id || acCtx.Previous != nil {
		t.Fatalf("AfterCreate ctx mismatch: %+v", acCtx)
	}
	if acCtx.Record["id"] != id || acCtx.Record["name"] != "Acme" || acCtx.Record["status"] != "active" {
		t.Fatalf("AfterCreate record mismatch: %#v", acCtx.Record)
	}
	if len(rec.published) != 1 {
		t.Fatalf("expected 1 event after create, got %d", len(rec.published))
	}
	evCreate := rec.published[0]
	if evCreate.orgID != 7 || evCreate.event != "resource.customers.created" {
		t.Fatalf("unexpected create event: %+v", evCreate)
	}
	if evCreate.data["resource"] != "customers" || evCreate.data["id"] != id || evCreate.data["actorId"] != uint(42) {
		t.Fatalf("unexpected create event data: %#v", evCreate.data)
	}
	if _, hasPrev := evCreate.data["previous"]; hasPrev {
		t.Fatalf("create event should not have previous: %#v", evCreate.data)
	}
	if evCreate.data["record"].(map[string]any)["name"] != "Acme" {
		t.Fatalf("create event record mismatch: %#v", evCreate.data["record"])
	}

	w = f.request(t, http.MethodPatch, "/api/resources/customers", "7", "43", `{"id":"`+id+`","name":"Acme 2","seats":10}`)
	if w.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", w.Code, w.Body.String())
	}
	if eventsAtBeforeUpdate != 1 || eventsAtAfterUpdate != 1 {
		t.Fatalf("events published inside update tx: before=%d after=%d", eventsAtBeforeUpdate, eventsAtAfterUpdate)
	}
	if buCtx.OrgID != 7 || buCtx.ActorID != 43 || buCtx.Resource != "customers" || buCtx.ID != id {
		t.Fatalf("BeforeUpdate ctx mismatch: %+v", buCtx)
	}
	if buCtx.Previous["name"] != "Acme" || buCtx.Record["name"] != "Acme 2" || buCtx.Record["seats"] != int64(10) {
		t.Fatalf("BeforeUpdate records mismatch: prev=%#v rec=%#v", buCtx.Previous, buCtx.Record)
	}
	if auCtx.OrgID != 7 || auCtx.ActorID != 43 || auCtx.Resource != "customers" || auCtx.ID != id {
		t.Fatalf("AfterUpdate ctx mismatch: %+v", auCtx)
	}
	if auCtx.Previous["name"] != "Acme" || auCtx.Record["name"] != "Acme 2" || auCtx.Record["seats"] != int64(10) {
		t.Fatalf("AfterUpdate records mismatch: prev=%#v rec=%#v", auCtx.Previous, auCtx.Record)
	}
	if len(rec.published) != 2 {
		t.Fatalf("expected 2 events after update, got %d", len(rec.published))
	}
	evUpdate := rec.published[1]
	if evUpdate.orgID != 7 || evUpdate.event != "resource.customers.updated" {
		t.Fatalf("unexpected update event: %+v", evUpdate)
	}
	if evUpdate.data["resource"] != "customers" || evUpdate.data["id"] != id || evUpdate.data["actorId"] != uint(43) {
		t.Fatalf("unexpected update event data: %#v", evUpdate.data)
	}
	if evUpdate.data["previous"].(map[string]any)["name"] != "Acme" || evUpdate.data["record"].(map[string]any)["name"] != "Acme 2" {
		t.Fatalf("update event records mismatch: %#v", evUpdate.data)
	}

	w = f.approvedRequest(t, http.MethodDelete, "/api/resources/customers/delete?id="+id, "7", "44", "")
	if w.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", w.Code, w.Body.String())
	}
	if eventsAtBeforeDelete != 2 || eventsAtAfterDelete != 2 {
		t.Fatalf("events published inside delete tx: before=%d after=%d", eventsAtBeforeDelete, eventsAtAfterDelete)
	}
	if bdCtx.OrgID != 7 || bdCtx.ActorID != 44 || bdCtx.Resource != "customers" || bdCtx.ID != id || bdCtx.Previous != nil {
		t.Fatalf("BeforeDelete ctx mismatch: %+v", bdCtx)
	}
	if bdCtx.Record["name"] != "Acme 2" {
		t.Fatalf("BeforeDelete record mismatch: %#v", bdCtx.Record)
	}
	if adCtx.OrgID != 7 || adCtx.ActorID != 44 || adCtx.Resource != "customers" || adCtx.ID != id || adCtx.Previous != nil {
		t.Fatalf("AfterDelete ctx mismatch: %+v", adCtx)
	}
	if adCtx.Record["name"] != "Acme 2" {
		t.Fatalf("AfterDelete record mismatch: %#v", adCtx.Record)
	}
	if len(rec.published) != 3 {
		t.Fatalf("expected 3 events after delete, got %d", len(rec.published))
	}
	evDelete := rec.published[2]
	if evDelete.orgID != 7 || evDelete.event != "resource.customers.deleted" {
		t.Fatalf("unexpected delete event: %+v", evDelete)
	}
	if evDelete.data["resource"] != "customers" || evDelete.data["id"] != id || evDelete.data["actorId"] != uint(44) {
		t.Fatalf("unexpected delete event data: %#v", evDelete.data)
	}
	if _, hasPrev := evDelete.data["previous"]; hasPrev {
		t.Fatalf("delete event should not have previous: %#v", evDelete.data)
	}
	if evDelete.data["record"].(map[string]any)["name"] != "Acme 2" {
		t.Fatalf("delete event record mismatch: %#v", evDelete.data["record"])
	}
}

func TestSchemaOmitsHooks(t *testing.T) {
	schema := customerSchema()
	schema.Hooks = &resource.Hooks{
		BeforeCreate: func(context.Context, resource.HookContext) error { return nil },
	}
	f := newFixture(t, schema)
	w := f.request(t, http.MethodGet, "/api/resources/customers/schema", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("schema status=%d body=%s", w.Code, w.Body.String())
	}
	raw := w.Body.String()
	if strings.Contains(strings.ToLower(raw), "hooks") {
		t.Fatalf("public schema JSON leaked hooks: %s", raw)
	}
	var out resource.SchemaOutput
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal schema: %v", err)
	}
	if out.Resource.Hooks != nil {
		t.Fatalf("expected nil Hooks in public schema, got %+v", out.Resource.Hooks)
	}
}

func TestHookErrorsAbortAndRollback(t *testing.T) {
	rec, host := newEventRecorder()
	var beforeCreateErr, afterCreateErr, beforeUpdateErr, afterUpdateErr, beforeDeleteErr, afterDeleteErr error

	schema := customerSchema()
	schema.Hooks = &resource.Hooks{
		BeforeCreate: func(context.Context, resource.HookContext) error { return beforeCreateErr },
		AfterCreate:  func(context.Context, resource.HookContext) error { return afterCreateErr },
		BeforeUpdate: func(context.Context, resource.HookContext) error { return beforeUpdateErr },
		AfterUpdate:  func(context.Context, resource.HookContext) error { return afterUpdateErr },
		BeforeDelete: func(context.Context, resource.HookContext) error { return beforeDeleteErr },
		AfterDelete:  func(context.Context, resource.HookContext) error { return afterDeleteErr },
	}
	f := newFixtureWithHost(t, host, schema)

	beforeCreateErr = plugin.NewAgentError(http.StatusConflict, "LIMIT_REACHED", "Workspace limit reached.", "", false)
	w := f.request(t, http.MethodPost, "/api/resources/customers", "7", "", `{"name":"Blocked","code":"B-1"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("BeforeCreate AgentError status=%d want 409 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 0 || countAudits(t, f.db, 7, "") != 0 {
		t.Fatalf("BeforeCreate AgentError side effects: events=%d audits=%d", len(rec.published), countAudits(t, f.db, 7, ""))
	}

	beforeCreateErr = errors.New("db check failed")
	w = f.request(t, http.MethodPost, "/api/resources/customers", "7", "", `{"name":"Boom","code":"B-2"}`)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("BeforeCreate generic error status=%d want 500 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 0 || countAudits(t, f.db, 7, "") != 0 {
		t.Fatalf("BeforeCreate generic error side effects: events=%d audits=%d", len(rec.published), countAudits(t, f.db, 7, ""))
	}
	beforeCreateErr = nil

	afterCreateErr = errors.New("after create boom")
	w = f.request(t, http.MethodPost, "/api/resources/customers", "7", "", `{"name":"Rolled","code":"R-1"}`)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("AfterCreate error status=%d want 500 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 0 || countAudits(t, f.db, 7, "") != 0 {
		t.Fatalf("AfterCreate error side effects: events=%d audits=%d", len(rec.published), countAudits(t, f.db, 7, ""))
	}
	wList := f.request(t, http.MethodGet, "/api/resources/customers", "7", "", "")
	if decodeBody(t, wList)["total"].(float64) != 0 {
		t.Fatalf("AfterCreate error did not roll back row: %s", wList.Body.String())
	}
	afterCreateErr = nil

	item := f.create(t, "7", `{"name":"Good","code":"G-1"}`)
	id := item["id"].(string)
	if len(rec.published) != 1 {
		t.Fatalf("expected 1 create event, got %d", len(rec.published))
	}

	beforeUpdateErr = plugin.NewAgentError(http.StatusConflict, "LOCKED", "Record is locked.", "", false)
	w = f.request(t, http.MethodPatch, "/api/resources/customers", "7", "", `{"id":"`+id+`","name":"Changed"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("BeforeUpdate status=%d want 409 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 1 || countAudits(t, f.db, 7, "resource.customers.update") != 0 {
		t.Fatalf("BeforeUpdate error leaked event or audit")
	}
	beforeUpdateErr = nil

	afterUpdateErr = errors.New("after update boom")
	w = f.request(t, http.MethodPatch, "/api/resources/customers", "7", "", `{"id":"`+id+`","name":"Changed"}`)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("AfterUpdate status=%d want 500 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 1 || countAudits(t, f.db, 7, "resource.customers.update") != 0 {
		t.Fatalf("AfterUpdate error leaked event or audit")
	}
	wGet := f.request(t, http.MethodGet, "/api/resources/customers/get?id="+id, "7", "", "")
	if decodeBody(t, wGet)["item"].(map[string]any)["name"] != "Good" {
		t.Fatalf("AfterUpdate error did not roll back update: %s", wGet.Body.String())
	}
	afterUpdateErr = nil

	beforeDeleteErr = plugin.NewAgentError(http.StatusConflict, "IN_USE", "Record is in use.", "", false)
	w = f.approvedRequest(t, http.MethodDelete, "/api/resources/customers/delete?id="+id, "7", "", "")
	if w.Code != http.StatusConflict {
		t.Fatalf("BeforeDelete status=%d want 409 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 1 || countAudits(t, f.db, 7, "resource.customers.delete") != 0 {
		t.Fatalf("BeforeDelete error leaked event or audit")
	}
	if w := f.request(t, http.MethodGet, "/api/resources/customers/get?id="+id, "7", "", ""); w.Code != http.StatusOK {
		t.Fatalf("BeforeDelete error removed row: %d", w.Code)
	}
	beforeDeleteErr = nil

	afterDeleteErr = errors.New("after delete boom")
	w = f.approvedRequest(t, http.MethodDelete, "/api/resources/customers/delete?id="+id, "7", "", "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("AfterDelete status=%d want 500 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 1 || countAudits(t, f.db, 7, "resource.customers.delete") != 0 {
		t.Fatalf("AfterDelete error leaked event or audit")
	}
	if w := f.request(t, http.MethodGet, "/api/resources/customers/get?id="+id, "7", "", ""); w.Code != http.StatusOK {
		t.Fatalf("AfterDelete error did not roll back delete: %d", w.Code)
	}
}

func TestMountRegistersWebhookEvents(t *testing.T) {
	rec, host := newEventRecorder()
	cust := customerSchema()
	cust.Actions = []resource.Action{
		{
			Name:        "archive",
			Label:       "Archive",
			Description: "Archive a customer account.",
			Handler:     func(context.Context, resource.ActionContext) (any, error) { return nil, nil },
		},
		{
			Name:    "ping",
			Label:   "Ping",
			Handler: func(context.Context, resource.ActionContext) (any, error) { return nil, nil },
		},
	}
	note := resource.Schema{
		Slug:   "notes",
		Label:  "Note",
		Fields: []resource.Field{{Name: "body", Type: "text", Required: true}},
	}
	newFixtureWithHost(t, host, cust, note)

	byKey := make(map[string]plugin.WebhookEventDef, len(rec.defs))
	for _, d := range rec.defs {
		byKey[d.Key] = d
	}
	want := []plugin.WebhookEventDef{
		{
			Key:         "resource.customers.created",
			Group:       "Customers",
			Title:       "Customer created",
			Description: "A Customer record was created in a workspace.",
		},
		{
			Key:         "resource.customers.updated",
			Group:       "Customers",
			Title:       "Customer updated",
			Description: "A Customer record was updated in a workspace.",
		},
		{
			Key:         "resource.customers.deleted",
			Group:       "Customers",
			Title:       "Customer deleted",
			Description: "A Customer record was deleted in a workspace.",
		},
		{
			Key:         "resource.customers.action.archive",
			Group:       "Customers",
			Title:       "Archive Customer",
			Description: "Archive a customer account.",
		},
		{
			Key:         "resource.customers.action.ping",
			Group:       "Customers",
			Title:       "Ping Customer",
			Description: "Ping action ran on a Customer record in a workspace.",
		},
		{
			Key:         "resource.notes.created",
			Group:       "Note",
			Title:       "Note created",
			Description: "A Note record was created in a workspace.",
		},
		{
			Key:         "resource.notes.updated",
			Group:       "Note",
			Title:       "Note updated",
			Description: "A Note record was updated in a workspace.",
		},
		{
			Key:         "resource.notes.deleted",
			Group:       "Note",
			Title:       "Note deleted",
			Description: "A Note record was deleted in a workspace.",
		},
	}
	if len(rec.defs) != len(want) {
		t.Fatalf("registered %d defs, want %d: %+v", len(rec.defs), len(want), rec.defs)
	}
	for _, w := range want {
		got, ok := byKey[w.Key]
		if !ok {
			t.Fatalf("missing webhook event def %q", w.Key)
		}
		if got != w {
			t.Fatalf("def %q = %+v, want %+v", w.Key, got, w)
		}
	}

	failRec, failHost := newEventRecorder()
	badPlugin := resource.NewPlugin("crm", resource.Schema{Slug: "bad"})
	badPlugin.Mount(nil, &plugin.Context{Host: failHost})
	if len(failRec.defs) != 0 {
		t.Fatalf("compile failure should not register events, got %+v", failRec.defs)
	}

	gdb, err := gorm.Open(sqlite.Open("file:eventregfail?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := gdb.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := gdb.AutoMigrate(&ontology.AppliedSpec{}); err != nil {
		t.Fatal(err)
	}
	regFailRec, regFailHost := newEventRecorder()
	p := resource.NewPlugin("crm", note)
	p.Mount(nil, &plugin.Context{
		DB:               gdb,
		Host:             regFailHost,
		RegisterEndpoint: func(any) error { return errors.New("boom") },
	})
	if len(regFailRec.defs) != 0 {
		t.Fatalf("failed endpoint registration should not register events, got %+v", regFailRec.defs)
	}
}

func TestBulkHooksEventsAndAtomicity(t *testing.T) {
	rec, host := newEventRecorder()
	var updateHooks []string
	var deleteHooks []string
	var failUpdateOnID string
	var failDeleteOnID string

	schema := customerSchema()
	schema.Hooks = &resource.Hooks{
		BeforeUpdate: func(_ context.Context, h resource.HookContext) error {
			updateHooks = append(updateHooks, "before:"+h.ID)
			if h.ID == failUpdateOnID {
				return plugin.NewAgentError(http.StatusConflict, "BULK_REJECT", "Rejected in bulk update.", "", false)
			}
			return nil
		},
		AfterUpdate: func(_ context.Context, h resource.HookContext) error {
			updateHooks = append(updateHooks, "after:"+h.ID)
			return nil
		},
		BeforeDelete: func(_ context.Context, h resource.HookContext) error {
			deleteHooks = append(deleteHooks, "before:"+h.ID)
			if h.ID == failDeleteOnID {
				return errors.New("rejected in bulk delete")
			}
			return nil
		},
		AfterDelete: func(_ context.Context, h resource.HookContext) error {
			deleteHooks = append(deleteHooks, "after:"+h.ID)
			return nil
		},
	}

	f := newFixtureWithHost(t, host, schema)
	r1 := f.create(t, "7", `{"name":"One","code":"C-1"}`)
	r2 := f.create(t, "7", `{"name":"Two","code":"C-2"}`)
	other := f.create(t, "8", `{"name":"Other","code":"C-3"}`)
	id1 := r1["id"].(string)
	id2 := r2["id"].(string)
	idOther := other["id"].(string)
	rec.published = nil

	body := `{"action":"update","ids":["` + id1 + `","missing","` + idOther + `","` + id2 + `"],"patch":{"status":"paused"}}`
	w := f.approvedRequest(t, http.MethodPost, "/api/resources/customers/bulk", "7", "51", body)
	if w.Code != http.StatusOK {
		t.Fatalf("bulk update status=%d body=%s", w.Code, w.Body.String())
	}
	if decodeBody(t, w)["affected"].(float64) != 2 {
		t.Fatalf("bulk update affected=%s", w.Body.String())
	}
	wantHooks := []string{"before:" + id1, "after:" + id1, "before:" + id2, "after:" + id2}
	if strings.Join(updateHooks, ",") != strings.Join(wantHooks, ",") {
		t.Fatalf("bulk update hooks = %v, want %v", updateHooks, wantHooks)
	}
	if len(rec.published) != 2 {
		t.Fatalf("expected 2 bulk update events, got %d", len(rec.published))
	}
	for i, wantID := range []string{id1, id2} {
		ev := rec.published[i]
		if ev.orgID != 7 || ev.event != "resource.customers.updated" || ev.data["id"] != wantID || ev.data["actorId"] != uint(51) {
			t.Fatalf("bulk update event[%d] = %+v", i, ev)
		}
		if ev.data["previous"].(map[string]any)["status"] != "active" || ev.data["record"].(map[string]any)["status"] != "paused" {
			t.Fatalf("bulk update event[%d] records = %#v", i, ev.data)
		}
	}
	if countAudits(t, f.db, 7, "resource.customers.bulk_update") != 1 {
		t.Fatalf("expected 1 bulk_update audit row")
	}

	rec.published = nil
	updateHooks = nil
	failUpdateOnID = id2
	body = `{"action":"update","ids":["` + id1 + `","` + id2 + `"],"patch":{"status":"active"}}`
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/customers/bulk", "7", "51", body)
	if w.Code != http.StatusConflict {
		t.Fatalf("bulk update rollback status=%d want 409 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 0 {
		t.Fatalf("rolled back bulk update emitted %d events", len(rec.published))
	}
	if countAudits(t, f.db, 7, "resource.customers.bulk_update") != 1 {
		t.Fatalf("rolled back bulk update wrote audit row")
	}
	wGet := f.request(t, http.MethodGet, "/api/resources/customers/get?id="+id1, "7", "", "")
	if decodeBody(t, wGet)["item"].(map[string]any)["status"] != "paused" {
		t.Fatalf("bulk update did not roll back first record: %s", wGet.Body.String())
	}
	failUpdateOnID = ""

	rec.published = nil
	failDeleteOnID = id2
	body = `{"action":"delete","ids":["` + id1 + `","` + id2 + `"]}`
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/customers/bulk", "7", "52", body)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("bulk delete rollback status=%d want 500 body=%s", w.Code, w.Body.String())
	}
	if len(rec.published) != 0 || countAudits(t, f.db, 7, "resource.customers.bulk_delete") != 0 {
		t.Fatalf("rolled back bulk delete emitted events or audit")
	}
	if w := f.request(t, http.MethodGet, "/api/resources/customers/get?id="+id1, "7", "", ""); w.Code != http.StatusOK {
		t.Fatalf("bulk delete did not roll back first record: %d", w.Code)
	}
	failDeleteOnID = ""

	rec.published = nil
	deleteHooks = nil
	body = `{"action":"delete","ids":["` + id1 + `","missing","` + idOther + `","` + id2 + `"]}`
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/customers/bulk", "7", "52", body)
	if w.Code != http.StatusOK || decodeBody(t, w)["affected"].(float64) != 2 {
		t.Fatalf("bulk delete status=%d body=%s", w.Code, w.Body.String())
	}
	wantDelHooks := []string{"before:" + id1, "after:" + id1, "before:" + id2, "after:" + id2}
	if strings.Join(deleteHooks, ",") != strings.Join(wantDelHooks, ",") {
		t.Fatalf("bulk delete hooks = %v, want %v", deleteHooks, wantDelHooks)
	}
	if len(rec.published) != 2 {
		t.Fatalf("expected 2 bulk delete events, got %d", len(rec.published))
	}
	for i, wantID := range []string{id1, id2} {
		ev := rec.published[i]
		if ev.orgID != 7 || ev.event != "resource.customers.deleted" || ev.data["id"] != wantID || ev.data["actorId"] != uint(52) {
			t.Fatalf("bulk delete event[%d] = %+v", i, ev)
		}
	}
	if countAudits(t, f.db, 7, "resource.customers.bulk_delete") != 1 {
		t.Fatalf("expected 1 bulk_delete audit row")
	}

	rec.published = nil
	deleteHooks = nil
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/customers/bulk", "7", "52", `{"action":"delete","ids":["missing"]}`)
	if w.Code != http.StatusOK || decodeBody(t, w)["affected"].(float64) != 0 {
		t.Fatalf("zero-match bulk delete = %d %s", w.Code, w.Body.String())
	}
	if len(deleteHooks) != 0 || len(rec.published) != 0 {
		t.Fatalf("zero-match bulk delete ran hooks=%d or events=%d", len(deleteHooks), len(rec.published))
	}
	if countAudits(t, f.db, 7, "resource.customers.bulk_delete") != 2 {
		t.Fatalf("expected 2 bulk_delete audit rows after zero-match")
	}
}

func TestActionHooksAndEvents(t *testing.T) {
	rec, host := newEventRecorder()
	var updateHookCalls int
	var rejectUpdate error

	schema := customerSchema()
	schema.Hooks = &resource.Hooks{
		BeforeUpdate: func(context.Context, resource.HookContext) error {
			updateHookCalls++
			return rejectUpdate
		},
		AfterUpdate: func(context.Context, resource.HookContext) error {
			updateHookCalls++
			return nil
		},
	}
	schema.Actions = []resource.Action{
		{
			Name:  "ping",
			Label: "Ping",
			Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
				return map[string]any{"pong": ac.Record["code"]}, nil
			},
		},
		{
			Name:  "pause",
			Label: "Pause",
			Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
				updated, err := ac.UpdateRecord(map[string]any{"status": "paused"})
				if err != nil {
					return nil, err
				}
				return map[string]any{"status": updated["status"]}, nil
			},
		},
		{
			Name:  "fail",
			Label: "Fail",
			Handler: func(context.Context, resource.ActionContext) (any, error) {
				return nil, plugin.NewAgentError(http.StatusConflict, "ACTION_FAILED", "Action failed.", "", false)
			},
		},
	}

	f := newFixtureWithHost(t, host, schema)
	item := f.create(t, "7", `{"name":"Acme","code":"A-1"}`)
	id := item["id"].(string)
	rec.published = nil

	w := f.request(t, http.MethodPost, "/api/resources/customers/actions/ping", "7", "61", `{"id":"`+id+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("ping status=%d body=%s", w.Code, w.Body.String())
	}
	if updateHookCalls != 0 {
		t.Fatalf("ping should not run update hooks, got %d", updateHookCalls)
	}
	if len(rec.published) != 1 {
		t.Fatalf("expected 1 event for ping, got %d", len(rec.published))
	}
	ev := rec.published[0]
	if ev.orgID != 7 || ev.event != "resource.customers.action.ping" {
		t.Fatalf("unexpected ping event: %+v", ev)
	}
	if ev.data["resource"] != "customers" || ev.data["id"] != id || ev.data["action"] != "ping" || ev.data["actorId"] != uint(61) {
		t.Fatalf("unexpected ping event data: %#v", ev.data)
	}
	if ev.data["record"].(map[string]any)["status"] != "active" {
		t.Fatalf("unexpected ping event record: %#v", ev.data["record"])
	}

	rec.published = nil
	w = f.request(t, http.MethodPost, "/api/resources/customers/actions/pause", "7", "62", `{"id":"`+id+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("pause status=%d body=%s", w.Code, w.Body.String())
	}
	if updateHookCalls != 2 {
		t.Fatalf("pause should run before+after update hooks, got %d", updateHookCalls)
	}
	if len(rec.published) != 2 {
		t.Fatalf("expected 2 events for pause (updated + action), got %d", len(rec.published))
	}
	if rec.published[0].event != "resource.customers.updated" {
		t.Fatalf("first event should be updated, got %s", rec.published[0].event)
	}
	if rec.published[1].event != "resource.customers.action.pause" {
		t.Fatalf("second event should be action.pause, got %s", rec.published[1].event)
	}
	if rec.published[1].data["record"].(map[string]any)["status"] != "active" {
		t.Fatalf("action event should carry pre-action record, got %#v", rec.published[1].data["record"])
	}

	rec.published = nil
	w = f.request(t, http.MethodPost, "/api/resources/customers/actions/fail", "7", "63", `{"id":"`+id+`"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("fail status=%d want 409", w.Code)
	}
	if len(rec.published) != 0 || countAudits(t, f.db, 7, "resource.customers.action.fail") != 0 {
		t.Fatalf("failed action emitted event or audit")
	}

	rec.published = nil
	rejectUpdate = plugin.NewAgentError(http.StatusConflict, "UPDATE_BLOCKED", "Blocked.", "", false)
	w = f.request(t, http.MethodPost, "/api/resources/customers/actions/pause", "7", "64", `{"id":"`+id+`"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("rejected update inside action status=%d want 409", w.Code)
	}
	if len(rec.published) != 0 || countAudits(t, f.db, 7, "resource.customers.action.pause") != 1 {
		t.Fatalf("rejected update inside action emitted events=%d or extra audit", len(rec.published))
	}
}

func TestNoEventsOnNoOpValidationConflictOrReads(t *testing.T) {
	rec, host := newEventRecorder()
	var beforeCreateCalls, afterCreateCalls, updateHookCalls int

	accounts := resource.Schema{
		Slug:        "accounts",
		Label:       "Account",
		PluralLabel: "Accounts",
		Fields:      []resource.Field{{Name: "name", Type: "string", Required: true}},
	}
	contacts := resource.Schema{
		Slug:        "contacts",
		Label:       "Contact",
		PluralLabel: "Contacts",
		Fields: []resource.Field{
			{Name: "email", Type: "email", Required: true, Unique: true},
			{Name: "status", Type: "string", Options: []string{"active", "paused"}, Default: strptr("active")},
			{Name: "locked", Type: "string", ReadOnly: true},
			{Name: "account_id", Type: "string", Relation: &resource.Relation{Resource: "accounts", LabelField: "name"}},
		},
		Hooks: &resource.Hooks{
			BeforeCreate: func(context.Context, resource.HookContext) error {
				beforeCreateCalls++
				return nil
			},
			AfterCreate: func(context.Context, resource.HookContext) error {
				afterCreateCalls++
				return nil
			},
			BeforeUpdate: func(context.Context, resource.HookContext) error {
				updateHookCalls++
				return nil
			},
			AfterUpdate: func(context.Context, resource.HookContext) error {
				updateHookCalls++
				return nil
			},
		},
	}

	f := newFixtureWithHost(t, host, accounts, contacts)

	if w := f.request(t, http.MethodPost, "/api/resources/contacts", "7", "", `{"status":"active"}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing required status=%d", w.Code)
	}
	if w := f.request(t, http.MethodPost, "/api/resources/contacts", "7", "", `{"email":"a@b.com","status":"bad"}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad option status=%d", w.Code)
	}
	if w := f.request(t, http.MethodPost, "/api/resources/contacts", "7", "", `{"email":"a@b.com","locked":"x"}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("readonly status=%d", w.Code)
	}
	if w := f.request(t, http.MethodPost, "/api/resources/contacts", "7", "", `{"email":"a@b.com","account_id":"missing-acct"}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad relation status=%d", w.Code)
	}
	if beforeCreateCalls != 0 || afterCreateCalls != 0 || len(rec.published) != 0 {
		t.Fatalf("invalid creates triggered hooks=%d/%d or events=%d", beforeCreateCalls, afterCreateCalls, len(rec.published))
	}

	w := f.request(t, http.MethodPost, "/api/resources/contacts", "7", "", `{"email":"a@b.com"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("valid create status=%d body=%s", w.Code, w.Body.String())
	}
	id := decodeBody(t, w)["item"].(map[string]any)["id"].(string)
	rec.published = nil
	beforeCreateCalls = 0
	afterCreateCalls = 0

	if w := f.request(t, http.MethodPost, "/api/resources/contacts", "7", "", `{"email":"a@b.com"}`); w.Code != http.StatusConflict {
		t.Fatalf("duplicate unique status=%d want 409", w.Code)
	}
	if beforeCreateCalls != 1 || afterCreateCalls != 0 || len(rec.published) != 0 {
		t.Fatalf("duplicate unique hooks=%d/%d events=%d", beforeCreateCalls, afterCreateCalls, len(rec.published))
	}

	if w := f.request(t, http.MethodPatch, "/api/resources/contacts", "7", "", `{"id":"`+id+`"}`); w.Code != http.StatusOK {
		t.Fatalf("noop patch status=%d", w.Code)
	}
	if w := f.request(t, http.MethodPatch, "/api/resources/contacts", "7", "", `{"id":"`+id+`","status":"bad"}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid patch status=%d", w.Code)
	}
	if w := f.request(t, http.MethodGet, "/api/resources/contacts", "7", "", ""); w.Code != http.StatusOK {
		t.Fatalf("list status=%d", w.Code)
	}
	if w := f.request(t, http.MethodGet, "/api/resources/contacts/get?id="+id, "7", "", ""); w.Code != http.StatusOK {
		t.Fatalf("get status=%d", w.Code)
	}
	if updateHookCalls != 0 || len(rec.published) != 0 {
		t.Fatalf("noop/invalid/reads triggered updateHooks=%d events=%d", updateHookCalls, len(rec.published))
	}
}

func TestEventsTenantIsolation(t *testing.T) {
	rec, host := newEventRecorder()
	var hookCalls int
	schema := customerSchema()
	schema.Hooks = &resource.Hooks{
		BeforeUpdate: func(context.Context, resource.HookContext) error {
			hookCalls++
			return nil
		},
		BeforeDelete: func(context.Context, resource.HookContext) error {
			hookCalls++
			return nil
		},
	}
	f := newFixtureWithHost(t, host, schema)

	r7 := f.create(t, "7", `{"name":"Org7","code":"O7"}`)
	r8 := f.create(t, "8", `{"name":"Org8","code":"O8"}`)
	if len(rec.published) != 2 || rec.published[0].orgID != 7 || rec.published[1].orgID != 8 {
		t.Fatalf("create event orgIDs wrong: %+v", rec.published)
	}

	rec.published = nil
	id7 := r7["id"].(string)
	if w := f.request(t, http.MethodPatch, "/api/resources/customers", "8", "", `{"id":"`+id7+`","name":"Hack"}`); w.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant patch status=%d want 404", w.Code)
	}
	if w := f.approvedRequest(t, http.MethodDelete, "/api/resources/customers/delete?id="+id7, "8", "", ""); w.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant delete status=%d want 404", w.Code)
	}
	if hookCalls != 0 || len(rec.published) != 0 {
		t.Fatalf("cross-tenant attempts triggered hooks=%d or events=%d", hookCalls, len(rec.published))
	}
	_ = r8
}
