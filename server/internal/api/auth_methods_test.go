package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/octarq-org/octarq/server/internal/auth"
)

func TestAuthMethodsPublicEndpoint(t *testing.T) {
	auth.ResetMethodsForTesting()
	defer auth.ResetMethodsForTesting()

	h, _ := newHandlerForAdminTest(t)
	mux := h.Routes()

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/auth/methods", nil))
	requireStatus(t, rec, http.StatusOK)

	var res1 []auth.AuthMethod
	must(t, json.Unmarshal(rec.Body.Bytes(), &res1))
	if len(res1) != 0 {
		t.Fatalf("expected empty list, got %#v", res1)
	}

	auth.Register(auth.AuthMethod{
		ID:       "sso",
		Label:    "Sign in with SSO",
		LoginURL: "/api/sso/login",
		IconKey:  "shield",
	})

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/auth/methods", nil))
	requireStatus(t, rec, http.StatusOK)

	var res2 []auth.AuthMethod
	must(t, json.Unmarshal(rec.Body.Bytes(), &res2))
	if len(res2) != 1 || res2[0].ID != "sso" || res2[0].Label != "Sign in with SSO" {
		t.Fatalf("unexpected auth methods response: %#v", res2)
	}
}
