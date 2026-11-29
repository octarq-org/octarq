package vault

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/plugin"
)

func (p *Plugin) listItems(ctx context.Context, in *ListItemsInput) (*ItemsOutput, error) {
	_, orgID, _, err := p.callerOrg(in.Ctx, "vault.item.read", "member")
	if err != nil {
		return nil, err
	}
	if in.Scope != "" && !strings.EqualFold(in.Scope, string(plugin.VaultScopeOrg)) {
		return nil, huma.Error400BadRequest("Invalid vault scope.")
	}
	items, err := p.ListItems(ctx, orgID, plugin.VaultFilter{
		Scope:          plugin.VaultScopeOrg,
		CollectionSlug: in.Collection,
		Environment:    in.Environment,
		FolderPath:     in.FolderPath,
		ItemType:       in.ItemType,
		ProviderType:   in.ProviderType,
		Provider:       in.Provider,
		Query:          in.Query,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to list vault items.")
	}
	return &ItemsOutput{Body: items}, nil
}

func (p *Plugin) createItem(ctx context.Context, in *CreateItemInput) (*ItemOutput, error) {
	b := in.Body
	r, orgID, uid, err := p.callerOrg(in.Ctx, "vault.item.create", "admin")
	if err != nil {
		return nil, err
	}
	if b.Scope != "" && !strings.EqualFold(b.Scope, string(plugin.VaultScopeOrg)) {
		return nil, huma.Error400BadRequest("Invalid vault scope.")
	}
	meta, err := p.PutSecret(ctx, plugin.PutSecretRequest{
		OrgID:                orgID,
		Scope:                plugin.VaultScopeOrg,
		CollectionSlug:       b.CollectionSlug,
		Environment:          b.Environment,
		FolderPath:           b.FolderPath,
		ItemType:             b.ItemType,
		ProviderType:         b.ProviderType,
		Provider:             b.Provider,
		KeyName:              b.KeyName,
		Name:                 b.Name,
		Tags:                 b.Tags,
		IsDefault:            b.IsDefault,
		Metadata:             b.Metadata,
		Payload:              b.Payload,
		ChangeNote:           b.ChangeNote,
		ActorUserID:          uid,
		ExpiresAt:            b.ExpiresAt,
		RotationIntervalDays: b.RotationIntervalDays,
	})
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	p.recordAudit(r, "vault.item.created", "vault_item", meta.ID, map[string]any{
		"scope": meta.Scope, "itemType": meta.ItemType, "providerType": meta.ProviderType, "provider": meta.Provider, "ref": meta.Ref,
	})
	return &ItemOutput{Body: *meta}, nil
}

func (p *Plugin) loadAndAuthorizeItemAccess(ctx context.Context, humaCtx huma.Context, permKey, orgMinRole string, itemID uint) (*http.Request, uint, uint, *plugin.VaultItemMeta, error) {
	r, orgID, uid, err := p.callerOrg(humaCtx, permKey, "member")
	if err != nil {
		return nil, 0, 0, nil, err
	}
	meta, err := p.GetMeta(ctx, orgID, itemID)
	if err != nil {
		if errors.Is(err, plugin.ErrSecretNotFound) {
			return nil, 0, 0, nil, huma.Error404NotFound("Vault item not found.")
		}
		return nil, 0, 0, nil, huma.Error500InternalServerError("Failed to read vault item.")
	}
	if meta.Scope != plugin.VaultScopeOrg {
		return nil, 0, 0, nil, huma.Error404NotFound("Vault item not found.")
	}
	if !p.host.Session().RequirePerm(r, permKey, orgMinRole) {
		return nil, 0, 0, nil, huma.Error403Forbidden("Insufficient workspace permissions.")
	}
	return r, orgID, uid, meta, nil
}

func (p *Plugin) getItem(ctx context.Context, in *IDPathInput) (*ItemOutput, error) {
	_, _, _, meta, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.item.read", "member", in.ID)
	if err != nil {
		return nil, err
	}
	return &ItemOutput{Body: *meta}, nil
}

func (p *Plugin) updateItem(ctx context.Context, in *UpdateItemInput) (*ItemOutput, error) {
	r, orgID, uid, _, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.item.update", "admin", in.ID)
	if err != nil {
		return nil, err
	}
	meta, err := p.UpdateSecret(ctx, orgID, in.ID, in.Body.Name, in.Body.Metadata, in.Body.Payload, in.Body.IsDefault, in.Body.ChangeNote, uid)
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	p.recordAudit(r, "vault.item.updated", "vault_item", meta.ID, map[string]any{"version": meta.CurrentVersion, "ref": meta.Ref})
	return &ItemOutput{Body: *meta}, nil
}

func (p *Plugin) deleteItem(ctx context.Context, in *IDPathInput) (*OKOutput, error) {
	r, orgID, _, existing, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.item.delete", "owner", in.ID)
	if err != nil {
		return nil, err
	}
	if err := p.DeleteSecret(ctx, orgID, in.ID); err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete vault item.")
	}
	p.recordAudit(r, "vault.item.deleted", "vault_item", in.ID, map[string]any{"ref": existing.Ref})
	out := &OKOutput{}
	out.Body.OK = true
	out.Body.Message = "Vault item permanently deleted and key shredded."
	return out, nil
}

