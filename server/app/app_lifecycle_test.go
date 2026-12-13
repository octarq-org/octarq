package app

import (
	"os"
	"testing"
)

func TestAppLifecycleNew(t *testing.T) {
	tempDir := t.TempDir()
	a := bootApp(t)
	dbPath := a.cfg.DBDSN

	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("New() returned without opening the database: %v", err)
	}
	var tables int
	if err := a.gdb.Raw(`SELECT count(*) FROM sqlite_master WHERE type='table'`).Scan(&tables).Error; err != nil {
		t.Fatalf("querying schema: %v", err)
	}
	if tables != 0 {
		t.Errorf("New() migrated %d tables; migration belongs to Run(), after plugins register their models", tables)
	}

	if got := a.WithWebFS(os.DirFS(tempDir)); got != a {
		t.Error("WithWebFS must return the same app for chaining")
	}
	if a.webFS == nil {
		t.Error("WithWebFS did not record the override, so the embedded dashboard would still be served")
	}
}
