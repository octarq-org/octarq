package db

import (
	"errors"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

func TestCoreMigrationsApplyOnce(t *testing.T) {
	gdb := openVersionTestDB(t)

	applied, err := ApplyCoreMigrations(gdb)
	if err != nil {
		t.Fatalf("ApplyCoreMigrations: %v", err)
	}
	if len(applied) != 1 || applied[0] != 2 {
		t.Fatalf("applied %v, want [2]", applied)
	}

	version, err := SchemaVersionOf(gdb)
	if err != nil {
		t.Fatalf("SchemaVersionOf: %v", err)
	}
	if version != SchemaVersion {
		t.Fatalf("recorded version %d, want %d", version, SchemaVersion)
	}

	var legacyFlags int64
	if err := gdb.Model(&models.Setting{}).Where("key = ?", legacyDataSetting).Count(&legacyFlags).Error; err != nil {
		t.Fatalf("count legacy flag: %v", err)
	}
	if legacyFlags != 1 {
		t.Fatalf("legacy normalization marker rows = %d, want 1", legacyFlags)
	}

	again, err := ApplyCoreMigrations(gdb)
	if err != nil {
		t.Fatalf("second ApplyCoreMigrations: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("second apply ran %v, want nothing", again)
	}
}

func TestSchemaVersionIsTheNewestCoreMigration(t *testing.T) {
	migrations := CoreMigrations()
	if len(migrations) == 0 {
		t.Fatal("CoreMigrations() must not be empty")
	}
	if got := coreSchemaVersion(migrations); SchemaVersion != got {
		t.Fatalf("SchemaVersion = %d, want the newest migration version %d", SchemaVersion, got)
	}
	if got := migrations[len(migrations)-1].Version; SchemaVersion != got {
		t.Fatalf("SchemaVersion = %d, want the newest migration version %d", SchemaVersion, got)
	}
}

func TestValidateCoreMigrationsRejectsDuplicatesAndBadOrder(t *testing.T) {
	noop := func(*gorm.DB) error { return nil }

	cases := map[string][]Migration{
		"duplicate version": {
			{Version: 2, Name: "first", Up: noop},
			{Version: 2, Name: "second", Up: noop},
		},
		"out of order": {
			{Version: 3, Name: "later", Up: noop},
			{Version: 2, Name: "earlier", Up: noop},
		},
		"missing Up": {
			{Version: 2, Name: "empty"},
		},
		"invalid version": {
			{Version: 0, Name: "zero", Up: noop},
		},
	}
	for name, migrations := range cases {
		if err := validateCoreMigrations(migrations); err == nil {
			t.Errorf("%s: expected an error, got nil", name)
		}
	}
}

func TestValidateCoreMigrationsAcceptsAnOrderedList(t *testing.T) {
	noop := func(*gorm.DB) error { return nil }
	if err := validateCoreMigrations([]Migration{
		{Version: 2, Name: "second", Up: noop},
		{Version: 3, Name: "third", Up: noop},
	}); err != nil {
		t.Fatalf("valid list rejected: %v", err)
	}
}

func TestNormalizeLegacyDataReturnsErrors(t *testing.T) {
	gdb := openVersionTestDB(t)
	if err := gdb.Migrator().DropTable(&models.User{}); err != nil {
		t.Fatalf("drop users: %v", err)
	}
	err := normalizeLegacyData(gdb)
	if err == nil || !strings.Contains(err.Error(), "no such table") {
		t.Fatalf("want a missing-table error, got %v", err)
	}
}

func TestCoreMigrationFailureRollsBackAndRetries(t *testing.T) {
	gdb := openVersionTestDB(t)
	failing := []Migration{{
		Version: 3,
		Name:    "will-fail",
		Up: func(*gorm.DB) error {
			return errors.New("boom")
		},
	}}
	if _, err := applyCoreMigrations(gdb, failing); err == nil {
		t.Fatal("a failing migration must return an error")
	}
	if v, err := SchemaVersionOf(gdb); err != nil || v != 0 {
		t.Fatalf("recorded version after a failed migration = %d, %v; want 0", v, err)
	}

	var ran bool
	retry := []Migration{{
		Version: 3,
		Name:    "retry",
		Up: func(*gorm.DB) error {
			ran = true
			return nil
		},
	}}
	applied, err := applyCoreMigrations(gdb, retry)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if !ran || len(applied) != 1 || applied[0] != 3 {
		t.Fatalf("retry applied %v (ran=%v), want [3]", applied, ran)
	}
}

func TestMigrationHelpersFailClosedOnBrokenDB(t *testing.T) {
	gdb := openVersionTestDB(t)
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatalf("unwrap db: %v", err)
	}
	if _, err := ApplyCoreMigrations(gdb); err != nil {
		t.Fatalf("seed core migrations: %v", err)
	}
	_ = sqlDB.Close()

	if err := RecordSchemaVersion(gdb, 99); err == nil {
		t.Error("RecordSchemaVersion on a closed database must fail")
	}
	if _, err := ApplyCoreMigrations(gdb); err == nil {
		t.Error("ApplyCoreMigrations on a closed database must fail")
	}
	if err := normalizeLegacyData(gdb); err == nil {
		t.Error("normalizeLegacyData on a closed database must fail")
	}
}

type plainPlugin struct{}

func (plainPlugin) Name() string                      { return "plain" }
func (plainPlugin) Models() []any                     { return nil }
func (plainPlugin) Mount(plugin.Mux, *plugin.Context) {}

func TestApplyCoreMigrationsValidatesTheList(t *testing.T) {
	gdb := openVersionTestDB(t)
	if _, err := applyCoreMigrations(gdb, []Migration{{Version: 1, Name: "one"}, {Version: 1, Name: "again"}}); err == nil {
		t.Fatal("applyCoreMigrations must reject a duplicate version")
	}
}

func TestApplyCoreMigrationsFailsWhenTheVersionCannotBeRead(t *testing.T) {
	gdb := openVersionTestDB(t)
	if err := gdb.Exec("DROP TABLE schema_migrations").Error; err != nil {
		t.Fatalf("drop the version table: %v", err)
	}
	if err := gdb.Exec("CREATE TABLE schema_migrations (bogus TEXT)").Error; err != nil {
		t.Fatalf("create a broken version table: %v", err)
	}
	if _, err := ApplyCoreMigrations(gdb); err == nil {
		t.Fatal("ApplyCoreMigrations must fail when the recorded version is unreadable")
	}
}

func TestPendingPluginMigrationsSkipsPlainPlugins(t *testing.T) {
	gdb := openVersionTestDB(t)
	pending, err := PendingPluginMigrations(gdb, []plugin.Plugin{plainPlugin{}})
	if err != nil {
		t.Fatalf("PendingPluginMigrations: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("pending = %v, want none", pending)
	}
}
