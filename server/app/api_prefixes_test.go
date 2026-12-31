package app

import (
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

type prefixPlugin struct {
	name     string
	prefixes []string
}

func (p prefixPlugin) Name() string                      { return p.name }
func (p prefixPlugin) Describe() plugin.Info             { return plugin.Info{Title: p.name} }
func (p prefixPlugin) Models() []any                     { return nil }
func (p prefixPlugin) Mount(plugin.Mux, *plugin.Context) {}
func (p prefixPlugin) APIPrefixes() []string             { return p.prefixes }

func TestCollectAPIPrefixes(t *testing.T) {
	t.Run("collects deduplicated sorted prefixes", func(t *testing.T) {
		got, err := collectAPIPrefixes([]plugin.Plugin{
			prefixPlugin{name: "p1", prefixes: []string{"/v1/", "/.well-known/"}},
			prefixPlugin{name: "p2", prefixes: []string{"/v1beta/"}},
		})
		if err != nil {
			t.Fatalf("collectAPIPrefixes error: %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("got %v, want 3 prefixes", got)
		}
	})

	for _, tc := range []struct {
		name    string
		plugins []plugin.Plugin
		wantErr string
	}{
		{"root rejected", []plugin.Plugin{prefixPlugin{name: "p", prefixes: []string{"/"}}}, "root"},
		{"missing leading slash", []plugin.Plugin{prefixPlugin{name: "p", prefixes: []string{"v1/"}}}, "must start and end with '/'"},
		{"missing trailing slash", []plugin.Plugin{prefixPlugin{name: "p", prefixes: []string{"/v1"}}}, "must start and end with '/'"},
		{"core overlap /api/", []plugin.Plugin{prefixPlugin{name: "p", prefixes: []string{"/api/custom/"}}}, "overlaps core"},
		{"core overlap /admin/", []plugin.Plugin{prefixPlugin{name: "p", prefixes: []string{"/admin/"}}}, "overlaps core"},
		{"plugin duplicate", []plugin.Plugin{
			prefixPlugin{name: "p1", prefixes: []string{"/v1/"}},
			prefixPlugin{name: "p2", prefixes: []string{"/v1/"}},
		}, "overlaps"},
		{"plugin nested overlap", []plugin.Plugin{
			prefixPlugin{name: "p1", prefixes: []string{"/v1/"}},
			prefixPlugin{name: "p2", prefixes: []string{"/v1/chat/"}},
		}, "overlaps"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := collectAPIPrefixes(tc.plugins); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}
