package resource_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/resource"
	"gorm.io/gorm"
)

func TestRelationSchemaValidationAndJSON(t *testing.T) {
	validCustomers := resource.Schema{
		Slug:        "customers",
		Label:       "Customer",
		PluralLabel: "Customers",
		Fields: []resource.Field{
			{Name: "name", Type: "string", Required: true, ListColumn: true},
			{Name: "summary", Type: "text"},
			{Name: "parent_id", Type: "uuid", Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
			{Name: "locked_name", Type: "string", ReadOnly: true},
			{Name: "seats", Type: "integer"},
		},
	}
	validTickets := resource.Schema{
		Slug:        "tickets",
		Label:       "Ticket",
		PluralLabel: "Tickets",
		Fields: []resource.Field{
			{Name: "subject", Type: "string", Required: true},
			{Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
			{Name: "summary_ref", Type: "uuid", Relation: &resource.Relation{Resource: "customers", LabelField: "summary"}},
		},
	}

	f := newFixture(t, validCustomers, validTickets)

	w := f.request(t, http.MethodGet, "/api/resources/tickets/schema", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("tickets schema status %d body %s", w.Code, w.Body.String())
	}
	schemaObj := decodeBody(t, w)["resource"].(map[string]any)
	fields := schemaObj["fields"].([]any)
	var subjectField, customerField map[string]any
	for _, raw := range fields {
		fm := raw.(map[string]any)
		switch fm["name"] {
		case "subject":
			subjectField = fm
		case "customer_id":
			customerField = fm
		}
	}
	if _, hasRel := subjectField["relation"]; hasRel {
		t.Fatalf("non-relation field should omit relation: %v", subjectField)
	}
	rel, ok := customerField["relation"].(map[string]any)
	if !ok || rel["resource"] != "customers" || rel["labelField"] != "name" {
		t.Fatalf("customer_id relation mismatch: %v", customerField)
	}
	if customerField["filterable"] != true || customerField["sortable"] != true {
		t.Fatalf("relation field must remain filterable and sortable: %v", customerField)
	}

	w = f.request(t, http.MethodGet, "/api/resources/customers/schema", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("customers schema status %d body %s", w.Code, w.Body.String())
	}
	custFields := decodeBody(t, w)["resource"].(map[string]any)["fields"].([]any)
	var parentField map[string]any
	for _, raw := range custFields {
		fm := raw.(map[string]any)
		if fm["name"] == "parent_id" {
			parentField = fm
		}
	}
	parentRel, ok := parentField["relation"].(map[string]any)
	if !ok || parentRel["resource"] != "customers" || parentRel["labelField"] != "name" {
		t.Fatalf("self relation mismatch: %v", parentField)
	}

	invalidCases := []struct {
		name    string
		schemas []resource.Schema
	}{
		{
			name: "unknown target resource",
			schemas: []resource.Schema{
				{
					Slug:  "tickets",
					Label: "Ticket",
					Fields: []resource.Field{
						{Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "missing", LabelField: "name"}},
					},
				},
			},
		},
		{
			name: "blank label field",
			schemas: []resource.Schema{
				validCustomers,
				{
					Slug:  "tickets",
					Label: "Ticket",
					Fields: []resource.Field{
						{Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "  "}},
					},
				},
			},
		},
		{
			name: "missing label field on target",
			schemas: []resource.Schema{
				validCustomers,
				{
					Slug:  "tickets",
					Label: "Ticket",
					Fields: []resource.Field{
						{Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "nope"}},
					},
				},
			},
		},
		{
			name: "label field wrong type",
			schemas: []resource.Schema{
				validCustomers,
				{
					Slug:  "tickets",
					Label: "Ticket",
					Fields: []resource.Field{
						{Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "seats"}},
					},
				},
			},
		},
		{
			name: "label field read only",
			schemas: []resource.Schema{
				validCustomers,
				{
					Slug:  "tickets",
					Label: "Ticket",
					Fields: []resource.Field{
						{Name: "customer_id", Type: "string", Relation: &resource.Relation{Resource: "customers", LabelField: "locked_name"}},
					},
				},
			},
		},
		{
			name: "relation on integer field",
			schemas: []resource.Schema{
				validCustomers,
				{
					Slug:  "tickets",
					Label: "Ticket",
					Fields: []resource.Field{
						{Name: "customer_num", Type: "integer", Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
					},
				},
			},
		},
		{
			name: "relation on text field",
			schemas: []resource.Schema{
				validCustomers,
				{
					Slug:  "tickets",
					Label: "Ticket",
					Fields: []resource.Field{
						{Name: "customer_note", Type: "text", Relation: &resource.Relation{Resource: "customers", LabelField: "name"}},
					},
				},
			},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			p := resource.NewPlugin("crm", tc.schemas...)
			err := p.Validate(context.Background(), nil)
			if err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
			if !errors.Is(err, resource.ErrInvalidPayload) {
				t.Fatalf("expected ErrInvalidPayload wrap, got %v", err)
			}
			mounted := false
			p.Mount(nil, &plugin.Context{
				DB: &gorm.DB{},
				RegisterEndpoint: func(any) error {
					mounted = true
					return nil
				},
			})
			if mounted {
				t.Fatalf("invalid plugin should not mount endpoints")
			}
		})
	}
}

