package main

import (
	"context"
	"os"

	"example.com/helpdesk-saas/modules/console"
	"github.com/octarq-org/octarq/server/boot"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/resource"
)

var helpdeskSchemas = []resource.Schema{
	{
		Slug: "customers", Label: "Customer", PluralLabel: "Customers", Icon: "users",
		Fields: []resource.Field{
			{Name: "name", Type: "string", Label: "Name", Required: true, ListColumn: true},
			{Name: "email", Type: "email", Label: "Email", Widget: "email", Indexed: true, ListColumn: true},
			{Name: "website", Type: "url", Label: "Website", Widget: "url"},
			{Name: "brand_color", Type: "color", Label: "Brand color", Widget: "color"},
			{Name: "plan", Type: "string", Label: "Plan", Options: []string{"starter", "growth", "enterprise"}, Default: strPtr("starter"), ListColumn: true},
			{Name: "channels", Type: "multiselect", Label: "Support channels", Widget: "multiselect", Options: []string{"email", "chat", "phone", "slack"}},
			{Name: "monthly_spend", Type: "decimal", Label: "Monthly spend", Widget: "decimal"},
			{Name: "support_window_start", Type: "time", Label: "Support window start", Widget: "time"},
			{Name: "notes", Type: "text", Label: "Notes", Widget: "textarea"},
			{Name: "logo", Type: "file", Label: "Logo", Widget: "upload"},
		},
		SearchFields: []string{"name", "email"},
	},
	{
		Slug: "tickets", Label: "Ticket", PluralLabel: "Tickets", Icon: "life-buoy",
		Fields: []resource.Field{
			{Name: "subject", Type: "string", Label: "Subject", Required: true, ListColumn: true},
			{Name: "description", Type: "text", Label: "Description", Widget: "textarea"},
			{Name: "details", Type: "rich-text", Label: "Details", Widget: "rich-text"},
			{Name: "status", Type: "string", Label: "Status", Options: []string{"open", "pending", "resolved"}, Default: strPtr("open"), ListColumn: true},
			{Name: "priority", Type: "string", Label: "Priority", Options: []string{"low", "normal", "high"}, Default: strPtr("normal"), ListColumn: true},
			{Name: "customer_id", Type: "string", Label: "Customer", Indexed: true, Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
			{Name: "impacted_customer_ids", Type: "string", Label: "Impacted customers", Relation: &resource.Relation{Resource: "customers", LabelField: "name", Many: true}},
			{Name: "assignee", Type: "string", Label: "Assignee", ListColumn: true},
			{Name: "due_at", Type: "timestamp", Label: "Due at"},
			{Name: "due_date", Type: "date", Label: "Due date", Widget: "date"},
			{Name: "tags", Type: "tags", Label: "Tags", Widget: "tags"},
		},
		Actions: []resource.Action{
			{
				Name:        "close",
				Label:       "Close",
				Description: "Mark a ticket as resolved.",
				Variant:     "outline",
				Confirm:     "Mark this ticket as resolved?",
				ExposeMCP:   true,
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					if ac.Record["status"] == "resolved" {
						return nil, plugin.NewAgentError(409, "ALREADY_RESOLVED", "Ticket is already resolved.", "", false)
					}
					if _, err := ac.UpdateRecord(map[string]any{"status": "resolved"}); err != nil {
						return nil, err
					}
					return map[string]any{"status": "resolved"}, nil
				},
			},
		},
		SearchFields: []string{"subject", "description"},
	},
	{
		Slug: "messages", Label: "Message", PluralLabel: "Messages", Icon: "message-square",
		Fields: []resource.Field{
			{Name: "ticket_id", Type: "string", Label: "Ticket", Required: true, Indexed: true, ListColumn: true, Relation: &resource.Relation{Resource: "tickets", LabelField: "subject"}},
			{Name: "author", Type: "string", Label: "Author", ListColumn: true},
			{Name: "body", Type: "text", Label: "Body", Required: true, Widget: "textarea"},
		},
		SearchFields: []string{"author", "body"},
	},
}

func strPtr(v string) *string { return &v }

func main() {
	os.Exit(boot.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, boot.Options{
		Name: "helpdesk-saas",
		Plugins: []plugin.Plugin{
			resource.NewPlugin("helpdesk", helpdeskSchemas...),
			console.Plugin{AppTitle: "Helpdesk SaaS"},
		},
	}))
}
