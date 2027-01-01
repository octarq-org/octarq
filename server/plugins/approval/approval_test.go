package approval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/glebarez/sqlite"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

type testHost struct {
	db     *gorm.DB
	plugin *Plugin
	mux    *http.ServeMux
	now    time.Time
}

func newTestHost(t *testing.T) *testHost {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	p := New()
	if err := gdb.AutoMigrate(p.Models()...); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	sqlDB, _ := gdb.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })

	h := &testHost{
		db:     gdb,
		plugin: p,
		mux:    http.NewServeMux(),
		now:    time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC),
	}
	p.nowFunc = func() time.Time { return h.now }

	api := humago.New(h.mux, huma.DefaultConfig("Approval Test", "1.0.0"))
	reg := plugin.NewRegistry()
	var eps []plugin.Endpoint
	pctx := &plugin.Context{
		DB:      gdb,
		Provide: reg.Provide,
		Lookup:  reg.Lookup,
		RegisterEndpoint: func(spec any) error {
			ep, ok := spec.(plugin.Endpoint)
			if !ok {
				return fmt.Errorf("unexpected spec %T", spec)
			}
			eps = append(eps, ep)
			return nil
		},
	}
	p.Mount(nil, pctx)

	if _, ok := plugin.LookupServiceAs[plugin.ApprovalGate](reg.Lookup, plugin.ServiceApprovalGate); !ok {
		t.Fatal("approval plugin did not provide ServiceApprovalGate")
	}

	opts := plugin.HTTPOptions{
		RequireAuth: func(ctx context.Context) (uint, error) {
			orgID := plugin.OrgIDFromContext(ctx)
			if orgID == 0 {
				return 0, huma.Error401Unauthorized("auth required")
			}
			return orgID, nil
		},
		RequireRole: func(ctx context.Context, roles []string) error {
			got := plugin.RoleFromContext(ctx)
			for _, r := range roles {
				if got == r {
					return nil
				}
			}
			return huma.Error403Forbidden("forbidden")
		},
	}
	for _, ep := range eps {
		if err := ep.(plugin.HTTPRegistrar).RegisterHTTP(api, opts); err != nil {
			t.Fatalf("RegisterHTTP %s: %v", ep.EndpointName(), err)
		}
	}
	return h
}

func (h *testHost) do(method, path string, orgID, userID uint, role string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	ctx := req.Context()
	if orgID != 0 {
		ctx = plugin.WithOrgID(ctx, orgID)
	}
	if userID != 0 {
		ctx = plugin.WithUserID(ctx, userID)
	}
	if role != "" {
		ctx = plugin.WithTokenRole(ctx, role)
	}
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	h.mux.ServeHTTP(w, req)
	return w
}

func TestPluginMetadataAndDocs(t *testing.T) {
	p := New()
	if p.Name() != "approval" {
		t.Fatalf("Name() = %q", p.Name())
	}
	info := p.Describe()
	if !info.Core || !info.EnabledByDefault || info.Title != "Approval Workflow" || info.Category != plugin.CategoryUtilities {
		t.Fatalf("unexpected Describe(): %+v", info)
	}
	docs := plugin.LoadHelpDocs(p.HelpDocsFS())
	if len(docs) == 0 {
		t.Fatal("expected embedded help docs")
	}
	if _, ok := docs[0].Translations["zh"]; !ok {
		t.Fatal("expected zh translation in help docs")
	}
	p.Mount(nil, nil)
}

