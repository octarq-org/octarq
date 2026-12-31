package console

import (
	"context"

	"example.com/helpdesk-saas/web"
	"github.com/octarq-org/octarq/server/plugin"
)

type InfoInput struct{}

type InfoOutput struct {
	Name string `json:"name"`
}

type Plugin struct {
	AppTitle string
}

func (Plugin) Name() string { return "console" }

func (Plugin) Models() []any { return nil }

func (p Plugin) Describe() plugin.Info {
	title := p.AppTitle
	if title == "" {
		title = "Console"
	}
	return plugin.Info{
		Title:            title,
		Description:      "Reference application console and sample endpoint.",
		Category:         plugin.CategoryUtilities,
		EnabledByDefault: true,
	}
}

func (p Plugin) Mount(_ plugin.Mux, ctx *plugin.Context) {
	if ctx == nil {
		return
	}
	_ = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[InfoInput, InfoOutput]{
		Name:        "console_info",
		Summary:     "Application identity",
		Description: "Returns the reference application name.",
		Method:      "GET",
		Path:        "/api/console/info",
		RequireAuth: true,
		RiskLevel:   plugin.RiskLevelRead,
		ExposeMCP:   true,
		Handler: func(context.Context, InfoInput) (*InfoOutput, error) {
			title := p.AppTitle
			if title == "" {
				title = "Console"
			}
			return &InfoOutput{Name: title}, nil
		},
	})
	if ctx.HandleStatic != nil {
		ctx.HandleStatic("/app", webassets.Dist())
	}
}
