package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/auth"
	"github.com/octarq-org/octarq/server/internal/crypto"
	"github.com/octarq-org/octarq/server/internal/geo"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

type dummyPlugin struct{}

func (d dummyPlugin) Name() string                      { return "dummy" }
func (d dummyPlugin) Models() []any                     { return nil }
func (d dummyPlugin) Mount(plugin.Mux, *plugin.Context) {}

var _ plugin.Plugin = dummyPlugin{}

func TestOverviewPluginAbsent(t *testing.T) {
	cfg := &config.Config{AdminUser: "admin", AdminPassword: "pw", SecretKey: "secret"}

	gdb := newTestDB(t)

	cipher := crypto.New(cfg.SecretKey)
	must(t, cipher.EnableEnvelope(apiEnvStore{gdb}))
	authMgr := auth.New(cfg, cipher).WithDB(gdb)
	geoResolver, _ := geo.Open("")
	taskQueue := testQueue()

	handler := New(cfg, gdb, cipher, authMgr, geoResolver, taskQueue)
	handler.SetPlugins([]plugin.Plugin{dummyPlugin{}})
	reg := plugin.NewRegistry()
	handler.SetServiceLookup(reg.Lookup)

	srv := handler.Routes()

	cookies := loginCookies(t, srv)

	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	addCookies(req, cookies)
	rec := serve(srv, req)

	requireStatus(t, rec, http.StatusOK)

	var res map[string]any
	must(t, json.Unmarshal(rec.Body.Bytes(), &res))

	for _, absentKey := range []string{"mailboxes", "emails", "domains", "links", "includeBot"} {
		if _, exists := res[absentKey]; exists {
			t.Errorf("expected absent key %q when plugins are not mounted", absentKey)
		}
	}

	if _, exists := res["tokens"]; !exists {
		t.Errorf("expected core key 'tokens' to be present")
	}
}

type linksPlugin struct{ dummyPlugin }

func (l linksPlugin) Name() string { return "links" }

func TestOverviewPluginDisabled(t *testing.T) {
	cfg := &config.Config{AdminUser: "admin", AdminPassword: "pw", SecretKey: "secret"}

	gdb := newTestDB(t)

	cipher := crypto.New(cfg.SecretKey)
	must(t, cipher.EnableEnvelope(apiEnvStore{gdb}))
	authMgr := auth.New(cfg, cipher).WithDB(gdb)
	geoResolver, _ := geo.Open("")
	taskQueue := testQueue()

	handler := New(cfg, gdb, cipher, authMgr, geoResolver, taskQueue)
	lp := linksPlugin{}
	handler.SetPlugins([]plugin.Plugin{lp})
	reg := plugin.NewRegistry()
	reg.Provide("links.overview", func(orgID uint) map[string]any {
		return map[string]any{
			"links":       10,
			"topLinks":    []any{},
			"series":      []any{},
			"totalClicks": 100,
		}
	})
	handler.SetServiceLookup(reg.Lookup)

	srv := handler.Routes()
	cookies := loginCookies(t, srv)

	must(t, gdb.Create(&models.PluginSetting{OrgID: 1, Plugin: "links", Enabled: false}).Error)

	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	addCookies(req, cookies)
	rec := serve(srv, req)

	requireStatus(t, rec, http.StatusOK)

	var res map[string]any
	must(t, json.Unmarshal(rec.Body.Bytes(), &res))

	for _, disabledKey := range []string{"links", "topLinks", "series", "totalClicks"} {
		if _, exists := res[disabledKey]; exists {
			t.Errorf("expected key %q to be absent when links plugin is disabled", disabledKey)
		}
	}
}
