package app

import "testing"

func TestCharacterization_AppLifecycleAndPlugins(t *testing.T) {
	a := bootApp(t)

	if a.DB() == nil {
		t.Fatal("expected non-nil DB() from initialized App")
	}

	if len(a.Plugins()) != 0 {
		t.Fatalf("expected 0 plugins initially, got %d", len(a.Plugins()))
	}

	p := testDummyPlugin{name: "test-plugin"}
	a.Use(p)

	if len(a.Plugins()) != 1 {
		t.Fatalf("expected 1 plugin after Use(), got %d", len(a.Plugins()))
	}
	if a.Plugins()[0].Name() != "test-plugin" {
		t.Fatalf("expected plugin name 'test-plugin', got %q", a.Plugins()[0].Name())
	}
}
