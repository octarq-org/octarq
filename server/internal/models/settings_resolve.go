package models

import (
	"os"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func resolveStoredSetting(db *gorm.DB, key, envVar string) string {
	if db == nil || !db.Migrator().HasTable("settings") {
		return os.Getenv(envVar)
	}
	var s Setting
	if err := db.Where("key = ?", key).Limit(1).Find(&s).Error; err == nil && s.Key != "" {
		return s.Value
	}
	raw := os.Getenv(envVar)
	if strings.TrimSpace(raw) != "" {
		db.Clauses(clause.OnConflict{DoNothing: true}).Create(&Setting{Key: key, Value: raw})
	}
	return raw
}