func TestAuthorizeLifecycleAndFailClosed(t *testing.T) {
	pNoDB := New()
	if err := pNoDB.Authorize(context.Background(), plugin.ApprovalRequest{
		OrgID: 1, ActorID: 2, Endpoint: "del", Method: "DELETE", Path: "/api/x", InputHash: "abc", InputJSON: `{}`,
	}); !errors.Is(err, plugin.ErrApprovalUnavailable) {
		t.Fatalf("nil DB Authorize = %v, want ErrApprovalUnavailable", err)
	}

	h := newTestHost(t)
	ctx := context.Background()

	for _, bad := range []plugin.ApprovalRequest{
		{OrgID: 0, ActorID: 1, Endpoint: "e", Method: "DELETE", Path: "/api/x", InputHash: "h"},
		{OrgID: 1, ActorID: 1, Endpoint: "", Method: "DELETE", Path: "/api/x", InputHash: "h"},
		{OrgID: 1, ActorID: 1, Endpoint: "e", Method: "", Path: "/api/x", InputHash: "h"},
		{OrgID: 1, ActorID: 1, Endpoint: "e", Method: "DELETE", Path: "", InputHash: "h"},
		{OrgID: 1, ActorID: 1, Endpoint: "e", Method: "DELETE", Path: "/api/x", InputHash: ""},
	} {
		if err := h.plugin.Authorize(ctx, bad); err == nil {
			t.Fatalf("expected invalid request error for %+v", bad)
		}
	}

	baseReq := plugin.ApprovalRequest{
		OrgID:     10,
		ActorID:   20,
		Endpoint:  "resource_customers_delete",
		Method:    "DELETE",
		Path:      "/api/resources/customers/delete",
		InputHash: "hash-1",
		InputJSON: `{"id":"rec-1"}`,
	}

	err1 := h.plugin.Authorize(ctx, baseReq)
	var reqErr1 *plugin.ApprovalRequiredError
	if !errors.As(err1, &reqErr1) || reqErr1.RequestID == 0 {
		t.Fatalf("first Authorize = %v, want *ApprovalRequiredError", err1)
	}

	err2 := h.plugin.Authorize(ctx, baseReq)
	var reqErr2 *plugin.ApprovalRequiredError
	if !errors.As(err2, &reqErr2) || reqErr2.RequestID != reqErr1.RequestID {
		t.Fatalf("second Authorize = %v, want reused request id %d", err2, reqErr1.RequestID)
	}

	wApprove := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqErr1.RequestID), 10, 99, "admin")
	if wApprove.Code != http.StatusOK {
		t.Fatalf("approve = %d body=%s", wApprove.Code, wApprove.Body.String())
	}
	var approved ApproveApprovalOutput
	if err := json.Unmarshal(wApprove.Body.Bytes(), &approved); err != nil {
		t.Fatalf("decode approve: %v", err)
	}
	if approved.ID != reqErr1.RequestID || approved.Token == "" {
		t.Fatalf("unexpected approve output: %+v", approved)
	}

	var stored ApprovalRequest
	if err := h.db.First(&stored, reqErr1.RequestID).Error; err != nil {
		t.Fatalf("load stored row: %v", err)
	}
	if stored.TokenHash == "" || stored.TokenHash == approved.Token || strings.Contains(stored.TokenHash, approved.Token) {
		t.Fatalf("raw token leaked or missing hash: %q", stored.TokenHash)
	}
	if stored.Status != StatusApproved || stored.DecidedBy != 99 || stored.DecidedAt == nil {
		t.Fatalf("unexpected stored row: %+v", stored)
	}

	mismatches := []plugin.ApprovalRequest{
		{OrgID: 11, ActorID: 20, Endpoint: baseReq.Endpoint, Method: baseReq.Method, Path: baseReq.Path, InputHash: baseReq.InputHash, InputJSON: baseReq.InputJSON, Token: approved.Token},
		{OrgID: 10, ActorID: 21, Endpoint: baseReq.Endpoint, Method: baseReq.Method, Path: baseReq.Path, InputHash: baseReq.InputHash, InputJSON: baseReq.InputJSON, Token: approved.Token},
		{OrgID: 10, ActorID: 20, Endpoint: "other", Method: baseReq.Method, Path: baseReq.Path, InputHash: baseReq.InputHash, InputJSON: baseReq.InputJSON, Token: approved.Token},
		{OrgID: 10, ActorID: 20, Endpoint: baseReq.Endpoint, Method: "POST", Path: baseReq.Path, InputHash: baseReq.InputHash, InputJSON: baseReq.InputJSON, Token: approved.Token},
		{OrgID: 10, ActorID: 20, Endpoint: baseReq.Endpoint, Method: baseReq.Method, Path: "/api/other", InputHash: baseReq.InputHash, InputJSON: baseReq.InputJSON, Token: approved.Token},
		{OrgID: 10, ActorID: 20, Endpoint: baseReq.Endpoint, Method: baseReq.Method, Path: baseReq.Path, InputHash: "hash-2", InputJSON: baseReq.InputJSON, Token: approved.Token},
		{OrgID: 10, ActorID: 20, Endpoint: baseReq.Endpoint, Method: baseReq.Method, Path: baseReq.Path, InputHash: baseReq.InputHash, InputJSON: baseReq.InputJSON, Token: "wrong-token"},
	}
	for i, m := range mismatches {
		if err := h.plugin.Authorize(ctx, m); !errors.Is(err, plugin.ErrApprovalTokenInvalid) {
			t.Fatalf("mismatch %d = %v, want ErrApprovalTokenInvalid", i, err)
		}
	}

	withTok := baseReq
	withTok.Token = approved.Token
	if err := h.plugin.Authorize(ctx, withTok); err != nil {
		t.Fatalf("valid token Authorize = %v, want nil", err)
	}
	if err := h.plugin.Authorize(ctx, withTok); !errors.Is(err, plugin.ErrApprovalTokenInvalid) {
		t.Fatalf("reused token Authorize = %v, want ErrApprovalTokenInvalid", err)
	}

	if err := h.db.First(&stored, reqErr1.RequestID).Error; err != nil {
		t.Fatalf("reload stored row: %v", err)
	}
	if stored.Status != StatusConsumed {
		t.Fatalf("status after use = %q, want consumed", stored.Status)
	}
}

