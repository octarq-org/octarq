package vault

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/plugin"
)

func (p *Plugin) listServiceTokens(ctx context.Context, in *ctxInput) (*ServiceTokensOutput, error) {
	_, orgID, _, err := p.callerOrg(in.Ctx, "vault.token.manage", "admin")
	if err != nil {
		return nil, err
	}
	var toks []VaultServiceToken
	if err := p.db.WithContext(ctx).Where("org_id = ?", orgID).Order("id DESC").Find(&toks).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to list service tokens.")
	}
	return &ServiceTokensOutput{Body: toks}, nil
}

func (p *Plugin) createServiceToken(ctx context.Context, in *CreateServiceTokenInput) (*CreateServiceTokenOutput, error) {
	r, orgID, uid, err := p.callerOrg(in.Ctx, "vault.token.manage", "admin")
	if err != nil {
		return nil, err
	}
	colSlug := normalizeSlug(in.Body.CollectionSlug, "default")
	_, _ = p.ensureCollection(ctx, orgID, plugin.VaultScopeOrg, colSlug)
	tok, raw, err := p.CreateServiceToken(ctx, orgID, in.Body.Name, colSlug, in.Body.Environment, in.Body.FolderPrefix, in.Body.Permissions, in.Body.ExpiresAt, uid)
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	p.recordAudit(r, "vault.token.created", "vault_service_token", tok.ID, map[string]any{"name": tok.Name, "env": tok.Environment})
	out := &CreateServiceTokenOutput{}
	out.Body.Token = *tok
	out.Body.Plaintext = raw
	return out, nil
}

func (p *Plugin) revokeServiceToken(ctx context.Context, in *IDPathInput) (*OKOutput, error) {
	r, orgID, _, err := p.callerOrg(in.Ctx, "vault.token.manage", "admin")
	if err != nil {
		return nil, err
	}
	now := time.Now()
	res := p.db.WithContext(ctx).Model(&VaultServiceToken{}).
		Where("org_id = ? AND id = ? AND revoked_at IS NULL", orgID, in.ID).
		Update("revoked_at", &now)
	if res.Error != nil {
		return nil, huma.Error500InternalServerError("Failed to revoke token.")
	}
	if res.RowsAffected == 0 {
		return nil, huma.Error404NotFound("Service token not found or already revoked.")
	}
	p.recordAudit(r, "vault.token.revoked", "vault_service_token", in.ID, nil)
	out := &OKOutput{}
	out.Body.OK = true
	out.Body.Message = "Service token revoked."
	return out, nil
}

func (p *Plugin) handleServiceTokenPull(w http.ResponseWriter, r *http.Request) {
	tok, err := p.AuthenticateServiceToken(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	var rows []VaultItem
	if err := p.db.WithContext(r.Context()).Where(
		"org_id = ? AND scope = ? AND collection_id = ? AND environment = ?",
		tok.OrgID, plugin.VaultScopeOrg, tok.CollectionID, tok.Environment,
	).Order("key_name ASC, id ASC").Find(&rows).Error; err != nil {
		http.Error(w, "failed to load secrets", http.StatusInternalServerError)
		return
	}
	var filtered []plugin.VaultSecret
	for _, row := range rows {
		if tok.FolderPrefix != "/" && row.FolderPath != tok.FolderPrefix && !strings.HasPrefix(row.FolderPath, tok.FolderPrefix+"/") {
			continue
		}
		sec, decErr := p.decryptItem(r.Context(), row)
		if decErr != nil {
			http.Error(w, "failed to decrypt secret", http.StatusInternalServerError)
			return
		}
		filtered = append(filtered, *sec)
	}
	auditMeta := map[string]any{
		"name":         tok.Name,
		"env":          tok.Environment,
		"folderPrefix": tok.FolderPrefix,
		"count":        len(filtered),
	}
	if p.audit != nil {
		rAudited := r.WithContext(plugin.WithOrgID(r.Context(), tok.OrgID))
		p.recordAudit(rAudited, "vault.service_token.pulled", "vault_service_token", tok.ID, auditMeta)
	} else if p.db != nil && p.db.Migrator().HasTable("audit_logs") {
		metaJSON, _ := json.Marshal(auditMeta)
		_ = p.db.WithContext(r.Context()).Table("audit_logs").Create(&struct {
			OrgID      uint      `gorm:"column:org_id"`
			ActorID    uint      `gorm:"column:actor_id"`
			Action     string    `gorm:"column:action"`
			TargetType string    `gorm:"column:target_type"`
			TargetID   uint      `gorm:"column:target_id"`
			Meta       string    `gorm:"column:meta"`
			IP         string    `gorm:"column:ip"`
			CreatedAt  time.Time `gorm:"column:created_at"`
		}{
			OrgID:      tok.OrgID,
			Action:     "vault.service_token.pulled",
			TargetType: "vault_service_token",
			TargetID:   tok.ID,
			Meta:       string(metaJSON),
			IP:         r.RemoteAddr,
			CreatedAt:  time.Now(),
		}).Error
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "env" || format == "dotenv" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(formatDotEnv(filtered)))
		return
	}
	kv := make(map[string]any, len(filtered))
	for _, s := range filtered {
		k := s.Meta.KeyName
		if k == "" {
			k = normalizeSlug(s.Meta.Name, fmt.Sprintf("item_%d", s.Meta.ID))
		}
		if v, ok := s.Payload["value"]; ok && len(s.Payload) == 1 {
			kv[k] = v
		} else {
			kv[k] = s.Payload
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"environment": tok.Environment,
		"secrets":     kv,
	})
}
