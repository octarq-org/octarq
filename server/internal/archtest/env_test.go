package archtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServerPackageReadsNoEnvDirectly(t *testing.T) {
	dir := filepath.Join("..", "server")
	if _, err := os.Stat(dir); err != nil {
		dir = filepath.Join("internal", "server")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		src := string(b)
		for _, marker := range []string{"os.Getenv(", "os.LookupEnv("} {
			if strings.Contains(src, marker) {
				t.Errorf("internal/server/%s reads env via %s; config owns the environment and passes values through RuntimeSettings", name, marker)
			}
		}
	}
}

func TestServerRuntimeSettingsComeFromOneBuilder(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "app", "app_server.go"))
	if err != nil {
		t.Fatalf("read app_server.go: %v", err)
	}
	if !strings.Contains(string(b), "a.runtimeSettings(p)") {
		t.Error("app_server.go must build RuntimeSettings through a.runtimeSettings so new settings cannot be wired in only one place")
	}
}
