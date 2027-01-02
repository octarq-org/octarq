package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	mcp_internal "github.com/octarq-org/octarq/server/internal/mcp"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/plugins/approval"
)

type approvalTestDeleteIn struct {
	ID string `query:"id" json:"id"`
}

type approvalTestDeleteOut struct {
	Deleted string `json:"deleted"`
}

type approvalTestPingIn struct{}

type approvalTestPingOut struct {
	OK bool `json:"ok"`
}

type approvalTestPlugin struct {
	deleted []string
}

func (p *approvalTestPlugin) Name() string { return "approval-test" }

func (p *approvalTestPlugin) Describe() plugin.Info {
	return plugin.Info{Title: "Approval Test", Core: true, EnabledByDefault: true}
}

func (p *approvalTestPlugin) Models() []any { return nil }

func (p *approvalTestPlugin) Mount(_ plugin.Mux, ctx *plugin.Context) {
	_ = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[approvalTestDeleteIn, approvalTestDeleteOut]{
		Name:            "approval_test_delete",
		MCPToolName:     "approval_test_delete",
		Method:          http.MethodDelete,
		Path:            "/api/approval-test/items",
		Summary:         "Delete item",
		Description:     "Delete a test item",
		RequireAuth:     true,
		RequireRole:     []string{"owner", "admin"},
		RiskLevel:       plugin.RiskLevelDestructive,
		RequireApproval: true,
		ExposeMCP:       true,
		Handler: func(_ context.Context, in approvalTestDeleteIn) (*approvalTestDeleteOut, error) {
			p.deleted = append(p.deleted, in.ID)
			return &approvalTestDeleteOut{Deleted: in.ID}, nil
		},
	})
	_ = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[approvalTestPingIn, approvalTestPingOut]{
		Name:        "approval_test_ping",
		Method:      http.MethodGet,
		Path:        "/api/approval-test/ping",
		RequireAuth: true,
		Handler: func(_ context.Context, _ approvalTestPingIn) (*approvalTestPingOut, error) {
			return &approvalTestPingOut{OK: true}, nil
		},
	})
}

func seedOrgSession(t *testing.T, a *App, email, slug, role, sessionRaw string) (uint, uint, *http.Cookie) {
	t.Helper()
	u := models.User{Email: email, EmailVerified: true}
	if err := a.gdb.Create(&u).Error; err != nil {
		t.Fatalf("create user %s: %v", email, err)
	}
	o := models.Org{Name: slug, Slug: slug, InboundToken: "tok-" + slug}
	if err := a.gdb.Create(&o).Error; err != nil {
		t.Fatalf("create org %s: %v", slug, err)
	}
	if err := a.gdb.Create(&models.OrgMember{OrgID: o.ID, UserID: u.ID, Role: role}).Error; err != nil {
		t.Fatalf("create membership: %v", err)
	}
	if err := a.gdb.Create(&models.Session{
		UserID: u.ID, OrgID: o.ID, Token: models.HashToken(sessionRaw),
		IP: "192.0.2.1", UserAgent: "test", LastSeenAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour),
	}).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	return o.ID, u.ID, &http.Cookie{Name: "octarq_session", Value: sessionRaw}
}

func seedOrgMemberSession(t *testing.T, a *App, orgID uint, email, role, sessionRaw string) (uint, *http.Cookie) {
	t.Helper()
	u := models.User{Email: email, EmailVerified: true}
	if err := a.gdb.Create(&u).Error; err != nil {
		t.Fatalf("create user %s: %v", email, err)
	}
	if err := a.gdb.Create(&models.OrgMember{OrgID: orgID, UserID: u.ID, Role: role}).Error; err != nil {
		t.Fatalf("create membership: %v", err)
	}
	if err := a.gdb.Create(&models.Session{
		UserID: u.ID, OrgID: orgID, Token: models.HashToken(sessionRaw),
		IP: "192.0.2.1", UserAgent: "test", LastSeenAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour),
	}).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	return u.ID, &http.Cookie{Name: "octarq_session", Value: sessionRaw}
}

func bootApprovalApp(t *testing.T, withApproval bool) (*App, *bootstrap, *approvalTestPlugin) {
	t.Helper()
	a := bootApp(t)
	a.auth.WithCache(newMapCache())
	tp := &approvalTestPlugin{}
	if withApproval {
		a.Use(approval.New())
	}
	a.Use(tp)
	b, err := a.bootstrap(context.Background(), bootstrapMode{
		label:        "ApprovalTest",
		httpMode:     true,
		handleRoot:   func(http.Handler) {},
		handleStatic: func(string, fs.FS) {},
		afterMount: func(b *bootstrap) {
			mountEndpointHTTP(b.apiHandler, b.endpointEngine)
		},
	})
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	return a, b, tp
}

