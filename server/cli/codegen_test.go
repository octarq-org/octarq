package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const minimalCodegenSpec = `{
  "openapi": "3.1.0",
  "info": { "title": "CLI Test", "version": "1.0.0" },
  "paths": {
    "/api/ping": {
      "get": {
        "operationId": "ping",
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "required": ["ok"],
                  "properties": { "ok": { "type": "boolean" } }
                }
              }
            }
          }
        }
      }
    }
  }
}`

func TestExecuteCodegenHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Execute(context.Background(), []string{"codegen", "--help"}, &out, &errb, testDeps()); code != 0 {
		t.Fatalf("codegen help exit = %d, want 0: %s", code, errb.String())
	}
	for _, want := range []string{"--spec", "--out", "--config", "octarq.yaml", "codegen:", "openapi:"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("codegen help missing %q:\n%s", want, out.String())
		}
	}
}

func TestExecuteCodegenDelegatesFlags(t *testing.T) {
	var got []string
	d := testDeps()
	d.Codegen = func(args []string) int { got = args; return 0 }
	var out, errb bytes.Buffer
	if code := Execute(context.Background(), []string{"codegen", "--spec", "a.json", "--out", "out", "--config", "octarq.yaml"}, &out, &errb, d); code != 0 {
		t.Fatalf("codegen exit = %d, want 0: %s", code, errb.String())
	}
	joined := strings.Join(got, " ")
	for _, want := range []string{"--spec a.json", "--out out", "--config octarq.yaml"} {
		if !strings.Contains(joined, want) {
			t.Errorf("forwarded args %q missing %q", joined, want)
		}
	}
}

