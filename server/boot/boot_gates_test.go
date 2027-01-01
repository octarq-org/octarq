package boot

import (
	"bytes"
	"context"
	"testing"

	"github.com/octarq-org/octarq/server/app"
	"github.com/octarq-org/octarq/server/plugin"
)

type gateStubPlugin struct{}

func (gateStubPlugin) Name() string                      { return "gate-stub" }
func (gateStubPlugin) Models() []any                     { return nil }
func (gateStubPlugin) Mount(plugin.Mux, *plugin.Context) {}

type recordingBootApp struct {
	httpGate plugin.HTTPTierGate
	mcpGate  plugin.TierGate
	plugins  []plugin.Plugin
}

func (r *recordingBootApp) WithHTTPTierGate(g plugin.HTTPTierGate) *app.App {
	r.httpGate = g
	return nil
}

func (r *recordingBootApp) WithMCPTierGate(g plugin.TierGate) *app.App {
	r.mcpGate = g
	return nil
}

func (r *recordingBootApp) Use(p plugin.Plugin) {
	r.plugins = append(r.plugins, p)
}

func TestApplyBootOptionsInstallsGatesAndPlugins(t *testing.T) {
	rec := &recordingBootApp{}
	httpCalls := 0
	mcpCalls := 0
	httpGate := func(context.Context, string) bool { httpCalls++; return true }
	mcpGate := func(string) bool { mcpCalls++; return false }
	p := gateStubPlugin{}
	applyBootOptions(rec, []plugin.Plugin{p}, httpGate, mcpGate)
	if rec.httpGate == nil || !rec.httpGate(context.Background(), "pro") || httpCalls != 1 {
		t.Fatalf("HTTP gate not installed or not invoked: calls=%d", httpCalls)
	}
	if rec.mcpGate == nil || rec.mcpGate("pro") || mcpCalls != 1 {
		t.Fatalf("MCP gate not installed or not invoked: calls=%d", mcpCalls)
	}
	if len(rec.plugins) != 1 {
		t.Fatalf("plugins = %d, want 1", len(rec.plugins))
	}
	if _, ok := rec.plugins[0].(gateStubPlugin); !ok {
		t.Fatalf("plugin = %T, want gateStubPlugin", rec.plugins[0])
	}
}

func TestRunPassesTierGateOptions(t *testing.T) {
	restoreDefaultLogger(t)
	chdirTemp(t)
	t.Setenv("OCTARQ_SECRET_KEY", "boot-run-edge-secret-key-32-bytes!!")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "boot-run-edge-admin-password-123")

	origServer := bootServerWithGates
	origMCP := runMCPWithGates
	t.Cleanup(func() {
		bootServerWithGates = origServer
		runMCPWithGates = origMCP
	})

	httpCalls := 0
	mcpCalls := 0
	httpGate := func(context.Context, string) bool { httpCalls++; return true }
	mcpGate := func(string) bool { mcpCalls++; return true }

	var gotHTTP plugin.HTTPTierGate
	var gotMCP plugin.TierGate
	bootServerWithGates = func(_ context.Context, _ []plugin.Plugin, h plugin.HTTPTierGate, m plugin.TierGate) int {
		gotHTTP = h
		gotMCP = m
		return 0
	}
	runMCPWithGates = func(_ context.Context, _ []plugin.Plugin, m plugin.TierGate) int {
		gotMCP = m
		return 0
	}

	for _, args := range [][]string{{"server"}, nil} {
		gotHTTP = nil
		gotMCP = nil
		var out, errb bytes.Buffer
		if code := Run(context.Background(), args, &out, &errb, Options{Name: "gate-cli", HTTPTierGate: httpGate, MCPTierGate: mcpGate}); code != 0 {
			t.Fatalf("Run(%v) = %d, stderr=%q", args, code, errb.String())
		}
		if gotHTTP == nil || gotMCP == nil {
			t.Fatalf("Run(%v) did not receive both gates", args)
		}
		if !gotHTTP(context.Background(), "pro") || httpCalls == 0 {
			t.Fatalf("Run(%v) HTTP gate behavior mismatch", args)
		}
		if !gotMCP("pro") || mcpCalls == 0 {
			t.Fatalf("Run(%v) MCP gate behavior mismatch", args)
		}
	}

	gotMCP = nil
	var out, errb bytes.Buffer
	if code := Run(context.Background(), []string{"mcp"}, &out, &errb, Options{Name: "gate-cli", HTTPTierGate: httpGate, MCPTierGate: mcpGate}); code != 0 {
		t.Fatalf("Run(mcp) = %d, stderr=%q", code, errb.String())
	}
	if gotMCP == nil || !gotMCP("pro") {
		t.Fatal("Run(mcp) did not forward the MCP gate")
	}
}
