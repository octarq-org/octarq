package plugin

import (
	"context"

	"gorm.io/gorm"
)

type Migration struct {
	ID           string
	Up           func(context.Context, *gorm.DB) error
	Irreversible bool
}

type Migrator interface {
	Migrations() []Migration
}
