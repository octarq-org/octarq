package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/octarq-org/octarq-plugins/contracts"
	"github.com/octarq-org/octarq/server/agent/harness"
	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/auth"
	"github.com/octarq-org/octarq/server/internal/crypto"
	"github.com/octarq-org/octarq/server/internal/geo"
	"github.com/octarq-org/octarq/server/llmprovider"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

type fakeStreamingLLM struct {
	thinking []string
	texts    []string
	tools    []llmprovider.ToolCallChunk
	resp     llmprovider.Response
	err      error
	lastReq  llmprovider.Request
}

func (f *fakeStreamingLLM) Name() string         { return "fake-stream" }
func (f *fakeStreamingLLM) DefaultModel() string { return "fake-stream-model" }
func (f *fakeStreamingLLM) CheapModel() string   { return "fake-stream-cheap" }

func (f *fakeStreamingLLM) Complete(ctx context.Context, req llmprovider.Request) (llmprovider.Response, error) {
	f.lastReq = req
	return llmprovider.Response{Text: strings.Join(f.texts, "")}, f.err
}

func (f *fakeStreamingLLM) StreamComplete(ctx context.Context, req llmprovider.Request, h llmprovider.StreamHandler) (llmprovider.Response, error) {
	f.lastReq = req
	if f.err != nil {
		return llmprovider.Response{}, f.err
	}
	for _, th := range f.thinking {
		if h != nil {
			h.OnThinking(th)
		}
	}
	for _, tx := range f.texts {
		if h != nil {
			h.OnText(tx)
		}
	}
	for _, tc := range f.tools {
		if h != nil {
			h.OnToolCall(tc)
		}
	}
	return f.resp, nil
}

func newAIStreamTestHandler(t *testing.T, p llmprovider.Provider) (http.Handler, *gorm.DB) {
	return newAIStreamTestHandlerWithEndpointSource(t, p, nil)
}

func newAIStreamTestHandlerWithEndpointSource(t *testing.T, p llmprovider.Provider, src harness.EndpointSource) (http.Handler, *gorm.DB) {
	srv, db, _ := newAIStreamTestHandlerFull(t, p, src)
	return srv, db
}

func newAIStreamTestHandlerFull(t *testing.T, p llmprovider.Provider, src harness.EndpointSource) (http.Handler, *gorm.DB, *Handler) {
	t.Helper()
	db := newTestDB(t)
	cfg := &config.Config{AdminUser: "admin", AdminPassword: "pw", SecretKey: "secret"}
	cipher := crypto.New(cfg.SecretKey)
	must(t, cipher.EnableEnvelope(apiEnvStore{db}))
	authMgr := auth.New(cfg, cipher).WithDB(db)
	g, _ := geo.Open("")
	h := New(cfg, db, cipher, authMgr, g, testQueue())
	h.SetHost(&plugin.TestHost{})
	reg := plugin.NewRegistry()
	if p != nil {
		reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return p, nil }))
	}
	if src != nil {
		h.SetEndpointSource(src)
	}
	h.SetServiceLookup(reg.Lookup)

	srv := h.Routes()
	return srv, db, h
}

func hostWithPublishedHarness(t *testing.T, spec harness.HarnessSpec) *plugin.TestHost {
	t.Helper()
	raw, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("marshal harness spec: %v", err)
	}
	return &plugin.TestHost{HarnessSpecFn: func(context.Context, uint) (json.RawMessage, error) {
		return raw, nil
	}}
}

