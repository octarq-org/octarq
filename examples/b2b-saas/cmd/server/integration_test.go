package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/octarq-org/octarq/server/plugin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type liveServer struct {
	baseURL string
	dbPath  string
	client  *http.Client
	logs    *syncBuffer
}

func startLiveServer(t *testing.T) *liveServer {
	t.Helper()

	dir := t.TempDir()
	binPath := filepath.Join(dir, "b2b-saas")
	build := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build b2b-saas: %v\n%s", err, string(out))
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("allocate free port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	dbPath := filepath.Join(dir, "b2b.db")
	storageDir := filepath.Join(dir, "storage")
	if err := os.MkdirAll(storageDir, 0o755); err != nil {
		t.Fatalf("mkdir storage: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	logs := &syncBuffer{}
	cmd := exec.CommandContext(ctx, binPath, "server")
	cmd.Dir = dir
	cmd.Stdout = logs
	cmd.Stderr = logs
	cmd.Env = append(os.Environ(),
		"OCTARQ_DB_DRIVER=sqlite",
		"OCTARQ_DB_DSN="+dbPath,
		"OCTARQ_LISTEN="+addr,
		"OCTARQ_ADMIN_USER=owner-a@b2b.test",
		"OCTARQ_ADMIN_PASSWORD=b2b-owner-password-123",
		"OCTARQ_SECRET_KEY=0123456789abcdef0123456789abcdef",
		"OCTARQ_STORAGE_DIR="+storageDir,
		"OCTARQ_LOG_LEVEL=error",
		"OCTARQ_RATE_LIMIT_AUTH_RPM=600",
		"OCTARQ_RATE_LIMIT_API_RPM=6000",
	)
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("start b2b-saas: %v", err)
	}

	t.Cleanup(func() {
		cancel()
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	})

	srv := &liveServer{
		baseURL: "http://" + addr,
		dbPath:  dbPath,
		client:  &http.Client{Timeout: 10 * time.Second},
		logs:    logs,
	}

	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := srv.client.Get(srv.baseURL + "/api/health")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not become healthy at %s; logs:\n%s", srv.baseURL, logs.String())
		}
		time.Sleep(100 * time.Millisecond)
	}

	return srv
}

func (s *liveServer) doJSON(t *testing.T, method, path, bearer string, cookies []*http.Cookie, headers map[string]string, body any) (int, []byte, []*http.Cookie) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, s.baseURL+path, reader)
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for _, c := range cookies {
		req.AddCookie(c)
		if c.Name == "octarq_csrf" {
			req.Header.Set("X-CSRF-Token", c.Value)
		}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		t.Fatalf("http %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response %s %s: %v", method, path, err)
	}
	return resp.StatusCode, data, resp.Cookies()
}

func (s *liveServer) login(t *testing.T, email, password string) []*http.Cookie {
	t.Helper()
	code, data, cookies := s.doJSON(t, http.MethodPost, "/api/auth/login", "", nil, nil, map[string]any{
		"email":    email,
		"password": password,
	})
	if code != http.StatusOK {
		t.Fatalf("login %s = %d: %s", email, code, string(data))
	}
	return cookies
}

func (s *liveServer) mintToken(t *testing.T, cookies []*http.Cookie, name, role string) string {
	t.Helper()
	code, data, _ := s.doJSON(t, http.MethodPost, "/api/tokens", "", cookies, nil, map[string]any{
		"name": name,
		"role": role,
	})
	if code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("mint token %s = %d: %s", name, code, string(data))
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(data, &out); err != nil || out.Token == "" {
		t.Fatalf("decode token %s: err=%v body=%s", name, err, string(data))
	}
	return out.Token
}

