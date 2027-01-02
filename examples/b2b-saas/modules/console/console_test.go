package console

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/ontology"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/testkit"
)

type publishedEvent struct {
	orgID   uint
	topic   string
	payload map[string]any
}

type fakeRealtimeBroker struct {
	events []publishedEvent
	err    error
}

func (b *fakeRealtimeBroker) Publish(orgID uint, topic string, payload any) error {
	if b.err != nil {
		return b.err
	}
	m, _ := payload.(map[string]any)
	b.events = append(b.events, publishedEvent{orgID: orgID, topic: topic, payload: m})
	return nil
}

func setupConsoleTables(t *testing.T, env *testkit.Env) {
	t.Helper()
	if err := env.AutoMigrate(&ontology.AppliedSpec{}); err != nil {
		t.Fatalf("migrate ontology bookkeeping: %v", err)
	}
	specs := []ontology.Spec{
		{
			Slug: "customers", Label: "Customer", Scope: ontology.ScopeOrg,
			Fields:     []ontology.Field{{Name: "name", Type: ontology.TypeString, Required: true}},
			Operations: ontology.AllowAllOperations(),
		},
		{
			Slug: "projects", Label: "Project", Scope: ontology.ScopeOrg,
			Fields:     []ontology.Field{{Name: "name", Type: ontology.TypeString, Required: true}},
			Operations: ontology.AllowAllOperations(),
		},
		{
			Slug: "contracts", Label: "Contract", Scope: ontology.ScopeOrg,
			Fields:     []ontology.Field{{Name: "title", Type: ontology.TypeString, Required: true}},
			Operations: ontology.AllowAllOperations(),
		},
		{
			Slug: "invoices", Label: "Invoice", Scope: ontology.ScopeOrg,
			Fields: []ontology.Field{
				{Name: "number", Type: ontology.TypeString, Required: true},
				{Name: "status", Type: ontology.TypeString},
				{Name: "amount", Type: ontology.TypeString},
			},
			Operations: ontology.AllowAllOperations(),
		},
	}
	if err := ontology.Apply(context.Background(), env.DB, "sqlite", specs); err != nil {
		t.Fatalf("apply ontology specs: %v", err)
	}
}

func TestConsolePluginMetadata(t *testing.T) {
	p := &Plugin{AppTitle: "B2B SaaS"}
	if p.Name() != "console" {
		t.Fatalf("Name() = %q", p.Name())
	}
	info := p.Describe()
	if !info.EnabledByDefault || info.Category != plugin.CategoryUtilities {
		t.Fatalf("unexpected plugin info: %+v", info)
	}
}

