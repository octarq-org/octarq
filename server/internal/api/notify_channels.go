package api

import (
	"context"
	"encoding/json"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/internal/notification"
	"github.com/octarq-org/octarq/server/plugin"
)

type NotificationChannelType struct {
	Type         string          `json:"type"`
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	Icon         string          `json:"icon"`
	ConfigSchema json.RawMessage `json:"configSchema,omitempty"`
}

type ListNotificationChannelTypesInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ListNotificationChannelTypesInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListNotificationChannelTypesOutput struct {
	Body []NotificationChannelType
}

func (h *Handler) listNotificationChannelTypes(ctx context.Context, input *ListNotificationChannelTypesInput) (*ListNotificationChannelTypesOutput, error) {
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
	spiChannels := notification.DefaultRouter().ListChannels()
	var result []NotificationChannelType
	for _, sp := range spiChannels {
		if d, ok := notification.DefaultRouter().GetDescriptor(sp.Name()); ok {
			if d.PluginName != "" {
				p := h.findPlugin(d.PluginName)
				if p == nil || !h.pluginActive(ctx, orgID, p) {
					continue
				}
			}
			icon := d.Icon
			if icon == "" {
				icon = "bell"
				if sp.Name() == "email" {
					icon = "mail"
				}
			}
			title := d.Title
			if title == "" {
				title = sp.DisplayName()
			}
			desc := d.Description
			if desc == "" {
				desc = sp.DisplayName()
			}
			result = append(result, NotificationChannelType{
				Type:         sp.Name(),
				Title:        title,
				Description:  desc,
				Icon:         icon,
				ConfigSchema: sp.ConfigSchema(),
			})
		} else {
			icon := "bell"
			if sp.Name() == "email" {
				icon = "mail"
			}
			result = append(result, NotificationChannelType{
				Type:         sp.Name(),
				Title:        sp.DisplayName(),
				Description:  sp.DisplayName(),
				Icon:         icon,
				ConfigSchema: sp.ConfigSchema(),
			})
		}
	}

	return &ListNotificationChannelTypesOutput{Body: result}, nil
}

func (h *Handler) findPlugin(name string) plugin.Plugin {
	for _, p := range h.plugins {
		if p.Name() == name {
			return p
		}
	}
	return nil
}

type ListNotificationChannelsInput struct {
	Ctx        huma.Context `hidden:"true"`
	Registered bool         `query:"registered" doc:"Return all registered SPI notification channels with Schemas"`
	Types      bool         `query:"types" doc:"Alias for registered"`
	Schema     bool         `query:"schema" doc:"Alias for registered"`
}

func (i *ListNotificationChannelsInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListNotificationChannelsOutput struct {
	Body []models.NotificationChannel
}

func (h *Handler) listNotificationChannels(ctx context.Context, input *ListNotificationChannelsInput) (*ListNotificationChannelsOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	r, _ := humago.Unwrap(input.Ctx)
	r, ok := h.auth.AuthenticateRequest(r)
	if !ok {
		return nil, huma.Error401Unauthorized("Authentication required; sign in to continue")
	}

	spiChannels := notification.DefaultRouter().ListChannels()
	if input.Registered || input.Types || input.Schema {
		var res []models.NotificationChannel
		for _, sp := range spiChannels {
			res = append(res, models.NotificationChannel{
				Name:         sp.DisplayName(),
				Type:         sp.Name(),
				ConfigSchema: sp.ConfigSchema(),
				Enabled:      true,
			})
		}
		return &ListNotificationChannelsOutput{Body: res}, nil
	}

	var channels []models.NotificationChannel
	h.orgDB(r).Order("created_at DESC").Find(&channels)
	vs := h.vault()
	for i := range channels {
		channels[i].Config = buildChannelConfigView(ctx, vs, channels[i])
		for _, sp := range spiChannels {
			if sp.Name() == channels[i].Type {
				channels[i].ConfigSchema = sp.ConfigSchema()
				break
			}
		}
	}
	return &ListNotificationChannelsOutput{Body: channels}, nil
}

func (i *CreateNotificationChannelInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func (i *UpdateNotificationChannelInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func (i *DeleteNotificationChannelInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

func (i *TestNotificationChannelInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}