func TestAIChatStream_AuthRequired(t *testing.T) {
	srv, _ := newAIStreamTestHandler(t, &fakeStreamingLLM{})
	body := `{"messages":[{"role":"user","content":"hello"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusUnauthorized)
}

func TestAIChatStream_InvalidMethod(t *testing.T) {
	srv, _ := newAIStreamTestHandler(t, &fakeStreamingLLM{})
	req := httptest.NewRequest(http.MethodGet, "/api/ai/chat/stream", nil)
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusMethodNotAllowed)
}

func TestAIChatStream_InvalidBody(t *testing.T) {
	srv, _ := newAIStreamTestHandler(t, &fakeStreamingLLM{})
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(`{bad-json`))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusBadRequest)
}

func TestAIChatStream_EmptyMessages(t *testing.T) {
	srv, _ := newAIStreamTestHandler(t, &fakeStreamingLLM{})
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(`{"messages":[]}`))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusBadRequest)
}

func TestAIChatStream_Unconfigured(t *testing.T) {
	srv, _ := newAIStreamTestHandler(t, nil)
	body := `{"messages":[{"role":"user","content":"hello"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusBadRequest)
}

func aguiEvents(t *testing.T, body string) []map[string]any {
	t.Helper()
	var events []map[string]any
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		var ev map[string]any
		must(t, json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data:"))), &ev))
		events = append(events, ev)
	}
	return events
}

func findAGUI(events []map[string]any, typ string) (map[string]any, bool) {
	for _, ev := range events {
		if ev["type"] == typ {
			return ev, true
		}
	}
	return nil, false
}

func TestAIChatStream_StreamingSuccess(t *testing.T) {
	fake := &fakeStreamingLLM{
		thinking: []string{"Thinking...", " deeply."},
		texts:    []string{"Hello ", "world!"},
		resp: llmprovider.Response{
			InputTokens:     10,
			OutputTokens:    5,
			ReasoningTokens: 4,
			StopReason:      "end_turn",
		},
	}

	srv, _ := newAIStreamTestHandler(t, fake)

	body := `{"messages":[{"role":"user","content":"Hi there"}],"thinking":true,"model":"fake-stream-model"}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)

	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("expected Content-Type text/event-stream, got %q", ct)
	}

	events := aguiEvents(t, rec.Body.String())
	if events[0]["type"] != "RUN_STARTED" {
		t.Fatalf("first event = %v, want RUN_STARTED", events[0])
	}
	if ev, ok := findAGUI(events, "THINKING_TEXT_MESSAGE_CONTENT"); !ok || ev["delta"] != "Thinking..." {
		t.Errorf("missing thinking delta in %v", events)
	}
	if ev, ok := findAGUI(events, "TEXT_MESSAGE_CONTENT"); !ok || ev["delta"] != "Hello " {
		t.Errorf("missing text delta in %v", events)
	}
	finished, ok := findAGUI(events, "RUN_FINISHED")
	if !ok {
		t.Fatalf("missing RUN_FINISHED in %v", events)
	}
	usage, _ := finished["usage"].([]any)
	if len(usage) != 1 {
		t.Fatalf("usage = %v, want one entry", finished["usage"])
	}
	entry, _ := usage[0].(map[string]any)
	if entry["reasoningTokens"] != float64(4) || entry["inputTokens"] != float64(10) {
		t.Errorf("usage entry = %v, want the turn totals", entry)
	}
}

func TestAIChatStream_StreamError(t *testing.T) {
	fake := &fakeStreamingLLM{
		err: errors.New("upstream API error"),
	}

	srv, _ := newAIStreamTestHandler(t, fake)

	body := `{"messages":[{"role":"user","content":"Hi"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)

	events := aguiEvents(t, rec.Body.String())
	errEvent, ok := findAGUI(events, "RUN_ERROR")
	if !ok {
		t.Fatalf("expected RUN_ERROR in stream, got %v", events)
	}
	if msg, _ := errEvent["message"].(string); !strings.Contains(msg, "upstream API error") {
		t.Errorf("expected upstream error message, got %q", msg)
	}
	if _, ok := findAGUI(events, "RUN_FINISHED"); ok {
		t.Errorf("a failed run must not finish successfully: %v", events)
	}
}

func TestAIChatStream_ToolStream(t *testing.T) {
	fake := &fakeStreamingLLM{
		tools: []llmprovider.ToolCallChunk{
			{Index: 0, ID: "call_10", Name: "search", ArgsJSON: `{"q":"golang"}`},
		},
		resp: llmprovider.Response{
			StopReason: "tool_use",
		},
	}

	srv, _ := newAIStreamTestHandler(t, fake)

	body := `{"messages":[{"role":"user","content":"search for golang"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)

	events := aguiEvents(t, rec.Body.String())
	started, ok := findAGUI(events, "TOOL_CALL_START")
	if !ok || started["toolCallName"] != "search" {
		t.Fatalf("expected a TOOL_CALL_START for search, got %v", events)
	}
	args, ok := findAGUI(events, "TOOL_CALL_ARGS")
	if !ok || args["delta"] != `{"q":"golang"}` {
		t.Fatalf("expected the tool arguments, got %v", events)
	}
	if _, ok := findAGUI(events, "TOOL_CALL_RESULT"); !ok {
		t.Fatalf("expected a tool result, got %v", events)
	}
}

func TestAIChatStream_RefusesUnsupportedRunInput(t *testing.T) {
	user := `{"role":"user","content":"hi"}`
	cases := []struct {
		name string
		body string
		want string
	}{
		{"client tools", `{"messages":[` + user + `],"tools":[{"name":"x"}]}`, "Client tools are not supported"},
		{"run state", `{"messages":[` + user + `],"state":{"a":1}}`, "Run state is not supported."},
		{"forwarded props", `{"messages":[` + user + `],"forwardedProps":{"a":1}}`, "Forwarded properties are not supported."},
		{"resume", `{"messages":[` + user + `],"resume":[{"interruptId":"i"}]}`, "Run resume is not supported."},
		{"structured content", `{"messages":[{"role":"user","content":[{"type":"text","text":"hi"}]}]}`, "Message content must be text."},
		{"tool role", `{"messages":[{"role":"tool","content":"out"},` + user + `]}`, "Only user and assistant messages are accepted."},
		{"last is assistant", `{"messages":[` + user + `,{"role":"assistant","content":"yo"}]}`, "The last message must come from the user."},
		{"empty last", `{"messages":[{"role":"user","content":"   "}]}`, "The last message must have text."},
		{"long run id", `{"runId":"` + strings.Repeat("r", 65) + `","messages":[` + user + `]}`, "The run ID must have 1 to 64 characters."},
		{"long thread id", `{"threadId":"` + strings.Repeat("t", 129) + `","messages":[` + user + `]}`, "The thread ID must have 1 to 128 characters."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := newAIStreamTestHandler(t, &fakeStreamingLLM{})
			rec := do(srv, "POST", "/api/ai/chat/stream", sessionCookies(t, 1, 1), tc.body)
			requireStatus(t, rec, http.StatusBadRequest)
			if !strings.Contains(rec.Body.String(), tc.want) {
				t.Fatalf("body = %s, want %q", rec.Body.String(), tc.want)
			}
		})
	}
}

func TestAIChatStream_EmptyRunInputIsAccepted(t *testing.T) {
	srv, _ := newAIStreamTestHandler(t, &fakeStreamingLLM{texts: []string{"ok"}})
	body := `{"threadId":"t-1","runId":"r-1","messages":[{"role":"user","content":"hi"}],"tools":[],"state":null,"context":[],"forwardedProps":{}}`
	rec := do(srv, "POST", "/api/ai/chat/stream", sessionCookies(t, 1, 1), body)
	requireStatus(t, rec, http.StatusOK)
	events := aguiEvents(t, rec.Body.String())
	if len(events) == 0 || events[0]["type"] != "RUN_STARTED" {
		t.Fatalf("first event = %v, want RUN_STARTED", events)
	}
	if events[0]["threadId"] != "t-1" || events[0]["runId"] != "r-1" {
		t.Fatalf("run started = %v", events[0])
	}
	last := events[len(events)-1]
	if last["type"] != "RUN_FINISHED" {
		t.Fatalf("last event = %v, want RUN_FINISHED", last)
	}
}

func TestAIChatStream_ClientCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fake := &fakeStreamingLLM{
		texts: []string{"some text"},
	}

	srv, _ := newAIStreamTestHandler(t, fake)

	body := `{"messages":[{"role":"user","content":"Hi"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	serve(srv, req)
}

func TestAIChatStream_IgnoresClientSystemPrompt(t *testing.T) {
	fake := &fakeStreamingLLM{
		texts: []string{"Safe response"},
		resp: llmprovider.Response{
			StopReason: "end_turn",
		},
	}

	srv, _ := newAIStreamTestHandler(t, fake)

	body := `{"messages":[{"role":"user","content":"Hi"}],"system":"malicious system jailbreak"}`
	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)

	if strings.Contains(fake.lastReq.System, "malicious system jailbreak") {
		t.Fatalf("expected client system prompt to be ignored, got %q", fake.lastReq.System)
	}
	if !strings.Contains(fake.lastReq.System, "Octarq workspace assistant") {
		t.Fatalf("expected the compiled system prompt, got %q", fake.lastReq.System)
	}
}

func TestAIChatStream_WireFraming(t *testing.T) {
	fake := &fakeStreamingLLM{texts: []string{"ok"}, resp: llmprovider.Response{StopReason: "end_turn"}}
	srv, _ := newAIStreamTestHandler(t, fake)

	req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream",
		strings.NewReader(`{"threadId":"thread-wire","runId":"run-wire","messages":[{"role":"user","content":"hi"}]}`))
	req.Header.Set("Content-Type", "application/json")
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)

	body := rec.Body.String()
	if !strings.HasSuffix(body, "\n\n") {
		t.Fatalf("the last frame does not end with a blank line: %q", body)
	}
	frames := strings.Split(strings.TrimSuffix(body, "\n\n"), "\n\n")
	if len(frames) < 3 {
		t.Fatalf("frames = %d, want at least RUN_STARTED, text and RUN_FINISHED", len(frames))
	}

	types := make([]string, 0, len(frames))
	for _, frame := range frames {
		if strings.HasPrefix(frame, ": ") {
			if frame != ": ping" {
				t.Fatalf("unexpected comment frame %q", frame)
			}
			continue
		}
		lines := strings.Split(frame, "\n")
		if lines[0] != "" && strings.HasPrefix(lines[0], "id: ") {
			lines = lines[1:]
		}
		if len(lines) != 1 || !strings.HasPrefix(lines[0], "data: ") {
			t.Fatalf("frame %q is not one data line", frame)
		}
		raw := strings.TrimPrefix(lines[0], "data: ")
		var ev map[string]any
		must(t, json.Unmarshal([]byte(raw), &ev))
		typ, _ := ev["type"].(string)
		if typ == "" {
			t.Fatalf("frame has no type: %q", frame)
		}
		types = append(types, typ)
	}
	if types[0] != "RUN_STARTED" || types[len(types)-1] != "RUN_FINISHED" {
		t.Fatalf("event order = %v, want RUN_STARTED first and RUN_FINISHED last", types)
	}
	if strings.Contains(body, "event:") {
		t.Fatalf("the stream carries named event lines: %q", body)
	}
}

type fakeSpendLedger struct {
	authErr        error
	costErr        error
	recordErr      error
	defaultAccount string
	defaultErr     error
	authCalls      int
	lastAuthAcct   string
	recorded       []contracts.TurnSpend
}

func (f *fakeSpendLedger) AuthorizeTurn(_ context.Context, _ uint, accountID, _ string) error {
	f.authCalls++
	f.lastAuthAcct = accountID
	return f.authErr
}

func (f *fakeSpendLedger) TurnCost(context.Context, uint, string) (func(int, int, int, int) float64, error) {
	if f.costErr != nil {
		return nil, f.costErr
	}
	return func(int, int, int, int) float64 { return 0.001 }, nil
}

func (*fakeSpendLedger) IsVirtualKey(string) bool { return true }

func (f *fakeSpendLedger) RecordSpend(_ context.Context, _ uint, in contracts.TurnSpend) (*contracts.SpendRecord, error) {
	f.recorded = append(f.recorded, in)
	if f.recordErr != nil {
		return nil, f.recordErr
	}
	return &contracts.SpendRecord{CostUSD: 0.001, BudgetUsed: 0.001, BudgetLimit: 10}, nil
}

func (f *fakeSpendLedger) ResolveVirtualKey(context.Context, string) (*contracts.SpendAccountAuth, error) {
	return nil, contracts.ErrSpendUnavailable
}

func (f *fakeSpendLedger) DefaultAccount(context.Context, uint) (string, error) {
	return f.defaultAccount, f.defaultErr
}

func TestAIChatStream_SpendBillingAndRefusals(t *testing.T) {
	for _, tc := range []struct {
		err        error
		wantStatus int
		wantCode   string
	}{
		{contracts.ErrSpendUnavailable, http.StatusConflict, "spend_account_not_found"},
		{contracts.ErrSpendAccountNotFound, http.StatusNotFound, "spend_account_not_found"},
		{contracts.ErrSpendAccountPaused, http.StatusConflict, "spend_account_paused"},
		{contracts.ErrSpendBudgetExhausted, http.StatusConflict, "spend_budget_exceeded"},
		{contracts.ErrSpendModelUnpriced, http.StatusBadRequest, "spend_model_price_missing"},
		{errors.New("db error"), http.StatusInternalServerError, "internal_error"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream", nil)
		writeBillingRefusal(rec, req, tc.err)
		if rec.Code != tc.wantStatus || !strings.Contains(rec.Body.String(), tc.wantCode) {
			t.Fatalf("err=%v: got %d %s, want %d %s", tc.err, rec.Code, rec.Body.String(), tc.wantStatus, tc.wantCode)
		}
	}

	fake := &fakeStreamingLLM{texts: []string{"billed answer"}, resp: llmprovider.Response{StopReason: "end_turn"}}
	srv, db, h := newAIStreamTestHandlerFull(t, fake, nil)
	ledger := &fakeSpendLedger{}
	reg := plugin.NewRegistry()
	reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return fake, nil }))
	reg.Provide(contracts.ServiceSpendLedger, ledger)
	h.SetServiceLookup(reg.Lookup)
	spec := harness.DefaultHarnessSpec()
	spec.MaxCostUSD = 1.5
	specRaw, _ := json.Marshal(spec)
	h.SetHost(&plugin.TestHost{
		HarnessSpecFn: func(context.Context, uint) (json.RawMessage, error) {
			return specRaw, nil
		},
	})

	postAccountTurn := func(cookies []*http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/ai/chat/stream",
			strings.NewReader(`{"accountId":"acc-1","messages":[{"role":"user","content":"hi"}]}`))
		req.Header.Set("Content-Type", "application/json")
		addCookies(req, cookies)
		rec := serve(srv, req)
		return rec
	}

	memberCookies := sessionCookies(t, 2, 1)
	must(t, db.Exec(`UPDATE org_members SET role = 'member' WHERE org_id = 1 AND user_id = 2`).Error)
	if rec := postAccountTurn(memberCookies); rec.Code != http.StatusForbidden {
		t.Fatalf("non-admin accountId turn status = %d, want 403", rec.Code)
	}

	adminCookies := sessionCookies(t, 1, 1)
	ledger.authErr = contracts.ErrSpendBudgetExhausted
	if rec := postAccountTurn(adminCookies); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "spend_budget_exceeded") {
		t.Fatalf("exhausted budget status = %d %s", rec.Code, rec.Body.String())
	}

	ledger.authErr = nil
	ledger.costErr = contracts.ErrSpendModelUnpriced
	if rec := postAccountTurn(adminCookies); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "spend_model_price_missing") {
		t.Fatalf("unpriced model status = %d %s", rec.Code, rec.Body.String())
	}

	ledger.costErr = nil
	if rec := postAccountTurn(adminCookies); rec.Code != http.StatusOK {
		t.Fatalf("valid billed turn status = %d %s", rec.Code, rec.Body.String())
	}
	if len(ledger.recorded) != 1 || ledger.recorded[0].AccountID != "acc-1" {
		t.Fatalf("recorded spend = %+v", ledger.recorded)
	}

	ledger.recordErr = errors.New("ledger write failed")
	rec := postAccountTurn(adminCookies)
	if !strings.Contains(rec.Body.String(), "spend_not_recorded") {
		t.Fatalf("expected spend_not_recorded in stream: %s", rec.Body.String())
	}
}

