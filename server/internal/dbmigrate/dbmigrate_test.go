package dbmigrate

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type testMigrationPlugin struct {
	name       string
	core       bool
	migrations []plugin.Migration
}

func (p *testMigrationPlugin) Name() string                      { return p.name }
func (p *testMigrationPlugin) Models() []any                     { return nil }
func (p *testMigrationPlugin) Mount(plugin.Mux, *plugin.Context) {}
func (p *testMigrationPlugin) Describe() plugin.Info             { return plugin.Info{Title: p.name, Core: p.core} }
func (p *testMigrationPlugin) Migrations() []plugin.Migration    { return p.migrations }

func configureMigrateTest(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	dbPath := filepath.Join(root, "app.db")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", dbPath)
	t.Setenv("OCTARQ_STORAGE_DIR", filepath.Join(root, "storage"))
	t.Setenv("OCTARQ_SECRET_KEY", "boot-mcp-secret-key-32-bytes-long!!")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "p07-verify-admin-password")
	return root, dbPath
}

func runMigrateCommand(t *testing.T, args []string, plugins []plugin.Plugin) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, plugins, &out, &errb)
	return code, out.String(), errb.String()
}

func inspectDB(t *testing.T, dbPath string) *gorm.DB {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open inspect db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return gdb
}

func backupFiles(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, "backups"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("read backups: %v", err)
	}
	var names []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "octarq-premigrate-") {
			names = append(names, entry.Name())
		}
	}
	return names
}

func TestMigrateStatusReportsSchemaAndPluginStates(t *testing.T) {
	_, dbPath := configureMigrateTest(t)
	p := &testMigrationPlugin{name: "thirdparty", migrations: []plugin.Migration{
		{ID: "thirdparty/create", Up: func(context.Context, *gorm.DB) error { return nil }},
		{ID: "thirdparty/drop-old", Irreversible: true, Up: func(context.Context, *gorm.DB) error { return nil }},
	}}
	code, out, errOut := runMigrateCommand(t, []string{"migrate", "status"}, []plugin.Plugin{p})
	if code != 0 {
		t.Fatalf("status exit = %d stderr=%q", code, errOut)
	}
	for _, want := range []string{
		"schema version: 0 -> 2 (upgrade pending)",
		"plugin migrations:",
		"  pending  thirdparty/create",
		"  pending  thirdparty/drop-old [irreversible]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status output missing %q:\n%s", want, out)
		}
	}
	gdb := inspectDB(t, dbPath)
	if gdb.Migrator().HasTable(&models.PluginMigration{}) {
		t.Fatalf("status must not create migration tables")
	}
}

func TestMigrateUpDryRunMakesNoDatabaseOrBackupWrites(t *testing.T) {
	root, dbPath := configureMigrateTest(t)
	var runs int
	p := &testMigrationPlugin{name: "thirdparty", migrations: []plugin.Migration{
		{ID: "thirdparty/create", Up: func(context.Context, *gorm.DB) error { runs++; return nil }},
		{ID: "thirdparty/drop-old", Irreversible: true, Up: func(context.Context, *gorm.DB) error { runs++; return nil }},
	}}
	code, out, errOut := runMigrateCommand(t, []string{"migrate", "up", "--dry-run"}, []plugin.Plugin{p})
	if code != 0 {
		t.Fatalf("dry-run exit = %d stderr=%q", code, errOut)
	}
	for _, want := range []string{
		"dry run: no changes applied",
		"would apply schema upgrade: 0 -> 2",
		"would apply thirdparty/create",
		"would apply thirdparty/drop-old [irreversible]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("dry-run output missing %q:\n%s", want, out)
		}
	}
	if runs != 0 {
		t.Fatalf("dry-run ran %d migrations, want 0", runs)
	}
	if backups := backupFiles(t, root); len(backups) != 0 {
		t.Fatalf("dry-run created backups %v", backups)
	}
	gdb := inspectDB(t, dbPath)
	if gdb.Migrator().HasTable(&models.PluginMigration{}) || gdb.Migrator().HasTable(&models.User{}) {
		t.Fatalf("dry-run created database tables")
	}
}