func (s *liveServer) activateInvitedUser(t *testing.T, email, password string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt password: %v", err)
	}
	gdb, err := gorm.Open(sqlite.Open(s.dbPath), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite %s: %v", s.dbPath, err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatalf("sqlite handle: %v", err)
	}
	defer sqlDB.Close()

	res := gdb.Exec(
		"UPDATE users SET password_hash = ?, email_verified = 1, invite_token_hash = '' WHERE LOWER(email) = LOWER(?)",
		string(hash),
		email,
	)
	if res.Error != nil {
		t.Fatalf("activate user %s: %v", email, res.Error)
	}
	if res.RowsAffected != 1 {
		t.Fatalf("activate user %s updated %d rows, want 1", email, res.RowsAffected)
	}
}

type sseFrame struct {
	Event string
	ID    string
	Data  string
}

func openInvoiceSSE(t *testing.T, baseURL, bearer string) (<-chan sseFrame, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/realtime/stream?events=invoices", nil)
	if err != nil {
		cancel()
		t.Fatalf("build SSE request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		cancel()
		t.Fatalf("connect SSE: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		cancel()
		t.Fatalf("SSE status = %d: %s", resp.StatusCode, string(body))
	}

	ch := make(chan sseFrame, 32)
	go func() {
		defer resp.Body.Close()
		defer close(ch)
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 256*1024)
		var cur sseFrame
		var dataLines []string
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				if cur.Event != "" || len(dataLines) > 0 {
					cur.Data = strings.Join(dataLines, "\n")
					select {
					case ch <- cur:
					case <-ctx.Done():
						return
					}
				}
				cur = sseFrame{}
				dataLines = nil
				continue
			}
			if strings.HasPrefix(line, ":") {
				continue
			}
			switch {
			case strings.HasPrefix(line, "event: "):
				cur.Event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "id: "):
				cur.ID = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "data: "):
				dataLines = append(dataLines, strings.TrimPrefix(line, "data: "))
			}
		}
	}()

	waitFrame(t, ch, 5*time.Second, func(f sseFrame) bool { return f.Event == "connected" })
	return ch, cancel
}

func waitFrame(t *testing.T, ch <-chan sseFrame, timeout time.Duration, match func(sseFrame) bool) []sseFrame {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var seen []sseFrame
	for {
		select {
		case f, ok := <-ch:
			if !ok {
				t.Fatalf("SSE stream closed before expected event; seen=%+v", seen)
			}
			seen = append(seen, f)
			if match(f) {
				return seen
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for SSE frame; seen=%+v", seen)
		}
	}
}

func decodeMap(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("decode JSON map: %v; body=%s", err, string(data))
	}
	return m
}