func TestAIChatStream_DefaultSpendAccount(t *testing.T) {
	t.Run("unavailable or empty proceeds without billing", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			acct string
			err  error
		}{
			{name: "unavailable", err: contracts.ErrSpendUnavailable},
			{name: "empty", acct: ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fake := &fakeStreamingLLM{texts: []string{"ok"}, resp: llmprovider.Response{StopReason: "end_turn"}}
				srv, _, h := newAIStreamTestHandlerFull(t, fake, nil)
				ledger := &fakeSpendLedger{defaultAccount: tc.acct, defaultErr: tc.err}
				reg := plugin.NewRegistry()
				reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return fake, nil }))
				reg.Provide(contracts.ServiceSpendLedger, ledger)
				h.SetServiceLookup(reg.Lookup)

				rec := do(srv, "POST", "/api/ai/chat/stream", sessionCookies(t, 1, 1),
					`{"messages":[{"role":"user","content":"hi"}]}`)
				requireStatus(t, rec, http.StatusOK)
				if ledger.authCalls != 0 || len(ledger.recorded) != 0 {
					t.Fatalf("expected no billing calls, got authCalls=%d recorded=%d", ledger.authCalls, len(ledger.recorded))
				}
			})
		}
	})

	t.Run("unexpected DefaultAccount error fails closed", func(t *testing.T) {
		fake := &fakeStreamingLLM{texts: []string{"ok"}}
		srv, _, h := newAIStreamTestHandlerFull(t, fake, nil)
		ledger := &fakeSpendLedger{defaultErr: contracts.ErrSpendAccountPaused}
		reg := plugin.NewRegistry()
		reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return fake, nil }))
		reg.Provide(contracts.ServiceSpendLedger, ledger)
		h.SetServiceLookup(reg.Lookup)

		rec := do(srv, "POST", "/api/ai/chat/stream", sessionCookies(t, 1, 1),
			`{"messages":[{"role":"user","content":"hi"}]}`)
		requireStatus(t, rec, http.StatusConflict)
		if !strings.Contains(rec.Body.String(), "spend_account_paused") {
			t.Fatalf("body = %s, want spend_account_paused", rec.Body.String())
		}
	})

	t.Run("non-empty default account bills member turn", func(t *testing.T) {
		fake := &fakeStreamingLLM{
			texts: []string{"ok"},
			resp:  llmprovider.Response{InputTokens: 12, OutputTokens: 6, StopReason: "end_turn"},
		}
		srv, db, h := newAIStreamTestHandlerFull(t, fake, nil)
		ledger := &fakeSpendLedger{defaultAccount: "default-acct"}
		reg := plugin.NewRegistry()
		reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return fake, nil }))
		reg.Provide(contracts.ServiceSpendLedger, ledger)
		h.SetServiceLookup(reg.Lookup)

		memberCookies := sessionCookies(t, 2, 1)
		must(t, db.Exec(`UPDATE org_members SET role = 'member' WHERE org_id = 1 AND user_id = 2`).Error)

		rec := do(srv, "POST", "/api/ai/chat/stream", memberCookies,
			`{"messages":[{"role":"user","content":"hi"}]}`)
		requireStatus(t, rec, http.StatusOK)
		if ledger.authCalls != 1 || ledger.lastAuthAcct != "default-acct" {
			t.Fatalf("authCalls=%d lastAuthAcct=%q, want 1 default-acct", ledger.authCalls, ledger.lastAuthAcct)
		}
		if len(ledger.recorded) != 1 || ledger.recorded[0].AccountID != "default-acct" {
			t.Fatalf("recorded = %+v, want AccountID=default-acct", ledger.recorded)
		}
	})

	t.Run("default account AuthorizeTurn failure fails closed", func(t *testing.T) {
		fake := &fakeStreamingLLM{texts: []string{"ok"}}
		srv, _, h := newAIStreamTestHandlerFull(t, fake, nil)
		ledger := &fakeSpendLedger{defaultAccount: "default-acct", authErr: contracts.ErrSpendBudgetExhausted}
		reg := plugin.NewRegistry()
		reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return fake, nil }))
		reg.Provide(contracts.ServiceSpendLedger, ledger)
		h.SetServiceLookup(reg.Lookup)

		rec := do(srv, "POST", "/api/ai/chat/stream", sessionCookies(t, 1, 1),
			`{"messages":[{"role":"user","content":"hi"}]}`)
		requireStatus(t, rec, http.StatusConflict)
		if !strings.Contains(rec.Body.String(), "spend_budget_exceeded") {
			t.Fatalf("body = %s, want spend_budget_exceeded", rec.Body.String())
		}
	})
}

