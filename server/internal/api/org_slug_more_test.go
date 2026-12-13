package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestOrgSlugMore(t *testing.T) {
	srv, db := newTestHandler(t)
	ownerCookies := loginCookies(t, srv)

	memberUser := models.User{Email: "slugmember@example.com"}
	db.Create(&memberUser)
	db.Create(&models.OrgMember{OrgID: 1, UserID: memberUser.ID, Role: "member"})
	memberCookies := sessionCookies(t, memberUser.ID, 1)

	rec := do(srv, "GET", "/api/org/slug", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/org/slug", memberCookies, "")
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "GET", "/api/org/slug", ownerCookies, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "PUT", "/api/org/slug", nil, `{"slug":"newslug"}`)
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "PUT", "/api/org/slug", memberCookies, `{"slug":"newslug"}`)
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "PUT", "/api/org/slug", ownerCookies, `{"slug":"-invalid-"}`)
	requireStatus(t, rec, http.StatusBadRequest)

	var org models.Org
	db.First(&org, 1)
	rec = do(srv, "PUT", "/api/org/slug", ownerCookies, `{"slug":"`+org.Slug+`"}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "PUT", "/api/org/slug", ownerCookies, `{"slug":"admin"}`)
	requireStatus(t, rec, http.StatusConflict)

	org2 := models.Org{Name: "Org 2", Slug: "org-two-taken"}
	db.Create(&org2)
	rec = do(srv, "PUT", "/api/org/slug", ownerCookies, `{"slug":"org-two-taken"}`)
	requireStatus(t, rec, http.StatusConflict)

	rec = do(srv, "PUT", "/api/org/slug", ownerCookies, `{"slug":"custom-brand-slug"}`)
	requireStatus(t, rec, http.StatusOK)

	h, _, _ := newTestHandlerRaw(t)
	ctx := context.Background()
	if _, err := h.getOrgSlug(ctx, &GetOrgSlugInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in getOrgSlug")
	}
	if _, err := h.updateOrgSlug(ctx, &UpdateOrgSlugInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in updateOrgSlug")
	}
}
