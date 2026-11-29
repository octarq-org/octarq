package vault

import (
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/plugin"
)

func (p *Plugin) listSchemas(_ context.Context, _ *ctxInput) (*SchemasOutput, error) {
	return &SchemasOutput{Body: SchemasCatalog()}, nil
}

func (p *Plugin) listCollections(ctx context.Context, in *ctxInput) (*CollectionsOutput, error) {
	_, orgID, _, err := p.callerOrg(in.Ctx, "vault.item.read", "member")
	if err != nil {
		return nil, err
	}
	_, _ = p.ensureCollection(ctx, orgID, plugin.VaultScopeOrg, "integrations")
	_, _ = p.ensureCollection(ctx, orgID, plugin.VaultScopeOrg, "default")

	var cols []VaultCollection
	if err := p.db.WithContext(ctx).Where("org_id = ? AND scope = ?", orgID, plugin.VaultScopeOrg).Order("id ASC").Find(&cols).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to list vault collections.")
	}
	return &CollectionsOutput{Body: cols}, nil
}

func (p *Plugin) createCollection(ctx context.Context, in *CreateCollectionInput) (*CollectionOutput, error) {
	r, orgID, uid, err := p.callerOrg(in.Ctx, "vault.item.create", "admin")
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Body.Name)
	if name == "" {
		return nil, huma.Error400BadRequest("Collection name is required.")
	}
	slug := normalizeSlug(in.Body.Slug, normalizeSlug(name, "vault"))
	kind := strings.TrimSpace(in.Body.Kind)
	if kind == "" {
		kind = "project"
	}
	col := VaultCollection{
		OrgID:       orgID,
		Scope:       plugin.VaultScopeOrg,
		Slug:        slug,
		Name:        name,
		Kind:        kind,
		Description: strings.TrimSpace(in.Body.Description),
		Icon:        strings.TrimSpace(in.Body.Icon),
		CreatedBy:   uid,
	}
	if err := p.db.WithContext(ctx).Create(&col).Error; err != nil {
		return nil, huma.Error409Conflict("A collection with this slug already exists.")
	}
	p.recordAudit(r, "vault.collection.created", "vault_collection", col.ID, map[string]any{"slug": col.Slug})
	return &CollectionOutput{Body: col}, nil
}

func (p *Plugin) deleteCollection(ctx context.Context, in *IDPathInput) (*OKOutput, error) {
	r, orgID, _, err := p.callerOrg(in.Ctx, "vault.item.delete", "owner")
	if err != nil {
		return nil, err
	}
	var col VaultCollection
	if err := p.db.WithContext(ctx).Where("org_id = ? AND scope = ? AND id = ?", orgID, plugin.VaultScopeOrg, in.ID).First(&col).Error; err != nil {
		return nil, huma.Error404NotFound("Collection not found.")
	}
	var itemCount int64
	p.db.WithContext(ctx).Model(&VaultItem{}).Where("org_id = ? AND collection_id = ?", orgID, col.ID).Count(&itemCount)
	if itemCount > 0 {
		return nil, huma.Error409Conflict("Collection still contains vault items. Delete or move items first.")
	}
	if err := p.db.WithContext(ctx).Delete(&col).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete collection.")
	}
	p.recordAudit(r, "vault.collection.deleted", "vault_collection", col.ID, map[string]any{"slug": col.Slug})
	out := &OKOutput{}
	out.Body.OK = true
	out.Body.Message = "Collection deleted."
	return out, nil
}
