package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func comprehensiveTestOverview(t *testing.T, srv http.Handler, cookies []*http.Cookie) {
	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	addCookies(req, cookies)
	rec := serve(srv, req)
	if rec.Code != http.StatusOK {
		t.Errorf("overview failed: got %d", rec.Code)
	}
}

func comprehensiveTestSettings(t *testing.T, srv http.Handler, cookies []*http.Cookie) {
	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	addCookies(req, cookies)
	rec := serve(srv, req)
	if rec.Code != http.StatusOK {
		t.Errorf("get settings failed: got %d", rec.Code)
	}

	body := `{}`
	reqPut := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body))
	for _, c := range cookies {
		reqPut.AddCookie(c)
	}
	recPut := serve(srv, reqPut)
	if recPut.Code != http.StatusOK {
		t.Errorf("put settings failed: got %d (%s)", recPut.Code, recPut.Body.String())
	}

	reqInst := httptest.NewRequest(http.MethodGet, "/api/instance-settings", nil)
	for _, c := range cookies {
		reqInst.AddCookie(c)
	}
	recInst := serve(srv, reqInst)
	if recInst.Code != http.StatusOK {
		t.Errorf("get instance settings failed: got %d (%s)", recInst.Code, recInst.Body.String())
	}

	bodyInst := `{"dataRetentionDays":30}`
	reqPutInst := httptest.NewRequest(http.MethodPut, "/api/instance-settings", strings.NewReader(bodyInst))
	for _, c := range cookies {
		reqPutInst.AddCookie(c)
	}
	recPutInst := serve(srv, reqPutInst)
	if recPutInst.Code != http.StatusOK {
		t.Errorf("put instance settings failed: got %d (%s)", recPutInst.Code, recPutInst.Body.String())
	}

	reqMcpUnauth := httptest.NewRequest(http.MethodGet, "/api/mcp/sse", nil)
	recMcpUnauth := serve(srv, reqMcpUnauth)
	if recMcpUnauth.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for unauth mcp, got %d", recMcpUnauth.Code)
	}

	ctxMcp, cancelMcp := context.WithCancel(context.Background())
	reqMcpAuth := httptest.NewRequest(http.MethodGet, "/api/mcp/sse", nil).WithContext(ctxMcp)
	for _, c := range cookies {
		reqMcpAuth.AddCookie(c)
	}
	recMcpAuth := httptest.NewRecorder()
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancelMcp()
	}()
	srv.ServeHTTP(recMcpAuth, reqMcpAuth)
	if recMcpAuth.Code != http.StatusOK {
		t.Errorf("expected 200 for auth mcp sse, got %d (%s)", recMcpAuth.Code, recMcpAuth.Body.String())
	}
}

func comprehensiveTestNotificationChannels(t *testing.T, srv http.Handler, cookies []*http.Cookie) {
	body := `{"name":"my-channel","type":"webhook","config":"{\"url\":\"http://localhost\"}","enabled":true}`
	req := httptest.NewRequest(http.MethodPost, "/api/notification-channels", strings.NewReader(body))
	addCookies(req, cookies)
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusCreated)
	var ch struct {
		ID uint `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ch)

	reqList := httptest.NewRequest(http.MethodGet, "/api/notification-channels", nil)
	for _, c := range cookies {
		reqList.AddCookie(c)
	}
	recList := serve(srv, reqList)
	if recList.Code != http.StatusOK {
		t.Errorf("list notify channels failed: got %d", recList.Code)
	}

	bodyUpdate := `{"enabled":false}`
	reqUpdate := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/notification-channels/%d", ch.ID), strings.NewReader(bodyUpdate))
	reqUpdate.SetPathValue("id", fmt.Sprintf("%d", ch.ID))
	for _, c := range cookies {
		reqUpdate.AddCookie(c)
	}
	recUpdate := serve(srv, reqUpdate)
	if recUpdate.Code != http.StatusOK {
		t.Errorf("update notify ch failed: got %d (%s)", recUpdate.Code, recUpdate.Body.String())
	}

	reqDelete := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/notification-channels/%d", ch.ID), nil)
	reqDelete.SetPathValue("id", fmt.Sprintf("%d", ch.ID))
	for _, c := range cookies {
		reqDelete.AddCookie(c)
	}
	recDelete := serve(srv, reqDelete)
	if recDelete.Code != http.StatusOK {
		t.Errorf("delete notify ch failed: got %d", recDelete.Code)
	}
}
