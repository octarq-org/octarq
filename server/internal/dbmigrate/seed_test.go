package dbmigrate

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

type seedItem struct {
	ID   uint `gorm:"primarykey"`
	Name string
}

type testSeederPlugin struct {
	name  string
	items []seedItem
	fail  error
	calls int
}

func (p *testSeederPlugin) Name() string                      { return p.name }
func (p *testSeederPlugin) Models() []any                     { return []any{&seedItem{}} }
func (p *testSeederPlugin) Mount(plugin.Mux, *plugin.Context) {}
func (p *testSeederPlugin) Describe() plugin.Info             { return plugin.Info{Title: p.name} }
func (p *testSeederPlugin) Seed(_ context.Context, tx *gorm.DB) error {
	p.calls++
	if p.fail != nil {
		return p.fail
	}
	for _, item := range p.items {
		var count int64
		if err := tx.Model(&seedItem{}).Where("name = ?", item.Name).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			if err := tx.Create(&seedItem{Name: item.Name}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func TestSeedRequiresCurrentSchema(t *testing.T) {
	configureMigrateTest(t)
	p := &testSeederPlugin{name: "demo", items: []seedItem{{Name: "one"}}}
	code, _, errOut := runMigrateCommand(t, []string{"seed"}, []plugin.Plugin{p})
	if code != 1 || !strings.Contains(errOut, "run db migrate up first") {
		t.Fatalf("seed on pending schema = %d %q", code, errOut)
	}
	if p.calls != 0 {
		t.Fatalf("seeder ran %d times on pending schema", p.calls)
	}
}

func TestSeedRunsIdempotentlyAndReportsNoSeeders(t *testing.T) {
	_, dbPath := configureMigrateTest(t)
	p := &testSeederPlugin{name: "demo", items: []seedItem{{Name: "one"}, {Name: "two"}}}
	if code, _, errOut := runMigrateCommand(t, []string{"migrate", "up"}, []plugin.Plugin{p}); code != 0 {
		t.Fatalf("migrate up = %d %q", code, errOut)
	}
	for run := 0; run < 2; run++ {
		code, out, errOut := runMigrateCommand(t, []string{"seed"}, []plugin.Plugin{p})
		if code != 0 || !strings.Contains(out, "seeded demo") {
			t.Fatalf("seed run %d = %d out=%q err=%q", run, code, out, errOut)
		}
	}
	if p.calls != 2 {
		t.Fatalf("seeder calls = %d, want 2", p.calls)
	}
	gdb := inspectDB(t, dbPath)
	var count int64
	if err := gdb.Model(&seedItem{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("seeded rows = %d, want 2", count)
	}
	code, out, errOut := runMigrateCommand(t, []string{"seed"}, nil)
	if code != 0 || !strings.Contains(out, "no seeders registered") {
		t.Fatalf("seed without seeders = %d out=%q err=%q", code, out, errOut)
	}
}

func TestSeedRollsBackAllSeedersOnFailure(t *testing.T) {
	_, dbPath := configureMigrateTest(t)
	first := &testSeederPlugin{name: "first", items: []seedItem{{Name: "a"}}}
	second := &testSeederPlugin{name: "second", items: []seedItem{{Name: "b"}}, fail: errors.New("boom")}
	plugins := []plugin.Plugin{first, second}
	if code, _, errOut := runMigrateCommand(t, []string{"migrate", "up"}, plugins); code != 0 {
		t.Fatalf("migrate up = %d %q", code, errOut)
	}
	code, _, errOut := runMigrateCommand(t, []string{"seed"}, plugins)
	if code != 1 || !strings.Contains(errOut, `seeder "second": boom`) {
		t.Fatalf("failing seed = %d %q", code, errOut)
	}
	gdb := inspectDB(t, dbPath)
	var count int64
	if err := gdb.Model(&seedItem{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("failed seed left %d rows; want rollback to 0", count)
	}
}

func TestSeedCommandArgumentsAndHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"seed", "--help"}, nil, &out, &errb); code != 0 || !strings.Contains(out.String(), "db seed") {
		t.Fatalf("seed help = %d out=%q err=%q", code, out.String(), errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := Run([]string{"seed", "extra"}, nil, &out, &errb); code != 2 || !strings.Contains(errb.String(), "unexpected arguments") {
		t.Fatalf("seed extra = %d out=%q err=%q", code, out.String(), errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := Run(nil, nil, &out, &errb); code != 0 || !strings.Contains(out.String(), "db seed") {
		t.Fatalf("usage = %d out=%q", code, out.String())
	}
	if code := Run([]string{"seed", "-bad"}, nil, &out, &errb); code != 2 {
		t.Fatalf("seed bad flag = %d", code)
	}
}
