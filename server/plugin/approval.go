package plugin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const ServiceApprovalProposer = "ai.approval_proposer"

const ServiceApprovalGate = "approval.gate"

const ApprovalTokenHeader = "X-Octarq-Approval-Token"

const MCPApprovalTokenMetaKey = "octarq/approvalToken"

var ErrApprovalUnavailable = errors.New("approval service is unavailable")

var ErrApprovalTokenInvalid = errors.New("approval token is invalid or expired")

type ApprovalProposal struct {
	OrgID    uint
	ThreadID string
	Tool     string
	ArgsJSON string
	Channel  string
}

type ApprovalTicket struct {
	ID        uint
	Token     string
	Tool      string
	Args      map[string]any
	Status    string
	ExpiresAt time.Time
}

type ApprovalProposer interface {
	ApprovalAvailable(ctx context.Context) bool
	ProposeApproval(ctx context.Context, req ApprovalProposal) (*ApprovalTicket, error)
}

type ApprovalRequest struct {
	OrgID     uint
	ActorID   uint
	Endpoint  string
	Method    string
	Path      string
	InputHash string
	InputJSON string
	Token     string
}

type ApprovalGate interface {
	Authorize(ctx context.Context, req ApprovalRequest) error
}

type ApprovalGateFunc func(ctx context.Context, req ApprovalRequest) error

func (f ApprovalGateFunc) Authorize(ctx context.Context, req ApprovalRequest) error {
	if f == nil {
		return ErrApprovalUnavailable
	}
	return f(ctx, req)
}

type ApprovalRequiredError struct {
	RequestID uint
}

func (e *ApprovalRequiredError) Error() string {
	if e == nil {
		return "approval required"
	}
	return fmt.Sprintf("approval required: request %d", e.RequestID)
}

type approvalContextKey string

const (
	approvalGateKey  approvalContextKey = "approval_gate"
	approvalTokenKey approvalContextKey = "approval_token"
)

func WithApprovalGate(ctx context.Context, gate ApprovalGate) context.Context {
	return context.WithValue(ctx, approvalGateKey, gate)
}

func approvalGateFromContext(ctx context.Context) ApprovalGate {
	if ctx == nil {
		return nil
	}
	gate, _ := ctx.Value(approvalGateKey).(ApprovalGate)
	return gate
}

func WithApprovalToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, approvalTokenKey, strings.TrimSpace(token))
}

func ApprovalTokenFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	tok, _ := ctx.Value(approvalTokenKey).(string)
	return tok
}

func CheckApproval(ctx context.Context, endpoint, method, path string, input any) error {
	gate := approvalGateFromContext(ctx)
	if gate == nil {
		return ErrApprovalUnavailable
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("marshal approval input: %w", err)
	}
	sum := sha256.Sum256(raw)
	return gate.Authorize(ctx, ApprovalRequest{
		OrgID:     OrgIDFromContext(ctx),
		ActorID:   UserIDFromContext(ctx),
		Endpoint:  endpoint,
		Method:    method,
		Path:      path,
		InputHash: hex.EncodeToString(sum[:]),
		InputJSON: string(raw),
		Token:     ApprovalTokenFromContext(ctx),
	})
}
