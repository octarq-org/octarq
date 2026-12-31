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

func TestPluginMigrationAcceptsThirdPartyPlugin(t *testing.T) {
	gdb := openVersionTestDB(t)
	var runs int
	p := fakeMigratorPlugin{name: "thirdparty", core: false, migrations: []plugin.Migration{
		migration("thirdparty/create", func(context.Context, *gorm.DB) error {
			runs++
			return nil
		}),
	}}
	applied, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p})
	if err != nil {
		t.Fatalf("ApplyPluginMigrations: %v", err)
	}
	if len(applied) != 1 || applied[0] != "thirdparty/create" || runs != 1 {
		t.Fatalf("applied %v runs %d, want thirdparty/create once", applied, runs)
	}
	again, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p})
	if err != nil || len(again) != 0 || runs != 1 {
		t.Fatalf("second run applied %v runs %d err %v, want no-op", again, runs, err)
	}
	var rows int64
	if err := gdb.Model(&models.PluginMigration{}).Where("scope = ? AND id = ?", "thirdparty", "thirdparty/create").Count(&rows).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("recorded rows = %d, want 1", rows)
	}
}

func TestPluginMigrationIrreversibleRequiresExplicitAllow(t *testing.T) {
	gdb := openVersionTestDB(t)
	var runs int
	irreversible := plugin.Migration{
		ID:           "alpha/drop-obsolete",
		Irreversible: true,
		Up: func(context.Context, *gorm.DB) error {
			runs++
			return nil
		},
	}
	p := fakeMigratorPlugin{name: "alpha", core: false, migrations: []plugin.Migration{noopMigration("alpha/create"), irreversible}}
	refused, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p})
	if err == nil || !strings.Contains(err.Error(), "alpha/drop-obsolete") || !strings.Contains(err.Error(), "--allow-irreversible") {
		t.Fatalf("want irreversible refusal naming migration and flag, got applied %v err %v", refused, err)
	}
	if runs != 0 {
		t.Fatalf("irreversible migration ran %d times without permission", runs)
	}
	var rows int64
	if err := gdb.Model(&models.PluginMigration{}).Count(&rows).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 0 {
		t.Fatalf("recorded rows = %d after refusal, want 0", rows)
	}
	applied, err := ApplyPluginMigrationsWithOptions(gdb, []plugin.Plugin{p}, ApplyPluginMigrationOptions{AllowIrreversible: true})
	if err != nil {
		t.Fatalf("ApplyPluginMigrationsWithOptions: %v", err)
	}
	if runs != 1 {
		t.Fatalf("irreversible migration ran %d times, want 1", runs)
	}
	if strings.Join(applied, ",") != "alpha/create,alpha/drop-obsolete" {
		t.Fatalf("applied %v, want both migrations in order", applied)
	}
}

func TestPluginMigrationPlanReportsAppliedPendingAndIrreversible(t *testing.T) {
	gdb := openVersionTestDB(t)
	appliedAt := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)
	p := fakeMigratorPlugin{name: "alpha", core: false, migrations: []plugin.Migration{
		noopMigration("alpha/create"),
		{ID: "alpha/drop-old", Irreversible: true, Up: func(context.Context, *gorm.DB) error { return nil }},
	}}
	if _, err := ApplyPluginMigrations(gdb, []plugin.Plugin{p}); err == nil {
		t.Fatal("expected irreversible refusal")
	}
	if err := gdb.Create(&models.PluginMigration{Scope: "alpha", ID: "alpha/create", AppliedAt: appliedAt}).Error; err != nil {
		t.Fatalf("seed applied row: %v", err)
	}
	plan, err := PluginMigrationPlan(gdb, []plugin.Plugin{p})
	if err != nil {
		t.Fatalf("PluginMigrationPlan: %v", err)
	}
	if len(plan) != 2 {
		t.Fatalf("plan %+v, want two entries", plan)
	}
	if !plan[0].Applied || plan[0].AppliedAt.UTC() != appliedAt || plan[0].Irreversible || plan[0].ID != "alpha/create" {
		t.Fatalf("first entry %+v, want applied alpha/create at %s", plan[0], appliedAt)
	}
	if plan[1].Applied || !plan[1].Irreversible || plan[1].ID != "alpha/drop-old" {
		t.Fatalf("second entry %+v, want pending irreversible alpha/drop-old", plan[1])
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
