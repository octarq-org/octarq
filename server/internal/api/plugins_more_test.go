package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

type depPluginA struct{}

func (depPluginA) Name() string                      { return "pluginA" }
func (depPluginA) Models() []any                     { return nil }
func (depPluginA) Init(*plugin.Context) error        { return nil }
func (depPluginA) Mount(plugin.Mux, *plugin.Context) {}
func (depPluginA) Describe() plugin.Info {
	return plugin.Info{
		Title:            "Plugin A",
		Category:         plugin.CategoryUtilities,
		EnabledByDefault: true,
	}
}

type depPluginB struct{}

func (depPluginB) Name() string                      { return "pluginB" }
func (depPluginB) Models() []any                     { return nil }
func (depPluginB) Init(*plugin.Context) error        { return nil }
func (depPluginB) Mount(plugin.Mux, *plugin.Context) {}
func (depPluginB) Describe() plugin.Info {
	return plugin.Info{
		Title:            "Plugin B",
		Category:         plugin.CategoryUtilities,
		EnabledByDefault: true,
		Requires:         []string{"pluginA"},
	}
}

func TestPluginsMore(t *testing.T) {
	h, srv, db := newTestHandlerRaw(t)
	adminCookies := loginCookies(t, srv)

	memberUser := models.User{Email: "plugmember@example.com"}
	db.Create(&memberUser)
	db.Create(&models.OrgMember{OrgID: 1, UserID: memberUser.ID, Role: "member"})
	memberCookies := sessionCookies(t, memberUser.ID, 1)

	rec := do(srv, "GET", "/api/instance/plugins", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/instance/plugins", memberCookies, "")
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "GET", "/api/instance/plugins", adminCookies, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "PUT", "/api/plugins/nonexistent-feature", adminCookies, `{"enabled":true}`)
	requireStatus(t, rec, http.StatusNotFound)

	depErr := &dependencyConflictError{
		Feature:    "dns",
		Dependents: []string{"mail", "links"},
	}
	if depErr.GetStatus() != http.StatusConflict {
		t.Errorf("depErr status = %d, want 409", depErr.GetStatus())
	}
	if depErr.Error() != "dns is required by mail, links" {
		t.Errorf("depErr error = %q", depErr.Error())
	}
	b, err := json.Marshal(depErr)
	if err != nil || len(b) == 0 {
		t.Errorf("depErr marshal error: %v", err)
	}

	h.plugins = []plugin.Plugin{depPluginA{}, depPluginB{}}
	rec = do(srv, "PUT", "/api/plugins/pluginA", adminCookies, `{"enabled":false}`)
	requireStatus(t, rec, http.StatusConflict)

	rec = do(srv, "PUT", "/api/plugins/pluginB", adminCookies, `{"enabled":false}`)
	requireStatus(t, rec, http.StatusOK)
	rec = do(srv, "PUT", "/api/plugins/pluginA", adminCookies, `{"enabled":false}`)
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "PUT", "/api/plugins/pluginB", adminCookies, `{"enabled":true}`)
	requireStatus(t, rec, http.StatusOK)

	ctx := context.Background()
	if _, err := h.listPlugins(ctx, &ListPluginsInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in listPlugins")
	}
	if _, err := h.updatePlugin(ctx, &UpdatePluginInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in updatePlugin")
	}
	if _, err := h.listInstancePlugins(ctx, &ListInstancePluginsInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in listInstancePlugins")
	}
}
