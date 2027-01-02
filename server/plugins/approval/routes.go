package approval

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

type ListApprovalsInput struct {
	Status string `query:"status" json:"status,omitempty"`
}

type ApprovalSummary struct {
	ID          uint            `json:"id"`
	Endpoint    string          `json:"endpoint"`
	Method      string          `json:"method"`
	Path        string          `json:"path"`
	Status      string          `json:"status"`
	RequestedBy uint            `json:"requestedBy"`
	InputHash   string          `json:"inputHash"`
	Input       json.RawMessage `json:"input,omitempty"`
	RequestedAt time.Time       `json:"requestedAt"`
	ExpiresAt   time.Time       `json:"expiresAt"`
	DecidedBy   uint            `json:"decidedBy,omitempty"`
	DecidedAt   *time.Time      `json:"decidedAt,omitempty"`
}

type ListApprovalsOutput struct {
	Requests      []ApprovalSummary `json:"requests"`
	CurrentUserID uint              `json:"currentUserId,omitempty"`
}

type ApprovalIDInput struct {
	ID uint `path:"id" json:"id"`
}

type ApproveApprovalOutput struct {
	ID        uint      `json:"id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type DenyApprovalOutput struct {
	ID     uint   `json:"id"`
	Status string `json:"status"`
}

type CancelApprovalOutput struct {
	ID     uint   `json:"id"`
	Status string `json:"status"`
}

type RevokeApprovalOutput struct {
	ID     uint   `json:"id"`
	Status string `json:"status"`
}

func (p *Plugin) registerRoutes(ctx *plugin.Context) {
	if err := plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[ListApprovalsInput, ListApprovalsOutput]{
		Name:        "list_action_approvals",
		Method:      http.MethodGet,
		Path:        "/api/approvals",
		Summary:     "List Approval Requests",
		Description: "List workspace approval requests for destructive actions.",
		RiskLevel:   plugin.RiskLevelWrite,
		RequireAuth: true,
		RequireRole: []string{"owner", "admin"},
		ExposeMCP:   false,
		Handler:     p.listApprovals,
	}); err != nil {
		slog.Error("approval: failed to register list_action_approvals endpoint", "err", err)
	}

	if err := plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[ApprovalIDInput, ApproveApprovalOutput]{
		Name:        "approve_action_approval",
		Method:      http.MethodPost,
		Path:        "/api/approvals/{id}/approve",
		Summary:     "Approve Request",
		Description: "Approve a pending destructive action request and issue a single-use approval token.",
		RiskLevel:   plugin.RiskLevelWrite,
		RequireAuth: true,
		RequireRole: []string{"owner", "admin"},
		ExposeMCP:   false,
		Handler:     p.approveApproval,
	}); err != nil {
		slog.Error("approval: failed to register approve_action_approval endpoint", "err", err)
	}

	if err := plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[ApprovalIDInput, DenyApprovalOutput]{
		Name:        "deny_action_approval",
		Method:      http.MethodPost,
		Path:        "/api/approvals/{id}/deny",
		Summary:     "Deny Request",
		Description: "Deny a pending destructive action request.",
		RiskLevel:   plugin.RiskLevelWrite,
		RequireAuth: true,
		RequireRole: []string{"owner", "admin"},
		ExposeMCP:   false,
		Handler:     p.denyApproval,
	}); err != nil {
		slog.Error("approval: failed to register deny_action_approval endpoint", "err", err)
	}

	if err := plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[ApprovalIDInput, CancelApprovalOutput]{
		Name:        "cancel_action_approval",
		Method:      http.MethodPost,
		Path:        "/api/approvals/{id}/cancel",
		Summary:     "Cancel Request",
		Description: "Cancel a pending destructive action request.",
		RiskLevel:   plugin.RiskLevelWrite,
		RequireAuth: true,
		ExposeMCP:   false,
		Handler:     p.cancelApproval,
	}); err != nil {
		slog.Error("approval: failed to register cancel_action_approval endpoint", "err", err)
	}

	if err := plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[ApprovalIDInput, RevokeApprovalOutput]{
		Name:        "revoke_action_approval",
		Method:      http.MethodPost,
		Path:        "/api/approvals/{id}/revoke",
		Summary:     "Revoke Approved Request",
		Description: "Revoke an approved destructive action request before its token is consumed.",
		RiskLevel:   plugin.RiskLevelWrite,
		RequireAuth: true,
		RequireRole: []string{"owner", "admin"},
		ExposeMCP:   false,
		Handler:     p.revokeApproval,
	}); err != nil {
		slog.Error("approval: failed to register revoke_action_approval endpoint", "err", err)
	}
}

func (p *Plugin) listApprovals(ctx context.Context, in ListApprovalsInput) (*ListApprovalsOutput, error) {
	if p == nil || p.db == nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, plugin.NewAgentError(401, "UNAUTHORIZED", "Authentication required.", "", false)
	}

	q := p.db.WithContext(ctx).Where("org_id = ?", orgID)
	if st := strings.TrimSpace(in.Status); st != "" {
		q = q.Where("status = ?", st)
	}

	var rows []ApprovalRequest
	if err := q.Order("id DESC").Limit(200).Find(&rows).Error; err != nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}

	items := make([]ApprovalSummary, 0, len(rows))
	for _, r := range rows {
		items = append(items, ApprovalSummary{
			ID:          r.ID,
			Endpoint:    r.Endpoint,
			Method:      r.Method,
			Path:        r.Path,
			Status:      r.Status,
			RequestedBy: r.ActorID,
			InputHash:   r.InputHash,
			Input:       json.RawMessage(r.InputJSON),
			RequestedAt: r.RequestedAt,
			ExpiresAt:   r.ExpiresAt,
			DecidedBy:   r.DecidedBy,
			DecidedAt:   r.DecidedAt,
		})
	}
	return &ListApprovalsOutput{
		Requests:      items,
		CurrentUserID: plugin.UserIDFromContext(ctx),
	}, nil
}

func (p *Plugin) approveApproval(ctx context.Context, in ApprovalIDInput) (*ApproveApprovalOutput, error) {
	if p == nil || p.db == nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, plugin.NewAgentError(401, "UNAUTHORIZED", "Authentication required.", "", false)
	}

	var row ApprovalRequest
	if err := p.db.WithContext(ctx).Where("id = ? AND org_id = ?", in.ID, orgID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, plugin.NewAgentError(404, "APPROVAL_NOT_FOUND", "approval request not found", "", false)
		}
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}

	actorID := plugin.UserIDFromContext(ctx)
	if row.ActorID != 0 && actorID == row.ActorID {
		return nil, plugin.NewAgentError(403, "APPROVAL_SELF_APPROVAL", "requesters cannot approve or deny their own approval requests", "", false)
	}

	now := p.now()
	if row.Status != StatusPending || !row.ExpiresAt.After(now) {
		return nil, plugin.NewAgentError(409, "APPROVAL_NOT_PENDING", "approval request is not pending or has expired", "", false)
	}

	rawToken, err := generateToken()
	if err != nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}

	decidedAt := now
	expiresAt := now.Add(approvedTTL)
	res := p.db.WithContext(ctx).Model(&ApprovalRequest{}).
		Where("id = ? AND org_id = ? AND status = ? AND expires_at > ?", row.ID, orgID, StatusPending, now).
		Updates(map[string]any{
			"status":     StatusApproved,
			"token_hash": hashToken(rawToken),
			"decided_by": actorID,
			"decided_at": &decidedAt,
			"expires_at": expiresAt,
		})
	if res.Error != nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	if res.RowsAffected != 1 {
		return nil, plugin.NewAgentError(409, "APPROVAL_NOT_PENDING", "approval request is not pending or has expired", "", false)
	}

	return &ApproveApprovalOutput{
		ID:        row.ID,
		Token:     rawToken,
		ExpiresAt: expiresAt,
	}, nil
}

func (p *Plugin) denyApproval(ctx context.Context, in ApprovalIDInput) (*DenyApprovalOutput, error) {
	if p == nil || p.db == nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, plugin.NewAgentError(401, "UNAUTHORIZED", "Authentication required.", "", false)
	}

	var row ApprovalRequest
	if err := p.db.WithContext(ctx).Where("id = ? AND org_id = ?", in.ID, orgID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, plugin.NewAgentError(404, "APPROVAL_NOT_FOUND", "approval request not found", "", false)
		}
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}

	actorID := plugin.UserIDFromContext(ctx)
	if row.ActorID != 0 && actorID == row.ActorID {
		return nil, plugin.NewAgentError(403, "APPROVAL_SELF_APPROVAL", "requesters cannot approve or deny their own approval requests", "", false)
	}

	now := p.now()
	if row.Status != StatusPending || !row.ExpiresAt.After(now) {
		return nil, plugin.NewAgentError(409, "APPROVAL_NOT_PENDING", "approval request is not pending or has expired", "", false)
	}

	decidedAt := now
	res := p.db.WithContext(ctx).Model(&ApprovalRequest{}).
		Where("id = ? AND org_id = ? AND status = ? AND expires_at > ?", row.ID, orgID, StatusPending, now).
		Updates(map[string]any{
			"status":     StatusDenied,
			"token_hash": "",
			"decided_by": actorID,
			"decided_at": &decidedAt,
		})
	if res.Error != nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	if res.RowsAffected != 1 {
		return nil, plugin.NewAgentError(409, "APPROVAL_NOT_PENDING", "approval request is not pending or has expired", "", false)
	}

	return &DenyApprovalOutput{
		ID:     row.ID,
		Status: StatusDenied,
	}, nil
}

func (p *Plugin) cancelApproval(ctx context.Context, in ApprovalIDInput) (*CancelApprovalOutput, error) {
	if p == nil || p.db == nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, plugin.NewAgentError(401, "UNAUTHORIZED", "Authentication required.", "", false)
	}

	var row ApprovalRequest
	if err := p.db.WithContext(ctx).Where("id = ? AND org_id = ?", in.ID, orgID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, plugin.NewAgentError(404, "APPROVAL_NOT_FOUND", "approval request not found", "", false)
		}
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}

	actorID := plugin.UserIDFromContext(ctx)
	role := strings.ToLower(strings.TrimSpace(plugin.RoleFromContext(ctx)))
	isRequester := actorID != 0 && actorID == row.ActorID
	isManager := role == "owner" || role == "admin"
	if !isRequester && !isManager {
		return nil, plugin.NewAgentError(403, "APPROVAL_FORBIDDEN", "only the requester or a workspace owner or admin can cancel an approval request", "", false)
	}

	now := p.now()
	if row.Status != StatusPending || !row.ExpiresAt.After(now) {
		return nil, plugin.NewAgentError(409, "APPROVAL_NOT_PENDING", "approval request is not pending or has expired", "", false)
	}

	decidedAt := now
	res := p.db.WithContext(ctx).Model(&ApprovalRequest{}).
		Where("id = ? AND org_id = ? AND status = ? AND expires_at > ?", row.ID, orgID, StatusPending, now).
		Updates(map[string]any{
			"status":     StatusCancelled,
			"token_hash": "",
			"decided_by": actorID,
			"decided_at": &decidedAt,
		})
	if res.Error != nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	if res.RowsAffected != 1 {
		return nil, plugin.NewAgentError(409, "APPROVAL_NOT_PENDING", "approval request is not pending or has expired", "", false)
	}

	return &CancelApprovalOutput{
		ID:     row.ID,
		Status: StatusCancelled,
	}, nil
}

func (p *Plugin) revokeApproval(ctx context.Context, in ApprovalIDInput) (*RevokeApprovalOutput, error) {
	if p == nil || p.db == nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, plugin.NewAgentError(401, "UNAUTHORIZED", "Authentication required.", "", false)
	}

	var row ApprovalRequest
	if err := p.db.WithContext(ctx).Where("id = ? AND org_id = ?", in.ID, orgID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, plugin.NewAgentError(404, "APPROVAL_NOT_FOUND", "approval request not found", "", false)
		}
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}

	now := p.now()
	if row.Status != StatusApproved || !row.ExpiresAt.After(now) {
		return nil, plugin.NewAgentError(409, "APPROVAL_NOT_APPROVED", "approval request is not approved or has expired", "", false)
	}

	decidedAt := now
	res := p.db.WithContext(ctx).Model(&ApprovalRequest{}).
		Where("id = ? AND org_id = ? AND status = ? AND expires_at > ?", row.ID, orgID, StatusApproved, now).
		Updates(map[string]any{
			"status":     StatusRevoked,
			"token_hash": "",
			"decided_by": plugin.UserIDFromContext(ctx),
			"decided_at": &decidedAt,
		})
	if res.Error != nil {
		return nil, plugin.NewAgentError(503, "APPROVAL_UNAVAILABLE", plugin.ErrApprovalUnavailable.Error(), "", true)
	}
	if res.RowsAffected != 1 {
		return nil, plugin.NewAgentError(409, "APPROVAL_NOT_APPROVED", "approval request is not approved or has expired", "", false)
	}

	return &RevokeApprovalOutput{
		ID:     row.ID,
		Status: StatusRevoked,
	}, nil
}