func TestConsoleSummaryAndRemindTenantIsolation(t *testing.T) {
	env := testkit.New(t)
	setupConsoleTables(t, env)
	broker := &fakeRealtimeBroker{}

	p := &Plugin{AppTitle: "B2B SaaS"}
	p.Mount(nil, &plugin.Context{
		TenantDB: func(orgID uint) *plugin.TenantDB {
			tdb, err := env.TenantDB(orgID)
			if err != nil {
				return nil
			}
			return tdb
		},
		Realtime: func() plugin.RealtimeBroker { return broker },
	})

	now := time.Now().UTC()
	for _, row := range []map[string]any{
		{"id": "cust-a1", "org_id": uint(1), "name": "Acme", "created_at": now, "updated_at": now},
		{"id": "cust-b1", "org_id": uint(2), "name": "Beta", "created_at": now, "updated_at": now},
	} {
		if err := env.DB.Table(ontology.TableName("customers")).Create(row).Error; err != nil {
			t.Fatalf("seed customer: %v", err)
		}
	}
	for _, row := range []map[string]any{
		{"id": "inv-a1", "org_id": uint(1), "number": "INV-1001", "status": "sent", "amount": "1250.00", "created_at": now, "updated_at": now},
		{"id": "inv-a2", "org_id": uint(1), "number": "INV-1002", "status": "paid", "amount": "500.00", "created_at": now, "updated_at": now},
		{"id": "inv-b1", "org_id": uint(2), "number": "INV-2001", "status": "draft", "amount": "900.00", "created_at": now, "updated_at": now},
	} {
		if err := env.DB.Table(ontology.TableName("invoices")).Create(row).Error; err != nil {
			t.Fatalf("seed invoice: %v", err)
		}
	}

	ctxA := env.Context(testkit.Actor{OrgID: 1, UserID: 10, Role: "owner"})
	ctxB := env.Context(testkit.Actor{OrgID: 2, UserID: 20, Role: "owner"})

	sumA, err := p.summary(ctxA, SummaryInput{})
	if err != nil {
		t.Fatalf("summary org A: %v", err)
	}
	if sumA.Customers != 1 || sumA.OpenInvoices != 1 || sumA.PaidInvoices != 1 || sumA.VoidInvoices != 0 {
		t.Fatalf("unexpected org A summary: %+v", sumA)
	}

	sumB, err := p.summary(ctxB, SummaryInput{})
	if err != nil {
		t.Fatalf("summary org B: %v", err)
	}
	if sumB.Customers != 1 || sumB.OpenInvoices != 1 || sumB.PaidInvoices != 0 {
		t.Fatalf("unexpected org B summary: %+v", sumB)
	}

	res, err := p.remindInvoice(ctxA, RemindInvoiceInput{ID: "inv-a1", Note: "Due Friday"})
	if err != nil {
		t.Fatalf("remind org A invoice: %v", err)
	}
	if !res.OK || res.Number != "INV-1001" || res.Topic != "invoices" {
		t.Fatalf("unexpected remind output: %+v", res)
	}
	if len(broker.events) != 1 || broker.events[0].orgID != 1 || broker.events[0].topic != "invoices" {
		t.Fatalf("unexpected published events: %+v", broker.events)
	}
	if broker.events[0].payload["number"] != "INV-1001" || broker.events[0].payload["note"] != "Due Friday" {
		t.Fatalf("unexpected event payload: %+v", broker.events[0].payload)
	}

	if _, err := p.remindInvoice(ctxB, RemindInvoiceInput{ID: "inv-a1"}); err == nil {
		t.Fatal("expected cross-tenant remind to fail")
	} else if ae, ok := plugin.AsAgentError(err); !ok || ae.HTTPCode != 404 {
		t.Fatalf("cross-tenant remind err = %v, want 404 agent error", err)
	}

	if _, err := p.remindInvoice(ctxA, RemindInvoiceInput{ID: "inv-a2"}); err == nil {
		t.Fatal("expected paid invoice remind to fail")
	} else if ae, ok := plugin.AsAgentError(err); !ok || ae.HTTPCode != 409 {
		t.Fatalf("paid invoice remind err = %v, want 409 agent error", err)
	}

	broker.err = errors.New("broker offline")
	if _, err := p.remindInvoice(ctxA, RemindInvoiceInput{ID: "inv-a1"}); err == nil {
		t.Fatal("expected publish failure to fail the reminder")
	} else if ae, ok := plugin.AsAgentError(err); !ok || ae.HTTPCode != 503 {
		t.Fatalf("publish failure err = %v, want 503 agent error", err)
	}
	broker.err = nil

	unwired := &Plugin{}
	unwired.Mount(nil, &plugin.Context{
		TenantDB: func(orgID uint) *plugin.TenantDB {
			tdb, err := env.TenantDB(orgID)
			if err != nil {
				return nil
			}
			return tdb
		},
	})
	if _, err := unwired.remindInvoice(ctxA, RemindInvoiceInput{ID: "inv-a1"}); err == nil {
		t.Fatal("expected missing realtime broker to fail the reminder")
	} else if ae, ok := plugin.AsAgentError(err); !ok || ae.HTTPCode != 503 {
		t.Fatalf("missing realtime err = %v, want 503 agent error", err)
	}
}
