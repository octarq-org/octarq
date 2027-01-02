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

func (h *testHost) actorCtx(orgID, userID uint, role string) context.Context {
	ctx := context.Background()
	if orgID != 0 {
		ctx = plugin.WithOrgID(ctx, orgID)
	}
	if userID != 0 {
		ctx = plugin.WithUserID(ctx, userID)
	}
	if role != "" {
		ctx = plugin.WithTokenRole(ctx, role)
	}
	return ctx
}

func (h *testHost) createPending(t *testing.T, orgID, actorID uint, suffix string) (uint, plugin.ApprovalRequest) {
	t.Helper()
	req := plugin.ApprovalRequest{
		OrgID:     orgID,
		ActorID:   actorID,
		Endpoint:  "ep_" + suffix,
		Method:    "DELETE",
		Path:      "/api/" + suffix,
		InputHash: "hash-" + suffix,
		InputJSON: fmt.Sprintf(`{"id":%q}`, suffix),
	}
	err := h.plugin.Authorize(context.Background(), req)
	var ae *plugin.ApprovalRequiredError
	if !errors.As(err, &ae) || ae.RequestID == 0 {
		t.Fatalf("createPending(%s) = %v, want *ApprovalRequiredError", suffix, err)
	}
	return ae.RequestID, req
}

func assertAgentError(t *testing.T, err error, wantStatus int, wantCode string) {
	t.Helper()
	ae, ok := plugin.AsAgentError(err)
	if !ok {
		t.Fatalf("err = %v, want *plugin.AgentError", err)
	}
	if ae.HTTPCode != wantStatus || ae.Code != wantCode {
		t.Fatalf("AgentError = (%d, %q), want (%d, %q)", ae.HTTPCode, ae.Code, wantStatus, wantCode)
	}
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
	if listOut.CurrentUserID != 10 {
		t.Fatalf("currentUserId = %d, want 10", listOut.CurrentUserID)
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
	if _, err := pNoDB.cancelApproval(plugin.WithOrgID(ctx, 1), ApprovalIDInput{ID: 1}); err == nil {
		t.Fatal("expected error from cancelApproval with nil DB")
	}
	if _, err := pNoDB.revokeApproval(plugin.WithOrgID(ctx, 1), ApprovalIDInput{ID: 1}); err == nil {
		t.Fatal("expected error from revokeApproval with nil DB")
	}
}

func TestFourEyesSelfApproveAndSelfDenyRejected(t *testing.T) {
	h := newTestHost(t)
	reqID, _ := h.createPending(t, 1, 42, "self")

	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), 1, 42, "owner"); w.Code != http.StatusForbidden {
		t.Fatalf("HTTP self approve = %d, want 403; body=%s", w.Code, w.Body.String())
	}
	_, err := h.plugin.approveApproval(h.actorCtx(1, 42, "owner"), ApprovalIDInput{ID: reqID})
	assertAgentError(t, err, http.StatusForbidden, "APPROVAL_SELF_APPROVAL")

	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", reqID), 1, 42, "admin"); w.Code != http.StatusForbidden {
		t.Fatalf("HTTP self deny = %d, want 403; body=%s", w.Code, w.Body.String())
	}
	_, err = h.plugin.denyApproval(h.actorCtx(1, 42, "admin"), ApprovalIDInput{ID: reqID})
	assertAgentError(t, err, http.StatusForbidden, "APPROVAL_SELF_APPROVAL")

	var stored ApprovalRequest
	if err := h.db.First(&stored, reqID).Error; err != nil {
		t.Fatalf("reload row: %v", err)
	}
	if stored.Status != StatusPending || stored.TokenHash != "" || stored.DecidedBy != 0 || stored.DecidedAt != nil {
		t.Fatalf("request mutated on self-approval attempt: %+v", stored)
	}

	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), 1, 99, "admin"); w.Code != http.StatusOK {
		t.Fatalf("different admin approve = %d, want 200; body=%s", w.Code, w.Body.String())
	}
}

