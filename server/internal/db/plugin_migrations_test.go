package db

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type fakeMigratorPlugin struct {
	name       string
	core       bool
	migrations []plugin.Migration
}

func (p fakeMigratorPlugin) Name() string                      { return p.name }
func (p fakeMigratorPlugin) Models() []any                     { return nil }
func (p fakeMigratorPlugin) Mount(plugin.Mux, *plugin.Context) {}
func (p fakeMigratorPlugin) Describe() plugin.Info             { return plugin.Info{Title: p.name, Core: p.core} }
func (p fakeMigratorPlugin) Migrations() []plugin.Migration    { return p.migrations }

func migration(id string, up func(context.Context, *gorm.DB) error) plugin.Migration {
	return plugin.Migration{ID: id, Up: up}
}

func noopMigration(id string) plugin.Migration {
	return migration(id, func(context.Context, *gorm.DB) error { return nil })
}

func TestPluginMigrationsApplyOnce(t *testing.T) {
	gdb := openVersionTestDB(t)
	var runs int
	p := fakeMigratorPlugin{
		name: "alpha",
		core: true,
		migrations: []plugin.Migration{
			migration("alpha/create-widgets", func(context.Context, *gorm.DB) error {
				runs++
				return nil
			}),
		},
	}

	applied, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p})
	if err != nil {
		t.Fatalf("ApplyPluginMigrations: %v", err)
	}
	if len(applied) != 1 || applied[0] != "alpha/create-widgets" {
		t.Fatalf("applied %v, want [alpha/create-widgets]", applied)
	}
	if runs != 1 {
		t.Fatalf("migration ran %d times, want 1", runs)
	}

	again, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p})
	if err != nil {
		t.Fatalf("second ApplyPluginMigrations: %v", err)
	}
	if len(again) != 0 || runs != 1 {
		t.Fatalf("second boot applied %v and ran %d times, want a no-op", again, runs)
	}

	var rows int64
	if err := gdb.Model(&models.PluginMigration{}).Where("scope = ?", "alpha").Count(&rows).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("recorded rows = %d, want 1", rows)
	}
}

func TestPluginMigrationsRunInRegistrationOrder(t *testing.T) {
	gdb := openVersionTestDB(t)
	var order []string
	record := func(id string) func(context.Context, *gorm.DB) error {
		return func(context.Context, *gorm.DB) error {
			order = append(order, id)
			return nil
		}
	}
	first := fakeMigratorPlugin{name: "first", core: true, migrations: []plugin.Migration{
		migration("first/one", record("first/one")),
		migration("first/two", record("first/two")),
	}}
	second := fakeMigratorPlugin{name: "second", core: true, migrations: []plugin.Migration{
		migration("second/one", record("second/one")),
	}}

	if _, err := ApplyPluginMigrations(gdb, []plugin.Plugin{first, second}); err != nil {
		t.Fatalf("ApplyPluginMigrations: %v", err)
	}
	if strings.Join(order, ",") != "first/one,first/two,second/one" {
		t.Fatalf("order %v", order)
	}
}

func TestPluginMigrationUnknownAppliedIDFails(t *testing.T) {
	gdb := openVersionTestDB(t)
	if err := gdb.Create(&models.PluginMigration{Scope: "alpha", ID: "alpha/removed", AppliedAt: time.Now()}).Error; err != nil {
		t.Fatalf("seed row: %v", err)
	}
	p := fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{noopMigration("alpha/create")}}

	_, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p})
	if err == nil {
		t.Fatal("expected a conflict error")
	}
	for _, want := range []string{"alpha", "alpha/removed", "this build does not declare"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q must mention %q", err, want)
		}
	}
}

