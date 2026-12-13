package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/octarq-org/octarq/server/internal/apierror"
	"github.com/octarq-org/octarq/server/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seedPasswordUser(t *testing.T, db *gorm.DB, email string) models.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("pw"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	user := models.User{Email: email, PasswordHash: string(hash), EmailVerified: true}
	must(t, db.Create(&user).Error)
	return user
}

func loginOrgID(t *testing.T, srv http.Handler, email string) uint {
	t.Helper()
	rec := do(srv, "POST", "/api/auth/login", nil, `{"email":"`+email+`","password":"pw"}`)
	requireStatus(t, rec, http.StatusOK)
	me := do(srv, "GET", "/api/auth/me", rec.Result().Cookies(), "")
	requireStatus(t, me, http.StatusOK)
	var body struct {
		OrgID uint `json:"orgId"`
	}
	must(t, json.Unmarshal(me.Body.Bytes(), &body))
	return body.OrgID
}

func assertNoCookies(t *testing.T, rec interface{ Result() *http.Response }, what string) {
	t.Helper()
	if cookies := rec.Result().Cookies(); len(cookies) > 0 {
		t.Fatalf("%s set %d cookies; a refused sign-in must issue no session", what, len(cookies))
	}
}

func refusedCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	must(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return body.Code
}

func TestLoginWithoutWorkspaceIsRefused(t *testing.T) {
	srv, db := newTestHandler(t)
	user := seedPasswordUser(t, db, "removed@example.com")

	rec := do(srv, "POST", "/api/auth/login", nil, `{"email":"removed@example.com","password":"pw"}`)
	requireStatus(t, rec, http.StatusForbidden)
	assertNoCookies(t, rec, "refused login")
	if code := refusedCode(t, rec); code != apierror.CodeNoWorkspace {
		t.Fatalf("refusal code = %q, want %q", code, apierror.CodeNoWorkspace)
	}

	var memberships int64
	must(t, db.Model(&models.OrgMember{}).Where("user_id = ?", user.ID).Count(&memberships).Error)
	if memberships != 0 {
		t.Fatalf("sign-in created %d membership rows; it must create none", memberships)
	}
}

func TestLoginLandsInTheExistingWorkspace(t *testing.T) {
	srv, db := newTestHandler(t)
	user := seedPasswordUser(t, db, "member@example.com")
	org := models.Org{Name: "member workspace", Slug: "member-workspace", InboundToken: "member-token"}
	must(t, db.Create(&org).Error)
	must(t, db.Create(&models.OrgMember{OrgID: org.ID, UserID: user.ID, Role: "member"}).Error)

	if got := loginOrgID(t, srv, "member@example.com"); got != org.ID {
		t.Fatalf("session landed in workspace %d, want %d", got, org.ID)
	}
}

func TestTwoFactorLoginWithoutWorkspaceIsRefused(t *testing.T) {
	srv, db := newTestHandler(t)
	seedPasswordUser(t, db, "removed2fa@example.com")

	rec := do(srv, "POST", "/api/auth/2fa/verify", nil, `{"email":"removed2fa@example.com","password":"pw","code":"123456"}`)
	requireStatus(t, rec, http.StatusForbidden)
	assertNoCookies(t, rec, "refused 2fa login")
	if code := refusedCode(t, rec); code != apierror.CodeNoWorkspace {
		t.Fatalf("refusal code = %q, want %q", code, apierror.CodeNoWorkspace)
	}
}

func TestLoginRequiresVerificationReportsItsOwnCode(t *testing.T) {
	srv, db := newTestHandler(t)
	user := seedPasswordUser(t, db, "unverified@example.com")
	must(t, db.Model(&user).Update("email_verified", false).Error)
	org := models.Org{Name: "unverified workspace", Slug: "unverified-workspace", InboundToken: "unverified-token"}
	must(t, db.Create(&org).Error)
	must(t, db.Create(&models.OrgMember{OrgID: org.ID, UserID: user.ID, Role: "member"}).Error)

	rec := do(srv, "POST", "/api/auth/login", nil, `{"email":"unverified@example.com","password":"pw"}`)
	requireStatus(t, rec, http.StatusForbidden)
	if code := refusedCode(t, rec); code != apierror.CodeEmailVerificationRequired {
		t.Fatalf("refusal code = %q, want %q", code, apierror.CodeEmailVerificationRequired)
	}
}

func TestLoginWrongPasswordStaysUnauthorized(t *testing.T) {
	srv, db := newTestHandler(t)
	seedPasswordUser(t, db, "removed3@example.com")

	rec := do(srv, "POST", "/api/auth/login", nil, `{"email":"removed3@example.com","password":"wrong-password"}`)
	requireStatus(t, rec, http.StatusUnauthorized)
}

func TestLoginReportsStorageFault(t *testing.T) {
	srv, db := newTestHandler(t)
	seedPasswordUser(t, db, "fault@example.com")
	must(t, db.Migrator().DropTable(&models.OrgMember{}))

	rec := do(srv, "POST", "/api/auth/login", nil, `{"email":"fault@example.com","password":"pw"}`)
	requireStatus(t, rec, http.StatusInternalServerError)
}

func TestTwoFactorLoginReportsStorageFault(t *testing.T) {
	srv, db := newTestHandler(t)
	seedPasswordUser(t, db, "fault2fa@example.com")
	must(t, db.Migrator().DropTable(&models.OrgMember{}))

	rec := do(srv, "POST", "/api/auth/2fa/verify", nil, `{"email":"fault2fa@example.com","password":"pw","code":"123456"}`)
	requireStatus(t, rec, http.StatusInternalServerError)
}
