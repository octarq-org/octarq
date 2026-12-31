package testkit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var envCounter atomic.Uint64

type Actor struct {
	OrgID  uint
	UserID uint
	Role   string
}

type Env struct {
	DB   *gorm.DB
	Host *plugin.TestHost
}

func New(t testing.TB) *Env {
	t.Helper()
	n := envCounter.Add(1)
	dsn := fmt.Sprintf("file:octarq-testkit-%d?mode=memory&cache=shared", n)
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("testkit: open in-memory database: %v", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatalf("testkit: database handle: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	env := &Env{DB: gdb}
	env.Host = &plugin.TestHost{
		TenantDBMock: func(orgID uint) *plugin.TenantDB {
			tdb, err := plugin.NewTenantDB(gdb, orgID)
			if err != nil {
				return nil
			}
			return tdb
		},
	}
	return env
}

func (e *Env) AutoMigrate(models ...any) error {
	return e.DB.AutoMigrate(models...)
}

func (e *Env) TenantDB(orgID uint) (*plugin.TenantDB, error) {
	return plugin.NewTenantDB(e.DB, orgID)
}

func (e *Env) Context(actor Actor) context.Context {
	ctx := plugin.WithOrgID(context.Background(), actor.OrgID)
	ctx = plugin.WithUserID(ctx, actor.UserID)
	if actor.Role != "" {
		ctx = plugin.WithTokenRole(ctx, actor.Role)
	}
	return ctx
}

func (e *Env) Do(handler http.Handler, actor Actor, req *http.Request) *httptest.ResponseRecorder {
	req = req.WithContext(e.Context(actor))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func (e *Env) DoJSON(handler http.Handler, actor Actor, method, target string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			panic(err)
		}
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return e.Do(handler, actor, req)
}

func (e *Env) AssertCrossTenantDenied(t testing.TB, handler http.Handler, actor Actor, method, target string, body any) {
	t.Helper()
	rec := e.DoJSON(handler, actor, method, target, body)
	if rec.Code == http.StatusForbidden || rec.Code == http.StatusNotFound {
		return
	}
	t.Fatalf("testkit: cross-tenant request %s %s by org %d returned %d, want 403 or 404; body: %s", method, target, actor.OrgID, rec.Code, rec.Body.String())
}

func (e *Env) AssertRoleDenied(t testing.TB, handler http.Handler, actor Actor, method, target string, body any) {
	t.Helper()
	rec := e.DoJSON(handler, actor, method, target, body)
	if rec.Code == http.StatusForbidden {
		return
	}
	t.Fatalf("testkit: request %s %s by role %q returned %d, want 403; body: %s", method, target, actor.Role, rec.Code, rec.Body.String())
}
