package db

import (
	"fmt"
	"slices"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Migration struct {
	Version int64
	Name    string
	Up      func(*gorm.DB) error
}

func CoreMigrations() []Migration {
	return []Migration{
		{
			Version: 2,
			Name:    "legacy-data-normalization",
			Up:      normalizeLegacyData,
		},
	}
}

func coreSchemaVersion(migrations []Migration) int64 {
	var maxVersion int64
	for _, m := range migrations {
		if m.Version > maxVersion {
			maxVersion = m.Version
		}
	}
	return maxVersion
}

func validateCoreMigrations(migrations []Migration) error {
	seen := make(map[int64]string, len(migrations))
	var previous int64
	for _, m := range migrations {
		if m.Version <= 0 {
			return fmt.Errorf("core migration %q has an invalid version %d", m.Name, m.Version)
		}
		if m.Up == nil {
			return fmt.Errorf("core migration %d (%s) has no Up function", m.Version, m.Name)
		}
		if first, duplicate := seen[m.Version]; duplicate {
			return fmt.Errorf("core migration version %d is declared twice (%q and %q)", m.Version, first, m.Name)
		}
		if m.Version <= previous {
			return fmt.Errorf("core migrations must be strictly increasing: version %d follows %d", m.Version, previous)
		}
		seen[m.Version] = m.Name
		previous = m.Version
	}
	return nil
}

func ApplyCoreMigrations(gdb *gorm.DB) ([]int64, error) {
	return applyCoreMigrations(gdb, CoreMigrations())
}

func applyCoreMigrations(gdb *gorm.DB, migrations []Migration) ([]int64, error) {
	if err := validateCoreMigrations(migrations); err != nil {
		return nil, err
	}
	recorded, err := SchemaVersionOf(gdb)
	if err != nil {
		return nil, err
	}
	var applied []int64
	for _, m := range migrations {
		if m.Version <= recorded {
			continue
		}
		ran := false
		if err := gdb.Transaction(func(tx *gorm.DB) error {
			claim := tx.Clauses(clause.OnConflict{DoNothing: true}).
				Create(&models.SchemaMigration{Version: m.Version, AppliedAt: time.Now().UTC()})
			if claim.Error != nil {
				return fmt.Errorf("claim core migration %d (%s): %w", m.Version, m.Name, claim.Error)
			}
			if claim.RowsAffected == 0 {
				return nil
			}
			ran = true
			if err := m.Up(tx); err != nil {
				return fmt.Errorf("core migration %d (%s): %w", m.Version, m.Name, err)
			}
			return nil
		}); err != nil {
			return applied, err
		}
		if ran {
			applied = append(applied, m.Version)
		}
	}
	return applied, nil
}

func normalizeLegacyData(tx *gorm.DB) error {
	var flagged int64
	if err := tx.Model(&models.User{}).Where("is_instance_admin = ?", true).Count(&flagged).Error; err != nil {
		return err
	}
	if flagged == 0 {
		var ownerID uint
		if err := tx.Model(&models.OrgMember{}).
			Where("org_id = ? AND role = ?", 1, "owner").
			Order("user_id ASC").
			Limit(1).
			Pluck("user_id", &ownerID).Error; err == nil && ownerID != 0 {
			if err := tx.Model(&models.User{}).Where("id = ?", ownerID).
				Updates(map[string]any{"is_instance_admin": true, "email_verified": true}).Error; err != nil {
				return err
			}
		}
	}

	if err := tx.Model(&models.User{}).Where("is_instance_admin = ? AND email_verified = ?", true, false).
		Update("email_verified", true).Error; err != nil {
		return err
	}

	var legacyRan int64
	if err := tx.Model(&models.Setting{}).Where("key = ?", legacyDataSetting).Count(&legacyRan).Error; err != nil {
		return err
	}
	if legacyRan != 0 {
		return nil
	}

	if err := tx.Where("org_id = 0").Delete(&models.Session{}).Error; err != nil {
		return err
	}
	tables, err := tx.Migrator().GetTables()
	if err != nil {
		return err
	}
	for _, table := range []string{"tokens", "user_tokens", "webhooks", "notification_channels"} {
		if !slices.Contains(tables, table) || !tx.Migrator().HasColumn(table, "owner_id") {
			continue
		}
		if err := tx.Table(table).Where("owner_id = 0 OR owner_id IS NULL").Update("owner_id", 1).Error; err != nil {
			return err
		}
	}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.Setting{Key: legacyDataSetting, Value: "1"}).Error
}
