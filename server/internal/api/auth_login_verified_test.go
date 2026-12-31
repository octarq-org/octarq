package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

func TestLoginVerifiedMissingUser(t *testing.T) {
	h, _, _ := newTestHandlerRaw(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/passkey/login/finish", nil)

	twoFA, err := h.LoginVerified(rec, req, 99999, "passkey")
	if twoFA {
		t.Fatal("expected twoFactorRequired=false for missing user")
	}
	if !errors.Is(err, plugin.ErrLoginUserNotFound) {
		t.Fatalf("err = %v, want plugin.ErrLoginUserNotFound", err)
	}
	if sessionCookie(rec.Result().Cookies()) != nil {
		t.Fatal("expected no session cookie on missing user")
	}
}

func TestLoginVerifiedEmailVerificationGate(t *testing.T) {
	h, _, db := newTestHandlerRaw(t)
	enableMail(t, db)
	must(t, db.Save(&models.Setting{Key: keyRequireEmailVerification, Value: "true"}).Error)

	user := models.User{Email: "unverified@example.com", EmailVerified: false}
	must(t, db.Create(&user).Error)
	org := models.Org{Name: "ws", Slug: "ws-unverified", InboundToken: "tok-1"}
	must(t, db.Create(&org).Error)
	must(t, db.Create(&models.OrgMember{OrgID: org.ID, UserID: user.ID, Role: "owner"}).Error)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/passkey/login/finish", nil)
	twoFA, err := h.LoginVerified(rec, req, user.ID, "passkey")
	if twoFA {
		t.Fatal("expected twoFactorRequired=false for unverified user")
	}
	if !errors.Is(err, plugin.ErrLoginEmailUnverified) {
		t.Fatalf("err = %v, want plugin.ErrLoginEmailUnverified", err)
	}
	if sessionCookie(rec.Result().Cookies()) != nil {
		t.Fatal("expected no session cookie for unverified user")
	}
}

func TestLoginVerifiedAdminAutoVerify(t *testing.T) {
	h, _, db := newTestHandlerRaw(t)
	enableMail(t, db)
	must(t, db.Save(&models.Setting{Key: keyRequireEmailVerification, Value: "true"}).Error)

	admin := models.User{Email: "admin-auto@example.com", IsInstanceAdmin: true, EmailVerified: false}
	must(t, db.Create(&admin).Error)
	org := models.Org{Name: "admin-ws", Slug: "ws-admin-auto", InboundToken: "tok-2"}
	must(t, db.Create(&org).Error)
	must(t, db.Create(&models.OrgMember{OrgID: org.ID, UserID: admin.ID, Role: "owner"}).Error)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/passkey/login/finish", nil)
	twoFA, err := h.LoginVerified(rec, req, admin.ID, "passkey")
	if err != nil {
		t.Fatalf("LoginVerified: %v", err)
	}
	if twoFA {
		t.Fatal("expected twoFactorRequired=false")
	}
	if sessionCookie(rec.Result().Cookies()) == nil {
		t.Fatal("expected session cookie for auto-verified admin")
	}
	var refreshed models.User
	must(t, db.First(&refreshed, admin.ID).Error)
	if !refreshed.EmailVerified {
		t.Fatal("expected instance admin email_verified to be updated to true")
	}
}

func TestLoginVerifiedNoWorkspace(t *testing.T) {
	h, _, db := newTestHandlerRaw(t)
	disableEmailVerification(t, db)

	user := models.User{Email: "noworkspace@example.com", EmailVerified: true}
	must(t, db.Create(&user).Error)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/passkey/login/finish", nil)
	twoFA, err := h.LoginVerified(rec, req, user.ID, "passkey")
	if twoFA {
		t.Fatal("expected twoFactorRequired=false")
	}
	if !errors.Is(err, plugin.ErrLoginNoWorkspace) {
		t.Fatalf("err = %v, want plugin.ErrLoginNoWorkspace", err)
	}
	if sessionCookie(rec.Result().Cookies()) != nil {
		t.Fatal("expected no session cookie when user has no workspace")
	}
}

func TestLoginVerifiedTOTPChallengeCookieOnly(t *testing.T) {
	h, _, db := newTestHandlerRaw(t)
	disableEmailVerification(t, db)

	user := models.User{Email: "totp@example.com", EmailVerified: true, TOTPEnabled: true}
	must(t, db.Create(&user).Error)
	org := models.Org{Name: "totp-ws", Slug: "ws-totp", InboundToken: "tok-3"}
	must(t, db.Create(&org).Error)
	must(t, db.Create(&models.OrgMember{OrgID: org.ID, UserID: user.ID, Role: "owner"}).Error)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/passkey/login/finish", nil)
	twoFA, err := h.LoginVerified(rec, req, user.ID, "passkey")
	if err != nil {
		t.Fatalf("LoginVerified: %v", err)
	}
	if !twoFA {
		t.Fatal("expected twoFactorRequired=true for TOTP user")
	}
	if sessionCookie(rec.Result().Cookies()) != nil {
		t.Fatal("TOTP user must not receive a session cookie")
	}
	c := challengeCookie(rec.Result().Cookies())
	if c == nil || !c.HttpOnly {
		t.Fatalf("expected HttpOnly 2FA challenge cookie, got %+v", c)
	}
	if gotUID := h.auth.VerifyTwoFAChallenge(c.Value); gotUID != user.ID {
		t.Fatalf("VerifyTwoFAChallenge = %d, want %d", gotUID, user.ID)
	}

	time.Sleep(50 * time.Millisecond)
	var auditCount int64
	must(t, db.Model(&models.AuditLog{}).Where("action = ? AND actor_id = ?", "user.login", user.ID).Count(&auditCount).Error)
	if auditCount != 0 {
		t.Fatalf("expected no user.login audit on TOTP challenge, got %d", auditCount)
	}
}

func TestLoginVerifiedSessionAuditAndFirstOrg(t *testing.T) {
	h, srv, db := newTestHandlerRaw(t)
	disableEmailVerification(t, db)

	user := models.User{Email: "verified@example.com", EmailVerified: true}
	must(t, db.Create(&user).Error)
	orgA := models.Org{Name: "ws-a", Slug: "ws-a", InboundToken: "tok-a"}
	orgB := models.Org{Name: "ws-b", Slug: "ws-b", InboundToken: "tok-b"}
	must(t, db.Create(&orgA).Error)
	must(t, db.Create(&orgB).Error)
	must(t, db.Create(&models.OrgMember{OrgID: orgB.ID, UserID: user.ID, Role: "member"}).Error)
	must(t, db.Create(&models.OrgMember{OrgID: orgA.ID, UserID: user.ID, Role: "owner"}).Error)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/passkey/login/finish", nil)
	twoFA, err := h.LoginVerified(rec, req, user.ID, "passkey")
	if err != nil {
		t.Fatalf("LoginVerified: %v", err)
	}
	if twoFA {
		t.Fatal("expected twoFactorRequired=false")
	}
	sess := sessionCookie(rec.Result().Cookies())
	if sess == nil {
		t.Fatal("expected session cookie")
	}
	if challengeCookie(rec.Result().Cookies()) != nil {
		t.Fatal("expected no 2FA challenge cookie for non-TOTP user")
	}

	me := do(srv, http.MethodGet, "/api/auth/me", []*http.Cookie{sess}, "")
	requireStatus(t, me, http.StatusOK)
	var body struct {
		OrgID uint `json:"orgId"`
	}
	must(t, json.Unmarshal(me.Body.Bytes(), &body))
	if body.OrgID != orgA.ID {
		t.Fatalf("session orgId = %d, want %d (ordered by org_id)", body.OrgID, orgA.ID)
	}

	log := waitForAudit(t, db, "user.login")
	if log.OrgID != orgA.ID || log.ActorID != user.ID {
		t.Fatalf("audit row org=%d actor=%d, want org=%d actor=%d", log.OrgID, log.ActorID, orgA.ID, user.ID)
	}
	var meta map[string]any
	must(t, json.Unmarshal([]byte(log.Meta), &meta))
	if meta["method"] != "passkey" {
		t.Fatalf("audit meta method = %v, want passkey", meta["method"])
	}
	if meta["email"] != user.Email {
		t.Fatalf("audit meta email = %v, want %s", meta["email"], user.Email)
	}
}
