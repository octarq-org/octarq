package db

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openTestGORM(t *testing.T, path string) *gorm.DB {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite %s: %v", path, err)
	}
	return gdb
}

func openMemoryGORM(t *testing.T) *gorm.DB {
	t.Helper()
	return openTestGORM(t, "file:"+t.Name()+"?mode=memory&cache=shared")
}

func mustMigrate(t *testing.T, gdb *gorm.DB, models ...any) {
	t.Helper()
	if err := gdb.AutoMigrate(models...); err != nil {
		t.Fatalf("auto-migrate: %v", err)
	}
}

func mustCreate(t *testing.T, gdb *gorm.DB, rows ...any) {
	t.Helper()
	for _, row := range rows {
		if err := gdb.Create(row).Error; err != nil {
			t.Fatalf("create %T: %v", row, err)
		}
	}
}

func seedSQLiteFile(t *testing.T, path string, migrated []any, rows ...any) {
	t.Helper()
	gdb := openTestGORM(t, path)
	mustMigrate(t, gdb, migrated...)
	mustCreate(t, gdb, rows...)
	if sqlDB, err := gdb.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
