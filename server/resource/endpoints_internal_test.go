package resource

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/ontology"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func directSchema() Schema {
	return Schema{
		Slug:        "notes",
		Label:       "Note",
		PluralLabel: "Notes",
		Fields: []Field{
			{Name: "title", Type: "string", Required: true, ListColumn: true},
			{Name: "status", Type: "string", Options: []string{"active", "archived"}, ListColumn: true},
			{Name: "rating", Type: "integer", Sortable: true},
			{Name: "locked", Type: "string", ReadOnly: true},
		},
	}
}

func newDirectService(t *testing.T, schema Schema) (*service, *gorm.DB) {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:direct-%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := gdb.AutoMigrate(&models.AuditLog{}, &ontology.AppliedSpec{}); err != nil {
		t.Fatal(err)
	}
	p := NewPlugin("crm", schema)
	if p.err != nil {
		t.Fatal(p.err)
	}
	if err := ontology.Apply(context.Background(), gdb, gdb.Name(), []ontology.Spec{p.compiled[0].spec}); err != nil {
		t.Fatal(err)
	}
	return &service{owner: "crm", c: p.compiled[0], db: gdb}, gdb
}

func TestServiceDirectDefaultsValidationAndHelpers(t *testing.T) {
	s, _ := newDirectService(t, directSchema())
	ctx := plugin.WithUserID(plugin.WithOrgID(context.Background(), 1), 7)
	plain := context.Background()

	first, err := s.create(ctx, map[string]any{"title": "Alpha", "status": "active", "rating": 3})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.create(ctx, map[string]any{"title": "Beta"}); err != nil {
		t.Fatalf("create second: %v", err)
	}
	list, err := s.list(ctx, ListInput{})
	if err != nil || list.Page != 1 || list.PageSize != 20 || list.Total != 2 {
		t.Fatalf("default list = %+v, %v", list, err)
	}
	if _, err := s.list(ctx, ListInput{PageSize: 201}); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("pageSize 201 = %v", err)
	}
	if _, err := s.list(plain, ListInput{}); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("list without tenant = %v", err)
	}
	if _, err := s.get(ctx, "  "); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("blank get id = %v", err)
	}
	if _, err := s.get(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing get = %v", err)
	}
	if _, err := s.get(plain, first.Item["id"].(string)); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("get without tenant = %v", err)
	}

	for _, raw := range []map[string]any{nil, {"id": 5}, {"id": " "}, {"id": first.Item["id"], "locked": "x"}, {"id": first.Item["id"], "rating": "abc"}} {
		if _, err := s.update(ctx, raw); err == nil {
			t.Fatalf("update %v accepted", raw)
		}
	}
	if _, err := s.update(ctx, map[string]any{"id": first.Item["id"], "title": "Updated"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if _, err := s.update(plain, map[string]any{"id": first.Item["id"], "title": "No tenant"}); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("update without tenant = %v", err)
	}
	if _, err := s.create(ctx, nil); err == nil {
		t.Fatal("create nil body accepted")
	}
	if _, err := s.create(ctx, map[string]any{"title": 5}); err == nil {
		t.Fatalf("create with invalid title accepted")
	}
	if _, err := s.create(plain, map[string]any{"title": "No tenant"}); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("create without tenant = %v", err)
	}
	if _, err := s.remove(ctx, " "); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("remove blank id = %v", err)
	}
	if _, err := s.remove(plain, first.Item["id"].(string)); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("remove without tenant = %v", err)
	}

	for _, in := range []BulkInput{
		{},
		{Action: "upsert", IDs: []string{"x"}},
		{Action: "delete"},
		{Action: "update", IDs: []string{"x"}},
		{Action: "update", IDs: []string{"x"}, Patch: map[string]any{"locked": "x"}},
		{Action: "update", IDs: []string{"x"}, Patch: map[string]any{"rating": "bad"}},
		{Action: "delete", IDs: make([]string, 201)},
	} {
		if _, err := s.bulk(ctx, in); err == nil {
			t.Fatalf("bulk %+v accepted", in)
		}
	}
	if _, err := s.bulk(plain, BulkInput{Action: "delete", IDs: []string{"x"}}); !errors.Is(err, ErrNoTenant) {
		t.Fatalf("bulk without tenant = %v", err)
	}
	if _, err := s.bulk(ctx, BulkInput{Action: "update", IDs: []string{first.Item["id"].(string)}, Patch: map[string]any{"title": "Bulk"}}); err != nil {
		t.Fatalf("bulk update: %v", err)
	}

	for _, raw := range []string{"{bad", "[]", `{"status":{"eq":3}}`, `{"rating":{"bad":"x"}}`, `{"title":{"contains":5}}`, `{"missing":"x"}`, `{"rating":{"gte":"abc"}}`} {
		if _, err := s.parseFilters(raw); !errors.Is(err, ErrInvalidFilter) {
			t.Fatalf("parseFilters(%q) = %v", raw, err)
		}
	}
	if clauses, err := s.parseFilters(""); err != nil || len(clauses) != 0 {
		t.Fatalf("empty filter = %v, %v", clauses, err)
	}
	if _, err := s.applyQuery(s.db.Model(&map[string]any{}), []filterClause{{field: "title", op: "bogus"}}, ""); !errors.Is(err, ErrInvalidFilter) {
		t.Fatalf("unknown operator = %v", err)
	}
	if order, err := s.orderClause("rating, ,-rating"); err != nil || !strings.Contains(order, "rating") {
		t.Fatalf("order = %q, %v", order, err)
	}
	if order, err := s.orderClause(" , "); err != nil || order != "created_at DESC" {
		t.Fatalf("default order = %q, %v", order, err)
	}
	if _, err := s.orderClause("missing"); !errors.Is(err, ErrInvalidSort) {
		t.Fatalf("missing sort field = %v", err)
	}
}

