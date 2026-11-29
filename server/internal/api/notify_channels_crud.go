package api

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/internal/authz"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/internal/notification"
	"github.com/octarq-org/octarq/server/plugin"
)

type CreateNotificationChannelInputBody struct {
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Config  *string `json:"config,omitempty"`
	Enabled *bool   `json:"enabled,omitempty"`
}

type CreateNotificationChannelInput struct {
	Ctx  huma.Context `hidden:"true"`
	Body CreateNotificationChannelInputBody
}

type CreateNotificationChannelOutput struct {
	Body models.NotificationChannel
}

func (h *Handler) createNotificationChannel(ctx context.Context, input *CreateNotificationChannelInput) (*CreateNotificationChannelOutput, error) {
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
	name := strings.TrimSpace(input.Body.Name)
	typ := strings.ToLower(strings.TrimSpace(input.Body.Type))
	if name == "" || typ == "" {
		return nil, huma.Error400BadRequest("Channel name and type are required; provide both fields")
	}
	enabled := true
	if input.Body.Enabled != nil {
		enabled = *input.Body.Enabled
	}
	orgID, err := h.requireOrg(r)
	if err != nil {
		return nil, err
	}
	config := ""
	if input.Body.Config != nil {
		config = *input.Body.Config
	}
	metaMap, secretMap, _, err := splitChannelConfig(config)
	if err != nil {
		return nil, huma.Error400BadRequest("Channel configuration must be valid JSON")
	}
	var vaultItemID uint
	var vs plugin.VaultService
	if len(secretMap) > 0 {
		vs = h.vault()
		if vs == nil {
			return nil, huma.Error500InternalServerError("Vault service is unavailable; retry the request")
		}
		meta, err := vs.PutSecret(ctx, plugin.PutSecretRequest{
			OrgID:          orgID,
			Scope:          plugin.VaultScopeOrg,
			CollectionSlug: "default",
			ItemType:       "notification_channel",
			ProviderType:   "notification",
			Provider:       typ,
			Name:           "Channel: " + name,
			Payload:        secretMap,
			ActorUserID:    h.auth.UserID(r),
		})
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not secure channel configuration; retry the request")
		}
		vaultItemID = meta.ID
	}
	d := models.NotificationChannel{
		OrgID:       orgID,
		Name:        name,
		Type:        typ,
		VaultItemID: vaultItemID,
		Config:      marshalChannelConfigMap(metaMap),
		Enabled:     enabled,
	}
	if err := h.db.Create(&d).Error; err != nil {
		if vaultItemID > 0 && vs != nil {
			_ = vs.DeleteSecret(ctx, orgID, vaultItemID)
		}
		return nil, huma.Error500InternalServerError("Could not create notification channel; retry the request")
	}
	h.audit(r, "notification.create", "notification_channel", d.ID, map[string]any{"name": d.Name, "type": d.Type})
	out := d
	out.Config = buildChannelConfigView(ctx, vs, d)
	return &CreateNotificationChannelOutput{Body: out}, nil
}

type UpdateNotificationChannelInputBody struct {
	Name    *string `json:"name,omitempty"`
	Type    *string `json:"type,omitempty"`
	Config  *string `json:"config,omitempty"`
	Enabled *bool   `json:"enabled,omitempty"`
}

type UpdateNotificationChannelInput struct {
	Ctx  huma.Context `hidden:"true"`
	ID   uint         `path:"id"`
	Body UpdateNotificationChannelInputBody
}

type UpdateNotificationChannelOutput struct {
	Body models.NotificationChannel
}

func (h *Handler) updateNotificationChannel(ctx context.Context, input *UpdateNotificationChannelInput) (*UpdateNotificationChannelOutput, error) {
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
	if err := h.requireRole(r, authz.RoleAdmin); err != nil {
		return nil, err
	}
	var ch models.NotificationChannel
	if h.db.Where("id = ? AND owner_id = ?", input.ID, orgID).First(&ch).Error != nil {
		return nil, huma.Error404NotFound("Notification channel not found; verify the channel identifier and try again")
	}
	d := input.Body
	if d.Name != nil {
		ch.Name = *d.Name
	}
	if d.Type != nil {
		ch.Type = strings.ToLower(strings.TrimSpace(*d.Type))
	}
	if d.Config != nil {
		metaMap, secretMap, redactedKeys, err := splitChannelConfig(*d.Config)
		if err != nil {
			return nil, huma.Error400BadRequest("Channel configuration must be valid JSON")
		}
		ch.Config = marshalChannelConfigMap(metaMap)
		if len(secretMap) > 0 {
			vs := h.vault()
			if vs == nil {
				return nil, huma.Error500InternalServerError("Vault service is unavailable; retry the request")
			}
			if ch.VaultItemID > 0 {
				_, updErr := vs.UpdateSecret(ctx, orgID, ch.VaultItemID, nil, nil, secretMap, nil, "notification channel updated", h.auth.UserID(r))
				if errors.Is(updErr, plugin.ErrSecretNotFound) {
					meta, putErr := vs.PutSecret(ctx, plugin.PutSecretRequest{
						OrgID:          orgID,
						Scope:          plugin.VaultScopeOrg,
						CollectionSlug: "default",
						ItemType:       "notification_channel",
						ProviderType:   "notification",
						Provider:       ch.Type,
						Name:           "Channel: " + ch.Name,
						Payload:        secretMap,
						ActorUserID:    h.auth.UserID(r),
					})
					if putErr != nil {
						return nil, huma.Error500InternalServerError("Could not secure channel configuration; retry the request")
					}
					ch.VaultItemID = meta.ID
				} else if updErr != nil {
					return nil, huma.Error500InternalServerError("Could not secure channel configuration; retry the request")
				}
			} else {
				meta, putErr := vs.PutSecret(ctx, plugin.PutSecretRequest{
					OrgID:          orgID,
					Scope:          plugin.VaultScopeOrg,
					CollectionSlug: "default",
					ItemType:       "notification_channel",
					ProviderType:   "notification",
					Provider:       ch.Type,
					Name:           "Channel: " + ch.Name,
					Payload:        secretMap,
					ActorUserID:    h.auth.UserID(r),
				})
				if putErr != nil {
					return nil, huma.Error500InternalServerError("Could not secure channel configuration; retry the request")
				}
				ch.VaultItemID = meta.ID
			}
		} else if len(redactedKeys) == 0 && ch.VaultItemID > 0 {
			if vs := h.vault(); vs != nil {
				_ = vs.DeleteSecret(ctx, orgID, ch.VaultItemID)
			}
			ch.VaultItemID = 0
		}
	}
	if d.Enabled != nil {
		ch.Enabled = *d.Enabled
	}
	h.db.Save(&ch)
	meta := make(map[string]any)
	if d.Name != nil {
		meta["name"] = *d.Name
	}
	if d.Type != nil {
		meta["type"] = *d.Type
	}
	if d.Config != nil {
		meta["config"] = "[REDACTED]"
	}
	if d.Enabled != nil {
		meta["enabled"] = *d.Enabled
	}
	h.audit(r, "notification.update", "notification_channel", ch.ID, meta)
	out := ch
	out.Config = buildChannelConfigView(ctx, h.vault(), ch)
	return &UpdateNotificationChannelOutput{Body: out}, nil
}

