package api

import (
	"context"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

func TestFeatureActiveUsesOneSnapshotPerRequest(t *testing.T) {
	h, _, db := newTestHandlerWithInstance(t)
	h.SetPlugins([]plugin.Plugin{groupedPlugin{name: "demo", path: "/demo"}})

	ctx := plugin.WithCapabilityStore(context.Background())
	if h.FeatureActive(ctx, 1, "demo") {
		t.Fatal("a plugin without a setting and without a default must be inactive")
	}
	if err := db.Create(&models.PluginSetting{OrgID: 1, Plugin: "demo", Enabled: true}).Error; err != nil {
		t.Fatalf("enable the plugin in the database: %v", err)
	}
	if h.FeatureActive(ctx, 1, "demo") {
		t.Fatal("the same request must keep its first capability snapshot")
	}
	if !h.FeatureActive(plugin.WithCapabilityStore(context.Background()), 1, "demo") {
		t.Fatal("a new request must read the updated capability")
	}
}

func TestFeatureActiveKeepsCoreAlwaysOn(t *testing.T) {
	h, _, _ := newTestHandlerWithInstance(t)
	h.SetPlugins([]plugin.Plugin{corePlugin{}})
	ctx := plugin.WithCapabilityStore(context.Background())
	if !h.FeatureActive(ctx, 1, "licensing") {
		t.Fatal("a core plugin must stay active without a setting")
	}
}

func TestFeatureActiveWithoutStoreAndZeroOrg(t *testing.T) {
	h, _, db := newTestHandlerWithInstance(t)
	h.SetPlugins([]plugin.Plugin{groupedPlugin{name: "demo", path: "/demo"}})
	if h.FeatureActive(context.Background(), 0, "demo") {
		t.Fatal("org 0 must not activate a plugin")
	}
	if err := db.Create(&models.PluginSetting{OrgID: 1, Plugin: "demo", Enabled: true}).Error; err != nil {
		t.Fatalf("enable the plugin: %v", err)
	}
	if !h.FeatureActive(context.Background(), 1, "demo") {
		t.Fatal("a request without a capability store must read the database")
	}
	active := h.activePlugins(context.Background(), 1)
	if len(active) != 1 || active[0].Name() != "demo" {
		t.Fatalf("activePlugins = %v, want the enabled demo plugin", active)
	}
	if len(h.activePlugins(context.Background(), 0)) != 0 {
		t.Fatal("org 0 must have no active plugins")
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("unwrap the database: %v", err)
	}
	_ = sqlDB.Close()
	if h.FeatureActive(plugin.WithCapabilityStore(context.Background()), 1, "demo") {
		t.Fatal("a failed capability read must be fail-closed")
	}
}
