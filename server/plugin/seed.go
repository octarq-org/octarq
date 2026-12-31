package plugin

import (
	"context"

	"gorm.io/gorm"
)

type Seeder interface {
	Plugin
	Seed(ctx context.Context, tx *gorm.DB) error
}
