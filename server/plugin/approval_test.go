package plugin_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/octarq-org/octarq/server/plugin"
)

func TestCheckApproval_Contract(t *testing.T) {
	var nilCtx context.Context
	if err := plugin.CheckApproval(context.Background(), "ep", "DELETE", "/api/x", map[string]any{"id": "1"}); !errors.Is(err, plugin.ErrApprovalUnavailable) {
		t.Fatalf("missing gate = %v, want ErrApprovalUnavailable", err)
	}
	if err := plugin.CheckApproval(nilCtx, "ep", "DELETE", "/api/x", nil); !errors.Is(err, plugin.ErrApprovalUnavailable) {
		t.Fatalf("nil ctx = %v, want ErrApprovalUnavailable", err)
	}
	var nilGate plugin.ApprovalGateFunc
	if err := plugin.CheckApproval(plugin.WithApprovalGate(context.Background(), nilGate), "ep", "DELETE", "/api/x", nil); !errors.Is(err, plugin.ErrApprovalUnavailable) {
		t.Fatalf("nil gate func = %v, want ErrApprovalUnavailable", err)
	}

	var gotReq plugin.ApprovalRequest
	gate := plugin.ApprovalGateFunc(func(_ context.Context, req plugin.ApprovalRequest) error {
		gotReq = req
		return nil
	})
	ctx := plugin.WithOrgID(context.Background(), 42)
	ctx = plugin.WithUserID(ctx, 99)
	ctx = plugin.WithApprovalGate(ctx, gate)
	ctx = plugin.WithApprovalToken(ctx, "  tok-abc  ")

	if got := plugin.ApprovalTokenFromContext(ctx); got != "tok-abc" {
		t.Fatalf("ApprovalTokenFromContext = %q, want tok-abc", got)
	}
	if got := plugin.ApprovalTokenFromContext(nilCtx); got != "" {
		t.Fatalf("ApprovalTokenFromContext(nil) = %q, want empty", got)
	}

	inputA := map[string]any{"b": 2, "a": 1}
	inputB := map[string]any{"a": 1, "b": 2}
	raw, _ := json.Marshal(inputA)
	sum := sha256.Sum256(raw)
	wantHash := hex.EncodeToString(sum[:])

	if err := plugin.CheckApproval(ctx, "del_item", "DELETE", "/api/items", inputA); err != nil {
		t.Fatalf("CheckApproval inputA = %v", err)
	}
	if gotReq.OrgID != 42 || gotReq.ActorID != 99 || gotReq.Endpoint != "del_item" || gotReq.Method != "DELETE" || gotReq.Path != "/api/items" || gotReq.Token != "tok-abc" || gotReq.InputHash != wantHash {
		t.Fatalf("unexpected ApprovalRequest: %+v", gotReq)
	}
	hashA := gotReq.InputHash
	if err := plugin.CheckApproval(ctx, "del_item", "DELETE", "/api/items", inputB); err != nil {
		t.Fatalf("CheckApproval inputB = %v", err)
	}
	if gotReq.InputHash != hashA {
		t.Fatalf("input hash not deterministic: %s vs %s", hashA, gotReq.InputHash)
	}

	if err := plugin.CheckApproval(ctx, "del_item", "DELETE", "/api/items", make(chan int)); err == nil {
		t.Fatal("expected marshal error for unmarshalable input")
	}

	var nilErr *plugin.ApprovalRequiredError
	if nilErr.Error() != "approval required" {
		t.Fatalf("nil ApprovalRequiredError.Error() = %q", nilErr.Error())
	}
	reqErr := &plugin.ApprovalRequiredError{RequestID: 17}
	if !strings.Contains(reqErr.Error(), "approval required: request 17") {
		t.Fatalf("ApprovalRequiredError.Error() = %q", reqErr.Error())
	}
}

