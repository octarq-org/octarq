package plugin

import (
	"context"

	"gorm.io/gorm"
)

type Migration struct {
	ID string
	Up func(context.Context, *gorm.DB) error
}

type Migrator interface {
	Migrations() []Migration
}
