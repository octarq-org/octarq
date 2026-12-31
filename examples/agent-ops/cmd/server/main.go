package main

import (
	"context"
	"os"

	"example.com/agent-ops/modules/console"
	"github.com/octarq-org/octarq/server/boot"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/resource"
)

var agentopsSchemas = []resource.Schema{
	{
		Slug: "agents", Label: "Agent", PluralLabel: "Agents", Icon: "bot",
		Fields: []resource.Field{
			{Name: "name", Type: "string", Label: "Name", Required: true, ListColumn: true},
			{Name: "model", Type: "string", Label: "Model", Options: []string{"sonnet", "opus", "haiku"}, Default: strPtr("sonnet"), ListColumn: true},
			{Name: "team", Type: "string", Label: "Team", ListColumn: true},
			{Name: "enabled", Type: "boolean", Label: "Enabled", ListColumn: true},
		},
		SearchFields: []string{"name", "team"},
	},
	{
		Slug: "runs", Label: "Run", PluralLabel: "Runs", Icon: "play",
		Fields: []resource.Field{
			{Name: "agent_id", Type: "string", Label: "Agent", Required: true, Indexed: true, ListColumn: true},
			{Name: "task", Type: "text", Label: "Task", Required: true, Widget: "textarea"},
			{Name: "status", Type: "string", Label: "Status", Options: []string{"queued", "running", "succeeded", "failed"}, Default: strPtr("queued"), ListColumn: true},
			{Name: "tokens", Type: "integer", Label: "Tokens", ListColumn: true},
			{Name: "cost", Type: "number", Label: "Cost", ListColumn: true},
		},
		SearchFields: []string{"task", "agent_id"},
	},
	{
		Slug: "approvals", Label: "Approval", PluralLabel: "Approvals", Icon: "shield-check",
		Fields: []resource.Field{
			{Name: "subject", Type: "string", Label: "Subject", Required: true, ListColumn: true},
			{Name: "run_id", Type: "string", Label: "Run", Indexed: true},
			{Name: "kind", Type: "string", Label: "Kind", Options: []string{"deploy", "refund", "outbound_message"}, ListColumn: true},
			{Name: "status", Type: "string", Label: "Status", Options: []string{"pending", "approved", "rejected"}, Default: strPtr("pending"), ListColumn: true},
			{Name: "risk", Type: "string", Label: "Risk", Options: []string{"low", "medium", "high"}, ListColumn: true},
			{Name: "amount", Type: "number", Label: "Amount"},
		},
		SearchFields: []string{"subject", "kind"},
	},
	{
		Slug: "usage_events", Label: "Usage event", PluralLabel: "Usage events", Icon: "receipt",
		Fields: []resource.Field{
			{Name: "account", Type: "string", Label: "Account", Required: true, ListColumn: true},
			{Name: "kind", Type: "string", Label: "Kind", Options: []string{"usage", "credit", "adjustment"}, Default: strPtr("usage"), ListColumn: true},
			{Name: "amount", Type: "number", Label: "Amount", Required: true, ListColumn: true},
			{Name: "note", Type: "text", Label: "Note", Widget: "textarea"},
		},
		SearchFields: []string{"account", "note"},
	},
}

func strPtr(v string) *string { return &v }

func main() {
	os.Exit(boot.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, boot.Options{
		Name: "agent-ops",
		Plugins: []plugin.Plugin{
			resource.NewPlugin("agentops", agentopsSchemas...),
			console.Plugin{AppTitle: "Agent Ops"},
		},
	}))
}