func TestCustomActionValidationAndExecution(t *testing.T) {
	noop := func(context.Context, resource.ActionContext) (any, error) {
		return map[string]any{"ok": true}, nil
	}

	invalidCases := []struct {
		name    string
		actions []resource.Action
	}{
		{"invalid name uppercase", []resource.Action{{Name: "Close", Label: "Close", Handler: noop}}},
		{"invalid name empty", []resource.Action{{Name: "", Label: "Close", Handler: noop}}},
		{"duplicate action name", []resource.Action{{Name: "close", Label: "Close", Handler: noop}, {Name: "close", Label: "Close 2", Handler: noop}}},
		{"blank label", []resource.Action{{Name: "close", Label: "  ", Handler: noop}}},
		{"nil handler", []resource.Action{{Name: "close", Label: "Close"}}},
		{"unknown variant", []resource.Action{{Name: "close", Label: "Close", Variant: "danger", Handler: noop}}},
		{"unknown role", []resource.Action{{Name: "close", Label: "Close", Roles: []string{"superadmin"}, Handler: noop}}},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			s := resource.Schema{
				Slug:    "tickets",
				Label:   "Ticket",
				Fields:  []resource.Field{{Name: "subject", Type: "string", Required: true}},
				Actions: tc.actions,
			}
			p := resource.NewPlugin("crm", s)
			if err := p.Validate(context.Background(), nil); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}

	var capturedOrg, capturedActor uint
	var capturedRecord, capturedInput map[string]any
	schema := resource.Schema{
		Slug:        "tickets",
		Label:       "Ticket",
		PluralLabel: "Tickets",
		WriteRoles:  []string{"owner", "admin"},
		Fields: []resource.Field{
			{Name: "subject", Type: "string", Required: true, ListColumn: true},
			{Name: "status", Type: "string", Default: strptr("open"), Options: []string{"open", "resolved"}},
			{Name: "locked", Type: "string", ReadOnly: true},
		},
		Actions: []resource.Action{
			{
				Name:        "close",
				Label:       "Close Ticket",
				Description: "Resolve the ticket",
				Variant:     "outline",
				ExposeMCP:   true,
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					capturedOrg = ac.OrgID
					capturedActor = ac.ActorID
					capturedRecord = ac.Record
					capturedInput = ac.Input
					updated, err := ac.UpdateRecord(map[string]any{"status": "resolved"})
					if err != nil {
						return nil, err
					}
					return map[string]any{"status": updated["status"]}, nil
				},
			},
			{
				Name:      "purge",
				Label:     "Purge Ticket",
				Variant:   "destructive",
				Confirm:   "Really purge?",
				Roles:     []string{"owner"},
				ExposeMCP: false,
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					if ac.Input != nil && ac.Input["mode"] == "agent_err" {
						return nil, plugin.NewAgentError(409, "ALREADY_PURGED", "Ticket already purged.", "", false)
					}
					if ac.Input != nil && ac.Input["mode"] == "raw_err" {
						return nil, errors.New("secret internal db detail")
					}
					if ac.Input != nil && ac.Input["mode"] == "bad_update" {
						_, err := ac.UpdateRecord(map[string]any{"locked": "nope"})
						return nil, err
					}
					return map[string]any{"purged": true}, nil
				},
			},
		},
	}

	f := newFixture(t, schema)

	var closeEP, purgeEP plugin.Endpoint
	for _, ep := range f.specs {
		switch ep.EndpointName() {
		case "resource_tickets_action_close":
			closeEP = ep
		case "resource_tickets_action_purge":
			purgeEP = ep
		}
	}
	if closeEP == nil || purgeEP == nil {
		t.Fatalf("missing action endpoints: close=%v purge=%v", closeEP != nil, purgeEP != nil)
	}
	if closeEP.EndpointMethod() != http.MethodPost || closeEP.EndpointPath() != "/api/resources/tickets/actions/close" {
		t.Fatalf("close endpoint route mismatch: %s %s", closeEP.EndpointMethod(), closeEP.EndpointPath())
	}
	if !closeEP.EndpointRequireAuth() || !closeEP.EndpointExposeMCP() || closeEP.EndpointRisk() != plugin.RiskLevelWrite || closeEP.EndpointRequireApproval() {
		t.Fatalf("close endpoint metadata mismatch")
	}
	if strings.Join(closeEP.EndpointRequireRole(), ",") != "owner,admin" {
		t.Fatalf("close default roles mismatch: %v", closeEP.EndpointRequireRole())
	}
	if purgeEP.EndpointExposeMCP() || purgeEP.EndpointRisk() != plugin.RiskLevelDestructive || !purgeEP.EndpointRequireApproval() {
		t.Fatalf("purge endpoint metadata mismatch")
	}
	if strings.Join(purgeEP.EndpointRequireRole(), ",") != "owner" {
		t.Fatalf("purge explicit roles mismatch: %v", purgeEP.EndpointRequireRole())
	}

	w := f.request(t, http.MethodGet, "/api/resources/tickets/schema", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("schema status %d", w.Code)
	}
	rawSchema := decodeBody(t, w)["resource"].(map[string]any)
	actionsRaw := rawSchema["actions"].([]any)
	if len(actionsRaw) != 2 {
		t.Fatalf("expected 2 actions in schema, got %d", len(actionsRaw))
	}
	firstAct := actionsRaw[0].(map[string]any)
	if firstAct["name"] != "close" || firstAct["label"] != "Close Ticket" || firstAct["exposeMCP"] != true {
		t.Fatalf("unexpected action metadata: %v", firstAct)
	}
	if _, hasHandler := firstAct["handler"]; hasHandler {
		t.Fatalf("schema JSON must omit handler: %v", firstAct)
	}

	w = f.request(t, http.MethodPost, "/api/resources/tickets", "7", "42", `{"subject":"Broken login"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create ticket failed: %d %s", w.Code, w.Body.String())
	}
	ticketID := decodeBody(t, w)["item"].(map[string]any)["id"].(string)

	w = f.request(t, http.MethodPost, "/api/resources/tickets/actions/close", "", "", `{"id":"`+ticketID+`"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated action = %d", w.Code)
	}

	w = f.request(t, http.MethodPost, "/api/resources/tickets/actions/close", "8", "42", `{"id":"`+ticketID+`"}`)
	if w.Code != http.StatusNotFound {
		t.Fatalf("cross-org action = %d %s", w.Code, w.Body.String())
	}

	w = f.request(t, http.MethodPost, "/api/resources/tickets/actions/close", "7", "42", `{"id":"missing"}`)
	if w.Code != http.StatusNotFound {
		t.Fatalf("missing record action = %d %s", w.Code, w.Body.String())
	}

	w = f.request(t, http.MethodPost, "/api/resources/tickets/actions/close", "7", "42", `{"id":"`+ticketID+`","input":{"reason":"fixed"}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("close action status %d body %s", w.Code, w.Body.String())
	}
	resBody := decodeBody(t, w)["result"].(map[string]any)
	if resBody["status"] != "resolved" {
		t.Fatalf("action result mismatch: %v", resBody)
	}
	if capturedOrg != 7 || capturedActor != 42 || capturedRecord["subject"] != "Broken login" || capturedInput["reason"] != "fixed" {
		t.Fatalf("captured context mismatch: org=%d actor=%d record=%v input=%v", capturedOrg, capturedActor, capturedRecord, capturedInput)
	}

	w = f.request(t, http.MethodGet, "/api/resources/tickets/get?id="+ticketID, "7", "42", "")
	if w.Code != http.StatusOK || decodeBody(t, w)["item"].(map[string]any)["status"] != "resolved" {
		t.Fatalf("record not updated by UpdateRecord: %d %s", w.Code, w.Body.String())
	}

	w = f.approvedRequest(t, http.MethodPost, "/api/resources/tickets/actions/purge", "7", "42", `{"id":"`+ticketID+`","input":{"mode":"agent_err"}}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("agent error passthrough = %d %s", w.Code, w.Body.String())
	}

	w = f.approvedRequest(t, http.MethodPost, "/api/resources/tickets/actions/purge", "7", "42", `{"id":"`+ticketID+`","input":{"mode":"raw_err"}}`)
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "secret internal") {
		t.Fatalf("raw error should be sanitized 500: %d %s", w.Code, w.Body.String())
	}

	w = f.approvedRequest(t, http.MethodPost, "/api/resources/tickets/actions/purge", "7", "42", `{"id":"`+ticketID+`","input":{"mode":"bad_update"}}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("readonly UpdateRecord should return 422: %d %s", w.Code, w.Body.String())
	}

	var audits []models.AuditLog
	if err := f.db.Where("org_id = ?", 7).Order("id").Find(&audits).Error; err != nil {
		t.Fatal(err)
	}
	foundActionAudit := false
	foundUpdateAudit := false
	for _, a := range audits {
		if a.Action == "resource.tickets.action.close" {
			foundActionAudit = true
			if a.ActorID != 42 || a.TargetType != "resource" {
				t.Fatalf("action audit metadata mismatch: %+v", a)
			}
			var meta map[string]any
			if err := json.Unmarshal([]byte(a.Meta), &meta); err != nil {
				t.Fatal(err)
			}
			if meta["id"] != ticketID || meta["resource"] != "tickets" || meta["action"] != "close" {
				t.Fatalf("action audit meta mismatch: %v", meta)
			}
		}
		if a.Action == "resource.tickets.update" {
			foundUpdateAudit = true
		}
	}
	if !foundActionAudit || !foundUpdateAudit {
		t.Fatalf("expected action and update audits, got action=%v update=%v", foundActionAudit, foundUpdateAudit)
	}
}