func TestB2BSaaSEndToEnd(t *testing.T) {
	srv := startLiveServer(t)

	ownerACookies := srv.login(t, "owner-a@b2b.test", "b2b-owner-password-123")
	ownerAToken := srv.mintToken(t, ownerACookies, "owner-a", "owner")

	code, data, _ := srv.doJSON(t, http.MethodPost, "/api/org/members", ownerAToken, nil, nil, map[string]any{
		"email": "admin-a@b2b.test",
		"role":  "admin",
	})
	if code != http.StatusOK {
		t.Fatalf("invite admin-a = %d: %s", code, string(data))
	}
	srv.activateInvitedUser(t, "admin-a@b2b.test", "b2b-admin-password-123")
	adminACookies := srv.login(t, "admin-a@b2b.test", "b2b-admin-password-123")
	adminAToken := srv.mintToken(t, adminACookies, "admin-a", "admin")

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/orgs", ownerAToken, nil, nil, map[string]any{
		"name": "Beta Tenant Corp",
	})
	if code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create org B = %d: %s", code, string(data))
	}
	var orgB struct {
		ID uint `json:"id"`
	}
	if err := json.Unmarshal(data, &orgB); err != nil || orgB.ID == 0 {
		t.Fatalf("decode org B: err=%v body=%s", err, string(data))
	}

	code, data, switchedCookies := srv.doJSON(t, http.MethodPost, "/api/auth/switch-org", "", ownerACookies, nil, map[string]any{
		"orgId": orgB.ID,
	})
	if code != http.StatusOK {
		t.Fatalf("switch to org B = %d: %s", code, string(data))
	}
	if len(switchedCookies) == 0 {
		switchedCookies = ownerACookies
	}
	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/org/members", "", switchedCookies, nil, map[string]any{
		"email": "owner-b@b2b.test",
		"role":  "owner",
	})
	if code != http.StatusOK {
		t.Fatalf("invite owner-b = %d: %s", code, string(data))
	}
	srv.activateInvitedUser(t, "owner-b@b2b.test", "b2b-ownerb-password-123")
	ownerBCookies := srv.login(t, "owner-b@b2b.test", "b2b-ownerb-password-123")
	ownerBToken := srv.mintToken(t, ownerBCookies, "owner-b", "owner")

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/resources/customers/schema", ownerAToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("customers schema = %d: %s", code, string(data))
	}
	schemaObj := decodeMap(t, data)["resource"].(map[string]any)
	if schemaObj["slug"] != "customers" {
		t.Fatalf("unexpected customers schema: %+v", schemaObj)
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/customers", ownerBToken, nil, nil, map[string]any{
		"name":         "Beta Industries",
		"email":        "ap@beta.test",
		"status":       "active",
		"tier":         "growth",
		"credit_limit": "20000.00",
	})
	if code != http.StatusOK {
		t.Fatalf("create org B customer = %d: %s", code, string(data))
	}
	custBID := decodeMap(t, data)["item"].(map[string]any)["id"].(string)

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/customers", ownerAToken, nil, nil, map[string]any{
		"name":            "Acme Enterprise",
		"email":           "finance@acme.test",
		"website":         "https://acme.test",
		"status":          "active",
		"tier":            "enterprise",
		"tags":            []string{"vip", "annual"},
		"onboarding_time": "09:30",
		"credit_limit":    "75000.50",
		"notes":           "Priority B2B customer",
	})
	if code != http.StatusOK {
		t.Fatalf("create org A customer = %d: %s", code, string(data))
	}
	custAID := decodeMap(t, data)["item"].(map[string]any)["id"].(string)

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/projects", ownerAToken, nil, nil, map[string]any{
		"name":        "Cross-Tenant Attempt",
		"customer_id": custBID,
		"status":      "planned",
	})
	if code != http.StatusUnprocessableEntity && code != http.StatusBadRequest {
		t.Fatalf("cross-tenant relation create = %d, want 422 or 400; body=%s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/projects", ownerAToken, nil, nil, map[string]any{
		"name":         "ERP Migration",
		"customer_id":  custAID,
		"status":       "active",
		"budget":       "25000.00",
		"start_date":   "2027-01-10",
		"go_live_time": "14:00",
		"services":     []string{"onboarding", "migration"},
		"members":      []string{"alice", "bob"},
	})
	if code != http.StatusOK {
		t.Fatalf("create org A project = %d: %s", code, string(data))
	}
	projAID := decodeMap(t, data)["item"].(map[string]any)["id"].(string)

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/contracts", ownerAToken, nil, nil, map[string]any{
		"title":             "FY27 Master Agreement",
		"customer_id":       custAID,
		"project_ids":       []string{projAID},
		"status":            "active",
		"value":             "120000.00",
		"billing_frequency": "annual",
		"signed_date":       "2027-01-02",
		"renewal_time":      "10:00",
		"terms":             "<p>Net 30 <script>alert(1)</script><strong>annual</strong></p>",
	})
	if code != http.StatusOK {
		t.Fatalf("create org A contract = %d: %s", code, string(data))
	}
	ctrItem := decodeMap(t, data)["item"].(map[string]any)
	ctrAID := ctrItem["id"].(string)
	termsHTML, _ := ctrItem["terms"].(string)
	if strings.Contains(termsHTML, "<script") || !strings.Contains(termsHTML, "<strong>annual</strong>") {
		t.Fatalf("unexpected sanitized contract terms: %q", termsHTML)
	}

	createInvoice := func(token, number, customerID, contractID, projectID, status, amount string) string {
		payload := map[string]any{
			"number":      number,
			"customer_id": customerID,
			"status":      status,
			"amount":      amount,
			"due_date":    "2027-02-01",
			"line_items":  []map[string]any{{"desc": "Platform subscription", "qty": 1}},
			"tags":        []string{"q1"},
		}
		if contractID != "" {
			payload["contract_id"] = contractID
		}
		if projectID != "" {
			payload["project_id"] = projectID
		}
		c, d, _ := srv.doJSON(t, http.MethodPost, "/api/resources/invoices", token, nil, nil, payload)
		if c != http.StatusOK {
			t.Fatalf("create invoice %s = %d: %s", number, c, string(d))
		}
		return decodeMap(t, d)["item"].(map[string]any)["id"].(string)
	}

	invA1ID := createInvoice(ownerAToken, "INV-A-001", custAID, ctrAID, projAID, "sent", "12500.00")
	invA2ID := createInvoice(ownerAToken, "INV-A-002", custAID, ctrAID, projAID, "sent", "8000.00")
	invA3ID := createInvoice(ownerAToken, "INV-A-003", custAID, ctrAID, projAID, "sent", "4500.00")
	invB1ID := createInvoice(ownerBToken, "INV-B-001", custBID, "", "", "sent", "3200.00")

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/resources/customers/get?id="+url.QueryEscape(custAID), ownerBToken, nil, nil, nil)
	if code != http.StatusNotFound && code != http.StatusForbidden {
		t.Fatalf("cross-tenant GET customer = %d, want 404 or 403; body=%s", code, string(data))
	}
	code, data, _ = srv.doJSON(t, http.MethodPatch, "/api/resources/customers", ownerBToken, nil, nil, map[string]any{
		"id":   custAID,
		"name": "Tampered",
	})
	if code != http.StatusNotFound && code != http.StatusForbidden {
		t.Fatalf("cross-tenant PATCH customer = %d, want 404 or 403; body=%s", code, string(data))
	}
	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/mark_paid", ownerBToken, nil, nil, map[string]any{
		"id": invA2ID,
	})
	if code != http.StatusNotFound && code != http.StatusForbidden {
		t.Fatalf("cross-tenant mark_paid = %d, want 404 or 403; body=%s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/void", ownerAToken, nil, nil, map[string]any{
		"id": invA1ID,
	})
	if code != http.StatusConflict {
		t.Fatalf("unapproved void = %d, want 409; body=%s", code, string(data))
	}
	if !strings.Contains(string(data), "approval required: request ") {
		t.Fatalf("unapproved void missing request id message: %s", string(data))
	}

	type approvalItem struct {
		ID       uint   `json:"id"`
		Endpoint string `json:"endpoint"`
		Status   string `json:"status"`
	}
	type approvalList struct {
		Requests []approvalItem `json:"requests"`
	}

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/approvals?status=pending", ownerAToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("list org A approvals = %d: %s", code, string(data))
	}
	var listA approvalList
	if err := json.Unmarshal(data, &listA); err != nil {
		t.Fatalf("decode org A approvals: %v", err)
	}
	if len(listA.Requests) != 1 || listA.Requests[0].Endpoint != "resource_invoices_action_void" {
		t.Fatalf("unexpected org A pending approvals: %+v", listA.Requests)
	}
	reqID := listA.Requests[0].ID

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/approvals?status=pending", ownerBToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("list org B approvals = %d: %s", code, string(data))
	}
	var listB approvalList
	_ = json.Unmarshal(data, &listB)
	if len(listB.Requests) != 0 {
		t.Fatalf("org B saw org A pending approvals: %+v", listB.Requests)
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), ownerBToken, nil, nil, nil)
	if code != http.StatusNotFound && code != http.StatusForbidden {
		t.Fatalf("org B approve org A request = %d, want 404 or 403; body=%s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), ownerAToken, nil, nil, nil)
	if code != http.StatusForbidden {
		t.Fatalf("self-approval = %d, want 403; body=%s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", reqID), adminAToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("admin-a approve = %d: %s", code, string(data))
	}
	var approveOut struct {
		ID    uint   `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(data, &approveOut); err != nil || approveOut.Token == "" {
		t.Fatalf("decode approve output: err=%v body=%s", err, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/void", ownerBToken, nil, map[string]string{
		plugin.ApprovalTokenHeader: approveOut.Token,
	}, map[string]any{"id": invA1ID})
	if code != http.StatusForbidden {
		t.Fatalf("org B using org A approval token = %d, want 403; body=%s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/void", ownerAToken, nil, map[string]string{
		plugin.ApprovalTokenHeader: approveOut.Token,
	}, map[string]any{"id": invA1ID})
	if code != http.StatusOK {
		t.Fatalf("approved void = %d: %s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/resources/invoices/get?id="+url.QueryEscape(invA1ID), ownerAToken, nil, nil, nil)
	if code != http.StatusOK || decodeMap(t, data)["item"].(map[string]any)["status"] != "void" {
		t.Fatalf("voided invoice status mismatch: %d %s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/audit?action=resource.invoices.action.void&limit=20", adminAToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("list void audits = %d: %s", code, string(data))
	}
	var voidAudits []struct {
		OrgID  uint   `json:"orgId"`
		Action string `json:"action"`
		Meta   string `json:"meta"`
	}
	if err := json.Unmarshal(data, &voidAudits); err != nil {
		t.Fatalf("decode void audits: %v; body=%s", err, string(data))
	}
	if len(voidAudits) != 1 || voidAudits[0].OrgID != 1 || voidAudits[0].Action != "resource.invoices.action.void" || !strings.Contains(voidAudits[0].Meta, invA1ID) {
		t.Fatalf("unexpected void audits: %+v", voidAudits)
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/void", ownerAToken, nil, map[string]string{
		plugin.ApprovalTokenHeader: approveOut.Token,
	}, map[string]any{"id": invA1ID})
	if code != http.StatusForbidden {
		t.Fatalf("reused approval token = %d, want 403; body=%s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/mark_paid", ownerAToken, nil, nil, map[string]any{
		"id": invA1ID,
	})
	if code != http.StatusConflict {
		t.Fatalf("mark_paid on void invoice = %d, want 409; body=%s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/mark_paid", ownerAToken, nil, nil, map[string]any{
		"id": invA2ID,
	})
	if code != http.StatusOK {
		t.Fatalf("mark_paid on sent invoice = %d: %s", code, string(data))
	}
	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/resources/invoices/get?id="+url.QueryEscape(invA2ID), ownerAToken, nil, nil, nil)
	paidItem := decodeMap(t, data)["item"].(map[string]any)
	if code != http.StatusOK || paidItem["status"] != "paid" || paidItem["paid_at"] == "" {
		t.Fatalf("paid invoice mismatch: %d %s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/void", ownerAToken, nil, nil, map[string]any{
		"id": invA3ID,
	})
	if code != http.StatusConflict {
		t.Fatalf("second void request = %d, want 409; body=%s", code, string(data))
	}
	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/approvals?status=pending", ownerAToken, nil, nil, nil)
	var cancelList approvalList
	_ = json.Unmarshal(data, &cancelList)
	if len(cancelList.Requests) != 1 {
		t.Fatalf("expected 1 pending request to cancel, got %+v", cancelList.Requests)
	}
	cancelID := cancelList.Requests[0].ID
	code, data, _ = srv.doJSON(t, http.MethodPost, fmt.Sprintf("/api/approvals/%d/cancel", cancelID), ownerAToken, nil, nil, nil)
	if code != http.StatusOK || !strings.Contains(string(data), `"cancelled"`) {
		t.Fatalf("cancel approval = %d: %s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/void", ownerAToken, nil, nil, map[string]any{
		"id": invA3ID,
	})
	if code != http.StatusConflict {
		t.Fatalf("third void request = %d, want 409; body=%s", code, string(data))
	}
	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/approvals?status=pending", ownerAToken, nil, nil, nil)
	var revokeList approvalList
	_ = json.Unmarshal(data, &revokeList)
	if len(revokeList.Requests) != 1 {
		t.Fatalf("expected 1 pending request to revoke, got %+v", revokeList.Requests)
	}
	revokeID := revokeList.Requests[0].ID
	code, data, _ = srv.doJSON(t, http.MethodPost, fmt.Sprintf("/api/approvals/%d/approve", revokeID), adminAToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("approve before revoke = %d: %s", code, string(data))
	}
	var revokedApprove struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(data, &revokedApprove)

	code, data, _ = srv.doJSON(t, http.MethodPost, fmt.Sprintf("/api/approvals/%d/revoke", revokeID), adminAToken, nil, nil, nil)
	if code != http.StatusOK || !strings.Contains(string(data), `"revoked"`) {
		t.Fatalf("revoke approval = %d: %s", code, string(data))
	}
	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/resources/invoices/actions/void", ownerAToken, nil, map[string]string{
		plugin.ApprovalTokenHeader: revokedApprove.Token,
	}, map[string]any{"id": invA3ID})
	if code != http.StatusForbidden {
		t.Fatalf("revoked token void = %d, want 403; body=%s", code, string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/resources/customers", ownerBToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("org B list customers = %d: %s", code, string(data))
	}
	if int(decodeMap(t, data)["total"].(float64)) != 1 {
		t.Fatalf("org B customer total mismatch: %s", string(data))
	}

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/b2b/summary", ownerAToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("org A summary = %d: %s", code, string(data))
	}
	sumA := decodeMap(t, data)
	if sumA["customers"].(float64) != 1 || sumA["projects"].(float64) != 1 || sumA["contracts"].(float64) != 1 ||
		sumA["openInvoices"].(float64) != 1 || sumA["paidInvoices"].(float64) != 1 || sumA["voidInvoices"].(float64) != 1 {
		t.Fatalf("unexpected org A summary: %+v", sumA)
	}

	code, data, _ = srv.doJSON(t, http.MethodGet, "/api/b2b/summary", ownerBToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("org B summary = %d: %s", code, string(data))
	}
	sumB := decodeMap(t, data)
	if sumB["customers"].(float64) != 1 || sumB["projects"].(float64) != 0 || sumB["openInvoices"].(float64) != 1 {
		t.Fatalf("unexpected org B summary: %+v", sumB)
	}

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/b2b/invoices/"+url.PathEscape(invA3ID)+"/remind", ownerBToken, nil, nil, nil)
	if code != http.StatusNotFound {
		t.Fatalf("org B remind org A invoice = %d, want 404; body=%s", code, string(data))
	}

	streamA, cancelA := openInvoiceSSE(t, srv.baseURL, ownerAToken)
	defer cancelA()
	streamB, cancelB := openInvoiceSSE(t, srv.baseURL, ownerBToken)
	defer cancelB()

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/b2b/invoices/"+url.PathEscape(invA3ID)+"/remind?note=Due+soon", ownerAToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("org A remind invoice = %d: %s", code, string(data))
	}

	waitFrame(t, streamA, 5*time.Second, func(f sseFrame) bool {
		return f.Event == "invoices" && strings.Contains(f.Data, invA3ID) && strings.Contains(f.Data, "INV-A-003") && strings.Contains(f.Data, "Due soon")
	})

	code, data, _ = srv.doJSON(t, http.MethodPost, "/api/b2b/invoices/"+url.PathEscape(invB1ID)+"/remind?note=TenantB+only", ownerBToken, nil, nil, nil)
	if code != http.StatusOK {
		t.Fatalf("org B remind invoice = %d: %s", code, string(data))
	}

	seenB := waitFrame(t, streamB, 5*time.Second, func(f sseFrame) bool {
		return f.Event == "invoices" && strings.Contains(f.Data, invB1ID) && strings.Contains(f.Data, "INV-B-001")
	})
	for _, f := range seenB {
		if strings.Contains(f.Data, invA3ID) || strings.Contains(f.Data, "INV-A-003") {
			t.Fatalf("realtime tenant isolation violated: org B received org A event %+v", f)
		}
	}

	mcpCtx, mcpCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer mcpCancel()
	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "b2b-integration-test", Version: "1.0.0"}, nil)
	mcpSession, err := mcpClient.Connect(mcpCtx, &mcp.StreamableClientTransport{
		Endpoint:             srv.baseURL + "/api/mcp/stream?token=" + url.QueryEscape(ownerAToken),
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect MCP stream: %v", err)
	}
	defer mcpSession.Close()

	toolsRes, err := mcpSession.ListTools(mcpCtx, nil)
	if err != nil {
		t.Fatalf("MCP ListTools: %v", err)
	}
	toolSet := make(map[string]bool, len(toolsRes.Tools))
	for _, tool := range toolsRes.Tools {
		toolSet[tool.Name] = true
	}
	for _, required := range []string{
		"resource_customers_list",
		"resource_projects_list",
		"resource_contracts_list",
		"resource_invoices_list",
		"resource_invoices_action_void",
		"resource_invoices_action_mark_paid",
		"b2b_summary",
		"b2b_invoice_remind",
	} {
		if !toolSet[required] {
			t.Fatalf("MCP tools missing %q", required)
		}
	}

	callRes, err := mcpSession.CallTool(mcpCtx, &mcp.CallToolParams{
		Name:      "resource_invoices_list",
		Arguments: map[string]any{"page": 1, "pageSize": 10},
	})
	if err != nil {
		t.Fatalf("MCP CallTool resource_invoices_list: %v", err)
	}
	if callRes == nil {
		t.Fatalf("MCP CallTool returned nil result")
	}
	var mcpText strings.Builder
	for _, c := range callRes.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			mcpText.WriteString(tc.Text)
		}
	}
	if callRes.IsError {
		t.Fatalf("MCP CallTool returned error: %s", mcpText.String())
	}
	if !strings.Contains(mcpText.String(), "INV-A-001") || strings.Contains(mcpText.String(), "INV-B-001") {
		t.Fatalf("unexpected MCP resource_invoices_list output: %s", mcpText.String())
	}

	summaryRes, err := mcpSession.CallTool(mcpCtx, &mcp.CallToolParams{
		Name:      "b2b_summary",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("MCP CallTool b2b_summary: %v", err)
	}
	if summaryRes == nil {
		t.Fatalf("MCP CallTool b2b_summary returned nil result")
	}
	var summaryText strings.Builder
	for _, c := range summaryRes.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			summaryText.WriteString(tc.Text)
		}
	}
	if summaryRes.IsError {
		t.Fatalf("MCP CallTool b2b_summary returned error: %s", summaryText.String())
	}
	var mcpSummary struct {
		Customers    int64 `json:"customers"`
		OpenInvoices int64 `json:"openInvoices"`
		PaidInvoices int64 `json:"paidInvoices"`
		VoidInvoices int64 `json:"voidInvoices"`
	}
	if err := json.Unmarshal([]byte(summaryText.String()), &mcpSummary); err != nil {
		t.Fatalf("decode MCP summary: %v; body=%s", err, summaryText.String())
	}
	if mcpSummary.Customers != 1 || mcpSummary.OpenInvoices != 1 || mcpSummary.PaidInvoices != 1 || mcpSummary.VoidInvoices != 1 {
		t.Fatalf("unexpected MCP summary: %+v", mcpSummary)
	}
}
