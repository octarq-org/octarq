package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestListOrgsAndUserSettings(t *testing.T) {
	srv, db := newTestHandler(t)
	cookies := loginCookies(t, srv)

	rec := do(srv, "GET", "/api/orgs", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/orgs", cookies, "")
	requireStatus(t, rec, http.StatusOK)
	var orgs []OrgItem
	must(t, json.Unmarshal(rec.Body.Bytes(), &orgs))
	if len(orgs) == 0 {
		t.Fatalf("expected at least 1 org for admin")
	}
	if orgs[0].Role != "owner" {
		t.Errorf("expected role 'owner', got %q", orgs[0].Role)
	}

	rec = do(srv, "GET", "/api/user/settings", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/user/settings", cookies, "")
	requireStatus(t, rec, http.StatusOK)
	var settings map[string]string
	must(t, json.Unmarshal(rec.Body.Bytes(), &settings))
	if len(settings) != 0 {
		t.Errorf("expected empty settings, got %v", settings)
	}

	rec = do(srv, "PUT", "/api/user/settings", cookies, `{"key":"","value":"true"}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "PUT", "/api/user/settings", cookies, `{"key":"theme","value":"dark"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "GET", "/api/user/settings", cookies, "")
	requireStatus(t, rec, http.StatusOK)
	must(t, json.Unmarshal(rec.Body.Bytes(), &settings))
	if settings["theme"] != "dark" {
		t.Errorf("setting theme: got %q, want dark", settings["theme"])
	}

	rec = do(srv, "PUT", "/api/user/settings", cookies, `{"key":"theme","value":"light"}`)
	requireStatus(t, rec, http.StatusOK)
	rec = do(srv, "GET", "/api/user/settings", cookies, "")
	_ = json.Unmarshal(rec.Body.Bytes(), &settings)
	if settings["theme"] != "light" {
		t.Errorf("setting theme after overwrite: got %q, want light", settings["theme"])
	}
	_ = db
}

func TestOrgLifecycleAndMemberManagement(t *testing.T) {
	srv, db := newTestHandler(t)
	ownerCookies := loginCookies(t, srv)

	rec := do(srv, "POST", "/api/orgs", ownerCookies, `{"name":""}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "POST", "/api/orgs", ownerCookies, `{"name":"Acme Corp"}`)
	if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("create org: got %d (%s)", rec.Code, rec.Body.String())
	}
	var newOrg models.Org
	must(t, json.Unmarshal(rec.Body.Bytes(), &newOrg))
	if newOrg.Name != "Acme Corp" || newOrg.Slug == "" {
		t.Errorf("unexpected created org: %+v", newOrg)
	}

	rec = do(srv, "POST", "/api/auth/switch-org", ownerCookies, fmt.Sprintf(`{"orgId":%d}`, newOrg.ID))
	requireStatus(t, rec, http.StatusOK)
	acmeCookies := rec.Result().Cookies()

	rec = do(srv, "PUT", "/api/org", acmeCookies, `{"name":""}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "PUT", "/api/org", acmeCookies, `{"name":"Acme Global"}`)
	requireStatus(t, rec, http.StatusOK)
	var updatedOrg models.Org
	must(t, json.Unmarshal(rec.Body.Bytes(), &updatedOrg))
	if updatedOrg.Name != "Acme Global" {
		t.Errorf("got name %q, want Acme Global", updatedOrg.Name)
	}

	user2 := models.User{Email: "alice@example.com"}
	user3 := models.User{Email: "bob@example.com"}
	must(t, db.Create(&user2).Error)
	must(t, db.Create(&user3).Error)

	rec = do(srv, "POST", "/api/org/members", acmeCookies, `{"email":"","role":"member"}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "POST", "/api/org/members", acmeCookies, `{"email":"charlie_new@example.com","role":"member"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "POST", "/api/org/members", acmeCookies, `{"email":"alice@example.com","role":"member"}`)
	requireStatus(t, rec, http.StatusOK)

	aliceCookies := sessionCookies(t, user2.ID, newOrg.ID)

	rec = do(srv, "PUT", "/api/org", aliceCookies, `{"name":"Hacked Org"}`)
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", user2.ID), aliceCookies, `{"role":"admin"}`)
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "POST", "/api/org/members", acmeCookies, `{"email":"alice@example.com","role":"admin"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "POST", "/api/org/members", acmeCookies, `{"email":"bob@example.com","role":"admin"}`)
	requireStatus(t, rec, http.StatusOK)

	bobCookies := sessionCookies(t, user3.ID, newOrg.ID)

	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", user2.ID), acmeCookies, `{"role":"superhero"}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "PATCH", "/api/org/members/999999", acmeCookies, `{"role":"admin"}`)
	requireStatus(t, rec, http.StatusNotFound)

	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", user2.ID), acmeCookies, `{"role":"member"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", user2.ID), bobCookies, `{"role":"owner"}`)
	requireStatus(t, rec, http.StatusForbidden)

	var ownerUser models.User
	db.Where("email = ?", "admin").First(&ownerUser)
	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", ownerUser.ID), bobCookies, `{"role":"member"}`)
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", ownerUser.ID), acmeCookies, `{"role":"admin"}`)
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusConflict {
		t.Fatalf("demote only owner: got %d, want 400 or 409", rec.Code)
	}

	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", user3.ID), acmeCookies, `{"role":"owner"}`)
	requireStatus(t, rec, http.StatusOK)

	bobAsOwnerCookies := sessionCookies(t, user3.ID, newOrg.ID)
	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", ownerUser.ID), bobAsOwnerCookies, `{"role":"admin"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/org/members/%d", user3.ID), bobAsOwnerCookies, "")
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "DELETE", "/api/org/members/999999", bobAsOwnerCookies, "")
	requireStatus(t, rec, http.StatusNotFound)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/org/members/%d", user2.ID), bobAsOwnerCookies, "")
	requireStatus(t, rec, http.StatusOK)

	var memCount int64
	db.Model(&models.OrgMember{}).Where("org_id = ? AND user_id = ?", newOrg.ID, user2.ID).Count(&memCount)
	if memCount != 0 {
		t.Errorf("alice still in org_members")
	}

	ownerAsAdminCookies := sessionCookies(t, ownerUser.ID, newOrg.ID)
	rec = do(srv, "DELETE", fmt.Sprintf("/api/org/members/%d", user3.ID), ownerAsAdminCookies, "")
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "PATCH", fmt.Sprintf("/api/org/members/%d", ownerUser.ID), bobAsOwnerCookies, `{"role":"owner"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/org/members/%d", ownerUser.ID), bobAsOwnerCookies, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/org/members/%d", user3.ID), bobAsOwnerCookies, "")
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "GET", "/api/org/members", bobAsOwnerCookies, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "POST", "/api/org/members", bobAsOwnerCookies, `{"email":"brandnew@example.com","role":"member"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "POST", "/api/org/members", bobAsOwnerCookies, `{"email":"","role":"member"}`)
	requireStatus(t, rec, http.StatusBadRequest)
}
