package api

import (
	"context"
	"sort"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/plugin"
)

type ListInstanceMenusInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ListInstanceMenusInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListInstanceMenusOutput struct {
	Body []MenuItem
}

func (h *Handler) listInstanceMenus(ctx context.Context, input *ListInstanceMenusInput) (*ListInstanceMenusOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	if _, err := h.authenticateInstanceAdmin(input.Ctx); err != nil {
		return nil, err
	}

	menus := []MenuItem{}
	for _, p := range h.plugins {
		mp, ok := p.(plugin.InstanceMenuProvider)
		if !ok {
			continue
		}
		for _, m := range mp.InstanceMenus() {
			routeKey := ""
			if !m.External {
				routeKey = plugin.RouteKey(m.Path)
			}
			menus = append(menus, MenuItem{
				ID:       m.ID,
				Label:    m.Label,
				Path:     m.Path,
				RouteKey: routeKey,
				Icon:     m.Icon,
				Category: m.Category,
				Order:    m.Order,
			})
		}
	}
	sort.SliceStable(menus, func(i, j int) bool {
		if menus[i].Order != menus[j].Order {
			return menus[i].Order < menus[j].Order
		}
		return menus[i].ID < menus[j].ID
	})

	return &ListInstanceMenusOutput{Body: menus}, nil
}
