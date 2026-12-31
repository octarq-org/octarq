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
			{Name: "email", Type: "string", Label: "Email", Indexed: true, ListColumn: true},
			{Name: "plan", Type: "string", Label: "Plan", Options: []string{"starter", "growth", "enterprise"}, Default: strPtr("starter"), ListColumn: true},
			{Name: "notes", Type: "text", Label: "Notes", Widget: "textarea"},
		},
		SearchFields: []string{"name", "email"},
	},
	{
		Slug: "tickets", Label: "Ticket", PluralLabel: "Tickets", Icon: "life-buoy",
		Fields: []resource.Field{
			{Name: "subject", Type: "string", Label: "Subject", Required: true, ListColumn: true},
			{Name: "description", Type: "text", Label: "Description", Widget: "textarea"},
			{Name: "status", Type: "string", Label: "Status", Options: []string{"open", "pending", "resolved"}, Default: strPtr("open"), ListColumn: true},
			{Name: "priority", Type: "string", Label: "Priority", Options: []string{"low", "normal", "high"}, Default: strPtr("normal"), ListColumn: true},
			{Name: "customer_id", Type: "string", Label: "Customer", Indexed: true},
			{Name: "assignee", Type: "string", Label: "Assignee", ListColumn: true},
			{Name: "due_at", Type: "timestamp", Label: "Due at"},
		},
		SearchFields: []string{"subject", "description"},
	},
	{
		Slug: "messages", Label: "Message", PluralLabel: "Messages", Icon: "message-square",
		Fields: []resource.Field{
			{Name: "ticket_id", Type: "string", Label: "Ticket", Required: true, Indexed: true, ListColumn: true},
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