func TestCancelApprovalWorkflow(t *testing.T) {
	h := newTestHost(t)

	id1, _ := h.createPending(t, 1, 5, "cancel-req")
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", id1), 0, 0, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauth cancel = %d, want 401", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", id1), 2, 5, "owner"); w.Code != http.StatusNotFound {
		t.Fatalf("cross-org cancel = %d, want 404", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", id1), 1, 7, "member"); w.Code != http.StatusForbidden {
		t.Fatalf("other member cancel = %d, want 403", w.Code)
	}
	_, err := h.plugin.cancelApproval(h.actorCtx(1, 7, "member"), ApprovalIDInput{ID: id1})
	assertAgentError(t, err, http.StatusForbidden, "APPROVAL_FORBIDDEN")

	wCancel := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", id1), 1, 5, "member")
	if wCancel.Code != http.StatusOK {
		t.Fatalf("requester cancel = %d body=%s", wCancel.Code, wCancel.Body.String())
	}
	var cancelOut CancelApprovalOutput
	if err := json.Unmarshal(wCancel.Body.Bytes(), &cancelOut); err != nil {
		t.Fatalf("decode cancel: %v", err)
	}
	if cancelOut.ID != id1 || cancelOut.Status != StatusCancelled {
		t.Fatalf("unexpected cancel output: %+v", cancelOut)
	}

	var stored ApprovalRequest
	if err := h.db.First(&stored, id1).Error; err != nil {
		t.Fatalf("load cancelled row: %v", err)
	}
	if stored.Status != StatusCancelled || stored.TokenHash != "" || stored.DecidedBy != 5 || stored.DecidedAt == nil {
		t.Fatalf("unexpected cancelled row: %+v", stored)
	}

	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", id1), 1, 10, "admin"); w.Code != http.StatusConflict {
		t.Fatalf("approve after cancel = %d, want 409", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", id1), 1, 10, "admin"); w.Code != http.StatusConflict {
		t.Fatalf("deny after cancel = %d, want 409", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", id1), 1, 10, "admin"); w.Code != http.StatusConflict {
		t.Fatalf("double cancel = %d, want 409", w.Code)
	}

	wListCancelled := h.do(http.MethodGet, "/api/approvals?status=cancelled", 1, 10, "admin")
	if wListCancelled.Code != http.StatusOK {
		t.Fatalf("list cancelled = %d", wListCancelled.Code)
	}
	var listCancelled ListApprovalsOutput
	_ = json.Unmarshal(wListCancelled.Body.Bytes(), &listCancelled)
	if len(listCancelled.Requests) != 1 || listCancelled.Requests[0].ID != id1 || listCancelled.Requests[0].Status != StatusCancelled {
		t.Fatalf("unexpected cancelled list: %+v", listCancelled.Requests)
	}

	id2, _ := h.createPending(t, 1, 5, "cancel-admin")
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", id2), 1, 10, "admin"); w.Code != http.StatusOK {
		t.Fatalf("admin cancel = %d body=%s", w.Code, w.Body.String())
	}

	idApproved, _ := h.createPending(t, 1, 5, "cancel-approved")
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", idApproved), 1, 10, "owner"); w.Code != http.StatusOK {
		t.Fatalf("approve = %d", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", idApproved), 1, 5, "member"); w.Code != http.StatusConflict {
		t.Fatalf("cancel approved = %d, want 409", w.Code)
	}

	idDenied, _ := h.createPending(t, 1, 5, "cancel-denied")
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", idDenied), 1, 10, "owner"); w.Code != http.StatusOK {
		t.Fatalf("deny = %d", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", idDenied), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("cancel denied = %d, want 409", w.Code)
	}

	idExpired, _ := h.createPending(t, 1, 5, "cancel-expired")
	h.now = h.now.Add(31 * time.Minute)
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", idExpired), 1, 5, "member"); w.Code != http.StatusConflict {
		t.Fatalf("cancel expired pending = %d, want 409", w.Code)
	}
	_, err = h.plugin.cancelApproval(h.actorCtx(1, 5, "member"), ApprovalIDInput{ID: idExpired})
	assertAgentError(t, err, http.StatusConflict, "APPROVAL_NOT_PENDING")
}

