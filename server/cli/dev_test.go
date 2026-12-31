package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

const devTestSpec = `{
  "openapi": "3.1.0",
  "info": {"title": "dev-probe", "version": "0.0.0"},
  "paths": {
    "/api/tickets/list": {
      "get": {
        "operationId": "tickets_list",
        "summary": "List sample tickets",
        "responses": {
          "200": {
            "description": "OK",
            "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ListOutput"}}}
          }
        }
      }
    }
  },
  "components": {
    "schemas": {
      "Ticket": {
        "type": "object",
        "required": ["id", "title", "status"],
        "properties": {
          "id": {"type": "string"},
          "title": {"type": "string"},
          "status": {"type": "string"}
        }
      },
      "ListOutput": {
        "type": "object",
        "required": ["items"],
        "properties": {
          "items": {"type": "array", "items": {"$ref": "#/components/schemas/Ticket"}}
        }
      }
    }
  }
}`

func writeDevApp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "octarq.yaml"), []byte("codegen:\n  spec: openapi.json\n  out: web/src/api/generated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "openapi.json"), []byte(devTestSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "modules", "sample"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "cmd", "server"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func writeDevStub(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func waitForDev(t *testing.T, timeout time.Duration, desc string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", desc)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func devStubLookPath(airPath, pnpmPath string) func(string) (string, error) {
	return func(name string) (string, error) {
		switch name {
		case "air":
			if airPath == "" {
				return "", errors.New("not found")
			}
			return airPath, nil
		case "pnpm":
			if pnpmPath == "" {
				return "", errors.New("not found")
			}
			return pnpmPath, nil
		default:
			return "", errors.New("not found")
		}
	}
}

func TestRunDevHelp(t *testing.T) {
	var out, errb syncBuffer
	code := runDev([]string{"--help"}, &out, &errb, devRuntime{signals: make(chan os.Signal)})
	if code != 0 {
		t.Fatalf("runDev --help exit = %d, want 0", code)
	}
	for _, want := range []string{"--dir", "--port", "--web-port", "octarq.yaml", "air", "GOPATH", "pnpm", "must differ"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("dev help missing %q:\n%s", want, out.String())
		}
	}
}

func TestRunDevRejectsInvalidConfigurationBeforeSpawn(t *testing.T) {
	appDir := writeDevApp(t)
	noAir := writeDevStub(t, t.TempDir(), "air", "#!/bin/sh\nexit 1\n")
	noPnpm := writeDevStub(t, t.TempDir(), "pnpm", "#!/bin/sh\nexit 1\n")

	tests := []struct {
		name    string
		args    []string
		rt      devRuntime
		wantErr string
	}{
		{
			name:    "missing octarq.yaml",
			args:    []string{"--dir", t.TempDir()},
			rt:      devRuntime{lookPath: devStubLookPath(noAir, noPnpm), gopath: func() (string, error) { return "", errors.New("no gopath") }, signals: make(chan os.Signal)},
			wantErr: "octarq.yaml not found",
		},
		{
			name:    "invalid backend port",
			args:    []string{"--dir", appDir, "--port", "abc"},
			rt:      devRuntime{lookPath: devStubLookPath(noAir, noPnpm), signals: make(chan os.Signal)},
			wantErr: "invalid --port",
		},
		{
			name:    "out of range backend port",
			args:    []string{"--dir", appDir, "--port", "70000"},
			rt:      devRuntime{lookPath: devStubLookPath(noAir, noPnpm), signals: make(chan os.Signal)},
			wantErr: "invalid --port",
		},
		{
			name:    "blank web port",
			args:    []string{"--dir", appDir, "--web-port", " "},
			rt:      devRuntime{lookPath: devStubLookPath(noAir, noPnpm), signals: make(chan os.Signal)},
			wantErr: "--web-port requires a port number",
		},
		{
			name:    "duplicate ports",
			args:    []string{"--dir", appDir, "--port", "9000", "--web-port", "9000"},
			rt:      devRuntime{lookPath: devStubLookPath(noAir, noPnpm), signals: make(chan os.Signal)},
			wantErr: "backend port and web port must differ",
		},
		{
			name:    "missing air",
			args:    []string{"--dir", appDir},
			rt:      devRuntime{lookPath: devStubLookPath("", noPnpm), gopath: func() (string, error) { return t.TempDir(), nil }, signals: make(chan os.Signal)},
			wantErr: "air not found",
		},
		{
			name:    "missing pnpm",
			args:    []string{"--dir", appDir},
			rt:      devRuntime{lookPath: devStubLookPath(noAir, ""), signals: make(chan os.Signal)},
			wantErr: "pnpm not found",
		},
		{
			name:    "blank dir flag",
			args:    []string{"--dir", " "},
			rt:      devRuntime{lookPath: devStubLookPath(noAir, noPnpm), signals: make(chan os.Signal)},
			wantErr: "--dir requires a directory path",
		},
		{
			name:    "unexpected argument",
			args:    []string{"--dir", appDir, "extra"},
			rt:      devRuntime{lookPath: devStubLookPath(noAir, noPnpm), signals: make(chan os.Signal)},
			wantErr: "unexpected arguments",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errb syncBuffer
			if code := runDev(tt.args, &out, &errb, tt.rt); code == 0 {
				t.Fatalf("runDev exit = 0, want non-zero; stdout=%s", out.String())
			}
			if !strings.Contains(errb.String(), tt.wantErr) {
				t.Errorf("stderr = %q, want %q", errb.String(), tt.wantErr)
			}
		})
	}
}

