package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestAuditLogsMore(t *testing.T) {
	srv, db := newTestHandler(t)
	adminCookies := loginCookies(t, srv)

	memberUser := models.User{Email: "memberaudit@example.com"}
	db.Create(&memberUser)
	db.Create(&models.OrgMember{OrgID: 1, UserID: memberUser.ID, Role: "member"})
	memberCookies := sessionCookies(t, memberUser.ID, 1)

	db.Create(&models.AuditLog{OrgID: 1, Action: "link.create", TargetType: "link", TargetID: 10})
	db.Create(&models.AuditLog{OrgID: 1, Action: "member.role", TargetType: "user", TargetID: 20})

	rec := do(srv, "GET", "/api/audit", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/audit", memberCookies, "")
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "GET", "/api/audit?action=link.create&targetType=link&limit=10&offset=0", adminCookies, "")
	requireStatus(t, rec, http.StatusOK)

	h, _, _ := newTestHandlerRaw(t)
	ctx := context.Background()
	if _, err := h.listAuditLogs(ctx, &ListAuditLogsInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in listAuditLogs")
	}
}
