package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/agent/harness"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/llmprovider"
	"github.com/octarq-org/octarq/server/plugin"
)

type fakeEndpoint struct {
	name            string
	method          string
	risk            string
	requireApproval bool
	executed        *bool
}

func (e *fakeEndpoint) EndpointName() string          { return e.name }
func (e *fakeEndpoint) EndpointSummary() string       { return "" }
func (e *fakeEndpoint) EndpointDescription() string   { return "" }
func (e *fakeEndpoint) EndpointMethod() string        { return e.method }
func (e *fakeEndpoint) EndpointPath() string          { return "/api/test" }
func (e *fakeEndpoint) EndpointRequireAuth() bool     { return false }
func (e *fakeEndpoint) EndpointRequireRole() []string { return nil }
func (e *fakeEndpoint) EndpointExposeMCP() bool       { return true }
func (e *fakeEndpoint) EndpointTier() string          { return "" }
func (e *fakeEndpoint) EndpointRequireApproval() bool { return e.requireApproval }
func (e *fakeEndpoint) EndpointRisk() string {
	if e.risk != "" {
		return e.risk
	}
	if strings.EqualFold(e.method, http.MethodGet) || strings.EqualFold(e.method, http.MethodHead) {
		return plugin.RiskLevelRead
	}
	return plugin.RiskLevelWrite
}
func (e *fakeEndpoint) EndpointInputSchema() json.RawMessage {
	return nil
}
func (e *fakeEndpoint) Execute(ctx context.Context, input any) (any, error) {
	if e.executed != nil {
		*e.executed = true
	}
	return map[string]string{"result": "ok"}, nil
}
func (e *fakeEndpoint) ExecuteAgentJSON(ctx context.Context, argsJSON string) (any, error) {
	if e.executed != nil {
		*e.executed = true
	}
	return map[string]string{"result": "ok"}, nil
}
func (e *fakeEndpoint) Spec() any { return nil }

type fakeEndpointSource struct {
	endpoints map[string]plugin.Endpoint
}

func (s *fakeEndpointSource) Lookup(name string) (plugin.Endpoint, bool) {
	ep, ok := s.endpoints[name]
	return ep, ok
}

func (s *fakeEndpointSource) Endpoints() []plugin.Endpoint {
	out := make([]plugin.Endpoint, 0, len(s.endpoints))
	for _, ep := range s.endpoints {
		out = append(out, ep)
	}
	return out
}