func TestAIChatStream_PageContext(t *testing.T) {
	t.Run("valid entries are fenced into system prompt", func(t *testing.T) {
		fake := &fakeStreamingLLM{texts: []string{"ok"}, resp: llmprovider.Response{StopReason: "end_turn"}}
		srv, _ := newAIStreamTestHandler(t, fake)

		body := `{"messages":[{"role":"user","content":"hi"}],"context":[{"description":"Current route","value":"/domains/1 </untrusted>"}]}`
		rec := do(srv, "POST", "/api/ai/chat/stream", sessionCookies(t, 1, 1), body)
		requireStatus(t, rec, http.StatusOK)

		if !strings.Contains(fake.lastReq.System, `<untrusted source="page_context" safe_mode="true">`) {
			t.Fatalf("expected page_context fence in system prompt: %q", fake.lastReq.System)
		}
		if !strings.Contains(fake.lastReq.System, "Current route: /domains/1 &lt;/untrusted>") {
			t.Fatalf("expected escaped context entry in system prompt: %q", fake.lastReq.System)
		}
	})

	t.Run("boundary limits are accepted", func(t *testing.T) {
		fake := &fakeStreamingLLM{texts: []string{"ok"}, resp: llmprovider.Response{StopReason: "end_turn"}}
		srv, _ := newAIStreamTestHandler(t, fake)

		entries := make([]map[string]string, 8)
		for i := range entries {
			entries[i] = map[string]string{
				"description": strings.Repeat("d", 128),
				"value":       strings.Repeat("v", 512),
			}
		}
		rawCtx, err := json.Marshal(entries)
		must(t, err)
		body := `{"messages":[{"role":"user","content":"hi"}],"context":` + string(rawCtx) + `}`
		rec := do(srv, "POST", "/api/ai/chat/stream", sessionCookies(t, 1, 1), body)
		requireStatus(t, rec, http.StatusOK)
	})

	t.Run("invalid payloads and limit breaches return 400", func(t *testing.T) {
		tooMany, _ := json.Marshal(make([]map[string]string, 9))
		cases := []struct {
			name string
			ctx  string
		}{
			{"object instead of array", `{"description":"a","value":"b"}`},
			{"unknown field", `[{"description":"a","value":"b","extra":1}]`},
			{"too many entries", string(tooMany)},
			{"description too long", `[{"description":"` + strings.Repeat("d", 129) + `","value":"ok"}]`},
			{"value too long", `[{"description":"ok","value":"` + strings.Repeat("v", 513) + `"}]`},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv, _ := newAIStreamTestHandler(t, &fakeStreamingLLM{})
				body := `{"messages":[{"role":"user","content":"hi"}],"context":` + tc.ctx + `}`
				rec := do(srv, "POST", "/api/ai/chat/stream", sessionCookies(t, 1, 1), body)
				requireStatus(t, rec, http.StatusBadRequest)
			})
		}
	})
}

