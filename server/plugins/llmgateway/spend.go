package llmgateway

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/octarq-org/octarq/server/plugin"
)

type spendAuthContextKey struct{}

func withSpendAccount(ctx context.Context, acct *plugin.SpendAccountAuth) context.Context {
	ctx = plugin.WithOrgID(ctx, acct.OrgID)
	return context.WithValue(ctx, spendAuthContextKey{}, acct)
}

func spendAccountFromContext(ctx context.Context) *plugin.SpendAccountAuth {
	acct, _ := ctx.Value(spendAuthContextKey{}).(*plugin.SpendAccountAuth)
	return acct
}

func (p *Plugin) spendLedger() plugin.SpendLedger {
	if p == nil || p.pctx == nil || p.pctx.Host == nil {
		return nil
	}
	return p.pctx.Host.SpendLedger()
}

func (p *Plugin) recordSpend(parent context.Context, orgID uint, spend plugin.TurnSpend) {
	ledger := p.spendLedger()
	if ledger == nil {
		slog.WarnContext(parent, "llmgateway: no spend ledger to record a turn", "org", orgID, "turn", spend.TurnID)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), spendWriteTimeout)
	defer cancel()
	if _, err := ledger.RecordSpend(ctx, orgID, spend); err != nil {
		slog.WarnContext(ctx, "llmgateway: record spend failed",
			"org", orgID, "account", spend.AccountID, "turn", spend.TurnID, "error", err)
	}
}

func modelRefused(acct *plugin.SpendAccountAuth, model string) bool {
	return acct != nil && len(acct.AllowedModels) > 0 && !isModelAllowed(strings.TrimSpace(model), acct.AllowedModels)
}

type billingRefusal struct {
	status  int
	message string
}

func billingRefusalFor(err error) billingRefusal {
	switch {
	case errors.Is(err, plugin.ErrSpendModelUnpriced),
		errors.Is(err, plugin.ErrModelUnpriced),
		errors.Is(err, plugin.ErrPricingUnavailable):
		return billingRefusal{http.StatusBadRequest, "The pricing dataset has no price for this model. Choose another model."}
	case errors.Is(err, plugin.ErrSpendAccountPaused), errors.Is(err, plugin.ErrSpendBudgetExhausted):
		return billingRefusal{http.StatusPaymentRequired, "The spend account is paused or has exhausted its budget."}
	case errors.Is(err, plugin.ErrSpendAccountNotFound):
		return billingRefusal{http.StatusNotFound, "The spend account does not exist in this workspace."}
	case errors.Is(err, plugin.ErrSpendUnavailable):
		return billingRefusal{http.StatusConflict, "This build has no spend ledger."}
	default:
		return billingRefusal{http.StatusInternalServerError, "The gateway cannot check the account budget. Retry the request."}
	}
}

func billingErrorType(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "invalid_request_error"
	case http.StatusPaymentRequired, http.StatusConflict:
		return "billing_error"
	case http.StatusForbidden:
		return "permission_error"
	case http.StatusNotFound:
		return "not_found_error"
	default:
		return "server_error"
	}
}

func buildTurnSpend(acct *plugin.SpendAccountAuth, model, turnID string, n normalizedUsage) plugin.TurnSpend {
	return plugin.TurnSpend{
		AccountID:        acct.AccountID,
		Model:            model,
		InputTokens:      n.Input,
		OutputTokens:     n.Output,
		ReasoningTokens:  n.Reasoning,
		CacheReadTokens:  n.CacheRead,
		CacheWriteTokens: n.CacheWrite,
		Source:           spendSourceProxy,
		TurnID:           gatewayTurnID(turnID),
	}
}