func TestEndpointSpec_RegisterHTTP_ApprovalMapping(t *testing.T) {
	type delIn struct {
		ID string `query:"id" json:"id"`
	}
	type delOut struct {
		OK bool `json:"ok"`
	}

	var gateErr error
	var sawReq plugin.ApprovalRequest
	var handlerCalls int

	postSpec := plugin.EndpointSpec[echoIn, echoOut]{
		Name:            "danger_post",
		Method:          "POST",
		Path:            "/api/danger-post",
		RiskLevel:       plugin.RiskLevelDestructive,
		RequireApproval: true,
		Handler: func(_ context.Context, in echoIn) (*echoOut, error) {
			handlerCalls++
			return &echoOut{Reply: in.Message}, nil
		},
	}
	delSpec := plugin.EndpointSpec[delIn, delOut]{
		Name:            "danger_del",
		Method:          "DELETE",
		Path:            "/api/danger-del",
		RiskLevel:       plugin.RiskLevelDestructive,
		RequireApproval: true,
		Handler: func(_ context.Context, _ delIn) (*delOut, error) {
			handlerCalls++
			return &delOut{OK: true}, nil
		},
	}

	router, api := newHumaAPI()
	var attachGate bool
	api.UseMiddleware(func(hctx huma.Context, next func(huma.Context)) {
		ctx := plugin.WithUserID(plugin.WithOrgID(hctx.Context(), 5), 11)
		if attachGate {
			ctx = plugin.WithApprovalGate(ctx, plugin.ApprovalGateFunc(func(_ context.Context, req plugin.ApprovalRequest) error {
				sawReq = req
				return gateErr
			}))
		}
		if tok := hctx.Header(plugin.ApprovalTokenHeader); tok != "" {
			ctx = plugin.WithApprovalToken(ctx, tok)
		}
		next(huma.WithContext(hctx, ctx))
	})

	if err := postSpec.RegisterHTTP(api, plugin.HTTPOptions{}); err != nil {
		t.Fatalf("RegisterHTTP post: %v", err)
	}
	if err := delSpec.RegisterHTTP(api, plugin.HTTPOptions{}); err != nil {
		t.Fatalf("RegisterHTTP del: %v", err)
	}

	doReq := func(method, target, body, tok string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			req.Header.Set(plugin.ApprovalTokenHeader, tok)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	attachGate = false
	if w := doReq("POST", "/api/danger-post", `{"message":"hi"}`, ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing gate POST = %d, want 503", w.Code)
	}
	if w := doReq("DELETE", "/api/danger-del?id=1", "", ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing gate DELETE = %d, want 503", w.Code)
	}

	attachGate = true
	gateErr = &plugin.ApprovalRequiredError{RequestID: 23}
	if w := doReq("POST", "/api/danger-post", `{"message":"hi"}`, ""); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "approval required: request 23") {
		t.Fatalf("required POST = %d body=%s", w.Code, w.Body.String())
	}

	gateErr = plugin.ErrApprovalTokenInvalid
	if w := doReq("DELETE", "/api/danger-del?id=1", "", "bad"); w.Code != http.StatusForbidden {
		t.Fatalf("invalid token DELETE = %d, want 403", w.Code)
	}

	gateErr = plugin.ErrApprovalUnavailable
	if w := doReq("POST", "/api/danger-post", `{"message":"hi"}`, ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable POST = %d, want 503", w.Code)
	}

	gateErr = errors.New("unexpected failure")
	if w := doReq("POST", "/api/danger-post", `{"message":"hi"}`, ""); w.Code != http.StatusInternalServerError {
		t.Fatalf("generic err POST = %d, want 500", w.Code)
	}

	if handlerCalls != 0 {
		t.Fatalf("handler called %d times on rejected requests, want 0", handlerCalls)
	}

	gateErr = nil
	if w := doReq("POST", "/api/danger-post", `{"message":"ok"}`, "good-tok"); w.Code != http.StatusOK {
		t.Fatalf("approved POST = %d body=%s", w.Code, w.Body.String())
	}
	if sawReq.Token != "good-tok" || sawReq.Endpoint != "danger_post" || sawReq.Method != "POST" || sawReq.Path != "/api/danger-post" {
		t.Fatalf("unexpected sawReq: %+v", sawReq)
	}
	if w := doReq("DELETE", "/api/danger-del?id=9", "", "good-tok-2"); w.Code != http.StatusOK {
		t.Fatalf("approved DELETE = %d body=%s", w.Code, w.Body.String())
	}
	if handlerCalls != 2 {
		t.Fatalf("handlerCalls = %d, want 2", handlerCalls)
	}
}

