package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestChangeEmailSuccess(t *testing.T) {
	srv, db := newTestHandler(t)
	cookies := registerUser(t, srv, db, "user1@example.com", "password123")

	must(t, db.Model(&models.User{}).Where("email = ?", "user1@example.com").Update("email_verified", true).Error)

	rec := do(srv, "PUT", "/api/auth/email", cookies, `{"newEmail":"newuser1@example.com","currentPassword":"password123"}`)
	requireStatus(t, rec, http.StatusOK)

	var user models.User
	must(t, db.Where("email = ?", "newuser1@example.com").First(&user).Error)

	if user.EmailVerified {
		t.Fatal("expected EmailVerified to be false after email change, got true")
	}

	var oldUser models.User
	if err := db.Where("email = ?", "user1@example.com").First(&oldUser).Error; err == nil {
		t.Fatal("old email still exists in DB")
		return
	}
}

func TestChangeEmailWrongPassword(t *testing.T) {
	srv, db := newTestHandler(t)
	cookies := registerUser(t, srv, db, "user2@example.com", "password123")

	rec := do(srv, "PUT", "/api/auth/email", cookies, `{"newEmail":"newuser2@example.com","currentPassword":"wrongpassword"}`)
	requireStatus(t, rec, http.StatusBadRequest)

	var user models.User
	must(t, db.Where("email = ?", "user2@example.com").First(&user).Error)
}

func TestChangeEmailConflict(t *testing.T) {
	srv, db := newTestHandler(t)
	cookies1 := registerUser(t, srv, db, "user3@example.com", "password123")
	_ = registerUser(t, srv, db, "occupied@example.com", "password123")

	rec := do(srv, "PUT", "/api/auth/email", cookies1, `{"newEmail":"occupied@example.com","currentPassword":"password123"}`)
	requireStatus(t, rec, http.StatusConflict)
}

func TestChangeEmailSSOUserRejected(t *testing.T) {
	h, srv, db := newTestHandlerRaw(t)
	ssoUser := models.User{
		Email:        "sso@example.com",
		PasswordHash: "",
	}
	must(t, db.Create(&ssoUser).Error)

	org := models.Org{Name: "sso-org", Slug: "sso-org"}
	db.Create(&org)
	db.Create(&models.OrgMember{OrgID: org.ID, UserID: ssoUser.ID, Role: "owner"})

	rec := httptest.NewRecorder()
	h.auth.SetSession(rec, httptest.NewRequest(http.MethodGet, "/", nil), ssoUser.ID, org.ID)
	cookies := rec.Result().Cookies()

	res := do(srv, "PUT", "/api/auth/email", cookies, `{"newEmail":"sso-new@example.com"}`)
	if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "external identity provider") {
		t.Fatalf("expected 400 with external identity provider message, got %d (%s)", res.Code, res.Body.String())
	}
}

func TestChangeEmailUnauthenticated(t *testing.T) {
	srv, _ := newTestHandler(t)
	rec := do(srv, "PUT", "/api/auth/email", nil, `{"newEmail":"unauth@example.com","currentPassword":"password123"}`)
	requireStatus(t, rec, http.StatusUnauthorized)
}

func TestChangeEmailInstanceAdminSuccess(t *testing.T) {
	h, srv, db := newTestHandlerRaw(t)
	adminUser := models.User{
		Email:           "admin",
		PasswordHash:    "",
		IsInstanceAdmin: true,
		EmailVerified:   true,
	}
	must(t, db.Create(&adminUser).Error)

	org := models.Org{Name: "admin-org", Slug: "admin-org"}
	db.Create(&org)
	db.Create(&models.OrgMember{OrgID: org.ID, UserID: adminUser.ID, Role: "owner"})

	rec := httptest.NewRecorder()
	h.auth.SetSession(rec, httptest.NewRequest(http.MethodGet, "/", nil), adminUser.ID, org.ID)
	cookies := rec.Result().Cookies()

	res := do(srv, "PUT", "/api/auth/email", cookies, `{"newEmail":"admin-new@example.com","currentPassword":"pw"}`)
	requireStatus(t, res, http.StatusOK)

	var user models.User
	must(t, db.Where("email = ?", "admin-new@example.com").First(&user).Error)
	if user.ID != adminUser.ID {
		t.Fatalf("user ID mismatch: got %d, want %d", user.ID, adminUser.ID)
	}
}

func TestChangeEmailInstanceAdminWrongPassword(t *testing.T) {
	h, srv, db := newTestHandlerRaw(t)
	adminUser := models.User{
		Email:           "admin",
		PasswordHash:    "",
		IsInstanceAdmin: true,
		EmailVerified:   true,
	}
	must(t, db.Create(&adminUser).Error)

	org := models.Org{Name: "admin-org", Slug: "admin-org"}
	db.Create(&org)
	db.Create(&models.OrgMember{OrgID: org.ID, UserID: adminUser.ID, Role: "owner"})

	rec := httptest.NewRecorder()
	h.auth.SetSession(rec, httptest.NewRequest(http.MethodGet, "/", nil), adminUser.ID, org.ID)
	cookies := rec.Result().Cookies()

	res := do(srv, "PUT", "/api/auth/email", cookies, `{"newEmail":"admin-new@example.com","currentPassword":"wrongpassword"}`)
	if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "Current password is incorrect") {
		t.Fatalf("expected 400 for wrong password, got %d (%s)", res.Code, res.Body.String())
	}
}

func TestChangeEmailInstanceAdminLifecycle(t *testing.T) {
	srv, db := newTestHandler(t)
	disableEmailVerification(t, db)
	enableMail(t, db)

	rec := do(srv, "POST", "/api/auth/login", nil, `{"email":"admin","password":"pw"}`)
	requireStatus(t, rec, http.StatusOK)
	cookies := rec.Result().Cookies()

	var adminUser models.User
	must(t, db.Where("email = ?", "admin").First(&adminUser).Error)
	if !adminUser.IsInstanceAdmin {
		t.Fatal("expected IsInstanceAdmin to be true")
	}

	rec = do(srv, "PUT", "/api/auth/email", cookies, `{"newEmail":"admin-v1@example.com","currentPassword":"pw"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "PUT", "/api/auth/email", cookies, `{"newEmail":"admin-v2@example.com","currentPassword":"pw"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "PUT", "/api/auth/email", cookies, `{"newEmail":"admin-v3@example.com","currentPassword":"wrongpassword"}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "POST", "/api/auth/login", nil, `{"email":"admin-v2@example.com","password":"pw"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "POST", "/api/auth/login", nil, `{"email":"admin","password":"pw"}`)
	requireStatus(t, rec, http.StatusOK)

	var adminCount int64
	db.Model(&models.User{}).Where("is_instance_admin = ?", true).Count(&adminCount)
	if adminCount != 1 {
		t.Fatalf("expected exactly 1 instance admin user, got %d (account split detected)", adminCount)
	}
}