func TestExpirationDenyRoutesAndTenantIsolation(t *testing.T) {
	h := newTestHost(t)
	ctx := context.Background()

	req1 := plugin.ApprovalRequest{OrgID: 1, ActorID: 5, Endpoint: "ep1", Method: "DELETE", Path: "/api/1", InputHash: "h1", InputJSON: `{"id":1}`}
	var ae1 *plugin.ApprovalRequiredError
	_ = errors.As(h.plugin.Authorize(ctx, req1), &ae1)

	req2 := plugin.ApprovalRequest{OrgID: 2, ActorID: 6, Endpoint: "ep2", Method: "DELETE", Path: "/api/2", InputHash: "h2", InputJSON: `{"id":2}`}
	var ae2 *plugin.ApprovalRequiredError
	_ = errors.As(h.plugin.Authorize(ctx, req2), &ae2)

	if w := h.do(http.MethodGet, "/api/approvals", 0, 0, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauth list = %d, want 401", w.Code)
	}
	if w := h.do(http.MethodGet, "/api/approvals", 1, 5, "member"); w.Code != http.StatusForbidden {
		t.Fatalf("member list = %d, want 403", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", ae1.RequestID), 1, 5, "member"); w.Code != http.StatusForbidden {
		t.Fatalf("member approve = %d, want 403", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", ae1.RequestID), 1, 5, "member"); w.Code != http.StatusForbidden {
		t.Fatalf("member deny = %d, want 403", w.Code)
	}

	wList := h.do(http.MethodGet, "/api/approvals?status=pending", 1, 10, "owner")
	if wList.Code != http.StatusOK {
		t.Fatalf("org1 list = %d body=%s", wList.Code, wList.Body.String())
	}
	var listOut ListApprovalsOutput
	if err := json.Unmarshal(wList.Body.Bytes(), &listOut); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listOut.Requests) != 1 || listOut.Requests[0].ID != ae1.RequestID {
		t.Fatalf("org1 list leaked or missing: %+v", listOut.Requests)
	}
	if string(listOut.Requests[0].Input) != `{"id":1}` {
		t.Fatalf("list input = %s, want request payload", listOut.Requests[0].Input)
	}

	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", ae1.RequestID), 2, 10, "owner"); w.Code != http.StatusNotFound {
		t.Fatalf("cross-org approve = %d, want 404", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", ae1.RequestID), 2, 10, "owner"); w.Code != http.StatusNotFound {
		t.Fatalf("cross-org deny = %d, want 404", w.Code)
	}

	wDeny := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", ae1.RequestID), 1, 10, "admin")
	if wDeny.Code != http.StatusOK {
		t.Fatalf("deny = %d body=%s", wDeny.Code, wDeny.Body.String())
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", ae1.RequestID), 1, 10, "admin"); w.Code != http.StatusConflict {
		t.Fatalf("approve after deny = %d, want 409", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", ae1.RequestID), 1, 10, "admin"); w.Code != http.StatusConflict {
		t.Fatalf("double deny = %d, want 409", w.Code)
	}

	wApprove2 := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", ae2.RequestID), 2, 10, "owner")
	if wApprove2.Code != http.StatusOK {
		t.Fatalf("approve org2 = %d body=%s", wApprove2.Code, wApprove2.Body.String())
	}
	var out2 ApproveApprovalOutput
	_ = json.Unmarshal(wApprove2.Body.Bytes(), &out2)

	h.now = h.now.Add(6 * time.Minute)
	req2Tok := req2
	req2Tok.Token = out2.Token
	if err := h.plugin.Authorize(ctx, req2Tok); !errors.Is(err, plugin.ErrApprovalTokenInvalid) {
		t.Fatalf("expired token Authorize = %v, want ErrApprovalTokenInvalid", err)
	}

	req3 := plugin.ApprovalRequest{OrgID: 1, ActorID: 5, Endpoint: "ep3", Method: "DELETE", Path: "/api/3", InputHash: "h3", InputJSON: `{"id":3}`}
	var ae3 *plugin.ApprovalRequiredError
	_ = errors.As(h.plugin.Authorize(ctx, req3), &ae3)
	h.now = h.now.Add(31 * time.Minute)
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", ae3.RequestID), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("approve expired pending = %d, want 409", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", ae3.RequestID), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("deny expired pending = %d, want 409", w.Code)
	}

	pNoDB := New()
	if _, err := pNoDB.listApprovals(plugin.WithOrgID(ctx, 1), ListApprovalsInput{}); err == nil {
		t.Fatal("expected error from listApprovals with nil DB")
	}
	if _, err := pNoDB.approveApproval(plugin.WithOrgID(ctx, 1), ApprovalIDInput{ID: 1}); err == nil {
		t.Fatal("expected error from approveApproval with nil DB")
	}
	if _, err := pNoDB.denyApproval(plugin.WithOrgID(ctx, 1), ApprovalIDInput{ID: 1}); err == nil {
		t.Fatal("expected error from denyApproval with nil DB")
	}
}
