# Product — Octarq Core (OSS)

Octarq Core is a self-hosted, single-binary operational back office for indie founders, one-person companies, and small AI-native teams. Core supplies shared identity, workspace tenancy, encrypted secrets storage, audit logging, webhooks, notifications, job queues, and an agent-safe MCP surface.

## Target Personas

1. **Workspace Owner (`owner`)**: Boots and operates the self-hosted Octarq workspace, configures billing/domain/third-party integrations, delegates access to admins/members, and controls destructive actions (deleting credentials, exporting `.env` bundles, purging workspace data).
2. **Workspace Admin (`admin`)**: Configures day-to-day operational integrations (LLM providers, payment rails, object storage, communication relays, DNS keys), rotates credentials, imports `.env` secrets, and issues scoped read-only CI service tokens.
3. **Workspace Member (`member`)**: Uses approved workspace integrations, checks connection health and TOTP codes, and reads workspace item metadata without touching shared workspace secrets.
4. **Instance Administrator (`IsInstanceAdmin`)**: Manages host-wide infrastructure secrets (OAuth client secrets, metrics bearer token, instance SMTP/storage defaults) across the entire Octarq deployment.

## Core User Stories & End-to-End Paths

Workspace SPA routes mount under `/admin` in the browser (for example `/admin/overview`, `/admin/settings/integrations`, `/admin/help`); instance routes mount under `/instance`.

### 1. Sign-In & Workspace Entry (`/login` → `/overview`)

- **Who**: Registered user (`owner`, `admin`, `member`) or Instance Administrator (`IsInstanceAdmin`).
- **Path**:
  1. Open `/login`.
  2. Enter email and password, or select a configured OAuth provider.
  3. Complete the 6-digit TOTP challenge when two-factor authentication is enabled.
  4. Resolve the target destination and load `/overview` inside the active workspace shell.
- **Entry criteria**: Unauthenticated browser session at `/login` with an active account and workspace membership.
- **Success state**: User signs in, passes optional 2FA, and enters `/overview` with workspace navigation loaded.
- **Failure state**: Invalid credentials show EN backend response `"Invalid credentials; check your email and password and try again"`. Rate-limited attempts show EN backend response `"Too many failed login attempts; wait a few minutes before trying again"`. Accounts without a workspace show EN backend response `"This account has no workspace; ask an administrator for an invitation"`. Invalid or expired links show EN `"That link is not valid. Request a new one and try again."` / ZH `"链接无效，请重新获取后再试。"` and EN `"That link has expired. Request a new one and try again."` / ZH `"链接已过期，请重新获取后再试。"`. Fallback login failure shows EN `"Sign-in failed. Try again."` / ZH `"登录失败，请重试。"`.
- **Exit criteria**: Session cookie is active and `/overview` renders, or the user stays on `/login` with inline error copy.
- **Evidence**: `cd web && pnpm test -- src/App.test.tsx` + `cd web && pnpm exec playwright test tests/e2e.spec.ts` + rendered screenshot of `/overview`.

### 2. Workspace Credential & Integrations Hub (`/settings/integrations`)

