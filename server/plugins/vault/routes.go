package vault

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/plugin"
)

func (p *Plugin) registerRoutes(mux plugin.Mux, ctx *plugin.Context) {
	if mux != nil {
		mux.Handle("GET /api/vault/raw", http.HandlerFunc(p.handleServiceTokenPull))
	}
	if ctx == nil || ctx.Huma == nil {
		return
	}
	api := ctx.Huma

	huma.Register(api, huma.Operation{OperationID: "vaultSchemas", Method: http.MethodGet, Path: "/api/vault/schemas", Summary: "List Vault Schemas", Tags: []string{"Vault"}}, p.listSchemas)

	huma.Register(api, huma.Operation{OperationID: "vaultCollectionsList", Method: http.MethodGet, Path: "/api/vault/collections", Summary: "List Vault Collections", Tags: []string{"Vault"}}, p.listCollections)
	huma.Register(api, huma.Operation{OperationID: "vaultCollectionsCreate", Method: http.MethodPost, Path: "/api/vault/collections", Summary: "Create Vault Collection", Tags: []string{"Vault"}, DefaultStatus: http.StatusCreated}, p.createCollection)
	huma.Register(api, huma.Operation{OperationID: "vaultCollectionsDelete", Method: http.MethodDelete, Path: "/api/vault/collections/{id}", Summary: "Delete Vault Collection", Tags: []string{"Vault"}}, p.deleteCollection)

	huma.Register(api, huma.Operation{OperationID: "vaultItemsList", Method: http.MethodGet, Path: "/api/vault/items", Summary: "List Vault Items", Tags: []string{"Vault"}}, p.listItems)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsCreate", Method: http.MethodPost, Path: "/api/vault/items", Summary: "Create Vault Item", Tags: []string{"Vault"}, DefaultStatus: http.StatusCreated}, p.createItem)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsGet", Method: http.MethodGet, Path: "/api/vault/items/{id}", Summary: "Get Vault Item Metadata", Tags: []string{"Vault"}}, p.getItem)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsUpdate", Method: http.MethodPut, Path: "/api/vault/items/{id}", Summary: "Update Vault Item", Tags: []string{"Vault"}}, p.updateItem)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsDelete", Method: http.MethodDelete, Path: "/api/vault/items/{id}", Summary: "Delete Vault Item", Tags: []string{"Vault"}}, p.deleteItem)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsReveal", Method: http.MethodPost, Path: "/api/vault/items/{id}/reveal", Summary: "Reveal Secret Payload", Tags: []string{"Vault"}}, p.revealItem)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsVersions", Method: http.MethodGet, Path: "/api/vault/items/{id}/versions", Summary: "List Secret Versions", Tags: []string{"Vault"}}, p.listItemVersions)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsRollback", Method: http.MethodPost, Path: "/api/vault/items/{id}/rollback/{version}", Summary: "Rollback Secret Version", Tags: []string{"Vault"}}, p.rollbackItem)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsDefault", Method: http.MethodPost, Path: "/api/vault/items/{id}/default", Summary: "Set Default Integration", Tags: []string{"Vault"}}, p.setDefaultItem)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsTest", Method: http.MethodPost, Path: "/api/vault/items/{id}/test", Summary: "Test Integration or Credential", Tags: []string{"Vault"}}, p.testItem)
	huma.Register(api, huma.Operation{OperationID: "vaultItemsTOTP", Method: http.MethodGet, Path: "/api/vault/items/{id}/totp", Summary: "Compute Live TOTP Code", Tags: []string{"Vault"}}, p.getItemTOTP)

	huma.Register(api, huma.Operation{OperationID: "vaultImport", Method: http.MethodPost, Path: "/api/vault/import", Summary: "Bulk Import Secrets", Tags: []string{"Vault"}}, p.importSecrets)
	huma.Register(api, huma.Operation{OperationID: "vaultExport", Method: http.MethodGet, Path: "/api/vault/export", Summary: "Export Secrets", Tags: []string{"Vault"}}, p.exportSecrets)

	huma.Register(api, huma.Operation{OperationID: "vaultTokensList", Method: http.MethodGet, Path: "/api/vault/tokens", Summary: "List Service Tokens", Tags: []string{"Vault"}}, p.listServiceTokens)
	huma.Register(api, huma.Operation{OperationID: "vaultTokensCreate", Method: http.MethodPost, Path: "/api/vault/tokens", Summary: "Create Service Token", Tags: []string{"Vault"}, DefaultStatus: http.StatusCreated}, p.createServiceToken)
	huma.Register(api, huma.Operation{OperationID: "vaultTokensRevoke", Method: http.MethodDelete, Path: "/api/vault/tokens/{id}", Summary: "Revoke Service Token", Tags: []string{"Vault"}}, p.revokeServiceToken)

	huma.Register(api, huma.Operation{OperationID: "instanceVaultList", Method: http.MethodGet, Path: "/api/instance/vault/items", Summary: "List Instance Secrets", Tags: []string{"Instance Vault"}}, p.listInstanceItems)
	huma.Register(api, huma.Operation{OperationID: "instanceVaultPut", Method: http.MethodPost, Path: "/api/instance/vault/items", Summary: "Upsert Instance Secret", Tags: []string{"Instance Vault"}}, p.putInstanceItem)
	huma.Register(api, huma.Operation{OperationID: "instanceVaultReveal", Method: http.MethodPost, Path: "/api/instance/vault/items/{id}/reveal", Summary: "Reveal Instance Secret", Tags: []string{"Instance Vault"}}, p.revealInstanceItem)
	huma.Register(api, huma.Operation{OperationID: "instanceVaultDelete", Method: http.MethodDelete, Path: "/api/instance/vault/items/{id}", Summary: "Delete Instance Secret", Tags: []string{"Instance Vault"}}, p.deleteInstanceItem)
}