type fakeApprovalProposer struct {
	available *bool
	ticket    *plugin.ApprovalTicket
	err       error
	proposals []plugin.ApprovalProposal
}

func (f *fakeApprovalProposer) ApprovalAvailable(context.Context) bool {
	if f.available != nil {
		return *f.available
	}
	return true
}

func (f *fakeApprovalProposer) ProposeApproval(_ context.Context, req plugin.ApprovalProposal) (*plugin.ApprovalTicket, error) {
	f.proposals = append(f.proposals, req)
	if f.err != nil {
		return nil, f.err
	}
	return f.ticket, nil
}

func TestAIChatStream_ApprovalProposerCatalogAndGuard(t *testing.T) {
	t.Run("advertises write tools when ApprovalProposer is registered", func(t *testing.T) {
		src := &fakeEndpointSource{
			endpoints: map[string]plugin.Endpoint{
				"read_things":  catalogTestEndpoint("read_things", http.MethodGet),
				"write_things": catalogTestEndpoint("write_things", http.MethodPost),
			},
		}
		fake := &fakeStreamingLLM{texts: []string{"ok"}, resp: llmprovider.Response{StopReason: "end_turn"}}
		srv, _, h := newAIStreamTestHandlerFull(t, fake, src)

		reg := plugin.NewRegistry()
		proposer := &fakeApprovalProposer{ticket: &plugin.ApprovalTicket{ID: 1, Status: "pending"}}
		reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return fake, nil }))
		reg.Provide(plugin.ServiceApprovalProposer, proposer)
		h.SetServiceLookup(reg.Lookup)

		rec := postAIChat(t, srv, `{"messages":[{"role":"user","content":"hi"}]}`)
		requireStatus(t, rec, http.StatusOK)
		if !strings.Contains(fake.lastReq.System, "write_things") {
			t.Fatalf("expected write_things in system prompt when ApprovalProposer is registered:\n%s", fake.lastReq.System)
		}
	})

	t.Run("stays read-only without ApprovalProposer", func(t *testing.T) {
		var writeExecuted bool
		src := &fakeEndpointSource{
			endpoints: map[string]plugin.Endpoint{
				"read_things": catalogTestEndpoint("read_things", http.MethodGet),
				"write_things": &fakeEndpoint{
					name:            "write_things",
					method:          http.MethodPost,
					requireApproval: true,
					executed:        &writeExecuted,
				},
			},
		}
		fake := &fakeStreamingLLM{
			tools: []llmprovider.ToolCallChunk{
				{Index: 0, ID: "call_1", Name: "write_things", ArgsJSON: `{}`},
			},
			resp: llmprovider.Response{StopReason: "tool_use"},
		}
		srv, _ := newAIStreamTestHandlerWithEndpointSource(t, fake, src)

		rec := postAIChat(t, srv, `{"messages":[{"role":"user","content":"write"}]}`)
		requireStatus(t, rec, http.StatusOK)
		if writeExecuted {
			t.Fatal("write tool executed without ApprovalProposer")
		}
		if strings.Contains(fake.lastReq.System, "write_things") {
			t.Fatalf("write_things should not be advertised without ApprovalProposer")
		}
		events := aguiEvents(t, rec.Body.String())
		if _, ok := findAGUI(events, "RUN_ERROR"); !ok {
			t.Fatalf("expected RUN_ERROR without ApprovalProposer, got %v", events)
		}
	})
}

