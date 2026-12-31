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

type PluginMigrationStatus struct {
	Plugin       string
	ID           string
	Irreversible bool
	Applied      bool
	AppliedAt    time.Time
}

type ApplyPluginMigrationOptions struct {
	AllowIrreversible bool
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

func PluginMigrationPlan(gdb *gorm.DB, plugins []plugin.Plugin) ([]PluginMigrationStatus, error) {
	declaredPlan, err := collectPluginMigrations(plugins)
	if err != nil {
		return nil, err
	}
	appliedAt := make(map[string]time.Time)
	if gdb != nil && gdb.Migrator().HasTable(&models.PluginMigration{}) {
		var rows []models.PluginMigration
		if err := gdb.Find(&rows).Error; err != nil {
			return nil, fmt.Errorf("read the applied plugin migrations: %w", err)
		}
		present := make(map[string]bool, len(plugins))
		for _, p := range plugins {
			present[p.Name()] = true
		}
		declared := make(map[string]bool, len(declaredPlan))
		for _, declaredMigration := range declaredPlan {
			declared[declaredMigration.Migration.ID] = true
		}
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
			appliedAt[row.ID] = row.AppliedAt
		}
	}
	statuses := make([]PluginMigrationStatus, 0, len(declaredPlan))
	for _, candidate := range declaredPlan {
		at, applied := appliedAt[candidate.Migration.ID]
		statuses = append(statuses, PluginMigrationStatus{
			Plugin:       candidate.Plugin,
			ID:           candidate.Migration.ID,
			Irreversible: candidate.Migration.Irreversible,
			Applied:      applied,
			AppliedAt:    at,
		})
	}
	return statuses, nil
}

func PendingPluginMigrations(gdb *gorm.DB, plugins []plugin.Plugin) ([]PendingPluginMigration, error) {
	statuses, err := PluginMigrationPlan(gdb, plugins)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]PendingPluginMigration, len(statuses))
	declaredPlan, err := collectPluginMigrations(plugins)
	if err != nil {
		return nil, err
	}
	for _, candidate := range declaredPlan {
		byID[candidate.Migration.ID] = candidate
	}
	var pending []PendingPluginMigration
	for _, status := range statuses {
		if status.Applied {
			continue
		}
		pending = append(pending, byID[status.ID])
	}
	return pending, nil
}

func ApplyPluginMigrationsWithOptions(gdb *gorm.DB, plugins []plugin.Plugin, opts ApplyPluginMigrationOptions) ([]string, error) {
	statuses, err := PluginMigrationPlan(gdb, plugins)
	if err != nil {
		return nil, err
	}
	declaredPlan, err := collectPluginMigrations(plugins)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]PendingPluginMigration, len(declaredPlan))
	for _, candidate := range declaredPlan {
		byID[candidate.Migration.ID] = candidate
	}
	var pending []PendingPluginMigration
	var blocked []string
	for _, status := range statuses {
		if status.Applied {
			continue
		}
		candidate := byID[status.ID]
		if status.Irreversible && !opts.AllowIrreversible {
			blocked = append(blocked, status.ID)
			continue
		}
		pending = append(pending, candidate)
	}
	if len(blocked) > 0 {
		return nil, fmt.Errorf("refusing to apply irreversible plugin migrations without --allow-irreversible: %s", strings.Join(blocked, ", "))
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

func ApplyPluginMigrations(gdb *gorm.DB, plugins []plugin.Plugin) ([]string, error) {
	return ApplyPluginMigrationsWithOptions(gdb, plugins, ApplyPluginMigrationOptions{})
}