func (p *Plugin) revealItem(ctx context.Context, in *IDPathInput) (*RevealOutput, error) {
	r, orgID, _, _, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.secret.reveal", "admin", in.ID)
	if err != nil {
		return nil, err
	}
	sec, err := p.GetSecret(ctx, orgID, in.ID)
	if err != nil {
		if errors.Is(err, plugin.ErrSecretNotFound) {
			return nil, huma.Error404NotFound("Vault item not found.")
		}
		return nil, huma.Error500InternalServerError("Failed to decrypt secret payload.")
	}
	p.recordAudit(r, "vault.secret.revealed", "vault_item", sec.Meta.ID, map[string]any{"version": sec.Version, "ref": sec.Meta.Ref})
	out := &RevealOutput{}
	out.Body.Meta = sec.Meta
	out.Body.Version = sec.Version
	out.Body.Payload = sec.Payload
	return out, nil
}

func (p *Plugin) listItemVersions(ctx context.Context, in *IDPathInput) (*VersionsOutput, error) {
	_, orgID, _, _, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.item.read", "member", in.ID)
	if err != nil {
		return nil, err
	}
	var vers []VaultItemVersion
	if err := p.db.WithContext(ctx).Where("org_id = ? AND item_id = ?", orgID, in.ID).Order("version DESC").Find(&vers).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to load version history.")
	}
	out := make([]VersionDTO, len(vers))
	for i, v := range vers {
		out[i] = VersionDTO{Version: v.Version, CreatedBy: v.CreatedBy, ChangeNote: v.ChangeNote, CreatedAt: v.CreatedAt}
	}
	return &VersionsOutput{Body: out}, nil
}

func (p *Plugin) rollbackItem(ctx context.Context, in *RollbackInput) (*ItemOutput, error) {
	r, orgID, uid, _, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.item.update", "admin", in.ID)
	if err != nil {
		return nil, err
	}
	meta, err := p.RollbackVersion(ctx, orgID, in.ID, in.Version, uid)
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	p.recordAudit(r, "vault.item.rolled_back", "vault_item", meta.ID, map[string]any{"targetVersion": in.Version, "newVersion": meta.CurrentVersion})
	return &ItemOutput{Body: *meta}, nil
}

func (p *Plugin) setDefaultItem(ctx context.Context, in *IDPathInput) (*ItemOutput, error) {
	r, orgID, uid, _, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.item.update", "admin", in.ID)
	if err != nil {
		return nil, err
	}
	isDef := true
	meta, err := p.UpdateSecret(ctx, orgID, in.ID, nil, nil, nil, &isDef, "", uid)
	if err != nil {
		if errors.Is(err, plugin.ErrSecretNotFound) {
			return nil, huma.Error404NotFound("Vault item not found.")
		}
		return nil, huma.Error500InternalServerError("Failed to set default integration.")
	}
	p.recordAudit(r, "vault.item.default_set", "vault_item", meta.ID, map[string]any{"providerType": meta.ProviderType})
	return &ItemOutput{Body: *meta}, nil
}

func (p *Plugin) testItem(ctx context.Context, in *IDPathInput) (*OKOutput, error) {
	_, orgID, _, _, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.item.read", "member", in.ID)
	if err != nil {
		return nil, err
	}
	var row VaultItem
	if err := p.db.WithContext(ctx).Where("org_id = ? AND id = ?", orgID, in.ID).First(&row).Error; err != nil {
		return nil, huma.Error404NotFound("Vault item not found.")
	}
	sec, err := p.decryptItem(ctx, row)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to decrypt item credentials.")
	}
	ok, msg := p.testVaultItem(ctx, row, sec.Payload)
	if !ok {
		return nil, huma.Error400BadRequest(msg)
	}
	out := &OKOutput{}
	out.Body.OK = true
	out.Body.Message = msg
	return out, nil
}

func (p *Plugin) getItemTOTP(ctx context.Context, in *IDPathInput) (*TOTPOutput, error) {
	_, orgID, _, _, err := p.loadAndAuthorizeItemAccess(ctx, in.Ctx, "vault.item.read", "member", in.ID)
	if err != nil {
		return nil, err
	}
	code, rem, err := p.ComputeTOTP(ctx, orgID, in.ID)
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	out := &TOTPOutput{}
	out.Body.Code = code
	out.Body.RemainingSeconds = rem
	return out, nil
}