func TestAIChatStream_ReadOnlyGuard_BlocksNonGet(t *testing.T) {
	var postExecuted bool
	src := &fakeEndpointSource{
		endpoints: map[string]plugin.Endpoint{
			"create_link": &fakeEndpoint{
				name:     "create_link",
				method:   "POST",
				executed: &postExecuted,
			},
		},
	}

	fake := &fakeStreamingLLM{
		tools: []llmprovider.ToolCallChunk{
			{Index: 0, ID: "call_1", Name: "create_link", ArgsJSON: `{"url":"https://example.com"}`},
		},
		resp: llmprovider.Response{
			StopReason: "tool_use",
		},
	}

	srv, _ := newAIStreamTestHandlerWithEndpointSource(t, fake, src)

	body := `{"messages":[{"role":"user","content":"create a link"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)

	if postExecuted {
		t.Fatalf("POST endpoint was executed but should have been blocked by readOnlyGuard")
	}
}

func TestAIChatStream_ReadOnlyGuard_AllowsPostWithReadRisk(t *testing.T) {
	var postReadExecuted bool
	src := &fakeEndpointSource{
		endpoints: map[string]plugin.Endpoint{
			"query_tenant_sql": &fakeEndpoint{
				name:     "query_tenant_sql",
				method:   "POST",
				risk:     plugin.RiskLevelRead,
				executed: &postReadExecuted,
			},
		},
	}

	guard := newReadOnlyGuard(src)
	must(t, guard.Allow(context.Background(), 1, "query_tenant_sql", "{}"))
	if !readOnlyTool(harness.ToolDescriptor{Name: "query_tenant_sql", Method: "POST", Risk: plugin.RiskLevelRead}) {
		t.Fatal("readOnlyTool rejected POST tool with RiskLevelRead")
	}
	if readOnlyTool(harness.ToolDescriptor{Name: "create_link", Method: "POST", Risk: plugin.RiskLevelWrite}) {
		t.Fatal("readOnlyTool allowed POST tool with RiskLevelWrite")
	}
}

func TestAIChatStream_ReadOnlyGuard_HaltsOnApprovalRequired(t *testing.T) {
	var executed bool
	src := &fakeEndpointSource{
		endpoints: map[string]plugin.Endpoint{
			"sensitive_read": &fakeEndpoint{
				name:            "sensitive_read",
				method:          "GET",
				requireApproval: true,
				executed:        &executed,
			},
		},
	}

	fake := &fakeStreamingLLM{
		tools: []llmprovider.ToolCallChunk{
			{Index: 0, ID: "call_1", Name: "sensitive_read", ArgsJSON: `{}`},
		},
		resp: llmprovider.Response{
			StopReason: "tool_use",
		},
	}

	srv, _ := newAIStreamTestHandlerWithEndpointSource(t, fake, src)

	body := `{"messages":[{"role":"user","content":"read sensitive data"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)

	if executed {
		t.Fatalf("approval required endpoint was executed but should have been vetoed")
	}

	events := aguiEvents(t, rec.Body.String())
	errEvent, ok := findAGUI(events, "RUN_ERROR")
	if !ok {
		t.Fatalf("expected RUN_ERROR in stream output, got %v", events)
	}
	if msg, _ := errEvent["message"].(string); !strings.Contains(msg, "requires operator approval") {
		t.Fatalf("expected approval required error message, got %q", msg)
	}
}

func TestAIChatStream_AuditRecordsTheStepOutcome(t *testing.T) {
	var postExecuted bool
	src := &fakeEndpointSource{
		endpoints: map[string]plugin.Endpoint{
			"create_link": &fakeEndpoint{
				name:     "create_link",
				method:   "POST",
				executed: &postExecuted,
			},
		},
	}

	fake := &fakeStreamingLLM{
		tools: []llmprovider.ToolCallChunk{
			{Index: 0, ID: "call_1", Name: "create_link", ArgsJSON: `{"url":"https://example.com"}`},
		},
		resp: llmprovider.Response{
			StopReason: "tool_use",
		},
	}

	srv, db := newAIStreamTestHandlerWithEndpointSource(t, fake, src)

	body := `{"messages":[{"role":"user","content":"create a link"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	serve(srv, req)

	var log models.AuditLog
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := db.Where("action = ?", "agent.turn").First(&log).Error; err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if log.ID == 0 {
		t.Fatal("no agent.turn audit row was written")
	}

	var meta map[string]any
	must(t, json.Unmarshal([]byte(log.Meta), &meta))
	steps, ok := meta["steps"].([]any)
	if !ok || len(steps) == 0 {
		t.Fatalf("audit meta carries no step: %s", log.Meta)
	}
	first, ok := steps[0].(map[string]any)
	if !ok {
		t.Fatalf("audit step is not an object: %v", steps[0])
	}
	if first["outcome"] != harness.TraceStatusDenied {
		t.Errorf("step outcome = %v, want %s", first["outcome"], harness.TraceStatusDenied)
	}
	if first["tool"] != "create_link" {
		t.Errorf("step tool = %v, want create_link", first["tool"])
	}
	if _, ok := first["failed"]; ok {
		t.Errorf("the audit step still carries the old failed flag: %v", first)
	}
}

func TestReadOnlyGuard_FailsClosedOnMissingSourceOrUnknownTool(t *testing.T) {
	cases := []struct {
		name string
		src  harness.EndpointSource
		tool string
	}{
		{name: "nil source", src: nil, tool: "missing_tool"},
		{name: "unknown tool", src: &fakeEndpointSource{endpoints: map[string]plugin.Endpoint{}}, tool: "missing_tool"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			guard := &readOnlyGuard{base: harness.NewRiskGuard(tc.src), src: tc.src}
			err := guard.Allow(context.Background(), 1, tc.tool, "{}")
			if err == nil {
				t.Fatal("expected UNKNOWN_TOOL error, got nil")
			}
			var ae *plugin.AgentError
			if !errors.As(err, &ae) {
				t.Fatalf("expected *plugin.AgentError, got %T (%v)", err, err)
			}
			if ae.HTTPCode != 404 || ae.Code != "UNKNOWN_TOOL" {
				t.Fatalf("got (%d, %q), want (404, UNKNOWN_TOOL)", ae.HTTPCode, ae.Code)
			}
		})
	}
}
