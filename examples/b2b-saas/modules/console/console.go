package console

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	webassets "example.com/b2b-saas/web"
	"github.com/octarq-org/octarq/server/ontology"
	"github.com/octarq-org/octarq/server/plugin"
)

type SummaryInput struct{}

type SummaryOutput struct {
	AppName      string `json:"appName"`
	Customers    int64  `json:"customers"`
	Projects     int64  `json:"projects"`
	Contracts    int64  `json:"contracts"`
	OpenInvoices int64  `json:"openInvoices"`
	PaidInvoices int64  `json:"paidInvoices"`
	VoidInvoices int64  `json:"voidInvoices"`
}

type RemindInvoiceInput struct {
	ID   string `path:"id" json:"id"`
	Note string `query:"note" json:"note,omitempty"`
}

type RemindInvoiceOutput struct {
	OK     bool   `json:"ok"`
	ID     string `json:"id"`
	Number string `json:"number"`
	Topic  string `json:"topic"`
}

type Plugin struct {
	AppTitle string
	ctx      *plugin.Context
}

func (p *Plugin) Name() string { return "console" }

func (p *Plugin) Models() []any { return nil }

func (p *Plugin) Describe() plugin.Info {
	title := p.title()
	return plugin.Info{
		Title:            title,
		Description:      "B2B SaaS application shell, workspace summary, and realtime invoice reminders.",
		Category:         plugin.CategoryUtilities,
		EnabledByDefault: true,
	}
}

func (p *Plugin) title() string {
	if p != nil && strings.TrimSpace(p.AppTitle) != "" {
		return p.AppTitle
	}
	return "B2B SaaS"
}

func (p *Plugin) Mount(_ plugin.Mux, ctx *plugin.Context) {
	if ctx == nil {
		return
	}
	p.ctx = ctx

	_ = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[SummaryInput, SummaryOutput]{
		Name:        "b2b_summary",
		MCPToolName: "b2b_summary",
		Summary:     "Workspace B2B summary",
		Description: "Returns tenant-scoped counts of customers, projects, contracts, and invoices.",
		Method:      http.MethodGet,
		Path:        "/api/b2b/summary",
		RequireAuth: true,
		RiskLevel:   plugin.RiskLevelRead,
		ExposeMCP:   true,
		Handler:     p.summary,
	})

	_ = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[RemindInvoiceInput, RemindInvoiceOutput]{
		Name:        "b2b_invoice_remind",
		MCPToolName: "b2b_invoice_remind",
		Summary:     "Send invoice reminder event",
		Description: "Verifies workspace ownership of an invoice and publishes a realtime reminder on topic invoices.",
		Method:      http.MethodPost,
		Path:        "/api/b2b/invoices/{id}/remind",
		RequireAuth: true,
		RequireRole: []string{"owner", "admin"},
		RiskLevel:   plugin.RiskLevelWrite,
		ExposeMCP:   true,
		Handler:     p.remindInvoice,
	})

	if ctx.HandleStatic != nil {
		ctx.HandleStatic("/app", webassets.Dist())
	}
}

func (p *Plugin) summary(ctx context.Context, _ SummaryInput) (*SummaryOutput, error) {
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, plugin.NewAgentError(401, "UNAUTHENTICATED", "Sign in to continue.", "", false)
	}
	if p.ctx == nil {
		return nil, plugin.NewAgentError(503, "DATABASE_UNAVAILABLE", "Database is unavailable.", "", true)
	}
	tdb := p.ctx.TenantDBFor(orgID)
	if tdb == nil {
		return nil, plugin.NewAgentError(503, "DATABASE_UNAVAILABLE", "Database is unavailable.", "", true)
	}

	customers, err := countTable(ctx, tdb, "customers", "", nil)
	if err != nil {
		return nil, err
	}
	projects, err := countTable(ctx, tdb, "projects", "", nil)
	if err != nil {
		return nil, err
	}
	contracts, err := countTable(ctx, tdb, "contracts", "", nil)
	if err != nil {
		return nil, err
	}
	openInvoices, err := countTable(ctx, tdb, "invoices", "status IN ?", []any{[]string{"draft", "sent"}})
	if err != nil {
		return nil, err
	}
	paidInvoices, err := countTable(ctx, tdb, "invoices", "status = ?", []any{"paid"})
	if err != nil {
		return nil, err
	}
	voidInvoices, err := countTable(ctx, tdb, "invoices", "status = ?", []any{"void"})
	if err != nil {
		return nil, err
	}

	return &SummaryOutput{
		AppName:      p.title(),
		Customers:    customers,
		Projects:     projects,
		Contracts:    contracts,
		OpenInvoices: openInvoices,
		PaidInvoices: paidInvoices,
		VoidInvoices: voidInvoices,
	}, nil
}

