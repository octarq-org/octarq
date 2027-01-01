package approval

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

//go:embed docs
var docs embed.FS

const (
	pendingTTL  = 30 * time.Minute
	approvedTTL = 5 * time.Minute
)

var (
	_ plugin.Plugin       = (*Plugin)(nil)
	_ plugin.Describer    = (*Plugin)(nil)
	_ plugin.HelpDocsFS   = (*Plugin)(nil)
	_ plugin.ApprovalGate = (*Plugin)(nil)
)

type Plugin struct {
	db      *gorm.DB
	nowFunc func() time.Time
}

func New() *Plugin {
	return &Plugin{}
}

func (p *Plugin) Name() string { return "approval" }

func (p *Plugin) Describe() plugin.Info {
	return plugin.Info{
		Title:            "Approval Workflow",
		Description:      "Manages approval requests and single-use tokens for destructive actions.",
		Category:         plugin.CategoryUtilities,
		Core:             true,
		EnabledByDefault: true,
	}
}

func (p *Plugin) Models() []any {
	return []any{&ApprovalRequest{}}
}

func (p *Plugin) HelpDocsFS() fs.FS { return docs }

func (p *Plugin) Mount(_ plugin.Mux, ctx *plugin.Context) {
	if ctx == nil {
		return
	}
	p.db = ctx.DB
	if ctx.Provide != nil {
		ctx.Provide(plugin.ServiceApprovalGate, plugin.ApprovalGate(p))
	}
	p.registerRoutes(ctx)
}

func (p *Plugin) now() time.Time {
	if p != nil && p.nowFunc != nil {
		return p.nowFunc().UTC()
	}
	return time.Now().UTC()
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (p *Plugin) Authorize(ctx context.Context, req plugin.ApprovalRequest) error {
	if p == nil || p.db == nil {
		return plugin.ErrApprovalUnavailable
	}
	if req.OrgID == 0 ||
		strings.TrimSpace(req.Endpoint) == "" ||
		strings.TrimSpace(req.Method) == "" ||
		strings.TrimSpace(req.Path) == "" ||
		strings.TrimSpace(req.InputHash) == "" ||
		!json.Valid([]byte(req.InputJSON)) {
		return errors.New("invalid approval request")
	}

	now := p.now()
	if req.Token != "" {
		tokenHash := hashToken(req.Token)
		return p.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var row ApprovalRequest
			err := tx.Where(
				"org_id = ? AND actor_id = ? AND endpoint = ? AND method = ? AND path = ? AND input_hash = ? AND token_hash = ? AND status = ? AND expires_at > ?",
				req.OrgID, req.ActorID, req.Endpoint, req.Method, req.Path, req.InputHash, tokenHash, StatusApproved, now,
			).First(&row).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return plugin.ErrApprovalTokenInvalid
				}
				return fmt.Errorf("%w: %v", plugin.ErrApprovalUnavailable, err)
			}
			res := tx.Model(&ApprovalRequest{}).
				Where("id = ? AND status = ?", row.ID, StatusApproved).
				Update("status", StatusConsumed)
			if res.Error != nil {
				return fmt.Errorf("%w: %v", plugin.ErrApprovalUnavailable, res.Error)
			}
			if res.RowsAffected != 1 {
				return plugin.ErrApprovalTokenInvalid
			}
			return nil
		})
	}

	var existing ApprovalRequest
	err := p.db.WithContext(ctx).Where(
		"org_id = ? AND actor_id = ? AND endpoint = ? AND method = ? AND path = ? AND input_hash = ? AND status = ? AND expires_at > ?",
		req.OrgID, req.ActorID, req.Endpoint, req.Method, req.Path, req.InputHash, StatusPending, now,
	).Order("id DESC").First(&existing).Error
	if err == nil {
		return &plugin.ApprovalRequiredError{RequestID: existing.ID}
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: %v", plugin.ErrApprovalUnavailable, err)
	}

	created := ApprovalRequest{
		OrgID:       req.OrgID,
		ActorID:     req.ActorID,
		Endpoint:    req.Endpoint,
		Method:      req.Method,
		Path:        req.Path,
		InputHash:   req.InputHash,
		InputJSON:   req.InputJSON,
		Status:      StatusPending,
		RequestedAt: now,
		ExpiresAt:   now.Add(pendingTTL),
	}
	if err := p.db.WithContext(ctx).Create(&created).Error; err != nil {
		return fmt.Errorf("%w: %v", plugin.ErrApprovalUnavailable, err)
	}
	return &plugin.ApprovalRequiredError{RequestID: created.ID}
}
