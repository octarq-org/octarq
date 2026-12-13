package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestAdminBackupEndpoint(t *testing.T) {
	srv, db := newTestHandler(t)

	req := httptest.NewRequest("GET", "/api/admin/backup", nil)
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusUnauthorized)

	disableEmailVerification(t, db)
	enableMail(t, db)
	do(srv, "POST", "/api/auth/register", nil, `{"email":"regular@user.com","password":"password123"}`)
	loginRec := do(srv, "POST", "/api/auth/login", nil, `{"email":"regular@user.com","password":"password123"}`)
	requireStatus(t, loginRec, http.StatusOK)
	cookies := loginRec.Result().Cookies()

	req = httptest.NewRequest("GET", "/api/admin/backup", nil)
	addCookies(req, cookies)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusForbidden)

	must(t, db.Model(&models.User{}).Where("email = ?", "regular@user.com").Update("is_instance_admin", true).Error)

	req = httptest.NewRequest("GET", "/api/admin/backup", nil)
	addCookies(req, cookies)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusOK)

	disposition := rec.Header().Get("Content-Disposition")
	if !strings.Contains(disposition, "attachment; filename=") {
		t.Errorf("expected attachment Content-Disposition header, got %q", disposition)
	}
	if rec.Body.Len() == 0 {
		t.Error("expected non-empty database backup stream")
	}
}