func (p *Plugin) remindInvoice(ctx context.Context, in RemindInvoiceInput) (*RemindInvoiceOutput, error) {
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, plugin.NewAgentError(401, "UNAUTHENTICATED", "Sign in to continue.", "", false)
	}
	id := strings.TrimSpace(in.ID)
	if id == "" {
		return nil, plugin.NewAgentError(422, "INVALID_ARGUMENT", "Invoice id is required.", "", false)
	}
	if p.ctx == nil {
		return nil, plugin.NewAgentError(503, "DATABASE_UNAVAILABLE", "Database is unavailable.", "", true)
	}
	tdb := p.ctx.TenantDBFor(orgID)
	if tdb == nil {
		return nil, plugin.NewAgentError(503, "DATABASE_UNAVAILABLE", "Database is unavailable.", "", true)
	}
	scope, err := tdb.TableScoped(ontology.TableName("invoices"), ontology.ColumnOrgID)
	if err != nil {
		return nil, plugin.NewAgentError(500, "QUERY_FAILED", "Could not query invoices.", "", true)
	}

	rows := []map[string]any{}
	if err := scope.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return nil, plugin.NewAgentError(500, "QUERY_FAILED", "Could not read invoice.", "", true)
	}
	if len(rows) == 0 {
		return nil, plugin.NewAgentError(404, "NOT_FOUND", "Invoice not found.", "", false)
	}

	row := rows[0]
	status := fmt.Sprint(row["status"])
	if status == "void" || status == "paid" {
		return nil, plugin.NewAgentError(409, "INVOICE_NOT_REMINDABLE", "Paid or void invoices cannot receive payment reminders.", "", false)
	}
	number := fmt.Sprint(row["number"])
	amount := fmt.Sprint(row["amount"])
	note := strings.TrimSpace(in.Note)

	payload := map[string]any{
		"type":   "invoice.reminder",
		"id":     id,
		"number": number,
		"status": status,
		"amount": amount,
		"note":   note,
		"sentAt": time.Now().UTC().Format(time.RFC3339),
	}
	if p.ctx.Realtime == nil {
		return nil, plugin.NewAgentError(503, "REALTIME_UNAVAILABLE", "Realtime events are unavailable.", "", true)
	}
	broker := p.ctx.Realtime()
	if broker == nil {
		return nil, plugin.NewAgentError(503, "REALTIME_UNAVAILABLE", "Realtime events are unavailable.", "", true)
	}
	if err := broker.Publish(orgID, "invoices", payload); err != nil {
		return nil, plugin.NewAgentError(503, "REALTIME_UNAVAILABLE", "Could not publish invoice reminder.", "", true)
	}

	return &RemindInvoiceOutput{
		OK:     true,
		ID:     id,
		Number: number,
		Topic:  "invoices",
	}, nil
}

func countTable(ctx context.Context, tdb *plugin.TenantDB, slug, clause string, args []any) (int64, error) {
	q, err := tdb.TableScoped(ontology.TableName(slug), ontology.ColumnOrgID)
	if err != nil {
		return 0, plugin.NewAgentError(500, "QUERY_FAILED", "Could not scope resource table.", "", true)
	}
	q = q.WithContext(ctx)
	if clause != "" {
		q = q.Where(clause, args...)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return 0, plugin.NewAgentError(500, "QUERY_FAILED", "Could not count workspace records.", "", true)
	}
	return count, nil
}
