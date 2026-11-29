package api

import (
	"context"
	"regexp"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/internal/authz"
	"github.com/octarq-org/octarq/server/internal/models"
)

var toolNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-]{1,64}$`)

type ListTokensInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ListTokensInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListTokensOutput struct {
	Body []models.Token
}

func (h *Handler) listTokens(ctx context.Context, input *ListTokensInput) (*ListTokensOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	r, _ := humago.Unwrap(input.Ctx)
	r, ok := h.auth.AuthenticateRequest(r)
	if !ok {
		return nil, huma.Error401Unauthorized("Authentication required; sign in to continue")
	}
	if _, err := h.requireOrg(r); err != nil {
		return nil, err
	}
	var toks []models.Token
	h.orgDB(r).Where("user_id = ?", h.auth.UserID(r)).
		Order("created_at DESC").Find(&toks)
	return &ListTokensOutput{Body: toks}, nil
}

func (i *CreateTokenInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func (i *DeleteTokenInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func (i *UpdateTokenInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func validTokenRole(role authz.Role) bool {
	switch role {
	case authz.RoleMember, authz.RoleAdmin, authz.RoleOwner:
		return true
	}
	return false
}
