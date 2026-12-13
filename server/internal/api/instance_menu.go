package api

import (
	"context"
	"sort"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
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
	r, _ := humago.Unwrap(input.Ctx)
	r, ok := h.auth.AuthenticateRequest(r)
	if !ok {
		return nil, huma.Error401Unauthorized("Authentication required; sign in to continue")
	}
	if !h.isInstanceAdmin(r) {
		return nil, huma.Error403Forbidden("Instance administrator role required; contact an instance administrator")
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
