package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/octarq-org/octarq-plugins/contracts"
	"github.com/octarq-org/octarq/server/agent/harness"
	"github.com/octarq-org/octarq/server/internal/apierror"
)

type unavailableSpendLedger struct{}

func (unavailableSpendLedger) AuthorizeTurn(context.Context, uint, string, string) error {
	return contracts.ErrSpendUnavailable
}

func (unavailableSpendLedger) TurnCost(context.Context, uint, string) (func(input, output, cacheRead, cacheWrite int) float64, error) {
	return nil, contracts.ErrSpendUnavailable
}

func (unavailableSpendLedger) RecordSpend(context.Context, uint, contracts.TurnSpend) (*contracts.SpendRecord, error) {
	return nil, contracts.ErrSpendUnavailable
}

func (unavailableSpendLedger) IsVirtualKey(string) bool { return false }

func (unavailableSpendLedger) ResolveVirtualKey(context.Context, string) (*contracts.SpendAccountAuth, error) {
	return nil, contracts.ErrSpendUnavailable
}

func (unavailableSpendLedger) DefaultAccount(context.Context, uint) (string, error) {
	return "", contracts.ErrSpendUnavailable
}

func (h *Handler) auditAgentTurn(
	r *http.Request,
	orgID uint,
	sessionID string,
	turn *harness.Turn,
	events []harness.TraceEvent,
	catalog harness.Catalog,
	spec harness.HarnessSpec,
	model string,
) {
	steps := make([]map[string]any, 0, len(events))
	for _, ev := range events {
		if ev.Kind != harness.TraceKindStep {
			continue
		}
		step := map[string]any{
			"tool":       ev.Tool,
			"outcome":    ev.Status,
			"durationMs": ev.DurationMS,
		}
		if ev.ErrorCode != "" {
			step["errorCode"] = ev.ErrorCode
		}
		steps = append(steps, step)
	}
	meta := map[string]any{
		"sessionId":         sessionID,
		"channel":           "web",
		"model":             model,
		"status":            turn.Status.String(),
		"steps":             steps,
		"inputTokens":       turn.InputTokens,
		"outputTokens":      turn.OutputTokens,
		"reasoningTokens":   turn.ReasoningTokens,
		"promptVersion":     harness.SystemPromptVersion,
		"promptFingerprint": catalog.Fingerprint(spec),
		"specFingerprint":   spec.Fingerprint(),
		"toolCount":         len(catalog.Tools),
		"traceEvents":       len(events),
	}
	h.auditAs(r, orgID, h.auth.UserID(r), "agent.turn", "agent_session", 0, meta)
}

func recordTurnSpend(parent context.Context, ledger contracts.SpendLedger, orgID uint, in contracts.TurnSpend) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), spendWriteTimeout)
	defer cancel()
	_, err := ledger.RecordSpend(ctx, orgID, in)
	return err
}

func writeBillingRefusal(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, contracts.ErrSpendUnavailable):
		writeErr(w, r, http.StatusConflict, apierror.CodeSpendAccountNotFound, "This build has no spend ledger. Install the spend feature to bill turns.")
	case errors.Is(err, contracts.ErrSpendAccountNotFound):
		writeErr(w, r, http.StatusNotFound, apierror.CodeSpendAccountNotFound, "No such spend account found in this workspace.")
	case errors.Is(err, contracts.ErrSpendAccountPaused):
		writeErr(w, r, http.StatusConflict, apierror.CodeSpendAccountPaused, "This account is paused. Resume it before you run a turn.")
	case errors.Is(err, contracts.ErrSpendBudgetExhausted):
		writeErr(w, r, http.StatusConflict, apierror.CodeSpendBudgetExceeded, "This account reached its monthly budget limit. Raise the limit before you run a turn.")
	case errors.Is(err, contracts.ErrSpendModelUnpriced):
		writeErr(w, r, http.StatusBadRequest, apierror.CodeSpendModelPriceAbsent, "The pricing dataset has no price for this model. Choose another model.")
	default:
		writeErr(w, r, http.StatusInternalServerError, "", "Could not check the account budget; retry the request.")
	}
}
