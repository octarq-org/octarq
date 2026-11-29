package models

import "time"

type PluginMigration struct {
	Scope     string    `gorm:"primaryKey;size:64" json:"scope"`
	ID        string    `gorm:"primaryKey;size:255" json:"id"`
	AppliedAt time.Time `json:"appliedAt"`
}

func (PluginMigration) TableName() string {
	return "plugin_migrations"
}
