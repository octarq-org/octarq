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
		".air.toml",
		".dockerignore",
		".gitignore",
		"Dockerfile",
		"README.md",
		"cmd/server/main.go",
		"go.mod",
		"modules/tickets/tickets.go",
		"octarq.yaml",
		"web/dist/index.html",
		"web/embed.go",
		"web/index.html",
		"web/package.json",
		"web/pnpm-workspace.yaml",
		"web/src/App.tsx",
		"web/src/api/generated/client.ts",
		"web/src/api/generated/hooks.ts",
		"web/src/api/generated/index.ts",
		"web/src/api/generated/schemas.ts",
		"web/src/api/generated/types.ts",
		"web/src/main.tsx",
		"web/src/styles.css",
		"web/tsconfig.json",
		"web/vite.config.ts",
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

	for _, relGo := range []string{"cmd/server/main.go", "modules/tickets/tickets.go", "web/embed.go"} {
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
		modPath + `/web"`,
		`ctx.HandleStatic("/app", webassets.Dist())`,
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
		`"@octarq/plugin-sdk": "^0.31.0"`,
		`"@tanstack/react-query": "^5.102.8"`,
		`"zod": "^4.5.4"`,
		`"vite": "^5.4.21"`,
		`"@vitejs/plugin-react": "^4.3.1"`,
		`"tailwindcss": "^4.0.0"`,
		`"@tailwindcss/vite": "^4.0.0"`,
		`"dev": "vite"`,
		`"build": "tsc --noEmit && vite build"`,
		`"typecheck": "tsc --noEmit"`,
		`"packageManager": "pnpm@11.8.0"`,
	} {
		if !strings.Contains(pkgStr, dep) {
			t.Errorf("web/package.json missing %q:\n%s", dep, pkgStr)
		}
	}
	workspaceYAML, _ := os.ReadFile(filepath.Join(dir, "web/pnpm-workspace.yaml"))
	workspaceStr := string(workspaceYAML)
	for _, substr := range []string{"onlyBuiltDependencies:", "- esbuild", "allowBuilds:", "esbuild: true", "verifyDepsBeforeRun: false"} {
		if !strings.Contains(workspaceStr, substr) {
			t.Errorf("web/pnpm-workspace.yaml missing %q:\n%s", substr, workspaceStr)
		}
	}

	viteConfig, _ := os.ReadFile(filepath.Join(dir, "web/vite.config.ts"))
	viteStr := string(viteConfig)
	for _, substr := range []string{`base: "/app/"`, `OCTARQ_PORT`, `"/api"`, `outDir: "dist"`, `emptyOutDir: true`} {
		if !strings.Contains(viteStr, substr) {
			t.Errorf("web/vite.config.ts missing %q:\n%s", substr, viteStr)
		}
	}

	appTSX, _ := os.ReadFile(filepath.Join(dir, "web/src/App.tsx"))
	appStr := string(appTSX)
	for _, substr := range []string{
		`from "@octarq/plugin-sdk"`,
		`useTicketsList`,
		`OctarqApiError`,
		`status === 401`,
		`status === 402`,
		`status === 404`,
		`Loading tickets`,
	} {
		if !strings.Contains(appStr, substr) {
			t.Errorf("web/src/App.tsx missing %q:\n%s", substr, appStr)
		}
	}

	embedGo, _ := os.ReadFile(filepath.Join(dir, "web/embed.go"))
	embedStr := string(embedGo)
	for _, substr := range []string{"package webassets", "//go:embed all:dist", "func Dist() fs.FS"} {
		if !strings.Contains(embedStr, substr) {
			t.Errorf("web/embed.go missing %q:\n%s", substr, embedStr)
		}
	}

	stylesCSS, _ := os.ReadFile(filepath.Join(dir, "web/src/styles.css"))
	stylesStr := string(stylesCSS)
	for _, substr := range []string{`@import "tailwindcss";`, `@octarq/plugin-sdk/dist/**/*.js`} {
		if !strings.Contains(stylesStr, substr) {
			t.Errorf("web/src/styles.css missing %q", substr)
		}
	}

	dockerfile, _ := os.ReadFile(filepath.Join(dir, "Dockerfile"))
	dockerStr := string(dockerfile)
	for _, substr := range []string{
		"pnpm install",
		"pnpm build",
		"CGO_ENABLED=0",
		"go build",
		"./cmd/server",
		"web/dist",
	} {
		if !strings.Contains(dockerStr, substr) {
			t.Errorf("Dockerfile missing %q:\n%s", substr, dockerStr)
		}
	}

	gitignore, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	gitignoreStr := string(gitignore)
	if !strings.Contains(gitignoreStr, "web/dist/assets/") {
		t.Errorf(".gitignore missing web/dist/assets/:\\n%s", gitignoreStr)
	}
	for _, line := range strings.Split(gitignoreStr, "\n") {
		if strings.TrimSpace(line) == "web/dist/" {
			t.Errorf(".gitignore must keep web/dist/index.html trackable:\\n%s", gitignoreStr)
		}
	}

	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	readmeStr := string(readme)
	for _, cmd := range []string{
		"cd web && pnpm install && pnpm build",
		"go build ./cmd/server",
		"octarq dev",
		"octarq codegen",
		"octarq new",
		"go run ./cmd/server db migrate status",
		"go run ./cmd/server db migrate up",
		"go run ./cmd/server db seed",
		"/app/",
		"/admin/",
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

func TestGenerateAppDefaultsDirToAppName(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := GenerateApp(AppOptions{Name: "billing"}); err != nil {
		t.Fatalf("GenerateApp: %v", err)
	}
	if _, err := os.Stat(filepath.Join("billing", "go.mod")); err != nil {
		t.Fatalf("default directory missing go.mod: %v", err)
	}
}

func TestGenerateAppFailsWhenOutputCannotBeWritten(t *testing.T) {
	base := t.TempDir()
	blocker := filepath.Join(base, "out")
	if err := os.WriteFile(blocker, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateApp(AppOptions{Name: "billing", Dir: blocker}); err == nil {
		t.Fatal("GenerateApp succeeded with a regular file as the output directory")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "cmd", "server", "main.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateApp(AppOptions{Name: "billing", Dir: dir, Force: true}); err == nil {
		t.Fatal("GenerateApp succeeded when a template path was already a directory")
	}
}
