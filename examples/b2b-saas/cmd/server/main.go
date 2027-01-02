package main

import (
	"context"
	"os"
	"time"

	"example.com/b2b-saas/modules/console"
	"github.com/octarq-org/octarq/server/boot"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/resource"
)

var b2bSchemas = []resource.Schema{
	{
		Slug:        "customers",
		Label:       "Customer",
		PluralLabel: "Customers",
		Icon:        "building-2",
		Description: "Tenant-scoped B2B accounts with billing tier, onboarding schedule, and credit limit.",
		Fields: []resource.Field{
			{Name: "name", Type: "string", Label: "Name", Required: true, ListColumn: true},
			{Name: "email", Type: "email", Label: "Email", Widget: "email", Indexed: true, ListColumn: true},
			{Name: "website", Type: "url", Label: "Website", Widget: "url"},
			{Name: "status", Type: "string", Label: "Status", Options: []string{"active", "prospect", "churned"}, Default: strPtr("prospect"), ListColumn: true},
			{Name: "tier", Type: "string", Label: "Tier", Options: []string{"starter", "growth", "enterprise"}, Default: strPtr("starter"), ListColumn: true},
			{Name: "tags", Type: "tags", Label: "Tags", Widget: "tags"},
			{Name: "onboarding_time", Type: "time", Label: "Onboarding time", Widget: "time"},
			{Name: "credit_limit", Type: "decimal", Label: "Credit limit", Widget: "decimal"},
			{Name: "notes", Type: "text", Label: "Notes", Widget: "textarea"},
		},
		SearchFields: []string{"name", "email"},
	},
	{
		Slug:        "projects",
		Label:       "Project",
		PluralLabel: "Projects",
		Icon:        "folder-kanban",
		Description: "Customer delivery projects with budget, go-live window, service scope, and team members.",
		Fields: []resource.Field{
			{Name: "name", Type: "string", Label: "Name", Required: true, ListColumn: true},
			{Name: "customer_id", Type: "string", Label: "Customer", Required: true, Indexed: true, ListColumn: true, Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
			{Name: "status", Type: "string", Label: "Status", Options: []string{"planned", "active", "paused", "completed"}, Default: strPtr("planned"), ListColumn: true},
			{Name: "budget", Type: "decimal", Label: "Budget", Widget: "decimal", ListColumn: true},
			{Name: "start_date", Type: "date", Label: "Start date", Widget: "date"},
			{Name: "go_live_time", Type: "time", Label: "Go-live time", Widget: "time"},
			{Name: "services", Type: "multiselect", Label: "Services", Widget: "multiselect", Options: []string{"onboarding", "migration", "support", "training"}},
			{Name: "members", Type: "tags", Label: "Members", Widget: "tags"},
		},
		SearchFields: []string{"name"},
	},
	{
		Slug:        "contracts",
		Label:       "Contract",
		PluralLabel: "Contracts",
		Icon:        "file-signature",
		Description: "Commercial agreements linked to a customer and covered projects with rich-text terms.",
		Fields: []resource.Field{
			{Name: "title", Type: "string", Label: "Title", Required: true, ListColumn: true},
			{Name: "customer_id", Type: "string", Label: "Customer", Required: true, Indexed: true, ListColumn: true, Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
			{Name: "project_ids", Type: "string", Label: "Projects", Relation: &resource.Relation{Resource: "projects", LabelField: "name", Many: true}},
			{Name: "status", Type: "string", Label: "Status", Options: []string{"draft", "active", "expired", "terminated"}, Default: strPtr("draft"), ListColumn: true},
			{Name: "value", Type: "decimal", Label: "Value", Widget: "decimal", ListColumn: true},
			{Name: "billing_frequency", Type: "string", Label: "Billing frequency", Options: []string{"monthly", "annual"}, Default: strPtr("annual")},
			{Name: "signed_date", Type: "date", Label: "Signed date", Widget: "date"},
			{Name: "renewal_time", Type: "time", Label: "Renewal time", Widget: "time"},
			{Name: "terms", Type: "rich-text", Label: "Terms", Widget: "rich-text"},
			{Name: "document_id", Type: "file", Label: "Document", Widget: "upload"},
		},
		SearchFields: []string{"title"},
	},
	{
		Slug:        "invoices",
		Label:       "Invoice",
		PluralLabel: "Invoices",
		Icon:        "receipt",
		Description: "Customer invoices with approval-gated voiding, payment settlement, and line items.",
		Fields: []resource.Field{
			{Name: "number", Type: "string", Label: "Number", Required: true, Unique: true, Indexed: true, ListColumn: true},
			{Name: "customer_id", Type: "string", Label: "Customer", Required: true, Indexed: true, ListColumn: true, Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
			{Name: "contract_id", Type: "string", Label: "Contract", Indexed: true, Relation: &resource.Relation{Resource: "contracts", LabelField: "title"}},
			{Name: "project_id", Type: "string", Label: "Project", Indexed: true, Relation: &resource.Relation{Resource: "projects", LabelField: "name"}},
			{Name: "status", Type: "string", Label: "Status", Options: []string{"draft", "sent", "paid", "void"}, Default: strPtr("draft"), ListColumn: true},
			{Name: "amount", Type: "decimal", Label: "Amount", Widget: "decimal", ListColumn: true},
			{Name: "due_date", Type: "date", Label: "Due date", Widget: "date"},
			{Name: "line_items", Type: "json", Label: "Line items"},
			{Name: "tags", Type: "tags", Label: "Tags", Widget: "tags"},
			{Name: "paid_at", Type: "timestamp", Label: "Paid at"},
		},
		Actions: []resource.Action{
			{
				Name:        "mark_paid",
				Label:       "Mark paid",
				Description: "Settle a draft or sent invoice as paid.",
				Variant:     "outline",
				Confirm:     "Mark this invoice as paid?",
				ExposeMCP:   true,
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					status, _ := ac.Record["status"].(string)
					if status == "void" {
						return nil, plugin.NewAgentError(409, "INVOICE_VOID", "Void invoices cannot be marked paid.", "", false)
					}
					if status == "paid" {
						return nil, plugin.NewAgentError(409, "INVOICE_ALREADY_PAID", "Invoice is already paid.", "", false)
					}
					paidAt := time.Now().UTC().Format(time.RFC3339)
					updated, err := ac.UpdateRecord(map[string]any{
						"status":  "paid",
						"paid_at": paidAt,
					})
					if err != nil {
						return nil, err
					}
					return map[string]any{"status": updated["status"], "paid_at": updated["paid_at"]}, nil
				},
			},
			{
				Name:        "void",
				Label:       "Void",
				Description: "Void an unpaid invoice. Requires four-eyes workspace approval.",
				Variant:     "destructive",
				Confirm:     "Void this invoice? This destructive action requires workspace approval.",
				ExposeMCP:   true,
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					status, _ := ac.Record["status"].(string)
					if status == "void" {
						return nil, plugin.NewAgentError(409, "INVOICE_ALREADY_VOID", "Invoice is already void.", "", false)
					}
					if status == "paid" {
						return nil, plugin.NewAgentError(409, "INVOICE_ALREADY_PAID", "Paid invoices cannot be voided.", "", false)
					}
					if _, err := ac.UpdateRecord(map[string]any{"status": "void"}); err != nil {
						return nil, err
					}
					return map[string]any{"status": "void"}, nil
				},
			},
		},
		SearchFields: []string{"number"},
	},
}

func strPtr(v string) *string { return &v }

func appPlugins() []plugin.Plugin {
	return []plugin.Plugin{
		resource.NewPlugin("b2b", b2bSchemas...),
		&console.Plugin{AppTitle: "B2B SaaS"},
	}
}

func main() {
	os.Exit(boot.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, boot.Options{
		Name:    "b2b-saas",
		Plugins: appPlugins(),
	}))
}
