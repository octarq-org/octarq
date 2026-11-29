package api

import (
	"context"
	"errors"
	"fmt"

	"github.com/octarq-org/octarq/server/agent/harness"
	"github.com/octarq-org/octarq/server/plugin"
)

type readOnlyGuard struct {
	base harness.Guard
	src  harness.EndpointSource
}

func newReadOnlyGuard(src harness.EndpointSource) harness.Guard {
	return &readOnlyGuard{
		base: harness.NewRiskGuard(src),
		src:  src,
	}
}

func (g *readOnlyGuard) Allow(ctx context.Context, orgID uint, tool, argsJSON string) error {
	if err := g.base.Allow(ctx, orgID, tool, argsJSON); err != nil {
		return err
	}
	if g.src == nil {
		return nil
	}
	ep, ok := g.src.Lookup(tool)
	if !ok {
		return nil
	}
	risk := ep.EndpointRisk()
	if risk != plugin.RiskLevelRead {
		return fmt.Errorf("tool %q is not read-only (risk %s)", tool, risk)
	}
	return nil
}

func readOnlyTool(d harness.ToolDescriptor) bool {
	return d.Risk == plugin.RiskLevelRead
}

func composeToolFilter(policy harness.ToolFilter, spec harness.HarnessSpec) harness.ToolFilter {
	specFilter := spec.ToolFilter()
	if policy == nil {
		return specFilter
	}
	if specFilter == nil {
		return policy
	}
	return func(d harness.ToolDescriptor) bool {
		return policy(d) && specFilter(d)
	}
}

func (h *Handler) harnessSpec(ctx context.Context, orgID uint) (harness.HarnessSpec, error) {
	if h == nil || h.host == nil {
		return harness.HarnessSpec{}, errors.New("the agent harness is not configured on this instance")
	}
	raw, err := h.host.HarnessSpec(ctx, orgID)
	if err != nil {
		return harness.HarnessSpec{}, err
	}
	if len(raw) == 0 {
		return harness.DefaultHarnessSpec(), nil
	}
	spec, err := harness.DecodeSpec(raw)
	if err != nil {
		return harness.HarnessSpec{}, fmt.Errorf("published harness spec is invalid: %w", err)
	}
	if err := harness.Validate(spec); err != nil {
		return harness.HarnessSpec{}, fmt.Errorf("published harness spec is invalid: %w", err)
	}
	return spec, nil
}
