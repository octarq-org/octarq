package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

type appMigratorPlugin struct {
	name       string
	core       bool
	migrations []plugin.Migration
}

func (p *appMigratorPlugin) Name() string                      { return p.name }
func (p *appMigratorPlugin) Models() []any                     { return nil }
func (p *appMigratorPlugin) Mount(plugin.Mux, *plugin.Context) {}
func (p *appMigratorPlugin) Describe() plugin.Info             { return plugin.Info{Title: p.name, Core: p.core} }
func (p *appMigratorPlugin) Migrations() []plugin.Migration    { return p.migrations }

func appNoopMigration(id string) plugin.Migration {
	return plugin.Migration{ID: id, Up: func(context.Context, *gorm.DB) error { return nil }}
}

func TestRunAppliesPluginMigrations(t *testing.T) {
	a, _ := bootCompositionApp(t, true)
	var runs int
	a.Use(&appMigratorPlugin{
		name: "migrator",
		core: true,
		migrations: []plugin.Migration{
			{ID: "migrator/first", Up: func(context.Context, *gorm.DB) error {
				runs++
				return nil
			}},
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.Run(ctx); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if runs != 1 {
		t.Fatalf("plugin migration ran %d times, want 1", runs)
	}
	var rows int64
	if err := a.gdb.Model(&models.PluginMigration{}).
		Where("scope = ? AND id = ?", "migrator", "migrator/first").Count(&rows).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("recorded rows = %d, want 1", rows)
	}
}

func TestStartupRejectsDuplicatePluginMigrationIDs(t *testing.T) {
	a := bootApp(t)
	a.plugins = []plugin.Plugin{
		&appMigratorPlugin{name: "dupe", core: true, migrations: []plugin.Migration{appNoopMigration("dupe/schema")}},
		&appMigratorPlugin{name: "dupe", core: true, migrations: []plugin.Migration{appNoopMigration("dupe/schema")}},
	}

	err := a.prepareMigrationAndCipher()
	if err == nil || !strings.Contains(err.Error(), "migration") {
		t.Fatalf("want a duplicate migration error, got %v", err)
	}
}

func TestStartupAppliesThirdPartyMigrator(t *testing.T) {
	a := bootApp(t)
	var runs int
	a.plugins = []plugin.Plugin{
		&appMigratorPlugin{name: "thirdparty", core: false, migrations: []plugin.Migration{{
			ID: "thirdparty/add-note",
			Up: func(context.Context, *gorm.DB) error {
				runs++
				return nil
			},
		}}},
	}

	if err := a.prepareMigrationAndCipher(); err != nil {
		t.Fatalf("prepareMigrationAndCipher: %v", err)
	}
	if runs != 1 {
		t.Fatalf("third-party migration ran %d times, want 1", runs)
	}
	var rows int64
	if err := a.gdb.Model(&models.PluginMigration{}).Where("id = ?", "thirdparty/add-note").Count(&rows).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("recorded rows = %d, want 1", rows)
	}
}

func TestPendingPluginMigrationTriggersBackup(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OCTARQ_STORAGE_DIR", filepath.Join(root, "storage"))
	a := bootApp(t)
	if err := a.prepareMigrationAndCipher(); err != nil {
		t.Fatalf("first prepare: %v", err)
	}

	a.plugins = []plugin.Plugin{
		&appMigratorPlugin{name: "late", core: true, migrations: []plugin.Migration{appNoopMigration("late/first")}},
	}
	if err := a.prepareMigrationAndCipher(); err != nil {
		t.Fatalf("second prepare: %v", err)
	}

	entries, err := os.ReadDir(filepath.Join(root, "backups"))
	if err != nil {
		t.Fatalf("read backup dir: %v", err)
	}
	var found int
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "octarq-premigrate-") {
			found++
		}
	}
	if found != 1 {
		t.Fatalf("want one pre-migration backup, found %d in %v", found, entries)
	}

	var rows int64
	if err := a.gdb.Model(&models.PluginMigration{}).Where("id = ?", "late/first").Count(&rows).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("recorded rows = %d, want 1", rows)
	}
}

func TestRunStopsWhenAPluginMigrationFails(t *testing.T) {
	a, _ := bootCompositionApp(t, true)
	a.Use(&appMigratorPlugin{
		name: "broken",
		core: true,
		migrations: []plugin.Migration{{
			ID: "broken/schema",
			Up: func(context.Context, *gorm.DB) error {
				return errors.New("migration failed")
			},
		}},
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.Run(ctx); err == nil {
		t.Fatal("Run must fail when a plugin migration fails")
	}
}

func TestPrepareFailsWhenTheSchemaVersionIsUnreadable(t *testing.T) {
	a := bootApp(t)
	if err := a.gdb.Exec("CREATE TABLE schema_migrations (bogus TEXT)").Error; err != nil {
		t.Fatalf("create a broken version table: %v", err)
	}
	if err := a.prepareMigrationAndCipher(); err == nil {
		t.Fatal("prepareMigrationAndCipher must fail when the version cannot be read")
	}
}

func TestPrepareFailsWhenAutoMigrateCannotRun(t *testing.T) {
	a := bootApp(t)
	sqlDB, err := a.gdb.DB()
	if err != nil {
		t.Fatalf("unwrap db: %v", err)
	}
	_ = sqlDB.Close()
	if err := a.prepareMigrationAndCipher(); err == nil {
		t.Fatal("prepareMigrationAndCipher must fail on a closed database")
	}
}

func TestBackupBeforeMigrationFailsWhenTheDirectoryIsAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("write the blocking file: %v", err)
	}
	a := &App{cfg: &config.Config{StorageDir: filepath.Join(file, "data")}}
	if _, err := a.backupBeforeMigration(); err == nil {
		t.Fatal("backupBeforeMigration must fail when the backup directory cannot be created")
	}
}

func TestBackupBeforeMigrationFailsWhenTheDriverIsUnknown(t *testing.T) {
	a := &App{cfg: &config.Config{StorageDir: filepath.Join(t.TempDir(), "data"), DBDriver: "unknown"}}
	if _, err := a.backupBeforeMigration(); err == nil {
		t.Fatal("backupBeforeMigration must fail for an unsupported driver")
	}
}

func TestStartupRefusesIrreversiblePluginMigrationBeforeSchemaWrites(t *testing.T) {
	a := bootApp(t)
	var runs int
	a.plugins = []plugin.Plugin{
		&appMigratorPlugin{name: "thirdparty", core: false, migrations: []plugin.Migration{{
			ID:           "thirdparty/drop-legacy",
			Irreversible: true,
			Up: func(context.Context, *gorm.DB) error {
				runs++
				return nil
			},
		}}},
	}

	err := a.prepareMigrationAndCipher()
	if err == nil || !strings.Contains(err.Error(), "thirdparty/drop-legacy") || !strings.Contains(err.Error(), "--allow-irreversible") {
		t.Fatalf("want irreversible startup refusal, got %v", err)
	}
	if runs != 0 {
		t.Fatalf("irreversible migration ran %d times during startup, want 0", runs)
	}
	if a.gdb.Migrator().HasTable(&models.User{}) || a.gdb.Migrator().HasTable(&models.PluginMigration{}) {
		t.Fatal("refused startup mutated the database schema")
	}
}
