package plugin

import (
	"context"
	"encoding/json"
)

const ServiceHarnessSpec = "harness.spec"

type HarnessSpecProvider interface {
	HarnessSpec(ctx context.Context, orgID uint) (json.RawMessage, error)
}