type DeleteNotificationChannelInput struct {
	Ctx huma.Context `hidden:"true"`
	ID  uint         `path:"id"`
}

type DeleteNotificationChannelOutputBody struct {
	OK bool `json:"ok"`
}

type DeleteNotificationChannelOutput struct {
	Body DeleteNotificationChannelOutputBody
}

func (h *Handler) deleteNotificationChannel(ctx context.Context, input *DeleteNotificationChannelInput) (*DeleteNotificationChannelOutput, error) {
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
	if err := h.requireRole(r, authz.RoleAdmin); err != nil {
		return nil, err
	}
	var ch models.NotificationChannel
	if h.db.Where("id = ? AND owner_id = ?", input.ID, orgID).First(&ch).Error != nil {
		return nil, huma.Error404NotFound("Notification channel not found; verify the channel identifier and try again")
	}
	if res := h.db.Where("id = ? AND owner_id = ?", input.ID, orgID).Delete(&models.NotificationChannel{}); res.RowsAffected == 0 {
		return nil, huma.Error404NotFound("Notification channel not found; verify the channel identifier and try again")
	}
	if ch.VaultItemID > 0 {
		if vs := h.vault(); vs != nil {
			_ = vs.DeleteSecret(ctx, orgID, ch.VaultItemID)
		}
	}
	h.audit(r, "notification.delete", "notification_channel", input.ID, nil)
	out := &DeleteNotificationChannelOutput{}
	out.Body.OK = true
	return out, nil
}

type TestNotificationChannelInput struct {
	Ctx huma.Context `hidden:"true"`
	ID  uint         `path:"id"`
}

type TestNotificationChannelOutputBody struct {
	OK bool `json:"ok"`
}

type TestNotificationChannelOutput struct {
	Body TestNotificationChannelOutputBody
}

func (h *Handler) testNotificationChannel(ctx context.Context, input *TestNotificationChannelInput) (*TestNotificationChannelOutput, error) {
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
	if err := h.requireRole(r, authz.RoleAdmin); err != nil {
		return nil, err
	}
	var ch models.NotificationChannel
	if h.db.Where("id = ? AND owner_id = ?", input.ID, orgID).First(&ch).Error != nil {
		return nil, huma.Error404NotFound("Notification channel not found; verify the channel identifier and try again")
	}
	ctxTimeout, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if sp, ok := notification.DefaultRouter().GetChannel(ch.Type); ok {
		cfgMap, err := notification.ResolveChannelConfig(ctxTimeout, h.vault(), ch)
		if err != nil {
			return nil, huma.Error400BadRequest("Could not resolve stored channel configuration; re-enter the configuration")
		}
		if ch.Type == "email" {
			if emailVal, _ := cfgMap["email"].(string); strings.TrimSpace(emailVal) == "" {
				var u models.User
				if err := h.db.First(&u, h.auth.UserID(r)).Error; err == nil && u.Email != "" {
					cfgMap["email"] = u.Email
				}
			}
		}
		err = sp.Send(ctxTimeout, plugin.NotificationRecipient{
			UserID: strconv.FormatUint(uint64(h.auth.UserID(r)), 10),
			OrgID:  strconv.FormatUint(uint64(orgID), 10),
			Config: cfgMap,
		}, plugin.NotificationPayload{
			Title:     "🔔 Test notification from Octarq",
			Body:      "Your notification channel is configured correctly.",
			EventType: "test",
			Priority:  "normal",
		})
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &TestNotificationChannelOutput{}
		out.Body.OK = true
		return out, nil
	}

	return nil, huma.Error400BadRequest("Unsupported notification channel type " + ch.Type + "; choose an available channel type")
}