func TestRevokeApprovalWorkflow(t *testing.T) {
	h := newTestHost(t)
	ctx := context.Background()

	id1, req1 := h.createPending(t, 1, 5, "revoke-ok")
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", id1), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("revoke pending = %d, want 409", w.Code)
	}
	_, err := h.plugin.revokeApproval(h.actorCtx(1, 10, "owner"), ApprovalIDInput{ID: id1})
	assertAgentError(t, err, http.StatusConflict, "APPROVAL_NOT_APPROVED")

	wApprove := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", id1), 1, 10, "owner")
	if wApprove.Code != http.StatusOK {
		t.Fatalf("approve = %d body=%s", wApprove.Code, wApprove.Body.String())
	}
	var approved ApproveApprovalOutput
	_ = json.Unmarshal(wApprove.Body.Bytes(), &approved)

	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", id1), 1, 5, "member"); w.Code != http.StatusForbidden {
		t.Fatalf("member revoke = %d, want 403", w.Code)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", id1), 2, 10, "owner"); w.Code != http.StatusNotFound {
		t.Fatalf("cross-org revoke = %d, want 404", w.Code)
	}

	wRevoke := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", id1), 1, 11, "admin")
	if wRevoke.Code != http.StatusOK {
		t.Fatalf("admin revoke = %d body=%s", wRevoke.Code, wRevoke.Body.String())
	}
	var revokeOut RevokeApprovalOutput
	if err := json.Unmarshal(wRevoke.Body.Bytes(), &revokeOut); err != nil {
		t.Fatalf("decode revoke: %v", err)
	}
	if revokeOut.ID != id1 || revokeOut.Status != StatusRevoked {
		t.Fatalf("unexpected revoke output: %+v", revokeOut)
	}

	var stored ApprovalRequest
	if err := h.db.First(&stored, id1).Error; err != nil {
		t.Fatalf("load revoked row: %v", err)
	}
	if stored.Status != StatusRevoked || stored.TokenHash != "" || stored.DecidedBy != 11 || stored.DecidedAt == nil {
		t.Fatalf("unexpected revoked row: %+v", stored)
	}

	withTok := req1
	withTok.Token = approved.Token
	if err := h.plugin.Authorize(ctx, withTok); !errors.Is(err, plugin.ErrApprovalTokenInvalid) {
		t.Fatalf("Authorize with revoked token = %v, want ErrApprovalTokenInvalid", err)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", id1), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("double revoke = %d, want 409", w.Code)
	}

	wListRevoked := h.do(http.MethodGet, "/api/approvals?status=revoked", 1, 10, "owner")
	if wListRevoked.Code != http.StatusOK {
		t.Fatalf("list revoked = %d", wListRevoked.Code)
	}
	var listRevoked ListApprovalsOutput
	_ = json.Unmarshal(wListRevoked.Body.Bytes(), &listRevoked)
	if len(listRevoked.Requests) != 1 || listRevoked.Requests[0].ID != id1 || listRevoked.Requests[0].Status != StatusRevoked {
		t.Fatalf("unexpected revoked list: %+v", listRevoked.Requests)
	}

	idDenied, _ := h.createPending(t, 1, 5, "revoke-denied")
	_ = h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/deny", idDenied), 1, 10, "owner")
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", idDenied), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("revoke denied = %d, want 409", w.Code)
	}

	idCancelled, _ := h.createPending(t, 1, 5, "revoke-cancelled")
	_ = h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", idCancelled), 1, 5, "member")
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", idCancelled), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("revoke cancelled = %d, want 409", w.Code)
	}

	idConsumed, reqConsumed := h.createPending(t, 1, 5, "revoke-consumed")
	wAppConsumed := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", idConsumed), 1, 10, "owner")
	var appConsumed ApproveApprovalOutput
	_ = json.Unmarshal(wAppConsumed.Body.Bytes(), &appConsumed)
	reqConsumed.Token = appConsumed.Token
	if err := h.plugin.Authorize(ctx, reqConsumed); err != nil {
		t.Fatalf("consume token: %v", err)
	}
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", idConsumed), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("revoke consumed = %d, want 409", w.Code)
	}

	idExpired, _ := h.createPending(t, 1, 5, "revoke-expired")
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", idExpired), 1, 10, "owner"); w.Code != http.StatusOK {
		t.Fatalf("approve for expiry = %d", w.Code)
	}
	h.now = h.now.Add(6 * time.Minute)
	if w := h.do(http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", idExpired), 1, 10, "owner"); w.Code != http.StatusConflict {
		t.Fatalf("revoke expired approved = %d, want 409", w.Code)
	}
}
