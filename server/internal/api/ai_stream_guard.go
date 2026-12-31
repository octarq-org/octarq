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
		return plugin.NewAgentError(
			404,
			"UNKNOWN_TOOL",
			fmt.Sprintf("tool %q not found", tool),
			"Use only tools listed in the system prompt. Call the tool-listing endpoint to see available tools.",
			false,
		)
	}
	ep, ok := g.src.Lookup(tool)
	if !ok {
		return plugin.NewAgentError(
			404,
			"UNKNOWN_TOOL",
			fmt.Sprintf("tool %q not found", tool),
			"Use only tools listed in the system prompt. Call the tool-listing endpoint to see available tools.",
			false,
		)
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

func buildStreamGuardAndCatalog(src harness.EndpointSource, spec harness.HarnessSpec, allowApproval bool) (harness.Guard, harness.Catalog) {
	if allowApproval && src != nil {
		guard := harness.ComposeGuards(harness.NewRiskGuard(src), harness.NewSpecGuard(spec))
		catalog := harness.BuildCatalog(src, spec.ToolFilter())
		return guard, catalog
	}
	guard := harness.ComposeGuards(newReadOnlyGuard(src), harness.NewSpecGuard(spec))
	catalog := harness.BuildCatalog(src, composeToolFilter(readOnlyTool, spec))
	return guard, catalog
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