func doApprovalHTTP(mux *http.ServeMux, method, path string, cookie *http.Cookie, approvalToken string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if approvalToken != "" {
		req.Header.Set(plugin.ApprovalTokenHeader, approvalToken)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestAppApprovalFlowHTTPAndCrossTenant(t *testing.T) {
	a, b, tp := bootApprovalApp(t, true)
	org1ID, _, org1Cookie := seedOrgSession(t, a, "owner1@approval.test", "approval-org-1", "owner", "sess-app-1")
	_, org1AdminCookie := seedOrgMemberSession(t, a, org1ID, "admin1@approval.test", "admin", "sess-app-1-admin")
	_, _, org2Cookie := seedOrgSession(t, a, "owner2@approval.test", "approval-org-2", "owner", "sess-app-2")

	w1 := doApprovalHTTP(b.mux, http.MethodDelete, "/api/approval-test/items?id=rec-42", org1Cookie, "", nil)
	if w1.Code != http.StatusConflict {
		t.Fatalf("unapproved DELETE = %d, want 409; body=%s", w1.Code, w1.Body.String())
	}
	if !strings.Contains(w1.Body.String(), "approval required: request ") {
		t.Fatalf("409 body missing request id message: %s", w1.Body.String())
	}
	if len(tp.deleted) != 0 {
		t.Fatalf("handler executed without approval: %v", tp.deleted)
	}

	wList := doApprovalHTTP(b.mux, http.MethodGet, "/api/approvals?status=pending", org1Cookie, "", nil)
	if wList.Code != http.StatusOK {
		t.Fatalf("list approvals = %d; body=%s", wList.Code, wList.Body.String())
	}
	var listOut approval.ListApprovalsOutput
	if err := json.Unmarshal(wList.Body.Bytes(), &listOut); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listOut.Requests) != 1 || listOut.Requests[0].Endpoint != "approval_test_delete" {
		t.Fatalf("unexpected pending requests: %+v", listOut.Requests)
	}
	if string(listOut.Requests[0].Input) != `{"id":"rec-42"}` {
		t.Fatalf("pending request input = %s, want the original request payload", listOut.Requests[0].Input)
	}
	reqID := listOut.Requests[0].ID

	wList2 := doApprovalHTTP(b.mux, http.MethodGet, "/api/approvals?status=pending", org2Cookie, "", nil)
	if wList2.Code != http.StatusOK {
		t.Fatalf("org2 list = %d", wList2.Code)
	}
	var listOut2 approval.ListApprovalsOutput
	_ = json.Unmarshal(wList2.Body.Bytes(), &listOut2)
	if len(listOut2.Requests) != 0 {
		t.Fatalf("org2 saw org1 pending requests: %+v", listOut2.Requests)
	}

	wCrossApprove := doApprovalHTTP(b.mux, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), org2Cookie, "", nil)
	if wCrossApprove.Code != http.StatusNotFound {
		t.Fatalf("org2 approve = %d, want 404", wCrossApprove.Code)
	}

	wSelfApprove := doApprovalHTTP(b.mux, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), org1Cookie, "", nil)
	if wSelfApprove.Code != http.StatusForbidden {
		t.Fatalf("self approve = %d, want 403; body=%s", wSelfApprove.Code, wSelfApprove.Body.String())
	}

	wApprove := doApprovalHTTP(b.mux, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), org1AdminCookie, "", nil)
	if wApprove.Code != http.StatusOK {
		t.Fatalf("approve = %d; body=%s", wApprove.Code, wApprove.Body.String())
	}
	var approved approval.ApproveApprovalOutput
	if err := json.Unmarshal(wApprove.Body.Bytes(), &approved); err != nil {
		t.Fatalf("decode approve: %v", err)
	}
	if approved.Token == "" {
		t.Fatal("expected non-empty approval token")
	}

	wCrossUse := doApprovalHTTP(b.mux, http.MethodDelete, "/api/approval-test/items?id=rec-42", org2Cookie, approved.Token, nil)
	if wCrossUse.Code != http.StatusForbidden {
		t.Fatalf("org2 using org1 token = %d, want 403; body=%s", wCrossUse.Code, wCrossUse.Body.String())
	}

	wExec := doApprovalHTTP(b.mux, http.MethodDelete, "/api/approval-test/items?id=rec-42", org1Cookie, approved.Token, nil)
	if wExec.Code != http.StatusOK {
		t.Fatalf("approved DELETE = %d, want 200; body=%s", wExec.Code, wExec.Body.String())
	}
	if len(tp.deleted) != 1 || tp.deleted[0] != "rec-42" {
		t.Fatalf("deleted = %v, want [rec-42]", tp.deleted)
	}

	wReuse := doApprovalHTTP(b.mux, http.MethodDelete, "/api/approval-test/items?id=rec-42", org1Cookie, approved.Token, nil)
	if wReuse.Code != http.StatusForbidden {
		t.Fatalf("reused token DELETE = %d, want 403; body=%s", wReuse.Code, wReuse.Body.String())
	}
}

