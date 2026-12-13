package plugin_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

type validatingPlugin struct {
	namedPlugin
	order   *[]string
	refuse  error
	hostGot *plugin.Host
}

func (p validatingPlugin) Validate(_ context.Context, host plugin.Host) error {
	*p.order = append(*p.order, p.name)
	if p.hostGot != nil {
		*p.hostGot = host
	}
	return p.refuse
}

func TestValidateAllRunsInDependencyOrder(t *testing.T) {
	var order []string
	plugins := []plugin.Plugin{
		validatingPlugin{namedPlugin: namedPlugin{name: "dependent", requires: []string{"base"}}, order: &order},
		validatingPlugin{namedPlugin: namedPlugin{name: "base"}, order: &order},
		namedPlugin{name: "plain"},
	}

	if err := plugin.ValidateAll(context.Background(), plugins, nil); err != nil {
		t.Fatalf("ValidateAll: %v", err)
	}
	want := []string{"base", "dependent"}
	if len(order) != len(want) {
		t.Fatalf("validation order = %v, want %v (non-validators must be skipped)", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("validation order = %v, want %v", order, want)
		}
	}
}

func TestValidateAllRefusals(t *testing.T) {
	refusal := errors.New("neither Host.Crypto nor a key is configured")
	mk := func(name string, requires []string, refuse error, order *[]string) plugin.Plugin {
		return validatingPlugin{namedPlugin: namedPlugin{name: name, requires: requires}, order: order, refuse: refuse}
	}

	for _, tc := range []struct {
		name      string
		build     func(order *[]string) []plugin.Plugin
		refusal   error
		wantSub   string
		wantOrder int
	}{
		{"names the refusing plugin", func(o *[]string) []plugin.Plugin {
			return []plugin.Plugin{mk("base", nil, nil, o), mk("needs-crypto", nil, refusal, o), mk("after", nil, nil, o)}
		}, refusal, `plugin "needs-crypto"`, 2},
		{"incomplete composition", func(o *[]string) []plugin.Plugin {
			return []plugin.Plugin{mk("mail", []string{"dns"}, nil, o)}
		}, nil, `"dns"`, 0},
		{"duplicate name", func(o *[]string) []plugin.Plugin {
			return []plugin.Plugin{mk("twice", nil, nil, o), mk("twice", nil, nil, o)}
		}, nil, "twice", -1},
		{"dependency cycle", func(o *[]string) []plugin.Plugin {
			return []plugin.Plugin{mk("a", []string{"b"}, nil, o), mk("b", []string{"a"}, nil, o)}
		}, nil, "cycle", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var order []string
			err := plugin.ValidateAll(context.Background(), tc.build(&order), nil)
			if err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.wantSub)
			}
			if tc.refusal != nil && !errors.Is(err, tc.refusal) {
				t.Fatalf("err = %v, want the plugin's own error", err)
			}
			if tc.wantOrder >= 0 && len(order) != tc.wantOrder {
				t.Fatalf("validation order = %v, want %d validators", order, tc.wantOrder)
			}
		})
	}
}

func TestValidateAllPassesTheGivenHost(t *testing.T) {
	var order []string
	var got plugin.Host
	host := plugin.EnsureHost(nil)
	if err := plugin.ValidateAll(context.Background(), []plugin.Plugin{
		validatingPlugin{namedPlugin: namedPlugin{name: "p"}, order: &order, hostGot: &got},
	}, host); err != nil {
		t.Fatalf("ValidateAll: %v", err)
	}
	if got != host {
		t.Fatalf("validator saw %#v, want the host the caller passes", got)
	}
}