func TestMigrateUpRefusesIrreversibleWithoutPermission(t *testing.T) {
	root, dbPath := configureMigrateTest(t)
	var runs int
	p := &testMigrationPlugin{name: "thirdparty", migrations: []plugin.Migration{
		{ID: "thirdparty/create", Up: func(context.Context, *gorm.DB) error { runs++; return nil }},
		{ID: "thirdparty/drop-old", Irreversible: true, Up: func(context.Context, *gorm.DB) error { runs++; return nil }},
	}}
	code, _, errOut := runMigrateCommand(t, []string{"migrate", "up"}, []plugin.Plugin{p})
	if code == 0 {
		t.Fatal("up without --allow-irreversible must fail")
	}
	for _, want := range []string{"thirdparty/drop-old", "--allow-irreversible"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr missing %q: %q", want, errOut)
		}
	}
	if runs != 0 {
		t.Fatalf("refused up ran %d migrations, want 0", runs)
	}
	if backups := backupFiles(t, root); len(backups) != 0 {
		t.Fatalf("refused up created backups %v", backups)
	}
	gdb := inspectDB(t, dbPath)
	if gdb.Migrator().HasTable(&models.PluginMigration{}) {
		t.Fatal("refused up created plugin_migrations table")
	}
}

func TestMigrateUpAppliesIrreversibleWithPermissionAndIsIdempotent(t *testing.T) {
	root, dbPath := configureMigrateTest(t)
	var runs []string
	p := &testMigrationPlugin{name: "thirdparty", core: false, migrations: []plugin.Migration{
		{ID: "thirdparty/create", Up: func(ctx context.Context, tx *gorm.DB) error {
			runs = append(runs, "create")
			return tx.Exec("CREATE TABLE thirdparty_items (id INTEGER PRIMARY KEY)").Error
		}},
		{ID: "thirdparty/drop-old", Irreversible: true, Up: func(context.Context, *gorm.DB) error {
			runs = append(runs, "drop-old")
			return nil
		}},
	}}
	code, out, errOut := runMigrateCommand(t, []string{"migrate", "up", "--allow-irreversible"}, []plugin.Plugin{p})
	if code != 0 {
		t.Fatalf("up exit = %d stderr=%q", code, errOut)
	}
	for _, want := range []string{
		"schema version: 0 -> 2",
		"applied plugin migration: thirdparty/create",
		"applied plugin migration: thirdparty/drop-old",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("up output missing %q:\n%s", want, out)
		}
	}
	if strings.Join(runs, ",") != "create,drop-old" {
		t.Fatalf("migration runs %v, want create then drop-old", runs)
	}
	if backups := backupFiles(t, root); len(backups) != 0 {
		t.Fatalf("fresh database migration created backups %v", backups)
	}
	gdb := inspectDB(t, dbPath)
	var rows []models.PluginMigration
	if err := gdb.Order("id").Find(&rows).Error; err != nil {
		t.Fatalf("read plugin migrations: %v", err)
	}
	if len(rows) != 2 || rows[0].ID != "thirdparty/create" || rows[1].ID != "thirdparty/drop-old" {
		t.Fatalf("recorded rows %+v, want both migrations", rows)
	}
	if !gdb.Migrator().HasTable("thirdparty_items") {
		t.Fatal("migration schema change missing")
	}
	code, out, errOut = runMigrateCommand(t, []string{"migrate", "status"}, []plugin.Plugin{p})
	if code != 0 {
		t.Fatalf("status exit = %d stderr=%q", code, errOut)
	}
	for _, want := range []string{
		"schema version: 2 (current)",
		"  applied  thirdparty/create at ",
		"  applied  thirdparty/drop-old at ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "pending") {
		t.Errorf("status after up still reports pending:\n%s", out)
	}
	code, out, errOut = runMigrateCommand(t, []string{"migrate", "up"}, []plugin.Plugin{p})
	if code != 0 || !strings.Contains(out, "no pending migrations") {
		t.Fatalf("second up exit=%d out=%q stderr=%q, want no-op success", code, out, errOut)
	}
	if strings.Join(runs, ",") != "create,drop-old" {
		t.Fatalf("second up reran migrations: %v", runs)
	}
	if backups := backupFiles(t, root); len(backups) != 0 {
		t.Fatalf("no-op up created backups %v", backups)
	}
}

