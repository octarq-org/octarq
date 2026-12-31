package app

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/octarq-org/octarq/server/idempotency"
	"github.com/octarq-org/octarq/server/internal/auth"
	"github.com/octarq-org/octarq/server/internal/db"
	"github.com/octarq-org/octarq/server/internal/eventbus"
	"github.com/octarq-org/octarq/server/internal/models"
)

func (a *App) prepareMigrationAndCipher() error {
	pendingPlugin, err := db.PendingPluginMigrations(a.gdb, a.plugins)
	if err != nil {
		return err
	}
	if err := preflightNameCollisions(a.plugins); err != nil {
		return err
	}
	if err := preflightDependencies(a.plugins); err != nil {
		return err
	}
	if err := preflightTableCollisions(a.gdb.NamingStrategy, a.plugins); err != nil {
		return err
	}

	upgrade, err := db.CheckSchemaVersion(a.gdb)
	if err != nil {
		return err
	}
	var backupPath string
	if (upgrade || len(pendingPlugin) > 0) && a.gdb.Migrator().HasTable(&models.User{}) {
		backupPath, err = a.backupBeforeMigration()
		if err != nil {
			return err
		}
	}

	extra := append(eventbus.Models(), idempotency.Models()...)
	for _, p := range a.plugins {
		extra = append(extra, p.Models()...)
	}
	if err := db.Migrate(a.gdb, extra...); err != nil {
		return wrapMigrationErr(err, backupPath)
	}
	if _, err := db.ApplyCoreMigrations(a.gdb); err != nil {
		return wrapMigrationErr(err, backupPath)
	}
	if _, err := db.ApplyPluginMigrations(a.gdb, a.plugins); err != nil {
		return wrapMigrationErr(err, backupPath)
	}
	if err := db.RecordSchemaVersion(a.gdb, db.SchemaVersion); err != nil {
		return wrapMigrationErr(err, backupPath)
	}
	if backupPath != "" {
		logMigrationBackup(upgrade, len(pendingPlugin), backupPath)
	}
	if err := auth.BackfillPersonalOrgs(a.gdb); err != nil {
		return wrapMigrationErr(fmt.Errorf("provision personal workspaces: %w", err), backupPath)
	}
	return wrapMigrationErr(a.cipher.EnableEnvelope(settingsStore{a.gdb}), backupPath)
}

func wrapMigrationErr(err error, backupPath string) error {
	if err == nil || backupPath == "" {
		return err
	}
	return fmt.Errorf("%w; restore the pre-migration backup at %s", err, backupPath)
}

func logMigrationBackup(upgrade bool, pendingPluginCount int, backupPath string) {
	if backupPath == "" {
		return
	}
	if upgrade {
		slog.Warn("schema upgrade applied. Do not start the previous release on this database. Restore the backup to roll back.", "backup", backupPath)
		return
	}
	if pendingPluginCount > 0 {
		slog.Warn("plugin migrations applied. Restore the backup to roll back.", "backup", backupPath)
	}
}

func (a *App) backupBeforeMigration() (string, error) {
	dir := filepath.Join(filepath.Dir(a.cfg.StorageDir), "backups")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("create the backup directory %q: %w", dir, err)
	}
	name := "octarq-premigrate-" + time.Now().UTC().Format("20060102-150405") + ".db"
	if a.cfg.DBDriver == "postgres" || a.cfg.DBDriver == "mysql" {
		name = name[:len(name)-3] + ".sql"
	}
	path := filepath.Join(dir, name)
	if err := db.Backup(a.cfg, path); err != nil {
		return "", fmt.Errorf("back up the database before the schema upgrade: %w", err)
	}
	slog.Info("pre-migration backup written", "path", path, "driver", a.cfg.DBDriver)
	return path, nil
}
