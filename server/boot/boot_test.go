package boot

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

type samplePlugin struct{}

type sampleInput struct{}

type sampleOutput struct {
	Status string `json:"status"`
}

func (samplePlugin) Name() string  { return "sample-boot" }
func (samplePlugin) Models() []any { return nil }

func (samplePlugin) Describe() plugin.Info {
	return plugin.Info{Title: "Sample Boot", EnabledByDefault: true}
}

func (samplePlugin) Mount(_ plugin.Mux, ctx *plugin.Context) {
	_ = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[sampleInput, sampleOutput]{
		Name:        "sample_boot_status",
		Summary:     "Return sample status",
		Method:      "GET",
		Path:        "/api/sample-boot/status",
		RequireAuth: true,
		ExposeMCP:   true,
		Handler: func(_ context.Context, _ sampleInput) (*sampleOutput, error) {
			return &sampleOutput{Status: "ok"}, nil
		},
	})
}

type failingValidatePlugin struct {
	err error
}

func (p failingValidatePlugin) Name() string                                { return "failing-validate" }
func (p failingValidatePlugin) Models() []any                               { return nil }
func (p failingValidatePlugin) Mount(plugin.Mux, *plugin.Context)           {}
func (p failingValidatePlugin) Validate(context.Context, plugin.Host) error { return p.err }

func TestRunOpenAPIIncludesCustomPluginRoute(t *testing.T) {
	var out, errb bytes.Buffer
	code := Run(context.Background(), []string{"openapi"}, &out, &errb, Options{
		Name:    "demoapp",
		Plugins: []plugin.Plugin{samplePlugin{}},
	})
	if code != 0 {
		t.Fatalf("Run openapi = %d, want 0 (stderr: %s)", code, errb.String())
	}
	if !strings.Contains(out.String(), "/api/sample-boot/status") {
		t.Errorf("OpenAPI output missing plugin route /api/sample-boot/status")
	}
}

func TestRunMCPRejectsInvalidConfigAndFailedValidation(t *testing.T) {
	t.Setenv("OCTARQ_DB_DRIVER", "invalid-driver")
	var out, errb bytes.Buffer
	if code := Run(context.Background(), []string{"mcp"}, &out, &errb, Options{Name: "demoapp"}); code != 1 {
		t.Fatalf("Run mcp with invalid driver = %d, want 1", code)
	}

	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", t.TempDir()+"/mcp.db")
	t.Setenv("OCTARQ_SECRET_KEY", "boot-mcp-secret-key-32-bytes-long!!")
	out.Reset()
	errb.Reset()
	code := Run(context.Background(), []string{"mcp"}, &out, &errb, Options{
		Name:    "demoapp",
		Plugins: []plugin.Plugin{failingValidatePlugin{err: errors.New("refused")}},
	})
	if code != 1 {
		t.Fatalf("Run mcp with failing plugin validation = %d, want 1", code)
	}
}

func TestRunUnknownCommandExitsNonZero(t *testing.T) {
	var out, errb bytes.Buffer
	code := Run(context.Background(), []string{"unknown-cmd"}, &out, &errb, Options{Name: "demoapp"})
	if code == 0 {
		t.Fatal("expected non-zero exit for unknown command")
	}
	if !strings.Contains(errb.String(), "unknown command") {
		t.Errorf("expected clear error on stderr, got %q", errb.String())
	}
}

func TestRunVersionAndHelp(t *testing.T) {
	var out, errb bytes.Buffer
	code := Run(context.Background(), []string{"version"}, &out, &errb, Options{
		Name:    "demoapp",
		Version: func(w io.Writer) { _, _ = w.Write([]byte("demoapp 0.1.0\n")) },
	})
	if code != 0 {
		t.Fatalf("Run version = %d, want 0", code)
	}
	if strings.TrimSpace(out.String()) != "demoapp 0.1.0" {
		t.Errorf("version output = %q, want demoapp 0.1.0", out.String())
	}

	out.Reset()
	errb.Reset()
	if code := Run(context.Background(), []string{"help"}, &out, &errb, Options{Name: "demoapp"}); code != 0 {
		t.Fatalf("Run help = %d, want 0", code)
	}
	for _, cmd := range []string{"server", "mcp", "openapi", "version", "help"} {
		if !strings.Contains(out.String(), cmd) {
			t.Errorf("help output missing %q", cmd)
		}
	}
}

func TestRunServerRejectsInvalidConfigFailClosed(t *testing.T) {
	t.Setenv("OCTARQ_DB_DRIVER", "invalid-driver")
	var out, errb bytes.Buffer
	if code := Run(context.Background(), []string{"server"}, &out, &errb, Options{Name: "demoapp"}); code != 1 {
		t.Fatalf("Run server with invalid driver = %d, want 1", code)
	}

	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_LOG_LEVEL", "not-a-level")
	out.Reset()
	errb.Reset()
	if code := Run(context.Background(), []string{"server"}, &out, &errb, Options{Name: "demoapp"}); code != 1 {
		t.Fatalf("Run server with invalid log level = %d, want 1", code)
	}
}
