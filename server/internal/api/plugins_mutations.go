package api

import (
	"context"
	"sort"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/internal/authz"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UpdatePluginInputBody struct {
	Enabled bool `json:"enabled"`
}

type UpdatePluginInput struct {
	Ctx  huma.Context `hidden:"true"`
	Name string       `path:"name"`
	Body UpdatePluginInputBody
}

type UpdatePluginOutputBody struct {
	OK bool `json:"ok"`
}

type UpdatePluginOutput struct {
	Body UpdatePluginOutputBody
}

func (h *Handler) updatePlugin(ctx context.Context, input *UpdatePluginInput) (*UpdatePluginOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	r, _ := humago.Unwrap(input.Ctx)
	r, ok := h.auth.AuthenticateRequest(r)
	if !ok {
		return nil, huma.Error401Unauthorized("Authentication required; sign in to continue")
	}
	if err := h.requireRole(r, authz.RoleAdmin); err != nil {
		return nil, huma.Error403Forbidden("Workspace owner or administrator role required; contact a workspace administrator")
	}
	key := input.Name
	known := false
	if !plugin.FeatureIsCore(h.plugins, key) {
		for _, p := range h.plugins {
			if plugin.FeatureKey(p) == key {
				known = true
				break
			}
		}
	}
	if !known {
		return nil, huma.Error404NotFound("Feature not found; verify the feature name and try again")
	}

	orgID, err := h.requireOrg(r)
	if err != nil {
		return nil, err
	}

	_, requires := h.getFeatureDeps()
	var rows []models.PluginSetting
	h.db.Where("org_id = ?", orgID).Find(&rows)
	enabledMap := make(map[string]bool)
	for _, p := range h.plugins {
		enabledMap[plugin.FeatureKey(p)] = h.FeatureDefaultEnabled(plugin.FeatureKey(p))
	}
	for _, row := range rows {
		enabledMap[row.Plugin] = row.Enabled
	}

	if !input.Body.Enabled {
		var dependents []string
		for dependent, reqs := range requires {
			if enabledMap[dependent] {
				for _, req := range reqs {
					if req == key {
						dependents = append(dependents, dependent)
						break
					}
				}
			}
		}
		if len(dependents) > 0 {
			sort.Strings(dependents)
			return nil, &dependencyConflictError{Feature: key, Dependents: dependents}
		}

		ps := models.PluginSetting{OrgID: orgID, Plugin: key, Enabled: false, UpdatedAt: time.Now()}
		if err := h.db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "org_id"}, {Name: "plugin"}},
			DoUpdates: clause.AssignmentColumns([]string{"enabled", "updated_at"}),
		}).Create(&ps).Error; err != nil {
			return nil, huma.Error500InternalServerError("Could not save feature configuration; retry the request")
		}
		h.audit(r, "plugin.toggle", "plugin", 0, map[string]any{"feature": key, "enabled": false})
	} else {
		err := h.db.Transaction(func(tx *gorm.DB) error {
			visited := make(map[string]bool)
			var enableRecursive func(string) error
			enableRecursive = func(fKey string) error {
				if visited[fKey] {
					return nil
				}
				visited[fKey] = true
				for _, req := range requires[fKey] {
					if err := enableRecursive(req); err != nil {
						return err
					}
				}
				if !enabledMap[fKey] || fKey == key {
					ps := models.PluginSetting{OrgID: orgID, Plugin: fKey, Enabled: true, UpdatedAt: time.Now()}
					if err := tx.Clauses(clause.OnConflict{
						Columns:   []clause.Column{{Name: "org_id"}, {Name: "plugin"}},
						DoUpdates: clause.AssignmentColumns([]string{"enabled", "updated_at"}),
					}).Create(&ps).Error; err != nil {
						return err
					}
					enabledMap[fKey] = true
					auditProps := map[string]any{"feature": fKey, "enabled": true}
					if fKey != key {
						auditProps["cascade"] = true
					}
					h.audit(r, "plugin.toggle", "plugin", 0, auditProps)
				}
				return nil
			}
			return enableRecursive(key)
		})
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not save feature configuration; retry the request")
		}
	}

	out := &UpdatePluginOutput{}
	out.Body.OK = true
	return out, nil
}