func (p *Plugin) callerOrg(ctx huma.Context, permKey, minRole string) (*http.Request, uint, uint, error) {
	r, _ := humago.Unwrap(ctx)
	if r == nil || p.host == nil || p.host.Session() == nil {
		return nil, 0, 0, huma.Error401Unauthorized("Authentication required. Sign in to continue.")
	}
	sess := p.host.Session()
	uid := sess.UserID(r)
	if uid == 0 {
		return nil, 0, 0, huma.Error401Unauthorized("Authentication required. Sign in to continue.")
	}
	orgID := sess.OrgID(r)
	if orgID == 0 {
		return nil, 0, 0, huma.Error400BadRequest("Workspace context required. Select an organization first.")
	}
	if !sess.RequirePerm(r, permKey, minRole) {
		return nil, 0, 0, huma.Error403Forbidden("Insufficient workspace permissions.")
	}
	if p.db == nil {
		return nil, 0, 0, huma.Error500InternalServerError("Vault database unavailable.")
	}
	return r, orgID, uid, nil
}

func (p *Plugin) callerInstanceAdmin(ctx huma.Context) (*http.Request, uint, error) {
	r, _ := humago.Unwrap(ctx)
	if r == nil || p.host == nil || p.host.Session() == nil {
		return nil, 0, huma.Error401Unauthorized("Authentication required. Sign in to continue.")
	}
	sess := p.host.Session()
	uid := sess.UserID(r)
	if uid == 0 {
		return nil, 0, huma.Error401Unauthorized("Authentication required. Sign in to continue.")
	}
	if !sess.IsInstanceAdmin(r) {
		return nil, 0, huma.Error403Forbidden("Instance administrator role required.")
	}
	if p.db == nil {
		return nil, 0, huma.Error500InternalServerError("Vault database unavailable.")
	}
	return r, uid, nil
}

func (p *Plugin) recordAudit(r *http.Request, action, targetType string, targetID uint, meta map[string]any) {
	if p.audit != nil && r != nil {
		p.audit(r, action, targetType, targetID, meta)
	}
}

type ctxInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ctxInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type SchemasOutput struct{ Body []CategorySchema }

type CollectionsOutput struct{ Body []VaultCollection }

type CreateCollectionInput struct {
	Ctx  huma.Context `hidden:"true"`
	Body struct {
		Slug        string `json:"slug,omitempty"`
		Name        string `json:"name"`
		Kind        string `json:"kind,omitempty"`
		Description string `json:"description,omitempty"`
		Icon        string `json:"icon,omitempty"`
	}
}