func TestAppApprovalMissingGateFailsClosed(t *testing.T) {
	a, b, tp := bootApprovalApp(t, false)
	_, _, cookie := seedOrgSession(t, a, "owner@nogate.test", "nogate-org", "owner", "sess-nogate")

	wDel := doApprovalHTTP(b.mux, http.MethodDelete, "/api/approval-test/items?id=1", cookie, "", nil)
	if wDel.Code != http.StatusServiceUnavailable {
		t.Fatalf("DELETE without approval plugin = %d, want 503; body=%s", wDel.Code, wDel.Body.String())
	}
	if len(tp.deleted) != 0 {
		t.Fatalf("handler executed without gate: %v", tp.deleted)
	}

	wPing := doApprovalHTTP(b.mux, http.MethodGet, "/api/approval-test/ping", cookie, "", nil)
	if wPing.Code != http.StatusOK {
		t.Fatalf("non-approval GET without gate = %d, want 200; body=%s", wPing.Code, wPing.Body.String())
	}
}

func TestAppApprovalFlowMCP(t *testing.T) {
	a, b, tp := bootApprovalApp(t, true)
	orgID, userID, cookie := seedOrgSession(t, a, "owner@mcp.test", "mcp-org", "owner", "sess-mcp")
	_, approverCookie := seedOrgMemberSession(t, a, orgID, "admin@mcp.test", "admin", "sess-mcp-admin")

	srv := mcp_internal.NewServerInstance(a.gdb, orgID, a.plugins, nil)
	t1, t2 := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx = plugin.WithTokenRole(plugin.WithUserID(plugin.WithOrgID(ctx, orgID), userID), "owner")

	go func() {
		_ = srv.Run(ctx, t1)
	}()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	defer func() { _ = session.Close() }()

	res1, err1 := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "approval_test_delete",
		Arguments: map[string]any{"id": "mcp-99"},
	})
	if err1 == nil && (res1 == nil || !res1.IsError) {
		t.Fatalf("expected MCP approval error without token, got res=%+v err=%v", res1, err1)
	}

	wList := doApprovalHTTP(b.mux, http.MethodGet, "/api/approvals?status=pending", cookie, "", nil)
	if wList.Code != http.StatusOK {
		t.Fatalf("list approvals = %d", wList.Code)
	}
	var listOut approval.ListApprovalsOutput
	_ = json.Unmarshal(wList.Body.Bytes(), &listOut)
	if len(listOut.Requests) != 1 {
		t.Fatalf("expected 1 pending MCP request, got %+v", listOut.Requests)
	}

	wApprove := doApprovalHTTP(b.mux, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", listOut.Requests[0].ID), approverCookie, "", nil)
	if wApprove.Code != http.StatusOK {
		t.Fatalf("approve MCP request = %d; body=%s", wApprove.Code, wApprove.Body.String())
	}
	var approved approval.ApproveApprovalOutput
	_ = json.Unmarshal(wApprove.Body.Bytes(), &approved)

	res2, err2 := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "approval_test_delete",
		Arguments: map[string]any{"id": "mcp-99"},
		Meta:      mcp.Meta{plugin.MCPApprovalTokenMetaKey: approved.Token},
	})
	if err2 != nil {
		t.Fatalf("approved MCP CallTool err: %v", err2)
	}
	if res2 == nil || res2.IsError {
		t.Fatalf("approved MCP CallTool returned error result: %+v", res2)
	}
	if len(tp.deleted) != 1 || tp.deleted[0] != "mcp-99" {
		t.Fatalf("deleted = %v, want [mcp-99]", tp.deleted)
	}

	res3, err3 := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "approval_test_delete",
		Arguments: map[string]any{"id": "mcp-99"},
		Meta:      mcp.Meta{plugin.MCPApprovalTokenMetaKey: approved.Token},
	})
	if err3 == nil && (res3 == nil || !res3.IsError) {
		t.Fatalf("expected error on MCP token reuse, got res=%+v err=%v", res3, err3)
	}
}
