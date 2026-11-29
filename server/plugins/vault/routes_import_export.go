package vault

import (
	"context"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/octarq-org/octarq/server/plugin"
)

func (p *Plugin) importSecrets(ctx context.Context, in *ImportSecretsInput) (*ImportSecretsOutput, error) {
	r, orgID, uid, err := p.callerOrg(in.Ctx, "vault.item.create", "admin")
	if err != nil {
		return nil, err
	}
	colSlug := normalizeSlug(in.Body.CollectionSlug, "default")
	env := normalizeEnvironment(in.Body.Environment)
	folder := normalizeFolderPath(in.Body.FolderPath)
	imported := 0

	switch strings.ToLower(strings.TrimSpace(in.Body.Format)) {
	case "env", "dotenv", "":
		entries, parseErr := parseDotEnv(in.Body.DotEnv)
		if parseErr != nil {
			return nil, huma.Error400BadRequest(parseErr.Error())
		}
		for _, e := range entries {
			if _, err := p.PutSecret(ctx, plugin.PutSecretRequest{
				OrgID:          orgID,
				Scope:          plugin.VaultScopeOrg,
				CollectionSlug: colSlug,
				Environment:    env,
				FolderPath:     folder,
				ItemType:       "kv_secret",
				KeyName:        e.Key,
				Name:           e.Key,
				Payload:        map[string]any{"value": e.Value},
				ChangeNote:     "Imported from .env",
				ActorUserID:    uid,
			}); err != nil {
				return nil, huma.Error400BadRequest(fmt.Sprintf("import %s: %v", e.Key, err))
			}
			imported++
		}
	case "json":
		for k, v := range in.Body.JSONItems {
			payload := map[string]any{"value": fmt.Sprint(v)}
			if m, ok := v.(map[string]any); ok {
				payload = m
			}
			if _, err := p.PutSecret(ctx, plugin.PutSecretRequest{
				OrgID:          orgID,
				Scope:          plugin.VaultScopeOrg,
				CollectionSlug: colSlug,
				Environment:    env,
				FolderPath:     folder,
				ItemType:       "kv_secret",
				KeyName:        k,
				Name:           k,
				Payload:        payload,
				ChangeNote:     "Imported from JSON",
				ActorUserID:    uid,
			}); err != nil {
				return nil, huma.Error400BadRequest(fmt.Sprintf("import %s: %v", k, err))
			}
			imported++
		}
	default:
		return nil, huma.Error400BadRequest("Unsupported format. Choose env or json.")
	}

	p.recordAudit(r, "vault.secrets.imported", "vault_collection", 0, map[string]any{"collection": colSlug, "env": env, "count": imported})
	out := &ImportSecretsOutput{}
	out.Body.Imported = imported
	return out, nil
}

func (p *Plugin) exportSecrets(ctx context.Context, in *ExportSecretsInput) (*ExportSecretsOutput, error) {
	r, orgID, _, err := p.callerOrg(in.Ctx, "vault.secret.export", "owner")
	if err != nil {
		return nil, err
	}
	metas, err := p.ListItems(ctx, orgID, plugin.VaultFilter{
		Scope:          plugin.VaultScopeOrg,
		CollectionSlug: in.Collection,
		Environment:    in.Environment,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to list items for export.")
	}
	decrypted := make([]plugin.VaultSecret, 0, len(metas))
	refs := make(map[string]string, len(metas))
	kvMap := make(map[string]any, len(metas))
	for _, m := range metas {
		sec, decErr := p.GetSecret(ctx, orgID, m.ID)
		if decErr != nil {
			return nil, huma.Error500InternalServerError("Failed to decrypt item during export.")
		}
		decrypted = append(decrypted, *sec)
		k := m.KeyName
		if k == "" {
			k = normalizeSlug(m.Name, fmt.Sprintf("item_%d", m.ID))
		}
		refs[k] = m.Ref
		if val, ok := sec.Payload["value"]; ok && len(sec.Payload) == 1 {
			kvMap[k] = val
		} else {
			kvMap[k] = sec.Payload
		}
	}

	p.recordAudit(r, "vault.secrets.exported", "vault_collection", 0, map[string]any{"collection": in.Collection, "env": in.Environment, "count": len(decrypted)})
	out := &ExportSecretsOutput{}
	fmtKind := strings.ToLower(strings.TrimSpace(in.Format))
	if fmtKind == "" {
		fmtKind = "env"
	}
	out.Body.Format = fmtKind
	out.Body.Refs = refs
	if fmtKind == "json" {
		out.Body.Secrets = kvMap
	} else {
		out.Body.DotEnv = formatDotEnv(decrypted)
	}
	return out, nil
}