func TestMigrateUpBacksUpExistingDatabaseAndReportsAppliedIDs(t *testing.T) {
	root, _ := configureMigrateTest(t)
	code, _, errOut := runMigrateCommand(t, []string{"migrate", "up"}, nil)
	if code != 0 {
		t.Fatalf("baseline up exit=%d stderr=%q", code, errOut)
	}
	var runs int
	p := &testMigrationPlugin{name: "late", migrations: []plugin.Migration{
		{ID: "late/backfill", Up: func(context.Context, *gorm.DB) error { runs++; return nil }},
	}}
	code, out, errOut := runMigrateCommand(t, []string{"migrate", "up"}, []plugin.Plugin{p})
	if code != 0 {
		t.Fatalf("second up exit=%d stderr=%q", code, errOut)
	}
	if runs != 1 {
		t.Fatalf("migration ran %d times, want 1", runs)
	}
	if !strings.Contains(out, "schema version: 2 (current)") || !strings.Contains(out, "applied plugin migration: late/backfill") {
		t.Errorf("up output missing applied summary:\n%s", out)
	}
	backups := backupFiles(t, root)
	if len(backups) != 1 {
		t.Fatalf("backups %v, want exactly one pre-migration backup", backups)
	}
	backupPath := filepath.Join(root, "backups", backups[0])
	info, err := os.Stat(backupPath)
	if err != nil || info.Size() == 0 {
		t.Fatalf("backup %s missing or empty: %v", backupPath, err)
	}
	if !strings.Contains(out, "backup: "+backupPath) {
		t.Errorf("up output missing backup path %s:\n%s", backupPath, out)
	}
	code, out, _ = runMigrateCommand(t, []string{"migrate", "up"}, []plugin.Plugin{p})
	if code != 0 || !strings.Contains(out, "no pending migrations") {
		t.Fatalf("repeat up exit=%d out=%q, want no-op", code, out)
	}
	if backupsAfter := backupFiles(t, root); len(backupsAfter) != 1 {
		t.Fatalf("no-op up created another backup: %v", backupsAfter)
	}
}

func TestMigrateUpRollsBackFailingMigration(t *testing.T) {
	root, dbPath := configureMigrateTest(t)
	boom := errors.New("backfill exploded")
	p := &testMigrationPlugin{name: "broken", migrations: []plugin.Migration{
		{ID: "broken/change", Up: func(ctx context.Context, tx *gorm.DB) error {
			if err := tx.Exec("CREATE TABLE broken_partial (id INTEGER PRIMARY KEY)").Error; err != nil {
				return err
			}
			return boom
		}},
	}}
	code, _, errOut := runMigrateCommand(t, []string{"migrate", "up"}, []plugin.Plugin{p})
	if code == 0 {
		t.Fatal("up must fail when a migration returns an error")
	}
	if !strings.Contains(errOut, boom.Error()) || !strings.Contains(errOut, "broken/change") {
		t.Errorf("stderr missing failure details: %q", errOut)
	}
	gdb := inspectDB(t, dbPath)
	if gdb.Migrator().HasTable("broken_partial") {
		t.Fatal("failed migration left its table behind")
	}
	var rows int64
	if err := gdb.Model(&models.PluginMigration{}).Where("id = ?", "broken/change").Count(&rows).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 0 {
		t.Fatalf("failed migration left %d bookkeeping rows", rows)
	}
	if backups := backupFiles(t, root); len(backups) != 0 {
		t.Fatalf("fresh-database failure created backups %v", backups)
	}
}

