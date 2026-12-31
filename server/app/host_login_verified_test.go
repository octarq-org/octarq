package app

import (
	"testing"

	"github.com/octarq-org/octarq/server/internal/api"
)

func TestBuildPluginContextLoginVerifiedWiring(t *testing.T) {
	a := bootApp(t)

	pctxNil := a.buildPluginContext(pluginContextParams{
		gdb:  a.gdb,
		auth: a.auth,
	})
	if pctxNil.LoginVerified != nil {
		t.Fatal("expected LoginVerified to be nil when apiHandler is nil")
	}

	apiHandler := api.New(a.cfg, a.gdb, a.cipher, a.auth, a.geo, nil)
	pctxWired := a.buildPluginContext(pluginContextParams{
		apiHandler: apiHandler,
		gdb:        a.gdb,
		auth:       a.auth,
	})
	if pctxWired.LoginVerified == nil {
		t.Fatal("expected LoginVerified to be wired when apiHandler is present")
	}
}

func TestBuildPluginContextRealtimeWiring(t *testing.T) {
	a := bootApp(t)
	pctx := a.buildPluginContext(pluginContextParams{gdb: a.gdb})
	if pctx.Realtime == nil {
		t.Fatal("expected Realtime to be wired")
	}
	broker := pctx.Realtime()
	if broker == nil {
		t.Fatal("expected a non-nil realtime broker")
	}
	if err := broker.Publish(0, "ticket.updated", map[string]any{"id": "t1"}); err == nil {
		t.Fatal("expected Publish with org 0 to fail")
	}
}