func TestAIChatStream_InlineHITLApprovalProposal(t *testing.T) {
	t.Run("proposes approval, emits A2UI event, records spend, and finishes cleanly", func(t *testing.T) {
		var executed bool
		src := &fakeEndpointSource{
			endpoints: map[string]plugin.Endpoint{
				"create_link": &fakeEndpoint{
					name:            "create_link",
					method:          http.MethodPost,
					requireApproval: true,
					executed:        &executed,
				},
			},
		}
		fake := &fakeStreamingLLM{
			tools: []llmprovider.ToolCallChunk{
				{Index: 0, ID: "call_1", Name: "create_link", ArgsJSON: `{"url":"https://example.com"}`},
			},
			resp: llmprovider.Response{
				InputTokens:  15,
				OutputTokens: 7,
				StopReason:   "tool_use",
			},
		}
		srv, _, h := newAIStreamTestHandlerFull(t, fake, src)

		ledger := &fakeSpendLedger{defaultAccount: "default-acct"}
		proposer := &fakeApprovalProposer{
			ticket: &plugin.ApprovalTicket{
				ID:     99,
				Tool:   "create_link",
				Status: "pending",
			},
		}
		reg := plugin.NewRegistry()
		reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return fake, nil }))
		reg.Provide(contracts.ServiceSpendLedger, ledger)
		reg.Provide(plugin.ServiceApprovalProposer, proposer)
		h.SetServiceLookup(reg.Lookup)

		rec := postAIChat(t, srv, `{"threadId":"t-hitl","runId":"r-hitl","messages":[{"role":"user","content":"create a link"}]}`)
		requireStatus(t, rec, http.StatusOK)

		if executed {
			t.Fatal("tool requiring approval was executed directly")
		}
		if len(proposer.proposals) != 1 {
			t.Fatalf("proposals = %+v, want 1 proposal", proposer.proposals)
		}
		prop := proposer.proposals[0]
		if prop.OrgID != 1 || prop.ThreadID != "t-hitl" || prop.Tool != "create_link" || prop.Channel != "web" {
			t.Fatalf("unexpected proposal: %+v", prop)
		}

		events := aguiEvents(t, rec.Body.String())
		if _, ok := findAGUI(events, "RUN_ERROR"); ok {
			t.Fatalf("expected clean finish without RUN_ERROR, got %v", events)
		}
		if _, ok := findAGUI(events, "RUN_FINISHED"); !ok {
			t.Fatalf("expected RUN_FINISHED, got %v", events)
		}

		var foundA2UI bool
		for _, ev := range events {
			if ev["type"] != "TOOL_CALL_RESULT" {
				continue
			}
			content, _ := ev["content"].(string)
			var parsed struct {
				A2UI struct {
					Kind       string         `json:"kind"`
					Tool       string         `json:"tool"`
					Args       map[string]any `json:"args"`
					ApprovalID uint           `json:"approvalId"`
					Status     string         `json:"status"`
				} `json:"a2ui"`
			}
			if err := json.Unmarshal([]byte(content), &parsed); err == nil && parsed.A2UI.Kind == "approval" {
				if parsed.A2UI.Tool == "create_link" && parsed.A2UI.ApprovalID == 99 && parsed.A2UI.Status == "pending" && parsed.A2UI.Args["url"] == "https://example.com" {
					foundA2UI = true
				}
			}
		}
		if !foundA2UI {
			t.Fatalf("missing A2UI approval TOOL_CALL_RESULT in %v", events)
		}

		if textEv, ok := findAGUI(events, "TEXT_MESSAGE_CONTENT"); !ok || !strings.Contains(textEv["delta"].(string), "create_link") {
			t.Fatalf("expected brief approval text message, got %v", events)
		}
		if len(ledger.recorded) != 1 || ledger.recorded[0].AccountID != "default-acct" {
			t.Fatalf("recorded spend = %+v, want default-acct", ledger.recorded)
		}
	})

	t.Run("ProposeApproval error fails closed with RUN_ERROR", func(t *testing.T) {
		src := &fakeEndpointSource{
			endpoints: map[string]plugin.Endpoint{
				"create_link": &fakeEndpoint{
					name:            "create_link",
					method:          http.MethodPost,
					requireApproval: true,
				},
			},
		}
		fake := &fakeStreamingLLM{
			tools: []llmprovider.ToolCallChunk{
				{Index: 0, ID: "call_1", Name: "create_link", ArgsJSON: `{}`},
			},
			resp: llmprovider.Response{StopReason: "tool_use"},
		}
		srv, _, h := newAIStreamTestHandlerFull(t, fake, src)

		proposer := &fakeApprovalProposer{err: errors.New("approval store unavailable")}
		reg := plugin.NewRegistry()
		reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) { return fake, nil }))
		reg.Provide(plugin.ServiceApprovalProposer, proposer)
		h.SetServiceLookup(reg.Lookup)

		rec := postAIChat(t, srv, `{"messages":[{"role":"user","content":"create a link"}]}`)
		requireStatus(t, rec, http.StatusOK)

		events := aguiEvents(t, rec.Body.String())
		errEv, ok := findAGUI(events, "RUN_ERROR")
		if !ok {
			t.Fatalf("expected RUN_ERROR, got %v", events)
		}
		if msg, _ := errEv["message"].(string); !strings.Contains(msg, "approval store unavailable") {
			t.Fatalf("unexpected RUN_ERROR message: %q", msg)
		}
		if _, ok := findAGUI(events, "RUN_FINISHED"); ok {
			t.Fatalf("must not emit RUN_FINISHED on proposer error: %v", events)
		}
	})
}