- **Who**: Workspace Owner or Admin (create/update/reveal/rollback/set default/import/service tokens) and Workspace Member (view metadata, test connection, view TOTP, view version history).
- **Path**:
  1. Sign in and select an active workspace.
  2. Navigate to **Settings › Integrations** (`/settings/integrations`). The page shows one workspace vault, with no scope selector.
  3. Filter by collection, environment (`default`, `prod`, `staging`, `dev`), category (`Integrations`, `Secrets & Infra`, `Logins & 2FA`), or search query (`?q=`).
  4. Click **New item**, choose a schema template (or custom KV fields), enter secret values, and save. Octarq seals the payload under a per-item key and assigns a `vault://` reference.
  5. Admins can **Reveal** (audit-logged), **Edit** (creates a new immutable version), **Rollback** to an earlier version, **Set default** for a provider type, **Import** `.env`/JSON secrets in bulk, or mint read-only **Service Tokens** (`octvq_...`) scoped to a collection, environment, and folder prefix for CI pipelines (`GET /api/vault/raw`).
  6. Owners can additionally **Export** workspace secrets (`.env` or JSON) and permanently **Delete** items (which shreds the item's encryption key).
- **Entry criteria**: Authenticated workspace user with an active workspace navigating to `/settings/integrations`.
- **Success state**: Vault items load with collection, environment, and category filters; authorized admins and owners manage items, versions, imports, exports, and `octvq_...` tokens.
- **Failure state**: Item load failure shows EN `"Failed to load vault items."` / ZH `"无法加载凭据条目。"`. Invalid JSON import shows EN `"Enter a valid JSON object."` / ZH `"请输入有效的 JSON 对象。"`. Clipboard copy failure shows EN `"Copy failed."` / ZH `"复制失败。"`. Workspace `member` role hides write, reveal, rollback, export, delete, and token controls, and direct unauthorized API calls return EN backend response `"Insufficient workspace permissions."`.
- **Exit criteria**: Credentials encrypt at rest under `vault://` references, or invalid inputs and unauthorized actions fail closed.
- **Evidence**: `cd web && pnpm test -- src/pages/settings/vault/IntegrationsVaultPage.test.tsx` + `cd server && go test ./plugins/vault/... -race` + rendered screenshot of `/settings/integrations`.

### 3. Instance System Vault (`/instance/settings`, Instance Vault section)

- **Who**: Instance Administrator (`IsInstanceAdmin`).
- **Path**:
  1. Open **Instance Settings** (`/instance/settings`).
  2. Scroll to the **Instance Vault** section.
  3. Click **Add instance secret** to store or rotate system-wide secrets (`org_id = 0`, `scope = "instance"`, e.g. `instance.oauth.google`, `instance.oauth.github`, `instance.metrics_token`).
  4. Reveal or delete instance secrets with instance-level audit logging. Workspace users cannot list or resolve instance secrets.
- **Entry criteria**: Authenticated user opening `/instance/settings`.
- **Success state**: Instance Administrator lists, creates, updates, reveals, and deletes `instance`-scoped secrets with audit logging.
- **Failure state**: Non-admin user sees EN `"This page isn't available to your account"` / `"You don't have permission to view this page."` (ZH `"你的账号无法访问此页面"` / `"你没有权限查看此页面。"`), and direct API calls return EN backend response `"Instance administrator role required."`. Instance status failure shows EN `"Couldn't load instance status. Try again."` / ZH `"无法加载实例状态。请重试。"`. Vault operation failure shows EN `"Failed to load vault items."` / ZH `"无法加载凭据条目。"`.
- **Exit criteria**: Instance secrets persist under `scope = "instance"` isolated from workspace users, or non-admin callers remain blocked.
- **Evidence**: `cd web && pnpm test -- src/pages/instance/settings.test.tsx src/pages/instance/console.test.tsx` + `cd server && go test ./plugins/vault/... -race` + rendered screenshot of `/instance/settings`.

### 4. Agent-Safe Credential Operations over MCP

- **Who**: AI agents connected to Octarq's MCP endpoint with a workspace token.
- **Path**:
  1. Agent calls `octarq_vault__list_items` or `octarq_vault__get_item_meta` to discover `vault://` references and non-secret metadata.
  2. Admin/Owner agents can call `octarq_vault__set_secret` to provision or rotate workspace secrets.
  3. Agents can verify health via `octarq_vault__test_integration` or obtain a time-bound 6-digit code via `octarq_vault__get_totp` — plaintext secrets are never returned into LLM context.
- **Entry criteria**: AI agent connected to Octarq MCP with a valid workspace context (`orgID`) and role claim.
- **Success state**: MCP tools return metadata, `vault://` references, connectivity status, or 6-digit TOTP codes; responses never return plaintext secret values.
- **Failure state**: Missing workspace context returns EN backend response `"vault: workspace context required"`. Missing item ID or workspace context returns EN backend response `"vault: workspace context and itemId are required"`. Non-admin write call returns EN backend response `"vault: admin role required to write secrets"`. Missing or out-of-scope secret returns EN backend response `"vault secret not found"`. Responses never return plaintext secret values.
- **Exit criteria**: Tool response delivers metadata, health status, TOTP code, or fail-closed error without exposing plaintext secrets.
- **Evidence**: `cd server && go test ./plugins/vault/... -race -run MCP` + MCP tool-call transcript showing zero plaintext secret values.

### 5. Help Center Drawer & Fallback Directory (`F1` / `?` / `/admin/help`)

- **Who**: Any authenticated user in the admin shell.
- **Path**:
  - The drawer is the main way to read docs. The book button, `F1`, or `?` opens it on any page. On a page mapped to a doc it shows that doc. On any other page it shows the search box and the doc list, and the reader stays on the current page.
  - `/admin/help` is the fallback directory. It lists every doc by category, and its article links (`/admin/help/<category>/<slug>`) are shareable.
  - `?help=<slug>` links share the open doc and reopen the drawer on load.
  - Docs show the workspace's real name and domain where configured, and say "(not configured)" when a value is missing.
  - When the workspace has an AI provider configured, "Ask AI" answers questions about the current doc; when it does not, the entry point is hidden.
- **Entry criteria**: Authenticated user pressing `F1`, `?`, or the book button, or navigating to `/admin/help`.
- **Success state**: Drawer or `/admin/help` directory renders installed docs, supports search and category navigation, resolves workspace placeholders, and shows `"Ask AI"` only when an AI provider is configured.
- **Failure state**: Missing article shows EN `"That page isn't in this build"` / `"No documentation is installed under this address. The plugin that owns it may not be part of this edition, or the page may have been renamed."` (ZH `"此版本未包含该页面"` / `"该地址下没有已安装的文档。它所属的插件可能不在当前版本中，或者页面已被重命名。"`). Empty directory shows EN `"No documentation is installed"` / `"This edition has no help docs yet."` (ZH `"尚未安装文档"` / `"当前版本还没有帮助文档。"`). Directory load failure shows EN `"Could not load the documentation"` / `"Check your connection, then try again."` (ZH `"无法加载文档"` / `"请检查网络连接，然后重试。"`). Search failure shows EN `"Search failed. Try again."` (ZH `"搜索失败，请重试。"`).
- **Exit criteria**: Target doc or directory renders cleanly, or an explicit empty/retry/index recovery view appears.
- **Evidence**: `cd web && pnpm test -- src/plugins/core/help/` + `cd web && pnpm exec playwright test tests/help-drawer.spec.ts tests/help.spec.ts` + rendered screenshot of help drawer.

### 6. Upgrade from v0.8.0 to the Current Release (same data directory)

- **Who**: Workspace Owner or operator running the self-hosted binary.
- **Path**:
  1. Stop the `v0.8.0` binary.
  2. Start the current release with the same `OCTARQ_DB_DSN` and `OCTARQ_STORAGE_DIR`.
  3. Startup writes `backups/octarq-premigrate-<UTC>.db` next to the storage directory, runs the migrations, and keeps existing workspaces and short links.
- **Entry criteria**: A stopped `v0.8.0` install and the current release binary pointed at the same `OCTARQ_DB_DSN` and `OCTARQ_STORAGE_DIR`.
- **Success state**: The current release starts, logs `pre-migration backup written`, prints EN `"schema upgrade applied. Do not start the previous release on this database. Restore the backup to roll back."`, and a short link created before the upgrade returns the same page.
- **Failure state**: Starting the previous release on the upgraded database prints no refusal and rewrites the database. The only copy the user sees at upgrade time is the EN `"schema upgrade applied. Do not start the previous release on this database. Restore the backup to roll back."` line.
- **Exit criteria**: After the upgrade the pre-upgrade short link returns the same page; after restoring the backup and starting `v0.8.0`, that short link returns the same page again.
- **Rollback**: Stop the current release, copy `backups/octarq-premigrate-<UTC>.db` over `octarq.db`, remove `octarq.db-wal` and `octarq.db-shm`, then start `v0.8.0`.
- **Coverage**: Core migrations and plugin-registry migrations only. Ontology DDL runs after the schema-version record and stays outside the pre-migration backup and the version check.
- **Evidence**: `bash scripts/verify-upgrade.sh` + log excerpt with `pre-migration backup written` and the warning line + `curl` output before upgrade, after upgrade, and after rollback + `sha256` of `octarq.db` before and after the restore.

## Shared Route Missing-State Anchor (D-02)

All gated, unauthorized, disabled, and uninstalled plugin routes must resolve through one shared `@octarq/plugin-sdk` component contract without raw HTTP status codes in user-visible text. See [packages/plugin-sdk/SPEC.md](packages/plugin-sdk/SPEC.md) and `octarq-org/octarq-pro#903`.
