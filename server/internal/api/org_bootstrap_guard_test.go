package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"gorm.io/gorm"
)

func TestAdminLoginDoesNotDuplicateOrg(t *testing.T) {
	h, srv, db := newTestHandlerRaw(t)

	admin := models.User{Email: "admin", PasswordHash: "", IsInstanceAdmin: true, EmailVerified: true}
	must(t, db.Create(&admin).Error)
	org := models.Org{Name: "admin", Slug: "preset-admin-org", InboundToken: "t"}
	must(t, db.Create(&org).Error)
	must(t, db.Create(&models.OrgMember{OrgID: org.ID, UserID: admin.ID, Role: "owner"}).Error)

	var lastRec *httptest.ResponseRecorder
	for i := 1; i <= 2; i++ {
		rec := do(srv, "POST", "/api/auth/login", nil, `{"email":"admin","password":"pw"}`)
		requireStatus(t, rec, http.StatusOK)
		lastRec = rec
	}

	var orgCount, memberCount, personalCount int64
	must(t, db.Model(&models.Org{}).Count(&orgCount).Error)
	if orgCount != 2 {
		t.Fatalf("orgs after two admin logins: got %d, want 2 (one team org plus one personal org, minted once)", orgCount)
	}
	must(t, db.Model(&models.Org{}).Where("kind = ?", models.OrgKindPersonal).Count(&personalCount).Error)
	if personalCount != 1 {
		t.Fatalf("personal orgs after two admin logins: got %d, want 1", personalCount)
	}
	must(t, db.Model(&models.OrgMember{}).Count(&memberCount).Error)
	if memberCount != 2 {
		t.Fatalf("org_members after two admin logins: got %d, want 2", memberCount)
	}
	if got := h.bootstrapOrgID(); got != org.ID {
		t.Fatalf("bootstrapOrgID after two logins: got %d, want %d (org resolution drifted)", got, org.ID)
	}

	me := do(srv, "GET", "/api/auth/me", lastRec.Result().Cookies(), "")
	requireStatus(t, me, http.StatusOK)
	var body struct {
		OrgID uint `json:"orgId"`
	}
	must(t, json.Unmarshal(me.Body.Bytes(), &body))
	if body.OrgID != org.ID {
		t.Fatalf("session org after second login: got %d, want %d", body.OrgID, org.ID)
	}
}

func TestLoginAuditCarriesActorAndOrg(t *testing.T) {
	_, srv, db := newTestHandlerRaw(t)

	rec := do(srv, "POST", "/api/auth/login", nil, `{"email":"admin","password":"pw"}`)
	requireStatus(t, rec, http.StatusOK)

	var user models.User
	must(t, db.Where("email = ?", "admin").First(&user).Error)
	var member models.OrgMember
	must(t, db.Where("user_id = ?", user.ID).First(&member).Error)

	log := waitForAudit(t, db, "user.login")
	if log.OrgID != member.OrgID {
		t.Fatalf("user.login audit row: org_id=%d, want %d (the org the login resolved)", log.OrgID, member.OrgID)
	}
	if log.ActorID != user.ID {
		t.Fatalf("user.login audit row: actor_id=%d, want %d", log.ActorID, user.ID)
	}
}

func waitForAudit(t *testing.T, db *gorm.DB, action string) models.AuditLog {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var log models.AuditLog
		if err := db.Where("action = ?", action).First(&log).Error; err == nil {
			return log
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("audit row for action %q never appeared within deadline", action)
	return models.AuditLog{}
}
