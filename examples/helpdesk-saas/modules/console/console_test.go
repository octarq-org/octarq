package console

import (
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

func TestConsolePluginMetadata(t *testing.T) {
	p := Plugin{AppTitle: "Helpdesk SaaS"}
	if p.Name() != "console" {
		t.Fatalf("Name() = %q", p.Name())
	}
	info := p.Describe()
	if !info.EnabledByDefault || info.Category != plugin.CategoryUtilities {
		t.Fatalf("unexpected plugin info: %+v", info)
	}
}
