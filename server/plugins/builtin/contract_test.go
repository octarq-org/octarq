package builtin_test

import (
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
	"github.com/octarq-org/octarq/server/plugins/builtin"
)

func TestBuiltinPluginsHaveUniqueNames(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range builtin.Default() {
		name := p.Name()
		if name == "" {
			t.Fatalf("%T has an empty name", p)
		}
		if seen[name] {
			t.Fatalf("two builtin plugins are named %q", name)
		}
		seen[name] = true
	}
}

func TestBuiltinProvidersSatisfyPublishedContracts(t *testing.T) {
	for _, p := range builtin.Default() {
		switch p.Name() {
		case "vault":
			if _, ok := p.(plugin.VaultService); !ok {
				t.Error("the vault plugin does not implement plugin.VaultService")
			}
			if _, ok := p.(plugin.CredentialResolver); !ok {
				t.Error("the vault plugin does not implement plugin.CredentialResolver")
			}
		case "approval":
			if _, ok := p.(plugin.ApprovalGate); !ok {
				t.Error("the approval plugin does not implement plugin.ApprovalGate")
			}
		}
	}
}
