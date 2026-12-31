package scaffold

import (
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGenerateAppProducesValidSkeleton(t *testing.T) {
	dir := t.TempDir()
	const modPath = "example/acme-ops"
	created, err := GenerateApp(AppOptions{
		Name:    "acme-ops",
		Dir:     dir,
		Module:  modPath,
		Version: "v0.9.0",
	})
	if err != nil {
		t.Fatalf("GenerateApp: %v", err)
	}

	want := []string{
		".gitignore",
		"Dockerfile",
		"README.md",
		"cmd/server/main.go",
		"go.mod",
		"modules/tickets/tickets.go",
		"octarq.yaml",
		"web/Page.tsx",
		"web/index.ts",
		"web/package.json",
		"web/tsconfig.json",
	}
	for _, f := range want {
		if !slices.Contains(created, f) {
			t.Errorf("expected %s to be generated; got %v", f, created)
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f))); err != nil {
			t.Errorf("missing generated file %s: %v", f, err)
		}
	}

	for _, f := range created {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if strings.Contains(string(b), "{{") {
			t.Errorf("%s still contains an unrendered placeholder", f)
		}
	}

	for _, relGo := range []string{"cmd/server/main.go", "modules/tickets/tickets.go"} {
		goPath := filepath.Join(dir, filepath.FromSlash(relGo))
		src, err := os.ReadFile(goPath)
		if err != nil {
			t.Fatalf("read %s: %v", relGo, err)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), goPath, src, parser.AllErrors); err != nil {
			t.Fatalf("generated %s does not parse: %v", relGo, err)
		}
		formatted, err := format.Source(src)
		if err != nil {
			t.Fatalf("gofmt %s: %v", relGo, err)
		}
		if string(formatted) != string(src) {
			t.Errorf("generated %s is not gofmt-clean", relGo)
		}
	}

	mod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	modStr := string(mod)
	for _, substr := range []string{
		"module " + modPath,
		"go 1.27.5",
		"v0.9.0",
	} {
		if !strings.Contains(modStr, substr) {
			t.Errorf("go.mod missing %q:\n%s", substr, modStr)
		}
	}

	mainGo, _ := os.ReadFile(filepath.Join(dir, "cmd/server/main.go"))
	mainStr := string(mainGo)
	for _, substr := range []string{
		"server/boot",
		modPath + "/modules/tickets",
		"boot.Run(",
		"tickets.Plugin{}",
	} {
		if !strings.Contains(mainStr, substr) {
			t.Errorf("cmd/server/main.go missing %q:\n%s", substr, mainStr)
		}
	}
	if strings.Contains(mainStr, "OCTARQ_PLUGINS") {
		t.Error("cmd/server/main.go must not reference OCTARQ_PLUGINS")
	}

	ticketsGo, _ := os.ReadFile(filepath.Join(dir, "modules/tickets/tickets.go"))
	ticketsStr := string(ticketsGo)
	for _, substr := range []string{
		`func (Plugin) Name() string { return "tickets" }`,
		"Describe() plugin.Info",
		"Menus() []plugin.MenuItem",
		"plugin.RegisterEndpoint",
		"ExposeMCP:   true",
		"RequireAuth: true",
		"/api/tickets/list",
	} {
		if !strings.Contains(ticketsStr, substr) {
			t.Errorf("modules/tickets/tickets.go missing %q:\n%s", substr, ticketsStr)
		}
	}

	yamlBytes, _ := os.ReadFile(filepath.Join(dir, "octarq.yaml"))
	yamlStr := string(yamlBytes)
	for _, key := range []string{
		"name: acme-ops",
		"module: " + modPath,
		"go:",
		"web:",
		"plugins:",
		"codegen:",
		"openapi: go run ./cmd/server openapi",
		"out: web/src/api/generated",
	} {
		if !strings.Contains(yamlStr, key) {
			t.Errorf("octarq.yaml missing %q:\n%s", key, yamlStr)
		}
	}

	pkgBytes, _ := os.ReadFile(filepath.Join(dir, "web/package.json"))
	pkgStr := string(pkgBytes)
	for _, dep := range []string{
		`"@tanstack/react-query": "^5.102.8"`,
		`"zod": "^4.5.4"`,
	} {
		if !strings.Contains(pkgStr, dep) {
			t.Errorf("web/package.json missing %q:\n%s", dep, pkgStr)
		}
	}

	dockerfile, _ := os.ReadFile(filepath.Join(dir, "Dockerfile"))
	if !strings.Contains(string(dockerfile), "go build") || !strings.Contains(string(dockerfile), "./cmd/server") {
		t.Errorf("Dockerfile missing go build ./cmd/server:\n%s", dockerfile)
	}

	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	readmeStr := string(readme)
	for _, cmd := range []string{
		"go mod tidy",
		"go build ./cmd/server",
		"go run ./cmd/server",
		"go run ./cmd/server openapi",
		"go run ./cmd/server mcp",
	} {
		if !strings.Contains(readmeStr, cmd) {
			t.Errorf("README.md missing command %q", cmd)
		}
	}
}

func TestGenerateAppDefaults(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "out")
	if _, err := GenerateApp(AppOptions{Name: "billing", Dir: dir}); err != nil {
		t.Fatalf("GenerateApp: %v", err)
	}
	mod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	if !strings.Contains(string(mod), "github.com"+"/you/billing") {
		t.Errorf("default module path missing:\n%s", mod)
	}
	if !strings.Contains(string(mod), DefaultOctarqVersion) {
		t.Errorf("default octarq version missing:\n%s", mod)
	}
}

func TestGenerateAppRejectsBadNames(t *testing.T) {
	for _, name := range []string{"", "App", "1app", "has space", "trailing-", "-lead", "under_score"} {
		if _, err := GenerateApp(AppOptions{Name: name, Dir: t.TempDir()}); err == nil {
			t.Errorf("expected error for invalid app name %q", name)
		}
	}
}

func TestGenerateAppRefusesNonEmptyDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateApp(AppOptions{Name: "billing", Dir: dir}); err == nil {
		t.Error("expected refusal to write into a non-empty directory")
	}
	if _, err := GenerateApp(AppOptions{Name: "billing", Dir: dir, Force: true}); err != nil {
		t.Errorf("Force should allow overwrite: %v", err)
	}
}
