package vault

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

func (p *Plugin) listInstanceItems(ctx context.Context, in *ctxInput) (*ItemsOutput, error) {
	if _, _, err := p.callerInstanceAdmin(in.Ctx); err != nil {
		return nil, err
	}
	items, err := p.ListItems(ctx, 0, plugin.VaultFilter{Scope: plugin.VaultScopeInstance})
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to list instance vault items.")
	}
	return &ItemsOutput{Body: items}, nil
}

func (p *Plugin) putInstanceItem(ctx context.Context, in *CreateItemInput) (*ItemOutput, error) {
	r, uid, err := p.callerInstanceAdmin(in.Ctx)
	if err != nil {
		return nil, err
	}
	b := in.Body
	meta, err := p.PutInstanceSecret(ctx, plugin.PutSecretRequest{
		CollectionSlug: b.CollectionSlug,
		Environment:    b.Environment,
		FolderPath:     b.FolderPath,
		ItemType:       b.ItemType,
		ProviderType:   b.ProviderType,
		Provider:       b.Provider,
		KeyName:        b.KeyName,
		Name:           b.Name,
		Tags:           b.Tags,
		IsDefault:      b.IsDefault,
		Metadata:       b.Metadata,
		Payload:        b.Payload,
		ChangeNote:     b.ChangeNote,
		ActorUserID:    uid,
	})
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	p.recordAudit(r, "vault.instance.upserted", "vault_item", meta.ID, map[string]any{"keyName": meta.KeyName})
	return &ItemOutput{Body: *meta}, nil
}

func (p *Plugin) revealInstanceItem(ctx context.Context, in *IDPathInput) (*RevealOutput, error) {
	r, _, err := p.callerInstanceAdmin(in.Ctx)
	if err != nil {
		return nil, err
	}
	var row VaultItem
	if err := p.db.WithContext(ctx).Where("org_id = 0 AND scope = ? AND id = ?", plugin.VaultScopeInstance, in.ID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Instance vault item not found.")
		}
		return nil, huma.Error500InternalServerError("Failed to read instance vault item.")
	}
	sec, err := p.decryptItem(ctx, row)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to decrypt instance secret.")
	}
	p.recordAudit(r, "vault.instance.revealed", "vault_item", row.ID, map[string]any{"keyName": row.KeyName})
	out := &RevealOutput{}
	out.Body.Meta = sec.Meta
	out.Body.Version = sec.Version
	out.Body.Payload = sec.Payload
	return out, nil
}

func (p *Plugin) deleteInstanceItem(ctx context.Context, in *IDPathInput) (*OKOutput, error) {
	r, _, err := p.callerInstanceAdmin(in.Ctx)
	if err != nil {
		return nil, err
	}
	var row VaultItem
	if err := p.db.WithContext(ctx).Where("org_id = 0 AND scope = ? AND id = ?", plugin.VaultScopeInstance, in.ID).First(&row).Error; err != nil {
		return nil, huma.Error404NotFound("Instance vault item not found.")
	}
	if err := p.deleteItemRow(ctx, row); err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete instance secret.")
	}
	p.recordAudit(r, "vault.instance.deleted", "vault_item", row.ID, map[string]any{"keyName": row.KeyName})
	out := &OKOutput{}
	out.Body.OK = true
	out.Body.Message = "Instance vault item deleted and key shredded."
	return out, nil
}