func TestResolveAirFallsBackToGOPATHBin(t *testing.T) {
	gopath := t.TempDir()
	binDir := filepath.Join(gopath, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	airPath := writeDevStub(t, binDir, "air", "#!/bin/sh\nexit 0\n")
	got, err := resolveAir(devRuntime{
		lookPath: func(string) (string, error) { return "", errors.New("not found") },
		gopath:   func() (string, error) { return gopath, nil },
	})
	if err != nil {
		t.Fatalf("resolveAir: %v", err)
	}
	if got != airPath {
		t.Errorf("resolveAir = %q, want %q", got, airPath)
	}
}

func TestRunDevCodegenFailureStopsBeforeSpawn(t *testing.T) {
	appDir := writeDevApp(t)
	logPath := filepath.Join(t.TempDir(), "stub.log")
	t.Setenv("STUB_LOG", logPath)
	stubDir := t.TempDir()
	airPath := writeDevStub(t, stubDir, "air", "#!/bin/sh\necho air >> \"$STUB_LOG\"\n")
	pnpmPath := writeDevStub(t, stubDir, "pnpm", "#!/bin/sh\necho pnpm >> \"$STUB_LOG\"\n")
	var out, errb syncBuffer
	code := runDev([]string{"--dir", appDir, "--port", "18765", "--web-port", "15173"}, &out, &errb, devRuntime{
		lookPath: devStubLookPath(airPath, pnpmPath),
		gopath:   func() (string, error) { return "", errors.New("no gopath") },
		signals:  make(chan os.Signal),
		codegen: func(args []string, stdout, stderr io.Writer) int {
			_, _ = stderr.Write([]byte("stop\n"))
			return 1
		},
	})
	if code == 0 {
		t.Fatal("runDev exit = 0, want non-zero on codegen failure")
	}
	if !strings.Contains(errb.String(), "[octarq dev] codegen failed:") {
		t.Errorf("stderr = %q, want structured codegen failure", errb.String())
	}
	if _, err := os.Stat(logPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stub log exists, tools were spawned before codegen failure: %v", err)
	}
}

func TestRunDevSpawnsWatchesAndStopsChildren(t *testing.T) {
	appDir := writeDevApp(t)
	logPath := filepath.Join(t.TempDir(), "stub.log")
	t.Setenv("STUB_LOG", logPath)
	stubDir := t.TempDir()
	airPath := writeDevStub(t, stubDir, "air", `#!/bin/sh
echo "air cwd=$PWD port=$OCTARQ_PORT listen=$OCTARQ_LISTEN mount=$OCTARQ_DEV_MOUNT_PROXY" >> "$STUB_LOG"
trap 'echo "air term" >> "$STUB_LOG"; exit 0' TERM INT
sleep 60
exit 0
`)
	pnpmPath := writeDevStub(t, stubDir, "pnpm", `#!/bin/sh
echo "pnpm cwd=$PWD args=$* port=$OCTARQ_PORT" >> "$STUB_LOG"
trap 'echo "pnpm term" >> "$STUB_LOG"; exit 0' TERM INT
sleep 60
exit 0
`)
	var out, errb syncBuffer
	signals := make(chan os.Signal, 1)
	exitCh := make(chan int, 1)
	go func() {
		exitCh <- runDev([]string{"--dir", appDir, "--port", "18765", "--web-port", "15173"}, &out, &errb, devRuntime{
			lookPath: devStubLookPath(airPath, pnpmPath),
			gopath:   func() (string, error) { return "", errors.New("no gopath") },
			signals:  signals,
			codegen:  RunCodegen,
		})
	}()

	waitForDev(t, 5*time.Second, "ready URLs", func() bool {
		return strings.Contains(out.String(), "http://localhost:18765/admin/") && strings.Contains(out.String(), "http://localhost:15173/app/")
	})
	waitForDev(t, 5*time.Second, "stub processes", func() bool {
		data, err := os.ReadFile(logPath)
		if err != nil {
			return false
		}
		s := string(data)
		return strings.Contains(s, "air cwd=") && strings.Contains(s, "pnpm cwd=")
	})
	logBytes, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	logStr := string(logBytes)
	resolvedAppDir, err := filepath.EvalSymlinks(appDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"air cwd=" + resolvedAppDir,
		"port=18765",
		"listen=:18765",
		"mount=http://localhost:15173",
		"pnpm cwd=" + filepath.Join(resolvedAppDir, "web"),
		"args=dev -- --port 15173",
	} {
		if !strings.Contains(logStr, want) {
			t.Errorf("stub log missing %q:\n%s", want, logStr)
		}
	}
	for _, rel := range []string{"types.ts", "schemas.ts", "client.ts", "hooks.ts", "index.ts"} {
		if _, err := os.Stat(filepath.Join(appDir, "web/src/api/generated", rel)); err != nil {
			t.Errorf("initial codegen did not generate %s: %v", rel, err)
		}
	}

	if err := os.WriteFile(filepath.Join(appDir, "modules", "sample", "sample.go"), []byte("package sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForDev(t, 5*time.Second, "types regenerated", func() bool {
		return strings.Contains(out.String(), "[octarq dev] types regenerated")
	})

	if err := os.WriteFile(filepath.Join(appDir, "octarq.yaml"), []byte("codegen:\n  spec: missing.json\n  out: web/src/api/generated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForDev(t, 5*time.Second, "codegen failure", func() bool {
		return strings.Contains(errb.String(), "[octarq dev] codegen failed:")
	})
	if err := os.WriteFile(filepath.Join(appDir, "octarq.yaml"), []byte("codegen:\n  spec: openapi.json\n  out: web/src/api/generated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForDev(t, 5*time.Second, "recovery regeneration", func() bool {
		return strings.Count(out.String(), "[octarq dev] types regenerated") >= 2
	})

	signals <- os.Interrupt
	select {
	case code := <-exitCh:
		if code != 0 {
			t.Fatalf("runDev exit after interrupt = %d, want 0; stderr=%s", code, errb.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runDev did not stop after interrupt")
	}
	waitForDev(t, 2*time.Second, "children terminated", func() bool {
		data, err := os.ReadFile(logPath)
		if err != nil {
			return false
		}
		return strings.Contains(string(data), "air term") || strings.Contains(string(data), "pnpm term")
	})
}

func TestRunDevUnexpectedChildExitStopsTheOther(t *testing.T) {
	appDir := writeDevApp(t)
	logPath := filepath.Join(t.TempDir(), "stub.log")
	t.Setenv("STUB_LOG", logPath)
	stubDir := t.TempDir()
	airPath := writeDevStub(t, stubDir, "air", `#!/bin/sh
echo "air started" >> "$STUB_LOG"
trap 'echo "air term" >> "$STUB_LOG"; exit 0' TERM INT
sleep 60
exit 0
`)
	pnpmPath := writeDevStub(t, stubDir, "pnpm", `#!/bin/sh
echo "pnpm exits" >> "$STUB_LOG"
exit 3
`)
	var out, errb syncBuffer
	exitCh := make(chan int, 1)
	go func() {
		exitCh <- runDev([]string{"--dir", appDir, "--port", "18765", "--web-port", "15173"}, &out, &errb, devRuntime{
			lookPath: devStubLookPath(airPath, pnpmPath),
			gopath:   func() (string, error) { return "", errors.New("no gopath") },
			codegen:  RunCodegen,
		})
	}()
	select {
	case code := <-exitCh:
		if code == 0 {
			t.Fatal("runDev exit = 0, want non-zero after unexpected pnpm exit")
		}
	case <-time.After(15 * time.Second):
		t.Fatal("runDev did not return after unexpected pnpm exit")
	}
	if !strings.Contains(errb.String(), "[octarq dev] pnpm exited unexpectedly") {
		t.Errorf("stderr = %q, want unexpected pnpm exit message", errb.String())
	}
}

func TestResolveDevPortDefaults(t *testing.T) {
	got, err := resolveDevPort("port", "--port", "OCTARQ_PORT", "", false, "", defaultDevPort)
	if err != nil || got != "8680" {
		t.Fatalf("fallback port = %q, err=%v; want 8680", got, err)
	}
	got, err = resolveDevPort("port", "--port", "OCTARQ_PORT", "", false, "19001", defaultDevPort)
	if err != nil || got != "19001" {
		t.Fatalf("env port = %q, err=%v; want 19001", got, err)
	}
	got, err = resolveDevPort("port", "--port", "OCTARQ_PORT", "19002", true, "19001", defaultDevPort)
	if err != nil || got != "19002" {
		t.Fatalf("flag port = %q, err=%v; want 19002", got, err)
	}
	if _, err := resolveDevPort("port", "--port", "OCTARQ_PORT", "bad", true, "", defaultDevPort); err == nil {
		t.Fatal("invalid flag port accepted")
	}
	got, err = resolveDevPort("webPort", "--web-port", "", "", false, "", defaultDevWebPort)
	if err != nil || got != "5173" {
		t.Fatalf("web port = %q, err=%v; want 5173", got, err)
	}
}

func TestRunDevEntryPointPrintsHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if code := RunDev([]string{"--help"}, &out, &errb); code != 0 {
		t.Fatalf("RunDev --help exit = %d, want 0; stderr=%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "octarq.yaml") || !strings.Contains(out.String(), "--web-port") {
		t.Errorf("RunDev --help output = %q, want documented flags and requirements", out.String())
	}
}

func TestGoEnvGOPATHReturnsValueAndFailsWhenGoIsUnavailable(t *testing.T) {
	value, err := goEnvGOPATH()
	if err != nil || strings.TrimSpace(value) == "" {
		t.Fatalf("goEnvGOPATH() = %q, %v; want a GOPATH", value, err)
	}
	t.Setenv("PATH", "")
	if _, err := goEnvGOPATH(); err == nil {
		t.Fatal("goEnvGOPATH() succeeded with an empty PATH")
	}
}

func TestRunDevFlagParsingEdgesAndDefaultDirectory(t *testing.T) {
	var out, errb bytes.Buffer
	if code := runDev([]string{"--unknown-flag"}, &out, &errb, devRuntime{}); code != 1 {
		t.Fatalf("unknown flag exit = %d, want 1", code)
	}
	if !strings.Contains(errb.String(), "flag provided but not defined") {
		t.Errorf("stderr = %q, want unknown flag error", errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := runDev([]string{"--dir", "somewhere", "-h"}, &out, &errb, devRuntime{}); code != 0 {
		t.Fatalf("flag help exit = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "octarq.yaml") {
		t.Errorf("flag help output = %q, want dev help", out.String())
	}
	t.Chdir(writeDevApp(t))
	out.Reset()
	errb.Reset()
	code := runDev(nil, &out, &errb, devRuntime{
		lookPath: func(string) (string, error) { return "", errors.New("not found") },
		gopath:   func() (string, error) { return "", errors.New("no gopath") },
		signals:  make(chan os.Signal),
		codegen:  func([]string, io.Writer, io.Writer) int { return 0 },
	})
	if code != 1 || !strings.Contains(errb.String(), "air not found") {
		t.Fatalf("default dir runDev exit = %d, stderr = %q; want air not found failure", code, errb.String())
	}
}

func TestRunDevStartFailures(t *testing.T) {
	t.Run("air", func(t *testing.T) {
		appDir := writeDevApp(t)
		pnpmPath := writeDevStub(t, t.TempDir(), "pnpm", "#!/bin/sh\nexit 0\n")
		var out, errb syncBuffer
		code := runDev([]string{"--dir", appDir, "--port", "18765", "--web-port", "15173"}, &out, &errb, devRuntime{
			lookPath: func(name string) (string, error) {
				if name == "air" {
					return filepath.Join(t.TempDir(), "missing-air"), nil
				}
				return pnpmPath, nil
			},
			gopath:  func() (string, error) { return "", errors.New("no gopath") },
			signals: make(chan os.Signal),
			codegen: func([]string, io.Writer, io.Writer) int { return 0 },
		})
		if code != 1 || !strings.Contains(errb.String(), "failed to start air") {
			t.Fatalf("runDev exit = %d, stderr = %q; want failed to start air", code, errb.String())
		}
	})
	t.Run("pnpm", func(t *testing.T) {
		appDir := writeDevApp(t)
		stubDir := t.TempDir()
		airPath := writeDevStub(t, stubDir, "air", "#!/bin/sh\ntrap 'exit 0' TERM INT\nsleep 30\n")
		var out, errb syncBuffer
		code := runDev([]string{"--dir", appDir, "--port", "18765", "--web-port", "15173"}, &out, &errb, devRuntime{
			lookPath: func(name string) (string, error) {
				if name == "air" {
					return airPath, nil
				}
				return filepath.Join(stubDir, "missing-pnpm"), nil
			},
			gopath:  func() (string, error) { return "", errors.New("no gopath") },
			signals: make(chan os.Signal),
			codegen: func([]string, io.Writer, io.Writer) int { return 0 },
		})
		if code != 1 || !strings.Contains(errb.String(), "failed to start pnpm") {
			t.Fatalf("runDev exit = %d, stderr = %q; want failed to start pnpm", code, errb.String())
		}
	})
}

func TestRunDevUnexpectedAirExitStopsTheOther(t *testing.T) {
	appDir := writeDevApp(t)
	logPath := filepath.Join(t.TempDir(), "stub.log")
	t.Setenv("STUB_LOG", logPath)
	stubDir := t.TempDir()
	airPath := writeDevStub(t, stubDir, "air", "#!/bin/sh\necho \"air exits\" >> \"$STUB_LOG\"\nexit 4\n")
	pnpmPath := writeDevStub(t, stubDir, "pnpm", "#!/bin/sh\ntrap 'echo \"pnpm term\" >> \"$STUB_LOG\"; exit 0' TERM INT\nsleep 60\n")
	var out, errb syncBuffer
	exitCh := make(chan int, 1)
	go func() {
		exitCh <- runDev([]string{"--dir", appDir, "--port", "18765", "--web-port", "15173"}, &out, &errb, devRuntime{
			lookPath: devStubLookPath(airPath, pnpmPath),
			gopath:   func() (string, error) { return "", errors.New("no gopath") },
			signals:  make(chan os.Signal),
			codegen:  RunCodegen,
		})
	}()
	select {
	case code := <-exitCh:
		if code == 0 {
			t.Fatal("runDev exit = 0, want non-zero after unexpected air exit")
		}
	case <-time.After(15 * time.Second):
		t.Fatal("runDev did not return after unexpected air exit")
	}
	if !strings.Contains(errb.String(), "[octarq dev] air exited unexpectedly") {
		t.Errorf("stderr = %q, want unexpected air exit message", errb.String())
	}
}

func TestDevHelperEdges(t *testing.T) {
	if got := codegenFailureMessage("", 7); got != "exit code 7" {
		t.Errorf("codegenFailureMessage empty = %q, want exit code 7", got)
	}
	if got := codegenFailureMessage(" boom \n", 1); got != "boom" {
		t.Errorf("codegenFailureMessage = %q, want boom", got)
	}
	if got := describeChildExit(nil); got != "exit status 0" {
		t.Errorf("describeChildExit(nil) = %q, want exit status 0", got)
	}
	if got := describeChildExit(errors.New("status 3")); got != "status 3" {
		t.Errorf("describeChildExit(err) = %q, want status 3", got)
	}
	env := withEnv([]string{"A=1", "B=2", "BROKEN"}, map[string]string{"B": "3", "C": "4"})
	joined := strings.Join(env, ",")
	for _, want := range []string{"A=1", "B=3", "C=4", "BROKEN"} {
		if !strings.Contains(joined, want) {
			t.Errorf("withEnv missing %q: %v", want, env)
		}
	}
	if strings.Contains(joined, "B=2") {
		t.Errorf("withEnv kept overridden entry: %v", env)
	}
}

func TestStartCodegenWatcherRejectsMissingDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	yamlPath := filepath.Join(t.TempDir(), "octarq.yaml")
	if _, err := startCodegenWatcher(missing, yamlPath, io.Discard, io.Discard, func([]string, io.Writer, io.Writer) int { return 0 }); err == nil {
		t.Fatal("startCodegenWatcher succeeded for a missing directory")
	}
}

func TestAddDevWatchTreeHandlesMissingFilesAndSkippedDirectories(t *testing.T) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watcher.Close() })
	base := t.TempDir()
	if err := addDevWatchTree(watcher, filepath.Join(base, "missing")); err != nil {
		t.Fatalf("missing path: %v", err)
	}
	file := filepath.Join(base, "plain.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := addDevWatchTree(watcher, file); err != nil {
		t.Fatalf("file path: %v", err)
	}
	root := filepath.Join(base, "tree")
	for _, sub := range []string{"keep", ".git", "node_modules"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "keep", "file.go"), []byte("package keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := addDevWatchTree(watcher, root); err != nil {
		t.Fatalf("tree path: %v", err)
	}
}