func TestRunCodegenWithSpecFile(t *testing.T) {
	tmp := t.TempDir()
	specPath := filepath.Join(tmp, "openapi.json")
	outDir := filepath.Join(tmp, "gen")
	if err := os.WriteFile(specPath, []byte(minimalCodegenSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := RunCodegen([]string{"--spec", specPath, "--out", outDir}, &out, &errb); code != 0 {
		t.Fatalf("RunCodegen exit = %d, want 0: %s", code, errb.String())
	}
	for _, name := range []string{"types.ts", "schemas.ts", "client.ts", "hooks.ts", "index.ts"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Errorf("missing generated file %s: %v", name, err)
		}
	}
}

func TestRunCodegenFromStdin(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "gen")
	var out, errb bytes.Buffer
	if code := runCodegenWithStdin([]string{"--spec", "-", "--out", outDir}, strings.NewReader(minimalCodegenSpec), &out, &errb); code != 0 {
		t.Fatalf("runCodegenWithStdin exit = %d, want 0: %s", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(outDir, "client.ts")); err != nil {
		t.Errorf("missing client.ts: %v", err)
	}
}

func TestRunCodegenWithConfigSpec(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "spec.json"), []byte(minimalCodegenSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(tmp, "octarq.yaml")
	cfg := "codegen:\n  spec: spec.json\n  out: generated\n"
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := RunCodegen([]string{"--config", cfgPath}, &out, &errb); code != 0 {
		t.Fatalf("RunCodegen config spec exit = %d, want 0: %s", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(tmp, "generated", "hooks.ts")); err != nil {
		t.Errorf("missing generated/hooks.ts: %v", err)
	}
}

func TestRunCodegenWithConfigOpenAPICommand(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "spec.json"), []byte(minimalCodegenSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(tmp, "octarq.yaml")
	cfg := "codegen:\n  openapi: cat spec.json\n  out: from-cmd\n"
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := RunCodegen([]string{"--config", cfgPath}, &out, &errb); code != 0 {
		t.Fatalf("RunCodegen config openapi cmd exit = %d, want 0: %s", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(tmp, "from-cmd", "index.ts")); err != nil {
		t.Errorf("missing from-cmd/index.ts: %v", err)
	}
}

func TestRunCodegenFailClosedLeavesNoOutput(t *testing.T) {
	tmp := t.TempDir()
	missingOut := filepath.Join(tmp, "missing-out")
	var out, errb bytes.Buffer
	if code := RunCodegen([]string{"--config", filepath.Join(tmp, "missing.yaml"), "--out", missingOut}, &out, &errb); code == 0 {
		t.Fatal("expected non-zero exit for missing config")
	}
	if _, err := os.Stat(missingOut); err == nil {
		t.Error("expected no output directory on missing config")
	}

	ambiguousCfg := filepath.Join(tmp, "ambiguous.yaml")
	if err := os.WriteFile(ambiguousCfg, []byte("codegen:\n  spec: a.json\n  openapi: echo {}\n  out: bad-out\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errb.Reset()
	if code := RunCodegen([]string{"--config", ambiguousCfg}, &out, &errb); code == 0 {
		t.Fatal("expected non-zero exit for ambiguous config")
	}
	if _, err := os.Stat(filepath.Join(tmp, "bad-out")); err == nil {
		t.Error("expected no output directory on ambiguous config")
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("stdin broken")
}

func TestRunCodegenRejectsInvalidInputAndCommandFailures(t *testing.T) {
	tmp := t.TempDir()
	write := func(name, body string) string {
		t.Helper()
		p := filepath.Join(tmp, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	badYAML := write("bad.yaml", "codegen: [")
	noSection := write("no-section.yaml", "name: demo\n")
	emptySection := write("empty-section.yaml", "codegen:\n  out: ignored-out\n")
	missingSpec := write("missing-spec.yaml", "codegen:\n  spec: absent.json\n  out: absent-out\n")
	openapiFails := write("openapi-fails.yaml", "codegen:\n  openapi: \"echo boom >&2; exit 3\"\n  out: fail-out\n")
	write("spec.json", minimalCodegenSpec)
	defaultOutCfg := write("default-out.yaml", "codegen:\n  spec: spec.json\n")

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"unknown_flag", []string{"--unknown"}, "flag provided but not defined"},
		{"extra_arg", []string{"--spec", "a.json", "extra"}, "unexpected arguments"},
		{"blank_spec", []string{"--spec", " "}, "--spec requires"},
		{"blank_out", []string{"--out", " "}, "--out requires"},
		{"blank_config", []string{"--config", " "}, "--config requires"},
		{"bad_yaml", []string{"--config", badYAML}, "parse config"},
		{"missing_section", []string{"--config", noSection}, "missing codegen section"},
		{"empty_section", []string{"--config", emptySection}, "must specify either spec or openapi"},
		{"missing_spec_file", []string{"--config", missingSpec}, "read spec"},
		{"openapi_command_failure", []string{"--config", openapiFails}, "boom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := RunCodegen(tc.args, &out, &errb); code == 0 {
				t.Fatalf("RunCodegen(%v) exit = 0, want failure; stdout=%s", tc.args, out.String())
			}
			if !strings.Contains(errb.String(), tc.want) {
				t.Errorf("stderr = %q, want substring %q", errb.String(), tc.want)
			}
		})
	}

	t.Run("stdin_read_failure", func(t *testing.T) {
		var out, errb bytes.Buffer
		if code := runCodegenWithStdin([]string{"--spec", "-", "--out", filepath.Join(tmp, "stdin-fail")}, failingReader{}, &out, &errb); code == 0 {
			t.Fatal("expected failure from failing stdin")
		}
		if !strings.Contains(errb.String(), "read spec from stdin") {
			t.Errorf("stderr = %q, want stdin read error", errb.String())
		}
	})

	t.Run("nil_writers_and_stdin_defaults", func(t *testing.T) {
		if code := runCodegenWithStdin([]string{"--spec", "-", "--out", filepath.Join(tmp, "nil-writers")}, strings.NewReader(minimalCodegenSpec), nil, nil); code != 0 {
			t.Fatalf("exit = %d, want 0", code)
		}
		if _, err := os.Stat(filepath.Join(tmp, "nil-writers", "client.ts")); err != nil {
			t.Errorf("missing generated client: %v", err)
		}
		if code := runCodegenWithStdin([]string{"--spec", "-", "--out", filepath.Join(tmp, "nil-stdin")}, nil, nil, nil); code == 0 {
			t.Fatal("expected failure for nil stdin with empty spec")
		}
	})

	t.Run("config_without_out_uses_default_directory", func(t *testing.T) {
		var out, errb bytes.Buffer
		if code := RunCodegen([]string{"--config", defaultOutCfg}, &out, &errb); code != 0 {
			t.Fatalf("exit = %d, want 0: %s", code, errb.String())
		}
		if _, err := os.Stat(filepath.Join(tmp, "web", "src", "api", "generated", "index.ts")); err != nil {
			t.Errorf("missing default generated index: %v", err)
		}
	})
}
