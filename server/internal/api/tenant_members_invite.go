package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/internal/eventbus"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

func (h *Handler) sendInviteEmail(to, acceptURL string) bool {
	if fn, ok := plugin.LookupServiceAs[plugin.SystemMessagingSender](h.LookupService, plugin.ServiceMessagingSendSystem); ok {
		text := fmt.Sprintf("You've been invited to join a workspace on Octarq.\n\n"+
			"Accept the invite and set a password:\n%s\n\n"+
			"This link expires in 24 hours.", acceptURL)
		if err := fn(to, "You're invited to join a workspace on Octarq", "", text); err != nil {
			slog.Error("invite: email failed", "to", to, "err", err)
			return false
		}
		return true
	}
	slog.Warn("invite: email skipped; mail plugin not mounted", "to", to)
	return false
}

type ResendOrgMemberInviteInput struct {
	UserID uint64       `path:"userId"`
	Ctx    huma.Context `hidden:"true"`
}

func (i *ResendOrgMemberInviteInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ResendOrgMemberInviteOutput struct {
	Body struct {
		OK        bool `json:"ok"`
		EmailSent bool `json:"emailSent"`
	}
}

func (h *Handler) resendOrgMemberInvite(ctx context.Context, input *ResendOrgMemberInviteInput) (*ResendOrgMemberInviteOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	r, _ := humago.Unwrap(input.Ctx)
	r, ok := h.auth.AuthenticateRequest(r)
	if !ok {
		return nil, huma.Error401Unauthorized("Authentication required; sign in to continue")
	}

	orgID, err := h.requireOrg(r)
	if err != nil {
		return nil, err
	}
	callerRole := string(h.effectiveRole(r))
	if callerRole != "owner" && callerRole != "admin" {
		return nil, huma.Error403Forbidden("Workspace owner or administrator role required to manage members")
	}

	if last, ok := h.resendInviteLimits.Load(input.UserID); ok {
		if t, isTime := last.(time.Time); isTime && time.Since(t) < 30*time.Second {
			return nil, huma.Error429TooManyRequests("Too many invitation requests; wait 30 seconds before trying again")
		}
	}

	var mem models.OrgMember
	if err := h.db.Where("org_id = ? AND user_id = ?", orgID, input.UserID).First(&mem).Error; err != nil {
		return nil, huma.Error404NotFound("Member not found in this workspace; verify the member identifier and try again")
	}

	var user models.User
	if err := h.db.Where("id = ?", input.UserID).First(&user).Error; err != nil {
		return nil, huma.Error404NotFound("User account not found; verify the member identifier and try again")
	}
	if user.InviteTokenHash == "" {
		return nil, huma.Error400BadRequest("Invitation already accepted; member has joined the workspace")
	}

	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, huma.Error500InternalServerError("Could not generate invitation token; retry the request")
	}
	rawInviteToken := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(24 * time.Hour)

	if err := h.db.Model(&user).Updates(map[string]any{
		"invite_token_hash": hashToken(rawInviteToken),
		"invite_expires_at": &expiresAt,
	}).Error; err != nil {
		return nil, huma.Error500InternalServerError("Could not update invitation; retry the request")
	}

	h.resendInviteLimits.Store(input.UserID, time.Now())

	acceptURL := "/admin/invite/accept?token=" + rawInviteToken
	if base := h.origin(r); base != "" {
		acceptURL = base + acceptURL
	}
	sent := h.sendInviteEmail(user.Email, acceptURL)

	h.audit(r, "member.invite_resend", "user", uint(input.UserID), map[string]any{
		"actor":     h.auth.UserID(r),
		"target":    input.UserID,
		"email":     user.Email,
		"emailSent": sent,
	})
	eventbus.Publish(orgID, "member.invite_resend", map[string]any{
		"userId":    input.UserID,
		"email":     user.Email,
		"emailSent": sent,
	})

	out := &ResendOrgMemberInviteOutput{}
	out.Body.OK = true
	out.Body.EmailSent = sent
	return out, nil
}