func TestMigrateStatusFailsClosedOnNewerSchemaAndInvalidConfig(t *testing.T) {
	_, dbPath := configureMigrateTest(t)
	code, _, errOut := runMigrateCommand(t, []string{"migrate", "up"}, nil)
	if code != 0 {
		t.Fatalf("baseline up exit=%d stderr=%q", code, errOut)
	}
	gdb := inspectDB(t, dbPath)
	if err := gdb.Create(&models.SchemaMigration{Version: 999, AppliedAt: time.Now().UTC()}).Error; err != nil {
		t.Fatalf("seed newer schema row: %v", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	_ = sqlDB.Close()
	code, _, errOut = runMigrateCommand(t, []string{"migrate", "status"}, nil)
	if code == 0 || !strings.Contains(errOut, "newer octarq release") {
		t.Fatalf("status newer schema exit=%d stderr=%q, want fail-closed", code, errOut)
	}
	code, _, errOut = runMigrateCommand(t, []string{"migrate", "up", "--dry-run"}, nil)
	if code == 0 || !strings.Contains(errOut, "newer octarq release") {
		t.Fatalf("up newer schema exit=%d stderr=%q, want fail-closed", code, errOut)
	}
	t.Setenv("OCTARQ_DB_DRIVER", "invalid-driver")
	code, _, errOut = runMigrateCommand(t, []string{"migrate", "status"}, nil)
	if code == 0 || !strings.Contains(errOut, "load configuration") {
		t.Fatalf("invalid config exit=%d stderr=%q, want fail-closed", code, errOut)
	}
}

func TestMigrateHelpAndFlagErrors(t *testing.T) {
	cases := []struct {
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{args: nil, wantCode: 0, wantStdout: "usage: db migrate"},
		{args: []string{"--help"}, wantCode: 0, wantStdout: "migrate up"},
		{args: []string{"migrate"}, wantCode: 2, wantStderr: "missing subcommand"},
		{args: []string{"migrate", "--help"}, wantCode: 0, wantStdout: "migrate status"},
		{args: []string{"migrate", "status", "--help"}, wantCode: 0, wantStdout: "migrate status"},
		{args: []string{"migrate", "up", "--help"}, wantCode: 0, wantStdout: "--allow-irreversible"},
		{args: []string{"migrate", "status", "extra"}, wantCode: 2, wantStderr: "unexpected arguments"},
		{args: []string{"migrate", "up", "--nope"}, wantCode: 2, wantStderr: "flag provided but not defined"},
		{args: []string{"migrate", "up", "extra"}, wantCode: 2, wantStderr: "unexpected arguments"},
		{args: []string{"migrate", "nope"}, wantCode: 2, wantStderr: "unknown command"},
		{args: []string{"nope"}, wantCode: 2, wantStderr: "unknown command"},
	}
	for _, tc := range cases {
		var out, errb bytes.Buffer
		code := Run(tc.args, nil, &out, &errb)
		if code != tc.wantCode {
			t.Errorf("Run(%v) exit=%d, want %d (stdout=%q stderr=%q)", tc.args, code, tc.wantCode, out.String(), errb.String())
			continue
		}
		if tc.wantStdout != "" && !strings.Contains(out.String(), tc.wantStdout) {
			t.Errorf("Run(%v) stdout=%q missing %q", tc.args, out.String(), tc.wantStdout)
		}
		if tc.wantStderr != "" && !strings.Contains(errb.String(), tc.wantStderr) {
			t.Errorf("Run(%v) stderr=%q missing %q", tc.args, errb.String(), tc.wantStderr)
		}
	}
}

func TestMigrateRunAcceptsNilWriters(t *testing.T) {
	configureMigrateTest(t)
	if code := Run([]string{"--help"}, nil, nil, nil); code != 0 {
		t.Fatalf("help with nil writers exit=%d, want 0", code)
	}
}