func (i *CreateCollectionInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type CollectionOutput struct{ Body VaultCollection }

type IDPathInput struct {
	ID  uint         `path:"id"`
	Ctx huma.Context `hidden:"true"`
}

func (i *IDPathInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type OKOutput struct {
	Body struct {
		OK      bool   `json:"ok"`
		Message string `json:"message"`
	}
}

type ListItemsInput struct {
	Collection   string       `query:"collection"`
	Environment  string       `query:"environment"`
	FolderPath   string       `query:"folder_path"`
	ItemType     string       `query:"item_type"`
	ProviderType string       `query:"provider_type"`
	Provider     string       `query:"provider"`
	Scope        string       `query:"scope"`
	Query        string       `query:"q"`
	Ctx          huma.Context `hidden:"true"`
}

func (i *ListItemsInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type ItemsOutput struct{ Body []plugin.VaultItemMeta }

type CreateItemInput struct {
	Ctx  huma.Context `hidden:"true"`
	Body struct {
		Scope                string         `json:"scope,omitempty"`
		CollectionSlug       string         `json:"collectionSlug,omitempty"`
		Environment          string         `json:"environment,omitempty"`
		FolderPath           string         `json:"folderPath,omitempty"`
		ItemType             string         `json:"itemType,omitempty"`
		ProviderType         string         `json:"providerType,omitempty"`
		Provider             string         `json:"provider,omitempty"`
		KeyName              string         `json:"keyName,omitempty"`
		Name                 string         `json:"name"`
		Tags                 []string       `json:"tags,omitempty"`
		IsDefault            bool           `json:"isDefault,omitempty"`
		Metadata             map[string]any `json:"metadata,omitempty"`
		Payload              map[string]any `json:"payload"`
		ChangeNote           string         `json:"changeNote,omitempty"`
		ExpiresAt            *time.Time     `json:"expiresAt,omitempty"`
		RotationIntervalDays int            `json:"rotationIntervalDays,omitempty"`
	}
}

func (i *CreateItemInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type ItemOutput struct{ Body plugin.VaultItemMeta }

type UpdateItemInput struct {
	ID   uint         `path:"id"`
	Ctx  huma.Context `hidden:"true"`
	Body struct {
		Name       *string        `json:"name,omitempty"`
		IsDefault  *bool          `json:"isDefault,omitempty"`
		Metadata   map[string]any `json:"metadata,omitempty"`
		Payload    map[string]any `json:"payload,omitempty"`
		ChangeNote string         `json:"changeNote,omitempty"`
	}
}

func (i *UpdateItemInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type RevealOutput struct {
	Body struct {
		Meta    plugin.VaultItemMeta `json:"meta"`
		Version int                  `json:"version"`
		Payload map[string]any       `json:"payload"`
	}
}

type VersionDTO struct {
	Version    int       `json:"version"`
	CreatedBy  uint      `json:"createdBy,omitempty"`
	ChangeNote string    `json:"changeNote,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

type VersionsOutput struct{ Body []VersionDTO }

type RollbackInput struct {
	ID      uint         `path:"id"`
	Version int          `path:"version"`
	Ctx     huma.Context `hidden:"true"`
}

func (i *RollbackInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type TOTPOutput struct {
	Body struct {
		Code             string `json:"code"`
		RemainingSeconds int    `json:"remainingSeconds"`
	}
}

type ImportSecretsInput struct {
	Ctx  huma.Context `hidden:"true"`
	Body struct {
		CollectionSlug string         `json:"collectionSlug,omitempty"`
		Environment    string         `json:"environment,omitempty"`
		FolderPath     string         `json:"folderPath,omitempty"`
		Format         string         `json:"format"`
		DotEnv         string         `json:"dotEnv,omitempty"`
		JSONItems      map[string]any `json:"jsonItems,omitempty"`
	}
}

func (i *ImportSecretsInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type ImportSecretsOutput struct {
	Body struct {
		Imported int `json:"imported"`
	}
}

type ExportSecretsInput struct {
	Collection  string       `query:"collection"`
	Environment string       `query:"environment"`
	Format      string       `query:"format"`
	Ctx         huma.Context `hidden:"true"`
}

func (i *ExportSecretsInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type ExportSecretsOutput struct {
	Body struct {
		Format  string            `json:"format"`
		DotEnv  string            `json:"dotEnv,omitempty"`
		Secrets map[string]any    `json:"secrets,omitempty"`
		Refs    map[string]string `json:"refs,omitempty"`
	}
}

type ServiceTokensOutput struct{ Body []VaultServiceToken }

type CreateServiceTokenInput struct {
	Ctx  huma.Context `hidden:"true"`
	Body struct {
		Name           string     `json:"name"`
		CollectionSlug string     `json:"collectionSlug,omitempty"`
		Environment    string     `json:"environment,omitempty"`
		FolderPrefix   string     `json:"folderPrefix,omitempty"`
		Permissions    string     `json:"permissions,omitempty"`
		ExpiresAt      *time.Time `json:"expiresAt,omitempty"`
	}
}

func (i *CreateServiceTokenInput) Resolve(ctx huma.Context) []error { i.Ctx = ctx; return nil }

type CreateServiceTokenOutput struct {
	Body struct {
		Token     VaultServiceToken `json:"token"`
		Plaintext string            `json:"plaintext"`
	}
}
