package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/internal/authz"
	"github.com/octarq-org/octarq/server/internal/eventbus"
	"github.com/octarq-org/octarq/server/internal/models"
)

type WebhookView struct {
	models.Webhook
	SecretSet bool `json:"secretSet"`
}

type WebhookCreateView struct {
	models.Webhook
	Secret    string `json:"secret"`
	SecretSet bool   `json:"secretSet"`
}

type ListWebhooksInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ListWebhooksInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListWebhooksOutput struct {
	Body []WebhookView
}

func (h *Handler) listWebhooks(ctx context.Context, input *ListWebhooksInput) (*ListWebhooksOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	r, _ := humago.Unwrap(input.Ctx)
	r, ok := h.auth.AuthenticateRequest(r)
	if !ok {
		return nil, huma.Error401Unauthorized("Authentication required; sign in to continue")
	}
	if err := h.requireRole(r, authz.RoleAdmin); err != nil {
		return nil, err
	}
	var hooks []models.Webhook
	h.orgDB(r).Order("created_at DESC").Find(&hooks)
	views := make([]WebhookView, len(hooks))
	for i, hook := range hooks {
		views[i] = WebhookView{
			Webhook:   hook,
			SecretSet: hook.VaultItemID > 0,
		}
	}
	return &ListWebhooksOutput{Body: views}, nil
}

func (i *CreateWebhookInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func (i *UpdateWebhookInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func (i *DeleteWebhookInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func (i *TestWebhookInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListWebhookEventsInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ListWebhookEventsInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListWebhookEventsOutput struct {
	Body []eventbus.EventGroup
}

func (h *Handler) listWebhookEvents(ctx context.Context, input *ListWebhookEventsInput) (*ListWebhookEventsOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	r, _ := humago.Unwrap(input.Ctx)
	if _, ok := h.auth.AuthenticateRequest(r); !ok {
		return nil, huma.Error401Unauthorized("Authentication required; sign in to continue")
	}
	return &ListWebhookEventsOutput{Body: eventbus.EventGroups()}, nil
}