func TestServiceDirectSearchDisabledAndErrors(t *testing.T) {
	s, _ := newDirectService(t, Schema{
		Slug:   "counters",
		Label:  "Counter",
		Fields: []Field{{Name: "value", Type: "integer"}},
	})
	ctx := plugin.WithOrgID(context.Background(), 1)
	if _, err := s.list(ctx, ListInput{Q: "x"}); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("search without searchable field = %v", err)
	}
	if err := s.register(nil); err == nil {
		t.Fatal("register nil context accepted")
	}
	if err := s.register(&plugin.Context{}); err == nil {
		t.Fatal("register without RegisterEndpoint accepted")
	}
	for _, err := range []error{ErrNotFound, ErrNoTenant, ErrNoDatabase, ErrInvalidFilter, ErrInvalidBulk, errors.New("boom")} {
		if _, ok := plugin.AsAgentError(agentError(err)); !ok {
			t.Fatalf("agentError(%v) did not return an agent error", err)
		}
	}
	if _, ok := plugin.AsAgentError(agentError(ontology.Errors{{Code: "invalid", Path: "value", Message: "bad"}})); !ok {
		t.Fatal("ontology error did not map to an agent error")
	}

	gdb2, err := gorm.Open(sqlite.Open("file:direct-closed?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := gdb2.DB()
	if err != nil {
		t.Fatal(err)
	}
	_ = sqlDB.Close()
	closed := &service{owner: s.owner, c: s.c, db: gdb2}
	if _, err := closed.list(ctx, ListInput{}); err == nil {
		t.Fatal("list on closed database succeeded")
	}
	if _, err := closed.create(ctx, map[string]any{"value": 1}); err == nil {
		t.Fatal("create on closed database succeeded")
	}
	if _, err := closed.get(ctx, "x"); err == nil {
		t.Fatal("get on closed database succeeded")
	}
	if err := closed.audit(gdb2, ctx, "create", "x", map[string]any{"a": 1}); err == nil {
		t.Fatal("audit on closed database succeeded")
	}
}

func TestPublicSchemaStripsHooksAndNilHostSafe(t *testing.T) {
	schema := directSchema()
	schema.Hooks = &Hooks{
		BeforeCreate: func(context.Context, HookContext) error { return nil },
	}
	s, _ := newDirectService(t, schema)
	pub := s.c.publicSchema()
	if pub.Hooks != nil {
		t.Fatalf("publicSchema did not strip Hooks: %+v", pub.Hooks)
	}
	s.registerEvents()
	s.publishEvent(1, "resource.notes.created", map[string]any{"id": "1"})
}
