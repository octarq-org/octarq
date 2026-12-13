package app

import (
	"context"
	"errors"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

func TestHostRegistryValidationErrors(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		setup func(t *testing.T, reg plugin.HostRegistry)
		run   func(reg plugin.HostRegistry) error
		want  error
	}{
		{
			name: "bind rejects localhost",
			run:  func(reg plugin.HostRegistry) error { return reg.Bind(ctx, 1, "localhost", true, "dns") },
			want: plugin.ErrHostInvalid,
		},
		{
			name: "bind requires an org",
			run:  func(reg plugin.HostRegistry) error { return reg.Bind(ctx, 0, "acme.example", true, "dns") },
			want: plugin.ErrHostOrgRequired,
		},
		{
			name: "bind requires a source",
			run:  func(reg plugin.HostRegistry) error { return reg.Bind(ctx, 1, "acme.example", true, " ") },
			want: plugin.ErrHostSourceRequired,
		},
		{
			name: "bind rejects a taken host",
			setup: func(t *testing.T, reg plugin.HostRegistry) {
				if err := reg.Bind(ctx, 1, "acme.example", true, "dns"); err != nil {
					t.Fatalf("Bind org 1: %v", err)
				}
			},
			run:  func(reg plugin.HostRegistry) error { return reg.Bind(ctx, 2, "acme.example", true, "dns") },
			want: plugin.ErrHostTaken,
		},
		{
			name: "unbind rejects an empty host",
			run:  func(reg plugin.HostRegistry) error { return reg.Unbind(ctx, 1, "", "dns") },
			want: plugin.ErrHostInvalid,
		},
		{
			name: "unbind requires an org",
			run:  func(reg plugin.HostRegistry) error { return reg.Unbind(ctx, 0, "acme.example", "dns") },
			want: plugin.ErrHostOrgRequired,
		},
		{
			name: "unbind requires a source",
			run:  func(reg plugin.HostRegistry) error { return reg.Unbind(ctx, 1, "acme.example", "") },
			want: plugin.ErrHostSourceRequired,
		},
		{
			name: "replace requires an org",
			run:  func(reg plugin.HostRegistry) error { return reg.ReplaceOwned(ctx, 0, "dns", nil, true) },
			want: plugin.ErrHostOrgRequired,
		},
		{
			name: "replace requires a source",
			run:  func(reg plugin.HostRegistry) error { return reg.ReplaceOwned(ctx, 1, "", nil, true) },
			want: plugin.ErrHostSourceRequired,
		},
		{
			name: "replace rejects an invalid host",
			run: func(reg plugin.HostRegistry) error {
				return reg.ReplaceOwned(ctx, 1, "dns", []string{"bad host"}, true)
			},
			want: plugin.ErrHostInvalid,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reg := newHostRegistry(openTestDB(t, &models.Setting{}, &models.OrgHost{}))
			if tc.setup != nil {
				tc.setup(t, reg)
			}
			if err := tc.run(reg); !errors.Is(err, tc.want) {
				t.Errorf("%s = %v, want %v", tc.name, err, tc.want)
			}
		})
	}
}

func TestHostRegistryReplaceOwnedDeduplicatesAndUpdates(t *testing.T) {
	ctx := context.Background()
	reg := newHostRegistry(openTestDB(t, &models.Setting{}, &models.OrgHost{}))

	if err := reg.Bind(ctx, 1, "one.example", false, "dns"); err != nil {
		t.Fatalf("Bind one: %v", err)
	}
	if err := reg.ReplaceOwned(ctx, 1, "dns", []string{"one.example", "two.example", "two.example"}, true); err != nil {
		t.Fatalf("ReplaceOwned: %v", err)
	}
	if !reg.ServesTraffic("one.example") {
		t.Error("existing row traffic flag was not updated")
	}
	if !reg.ServesTraffic("two.example") {
		t.Error("new row was not bound")
	}
	if err := reg.ReplaceOwned(ctx, 1, "dns", nil, true); err != nil {
		t.Fatalf("ReplaceOwned empty: %v", err)
	}
	if reg.ServesTraffic("one.example") || reg.ServesTraffic("two.example") {
		t.Error("empty ReplaceOwned did not remove the source rows")
	}
}
