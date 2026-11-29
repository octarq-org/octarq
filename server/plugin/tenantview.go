package plugin

import (
	"context"

	"github.com/octarq-org/octarq/server/internal/tenantsql"
	"gorm.io/gorm"
)

type TenantColumn = tenantsql.TenantColumn

type TenantView = tenantsql.TenantView

type TenantDB = tenantsql.TenantDB

type Scope = tenantsql.Scope

type TenantRegistry = tenantsql.Registry

type ExecMeta = tenantsql.ExecMeta

type TenantDBOption = tenantsql.TenantDBOption

type ExecOption = tenantsql.ExecOption

func NewTenantDB(db *gorm.DB, orgID uint, opts ...TenantDBOption) (*TenantDB, error) {
	return tenantsql.NewTenantDB(db, orgID, opts...)
}

func WithTenantColumn(col string) TenantDBOption {
	return tenantsql.WithTenantColumn(col)
}

func DefaultTenantRegistry() *TenantRegistry {
	return tenantsql.DefaultRegistry()
}

func ExecuteTenantQuery(ctx context.Context, db *gorm.DB, reg *TenantRegistry, querySQL string, opts ...ExecOption) ([]map[string]any, ExecMeta, error) {
	return tenantsql.Execute(ctx, db, reg, querySQL, opts...)
}

func WithMaxRows(maxRows int) ExecOption {
	return tenantsql.WithMaxRows(maxRows)
}

func ExtractReferencedViews(sql string) ([]string, error) {
	return tenantsql.ExtractReferencedViews(sql)
}

func HasScopeColumn(view TenantView) bool {
	return tenantsql.HasScopeColumn(view)
}

func RegisterTenantView(ctx *Context, view TenantView) {
	if ctx != nil && ctx.RegisterTenantView != nil {
		ctx.RegisterTenantView(view)
	}
}
