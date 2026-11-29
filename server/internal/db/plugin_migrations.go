package db

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PendingPluginMigration struct {
	Plugin    string
	Migration plugin.Migration
}

var (
	pluginMigrationNamePattern = regexp.MustCompile(`^[a-z0-9_]+$`)
	pluginMigrationSlugPattern = regexp.MustCompile(`^[a-z0-9-]+$`)
)

func validatePluginMigrationID(pluginName, id string) error {
	if !pluginMigrationNamePattern.MatchString(pluginName) {
		return fmt.Errorf("plugin %q has an invalid name for migrations; use lowercase letters, digits, and underscores", pluginName)
	}
	prefix := pluginName + "/"
	if !strings.HasPrefix(id, prefix) {
		return fmt.Errorf("plugin %q migration ID %q must start with %q", pluginName, id, prefix)
	}
	slug := strings.TrimPrefix(id, prefix)
	if !pluginMigrationSlugPattern.MatchString(slug) {
		return fmt.Errorf("plugin %q migration ID %q has an invalid slug; use lowercase letters, digits, and dashes", pluginName, id)
	}
	return nil
}

func collectPluginMigrations(plugins []plugin.Plugin) ([]PendingPluginMigration, error) {
	seen := make(map[string]string)
	var plan []PendingPluginMigration
	for _, p := range plugins {
		migrator, ok := p.(plugin.Migrator)
		if !ok {
			continue
		}
		name := p.Name()
		if !plugin.Describe(p).Core {
			return nil, fmt.Errorf("plugin %q implements migrations, but only core plugins may migrate the schema", name)
		}
		declared := make(map[string]bool)
		for _, migration := range migrator.Migrations() {
			if err := validatePluginMigrationID(name, migration.ID); err != nil {
				return nil, err
			}
			if migration.Up == nil {
				return nil, fmt.Errorf("plugin %q migration %q has no Up function", name, migration.ID)
			}
			if declared[migration.ID] {
				return nil, fmt.Errorf("plugin %q declares migration %q twice", name, migration.ID)
			}
			if owner, duplicate := seen[migration.ID]; duplicate {
				return nil, fmt.Errorf("plugins %q and %q both declare migration %q", owner, name, migration.ID)
			}
			declared[migration.ID] = true
			seen[migration.ID] = name
			plan = append(plan, PendingPluginMigration{Plugin: name, Migration: migration})
		}
	}
	return plan, nil
}

func PendingPluginMigrations(gdb *gorm.DB, plugins []plugin.Plugin) ([]PendingPluginMigration, error) {
	plan, err := collectPluginMigrations(plugins)
	if err != nil {
		return nil, err
	}
	if gdb == nil || !gdb.Migrator().HasTable(&models.PluginMigration{}) {
		return plan, nil
	}

	var rows []models.PluginMigration
	if err := gdb.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read the applied plugin migrations: %w", err)
	}

	present := make(map[string]bool, len(plugins))
	for _, p := range plugins {
		present[p.Name()] = true
	}
	declared := make(map[string]bool, len(plan))
	for _, pending := range plan {
		declared[pending.Migration.ID] = true
	}
	applied := make(map[string]bool, len(rows))
	for _, row := range rows {
		if !present[row.Scope] {
			continue
		}
		if !declared[row.ID] {
			return nil, fmt.Errorf(
				"plugin %q: the database has a migration this build does not declare (%q); restore the plugin that declared it or restore the backup taken before the upgrade",
				row.Scope, row.ID,
			)
		}
		applied[row.ID] = true
	}

	var pending []PendingPluginMigration
	for _, candidate := range plan {
		if !applied[candidate.Migration.ID] {
			pending = append(pending, candidate)
		}
	}
	return pending, nil
}

func ApplyPluginMigrations(gdb *gorm.DB, plugins []plugin.Plugin) ([]string, error) {
	pending, err := PendingPluginMigrations(gdb, plugins)
	if err != nil {
		return nil, err
	}
	var applied []string
	for _, candidate := range pending {
		candidate := candidate
		ran := false
		if err := gdb.Transaction(func(tx *gorm.DB) error {
			row := models.PluginMigration{
				Scope:     candidate.Plugin,
				ID:        candidate.Migration.ID,
				AppliedAt: time.Now().UTC(),
			}
			claim := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
			if claim.Error != nil {
				return fmt.Errorf("claim plugin %q migration %q: %w", candidate.Plugin, candidate.Migration.ID, claim.Error)
			}
			if claim.RowsAffected == 0 {
				return nil
			}
			ran = true
			if err := candidate.Migration.Up(context.Background(), tx); err != nil {
				return fmt.Errorf("plugin %q migration %q: %w", candidate.Plugin, candidate.Migration.ID, err)
			}
			return nil
		}); err != nil {
			return applied, err
		}
		if ran {
			applied = append(applied, candidate.Migration.ID)
		}
	}
	return applied, nil
}
