package plugin_test

import (
	"context"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

func TestTierGateAllows(t *testing.T) {
	cases := []struct {
		name string
		gate plugin.TierGate
		tier string
		want bool
	}{
		{"nil gate allows a paid tier", nil, "pro", true},
		{"nil gate allows free", nil, "", true},
		{"empty tier is free under a denying gate", func(string) bool { return false }, "", true},
		{"gate allows a covered tier", func(tier string) bool { return tier == "pro" }, "pro", true},
		{"gate denies an uncovered tier", func(tier string) bool { return tier == "pro" }, "elite", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.gate.Allows(tc.tier); got != tc.want {
				t.Errorf("Allows(%q) = %v, want %v", tc.tier, got, tc.want)
			}
		})
	}
}

func TestHTTPTierGate(t *testing.T) {
	var gotOrg uint
	var gotTier string
	var gate plugin.HTTPTierGate = func(ctx context.Context, requiredTier string) bool {
		gotOrg = plugin.OrgIDFromContext(ctx)
		gotTier = requiredTier
		return gotOrg == 42 && requiredTier == "pro"
	}

	ctx := plugin.WithOrgID(context.Background(), 42)
	if !gate(ctx, "pro") {
		t.Fatal("expected gate to allow org 42 for pro")
	}
	if gotOrg != 42 || gotTier != "pro" {
		t.Fatalf("gate received org=%d tier=%q, want org=42 tier=pro", gotOrg, gotTier)
	}
	if gate(ctx, "elite") {
		t.Fatal("expected gate to deny org 42 for elite")
	}
}

func TestEndpointSpecRegisterHTTPTierMetadata(t *testing.T) {
	for _, tc := range []struct {
		name     string
		tier     string
		instance string
	}{
		{"declared", "pro", "/api/tiered"},
		{"omitted", "", "/api/free"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, api := newHumaAPI()

			spec := plugin.EndpointSpec[echoIn, echoOut]{
				Name:    "tiered",
				Method:  "POST",
				Path:    tc.instance,
				Tier:    tc.tier,
				Handler: func(_ context.Context, in echoIn) (*echoOut, error) { return &echoOut{Reply: in.Message}, nil },
			}
			if err := spec.RegisterHTTP(api, plugin.HTTPOptions{}); err != nil {
				t.Fatalf("RegisterHTTP: %v", err)
			}

			item := api.OpenAPI().Paths[tc.instance]
			if item == nil || item.Post == nil {
				t.Fatalf("operation %s not registered", tc.instance)
			}
			got, ok := item.Post.Metadata[plugin.MetadataTier].(string)
			if tc.tier == "" {
				if ok {
					t.Errorf("free endpoint must not declare a tier, got %q", got)
				}
				return
			}
			if got != tc.tier {
				t.Errorf("operation tier metadata = %q, want %q", got, tc.tier)
			}
		})
	}
}
