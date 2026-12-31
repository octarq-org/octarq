package testkit_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/testkit"
)

type Widget struct {
	ID    uint `gorm:"primarykey"`
	OrgID uint
	Name  string
}

func (Widget) TableName() string { return "testkit_widgets" }

func TestEnvTenantIsolationAndActorRoles(t *testing.T) {
	env := testkit.New(t)
	if err := env.AutoMigrate(&Widget{}); err != nil {
		t.Fatal(err)
	}
	tdb, err := env.TenantDB(1)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := tdb.TableScoped("testkit_widgets", "org_id")
	if err != nil {
		t.Fatal(err)
	}
	if err := scope.Create(&Widget{OrgID: 1, Name: "owned"}).Error; err != nil {
		t.Fatal(err)
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if plugin.RoleFromContext(r.Context()) != "admin" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		tdb, err := env.TenantDB(plugin.OrgIDFromContext(r.Context()))
		if err != nil {
			http.Error(w, "scope failed", http.StatusInternalServerError)
			return
		}
		scoped, err := tdb.TableScoped("testkit_widgets", "org_id")
		if err != nil {
			http.Error(w, "scope failed", http.StatusInternalServerError)
			return
		}
		var widgets []Widget
		if err := scoped.WithContext(r.Context()).Find(&widgets).Error; err != nil {
			http.Error(w, "read failed", http.StatusInternalServerError)
			return
		}
		if len(widgets) == 0 {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(widgets[0].Name))
	})
	admin := testkit.Actor{OrgID: 1, UserID: 10, Role: "admin"}
	member := testkit.Actor{OrgID: 1, UserID: 11, Role: "member"}
	other := testkit.Actor{OrgID: 2, UserID: 12, Role: "admin"}

	if rec := env.DoJSON(handler, admin, http.MethodGet, "/widgets", nil); rec.Code != http.StatusOK || rec.Body.String() != "owned" {
		t.Fatalf("owner request = %d %q", rec.Code, rec.Body.String())
	}
	env.AssertRoleDenied(t, handler, member, http.MethodGet, "/widgets", nil)
	env.AssertCrossTenantDenied(t, handler, other, http.MethodGet, "/widgets", nil)
	if env.Host.TenantDB(3) == nil {
		t.Fatal("host tenant db mock is not wired")
	}
	if ctx := env.Context(admin); plugin.UserIDFromContext(ctx) != 10 || plugin.OrgIDFromContext(ctx) != 1 {
		t.Fatal("actor context mismatch")
	}
}

func TestDoJSONEncodesBodyAndRejectsUnencodableValues(t *testing.T) {
	env := testkit.New(t)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "missing content type", http.StatusUnsupportedMediaType)
			return
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["name"] != "widget" {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
	actor := testkit.Actor{OrgID: 1, UserID: 2, Role: "admin"}
	if rec := env.DoJSON(handler, actor, http.MethodPost, "/widgets", map[string]string{"name": "widget"}); rec.Code != http.StatusCreated {
		t.Fatalf("POST /widgets = %d %s", rec.Code, rec.Body.String())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("unencodable body did not panic")
		}
	}()
	env.DoJSON(handler, actor, http.MethodPost, "/widgets", map[string]any{"bad": make(chan int)})
}
