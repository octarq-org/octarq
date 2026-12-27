package plugin

import (
	"context"
	"time"
)

const ServiceApprovalProposer = "ai.approval_proposer"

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