func TestPluginMigrationAbsentPluginRowIsIgnored(t *testing.T) {
	gdb := openVersionTestDB(t)
	if err := gdb.Create(&models.PluginMigration{Scope: "gone", ID: "gone/legacy", AppliedAt: time.Now()}).Error; err != nil {
		t.Fatalf("seed row: %v", err)
	}
	p := fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{noopMigration("alpha/create")}}

	applied, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p})
	if err != nil {
		t.Fatalf("absent plugin rows must be ignored, got %v", err)
	}
	if len(applied) != 1 || applied[0] != "alpha/create" {
		t.Fatalf("applied %v, want [alpha/create]", applied)
	}
}

func TestPluginMigrationRejectsDuplicateIDs(t *testing.T) {
	gdb := openVersionTestDB(t)

	t.Run("same plugin twice", func(t *testing.T) {
		p := fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{
			noopMigration("alpha/same"),
			noopMigration("alpha/same"),
		}}
		if _, err := PendingPluginMigrations(gdb, []plugin.Plugin{p}); err == nil || !strings.Contains(err.Error(), "twice") {
			t.Fatalf("want a duplicate error, got %v", err)
		}
	})

	t.Run("two plugins with the same full ID", func(t *testing.T) {
		one := fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{noopMigration("alpha/same")}}
		two := fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{noopMigration("alpha/same")}}
		err := func() error {
			_, err := PendingPluginMigrations(gdb, []plugin.Plugin{one, two})
			return err
		}()
		if err == nil || !strings.Contains(err.Error(), "both declare") {
			t.Fatalf("want a cross-plugin duplicate error, got %v", err)
		}
	})
}

func TestPluginMigrationRequiresCorePlugin(t *testing.T) {
	gdb := openVersionTestDB(t)
	p := fakeMigratorPlugin{name: "thirdparty", core: false, migrations: []plugin.Migration{noopMigration("thirdparty/x")}}
	if _, err := PendingPluginMigrations(gdb, []plugin.Plugin{p}); err == nil || !strings.Contains(err.Error(), "only core plugins") {
		t.Fatalf("want a core-only error, got %v", err)
	}
}

func TestPluginMigrationRejectsInvalidIDs(t *testing.T) {
	gdb := openVersionTestDB(t)
	cases := map[string]plugin.Plugin{
		"uppercase slug": fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{noopMigration("alpha/Bad")}},
		"wrong prefix":   fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{noopMigration("beta/x")}},
		"empty slug":     fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{noopMigration("alpha/")}},
		"bad plugin name": fakeMigratorPlugin{name: "Alpha", core: true, migrations: []plugin.Migration{
			migration("Alpha/x", func(context.Context, *gorm.DB) error { return nil }),
		}},
		"missing Up": fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{{ID: "alpha/x"}}},
	}
	for name, p := range cases {
		if _, err := PendingPluginMigrations(gdb, []plugin.Plugin{p}); err == nil {
			t.Errorf("%s: expected an error, got nil", name)
		}
	}
}

func TestPluginMigrationFailureRollsBack(t *testing.T) {
	gdb := openVersionTestDB(t)
	boom := errors.New("boom")
	p := fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{
		migration("alpha/boom", func(context.Context, *gorm.DB) error { return boom }),
	}}

	applied, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p})
	if !errors.Is(err, boom) {
		t.Fatalf("want boom, got %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("applied %v after a failure, want none", applied)
	}
	var rows int64
	if err := gdb.Model(&models.PluginMigration{}).Count(&rows).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 0 {
		t.Fatalf("recorded rows = %d after a failed migration, want 0", rows)
	}
}

func TestPendingPluginMigrationsWithoutTableReturnsDeclarations(t *testing.T) {
	gdb, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	p := fakeMigratorPlugin{name: "alpha", core: true, migrations: []plugin.Migration{noopMigration("alpha/create")}}

	pending, err := PendingPluginMigrations(gdb, []plugin.Plugin{p})
	if err != nil {
		t.Fatalf("PendingPluginMigrations: %v", err)
	}
	if len(pending) != 1 || pending[0].Migration.ID != "alpha/create" {
		t.Fatalf("pending %v, want [alpha/create]", pending)
	}
}
