package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

func (h *Handler) authenticateInstanceAdmin(ctx huma.Context) (*http.Request, error) {
	if ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	r, _ := humago.Unwrap(ctx)
	r, ok := h.auth.AuthenticateRequest(r)
	if !ok {
		return nil, huma.Error401Unauthorized("Authentication required; sign in to continue")
	}
	if !h.isInstanceAdmin(r) {
		return nil, huma.Error403Forbidden("Instance administrator role required; contact an instance administrator")
	}
	return r, nil
}

func (h *Handler) orgScope(orgID uint) *gorm.DB {
	return h.db.Where("org_id = ?", orgID)
}

func pageWindow(limit, offset int) (int, int) {
	return plugin.PageLimit(limit, 50, 500), plugin.PageOffset(offset)
}

func notFound(subject, hint string) error {
	return huma.Error404NotFound(subject + " not found; " + hint)
}
