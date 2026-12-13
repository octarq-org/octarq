package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/internal/buildinfo"
)

type InstanceBuildInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *InstanceBuildInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type InstanceBuildOutput struct {
	Body buildinfo.Info
}

func (h *Handler) instanceBuild(ctx context.Context, input *InstanceBuildInput) (*InstanceBuildOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable; retry the request")
	}
	if _, err := h.authenticateInstanceAdmin(input.Ctx); err != nil {
		return nil, err
	}
	return &InstanceBuildOutput{Body: buildinfo.Get()}, nil
}
