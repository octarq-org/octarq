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