func TestEndpointSpec_RegisterMCP_ApprovalMapping(t *testing.T) {
	var gateErr error
	var sawReq plugin.ApprovalRequest
	var handlerCalls int

	spec := plugin.EndpointSpec[echoIn, echoOut]{
		Name:            "danger_mcp",
		Method:          "DELETE",
		Path:            "/api/danger-mcp",
		RiskLevel:       plugin.RiskLevelDestructive,
		RequireApproval: true,
		RequireAuth:     true,
		ExposeMCP:       true,
		Handler: func(_ context.Context, in echoIn) (*echoOut, error) {
			handlerCalls++
			return &echoOut{Reply: in.Message}, nil
		},
	}

	ctx := plugin.WithUserID(plugin.WithOrgID(context.Background(), 9), 12)
	cNoGate := withMCPClient(t, ctx, spec.RegisterMCP)
	res, err := cNoGate.CallTool(ctx, &mcp.CallToolParams{
		Name:      "danger_mcp",
		Arguments: map[string]any{"message": "x"},
	})
	if err == nil && (res == nil || !res.IsError) {
		t.Fatalf("expected error without gate, got res=%+v err=%v", res, err)
	}

	ctxWithGate := plugin.WithApprovalGate(ctx, plugin.ApprovalGateFunc(func(_ context.Context, req plugin.ApprovalRequest) error {
		sawReq = req
		return gateErr
	}))
	cGate := withMCPClient(t, ctxWithGate, spec.RegisterMCP)

	for _, tc := range []struct {
		name     string
		err      error
		wantCode string
	}{
		{"required", &plugin.ApprovalRequiredError{RequestID: 88}, "APPROVAL_REQUIRED"},
		{"unavailable", plugin.ErrApprovalUnavailable, "APPROVAL_UNAVAILABLE"},
		{"invalid", plugin.ErrApprovalTokenInvalid, "APPROVAL_INVALID"},
		{"generic", errors.New("boom"), "boom"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gateErr = tc.err
			r, callErr := cGate.CallTool(ctxWithGate, &mcp.CallToolParams{
				Name:      "danger_mcp",
				Arguments: map[string]any{"message": "x"},
			})
			var msg string
			if callErr != nil {
				msg = callErr.Error()
			} else if r != nil && r.IsError && len(r.Content) > 0 {
				if tc, ok := r.Content[0].(*mcp.TextContent); ok {
					msg = tc.Text
				}
			}
			if !strings.Contains(msg, tc.wantCode) {
				t.Fatalf("case %s: got msg=%q (res=%+v, err=%v), want substring %q", tc.name, msg, r, callErr, tc.wantCode)
			}
		})
	}

	gateErr = nil
	res, err = cGate.CallTool(ctxWithGate, &mcp.CallToolParams{
		Name:      "danger_mcp",
		Arguments: map[string]any{"message": "go"},
		Meta:      mcp.Meta{plugin.MCPApprovalTokenMetaKey: "mcp-tok-123"},
	})
	if err != nil {
		t.Fatalf("approved MCP call err: %v", err)
	}
	if res == nil || res.IsError {
		t.Fatalf("approved MCP call returned error result: %+v", res)
	}
	if sawReq.Token != "mcp-tok-123" || sawReq.Endpoint != "danger_mcp" || sawReq.Method != "DELETE" || sawReq.Path != "/api/danger-mcp" {
		t.Fatalf("unexpected MCP sawReq: %+v", sawReq)
	}
	if handlerCalls != 1 {
		t.Fatalf("handlerCalls = %d, want 1", handlerCalls)
	}
}
