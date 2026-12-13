package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/plugin"
)

type instancePluginOut struct {
	Name             string   `json:"name"`
	FeatureKey       string   `json:"featureKey"`
	Title            string   `json:"title"`
	Category         string   `json:"category"`
	Core             bool     `json:"core"`
	EnabledByDefault bool     `json:"enabledByDefault"`
	Requires         []string `json:"requires"`
	HasUI            bool     `json:"hasUI"`
}

type ListInstancePluginsInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ListInstancePluginsInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListInstancePluginsOutput struct {
	Body []instancePluginOut
}

func (h *Handler) listInstancePlugins(ctx context.Context, input *ListInstancePluginsInput) (*ListInstancePluginsOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	if _, err := h.authenticateInstanceAdmin(input.Ctx); err != nil {
		return nil, err
	}

	var out []instancePluginOut
	for _, p := range h.plugins {
		info := plugin.Describe(p)

		cat := info.Category
		if cat != "" && !plugin.ValidCategories[cat] {
			cat = plugin.CategoryUtilities
		}
		if cat == "" {
			cat = plugin.CategoryUtilities
		}

		_, hasUI := p.(plugin.MenuProvider)

		reqs := info.Requires
		if reqs == nil {
			reqs = []string{}
		}

		key := plugin.FeatureKey(p)
		out = append(out, instancePluginOut{
			Name:             p.Name(),
			FeatureKey:       key,
			Title:            info.Title,
			Category:         cat,
			Core:             plugin.FeatureIsCore(h.plugins, key),
			EnabledByDefault: h.FeatureDefaultEnabled(key),
			Requires:         reqs,
			HasUI:            hasUI,
		})
	}

	return &ListInstancePluginsOutput{Body: out}, nil
}
