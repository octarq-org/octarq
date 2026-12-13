package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/internal/readiness"
	"github.com/octarq-org/octarq/server/origin"
)

type InstanceReadinessInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *InstanceReadinessInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type InstanceReadinessOutput struct {
	Body []readiness.Check
}

func (h *Handler) instanceReadiness(ctx context.Context, input *InstanceReadinessInput) (*InstanceReadinessOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	if _, err := h.authenticateInstanceAdmin(input.Ctx); err != nil {
		return nil, err
	}
	checks := readiness.Evaluate(h.cfg, h.mailReady(), h.anyRegisteredHost() || origin.HasSharedHosts(h.db), h.requireEmailVerification())
	for i := range checks {
		if checks[i].Status == readiness.StatusDev {
			checks[i].Status = readiness.StatusOK
		}
	}
	return &InstanceReadinessOutput{Body: checks}, nil
}
