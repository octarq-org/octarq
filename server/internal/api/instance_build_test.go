package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInstanceBuildRequiresAuth(t *testing.T) {
	_, srv, _ := newTestHandlerRaw(t)

	req := httptest.NewRequest(http.MethodGet, "/api/instance/build", nil)
	rec := serve(srv, req)

	requireStatus(t, rec, http.StatusUnauthorized)
}

func TestInstanceBuildNotPublicPinned(t *testing.T) {
	if publicExactPaths["/api/instance/build"] {
		t.Fatal("/api/instance/build must NOT be in publicExactPaths: build info " +
			"fingerprints the instance's octarq version for CVE scanning; keep it " +
			"behind the dashboard session")
	}
	if isPublicPath("/api/instance/build") {
		t.Fatal("/api/instance/build must require a session, but isPublicPath returned true")
	}
}

func TestInstanceBuildRequiresInstanceAdmin(t *testing.T) {
	_, srv, db := newTestHandlerRaw(t)

	const org = uint(101)
	memberUID := seedOrgMember(t, db, org, "member@x.com", "member")
	req := httptest.NewRequest(http.MethodGet, "/api/instance/build", nil)
	addCookies(req, sessionCookies(t, memberUID, org))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusForbidden)
}

func TestInstanceBuildAuthenticated(t *testing.T) {
	_, srv, _ := newTestHandlerRaw(t)

	req := httptest.NewRequest(http.MethodGet, "/api/instance/build", nil)
	addCookies(req, loginCookies(t, srv))
	rec := serve(srv, req)

	requireStatus(t, rec, http.StatusOK)

	var res map[string]any
	must(t, json.Unmarshal(rec.Body.Bytes(), &res))
	for _, k := range []string{"version", "commit", "builtAt"} {
		v, ok := res[k].(string)
		if !ok || v == "" {
			t.Errorf("expected non-empty string key %q in response, got %#v", k, res[k])
		}
	}
}
