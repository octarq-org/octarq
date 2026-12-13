package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func bootApp(t *testing.T) *App {
	t.Helper()
	tempDir := t.TempDir()
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(tempDir, "boot.db"))
	t.Setenv("OCTARQ_SECRET_KEY", "app-boot-secret-key-32-bytes-long!!!")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "app-boot-admin-pass")
	t.Setenv("OCTARQ_LISTEN", "127.0.0.1:0")
	a, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a
}

func openTestDB(t *testing.T, models ...any) *gorm.DB {
	t.Helper()
	dsn := "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	if len(models) > 0 {
		if err := db.AutoMigrate(models...); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	}
	return db
}

func bootCompositionApp(t *testing.T, httpMode bool) (*App, *wiringCapture) {
	a := bootApp(t)
	c := &wiringCapture{}
	a.auth.WithCache(newMapCache())
	for _, p := range appBootComposition(t, c, httpMode) {
		a.Use(p)
	}
	return a, c
}
