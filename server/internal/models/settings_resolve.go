package models

import (
	"os"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func resolveStoredSetting(db *gorm.DB, key, envVar string, fallbackWhenEmpty bool) string {
	if db == nil || !db.Migrator().HasTable("settings") {
		return os.Getenv(envVar)
	}
	var s Setting
	raw := ""
	found := false
	if err := db.Where("key = ?", key).Limit(1).Find(&s).Error; err == nil && s.Key != "" {
		raw = s.Value
		found = true
	}
	if !found || (fallbackWhenEmpty && strings.TrimSpace(raw) == "") {
		raw = os.Getenv(envVar)
		if strings.TrimSpace(raw) != "" {
			db.Clauses(clause.OnConflict{DoNothing: true}).Create(&Setting{Key: key, Value: raw})
		}
	}
	return raw
}
