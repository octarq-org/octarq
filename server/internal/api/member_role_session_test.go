package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestMemberRoleChangeInvalidatesSessions(t *testing.T) {
	srv, db := newTestHandler(t)
	const orgA = uint(5101)
	const orgB = uint(5102)

	memberEmail := t.Name() + "+membera@example.com"
	ownerUID := seedOrgMember(t, db, orgA, "owner@example.com", "owner")
	memberUID := seedOrgMember(t, db, orgA, "membera@example.com", "member")
	must(t, db.Create(&models.OrgMember{OrgID: orgB, UserID: memberUID, Role: "member"}).Error)

	ownerSession := sessionCookies(t, ownerUID, orgA)

	rec := do(srv, "PATCH", "/api/org/members/"+strconv.FormatUint(uint64(memberUID), 10), ownerSession, `{"role":"admin"}`)
	requireStatus(t, rec, http.StatusOK)

	memberSessionA := sessionCookies(t, memberUID, orgA)
	memberSessionB := sessionCookies(t, memberUID, orgB)

	rec = do(srv, "GET", "/api/settings", memberSessionA, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "GET", "/api/settings/inbound-token", memberSessionA, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "PATCH", "/api/org/members/"+strconv.FormatUint(uint64(memberUID), 10), ownerSession, `{"role":"member"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "GET", "/api/settings", memberSessionA, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/settings/inbound-token", memberSessionA, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	var countA int64
	db.Model(&models.Session{}).Where("user_id = ? AND org_id = ?", memberUID, orgA).Count(&countA)
	if countA != 0 {
		t.Errorf("demoted member kept %d live session(s) in orgA, want 0", countA)
	}

	var countB int64
	db.Model(&models.Session{}).Where("user_id = ? AND org_id = ?", memberUID, orgB).Count(&countB)
	if countB == 0 {
		t.Errorf("memberA session in orgB was unexpectedly revoked; must be per-org")
	}

	rec = do(srv, "GET", "/api/settings", memberSessionB, "")
	requireStatus(t, rec, http.StatusOK)

	var foundDemotionLog bool
	for attempt := 0; attempt < 20; attempt++ {
		var auditLogs []models.AuditLog
		db.Where("org_id = ? AND target_id = ? AND (action = ? OR action = ?)", orgA, memberUID, "member.role", "member.role_changed").
			Order("id desc").
			Find(&auditLogs)
		for _, l := range auditLogs {
			var meta map[string]any
			if err := json.Unmarshal([]byte(l.Meta), &meta); err == nil {
				if (meta["from"] == "admin" || meta["oldRole"] == "admin") &&
					(meta["to"] == "member" || meta["newRole"] == "member") {
					foundDemotionLog = true
					if l.ActorID != ownerUID {
						t.Errorf("audit log ActorID = %d, want %d", l.ActorID, ownerUID)
					}
					if l.TargetID != memberUID {
						t.Errorf("audit log TargetID = %d, want %d", l.TargetID, memberUID)
					}
					if meta["actor"] != float64(ownerUID) && meta["actor"] != ownerUID {
						t.Errorf("audit meta missing actor: %+v", meta)
					}
					if meta["target"] != float64(memberUID) && meta["target"] != memberUID {
						t.Errorf("audit meta missing target: %+v", meta)
					}
					break
				}
			}
		}
		if foundDemotionLog {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if !foundDemotionLog {
		t.Fatalf("expected audit log for member demotion (admin -> member), none found")
	}
	_ = memberEmail
}

func TestAddOrgMemberRoleChangeInvalidatesSessions(t *testing.T) {
	srv, db := newTestHandler(t)
	const org = uint(5201)

	targetEmail := "target@example.com"
	namespacedTargetEmail := t.Name() + "+" + targetEmail

	ownerUID := seedOrgMember(t, db, org, "owner2@example.com", "owner")
	memberUID := seedOrgMember(t, db, org, targetEmail, "admin")

	ownerSession := sessionCookies(t, ownerUID, org)
	memberSession := sessionCookies(t, memberUID, org)

	rec := do(srv, "GET", "/api/settings/inbound-token", memberSession, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "POST", "/api/org/members", ownerSession, `{"email":"`+namespacedTargetEmail+`","role":"member"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "GET", "/api/settings/inbound-token", memberSession, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	var sessions int64
	db.Model(&models.Session{}).Where("user_id = ? AND org_id = ?", memberUID, org).Count(&sessions)
	if sessions != 0 {
		t.Errorf("demoted member kept %d session(s) in user_sessions, want 0", sessions)
	}
}
