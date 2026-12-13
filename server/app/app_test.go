package app

import (
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

func TestSettingsStore(t *testing.T) {
	t.Parallel()

	db := openTestDB(t, &models.Setting{})

	store := settingsStore{db: db}

	_, ok := store.Get("key1")
	if ok {
		t.Error("expected false for missing key")
	}

	if err := store.Set("key1", "val1"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, ok := store.Get("key1")
	if !ok || val != "val1" {
		t.Errorf("Get expected val1, got %q, ok=%v", val, ok)
	}

	if err := store.Set("key1", "val2"); err != nil {
		t.Fatalf("Set update failed: %v", err)
	}
	val, _ = store.Get("key1")
	if val != "val2" {
		t.Errorf("Get after update expected val2, got %q", val)
	}
}

type testDummyPlugin struct {
	name   string
	models []any
}

func (p testDummyPlugin) Name() string                      { return p.name }
func (p testDummyPlugin) Describe() plugin.Info             { return plugin.Info{Title: p.name} }
func (p testDummyPlugin) Models() []any                     { return p.models }
func (p testDummyPlugin) Menus() []plugin.MenuItem          { return nil }
func (p testDummyPlugin) Actions() []plugin.Action          { return nil }
func (p testDummyPlugin) Mount(plugin.Mux, *plugin.Context) {}

type customModelA struct {
	ID uint `gorm:"primaryKey"`
}

func (customModelA) TableName() string { return "custom_table" }

type customModelB struct {
	ID uint `gorm:"primaryKey"`
}

func (customModelB) TableName() string { return "custom_table" }

type trustProxyPlugin struct {
	name        string
	serviceName string
	got         bool
}

func (p *trustProxyPlugin) Name() string             { return p.name }
func (p *trustProxyPlugin) Describe() plugin.Info    { return plugin.Info{Title: p.name} }
func (p *trustProxyPlugin) Models() []any            { return nil }
func (p *trustProxyPlugin) Menus() []plugin.MenuItem { return nil }
func (p *trustProxyPlugin) Actions() []plugin.Action { return nil }
func (p *trustProxyPlugin) Mount(mux plugin.Mux, ctx *plugin.Context) {
	if ctx.Provide != nil {
		ctx.Provide(p.serviceName, func(v bool) {
			p.got = v
		})
	}
}

func TestTrustProxyWiring(t *testing.T) {
	linksP := &trustProxyPlugin{name: "links", serviceName: "links.trust_proxy"}
	dnsP := &trustProxyPlugin{name: "dns", serviceName: "dns.trust_proxy"}

	services := plugin.NewRegistry()
	pctx := &plugin.Context{
		Provide: services.Provide,
		Lookup:  services.Lookup,
	}

	linksP.Mount(nil, pctx)
	dnsP.Mount(nil, pctx)

	cfgTrustProxy := true
	if fn, ok := plugin.LookupServiceAs[func(bool)](services.Lookup, "links.trust_proxy"); ok {
		fn(cfgTrustProxy)
	}
	if fn, ok := plugin.LookupServiceAs[func(bool)](services.Lookup, "dns.trust_proxy"); ok {
		fn(cfgTrustProxy)
	}

	if !linksP.got {
		t.Errorf("links plugin did not receive TrustProxy setting")
	}
	if !dnsP.got {
		t.Errorf("dns plugin did not receive TrustProxy setting")
	}
}
