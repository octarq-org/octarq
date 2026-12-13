# Upgrade notes

## Legacy secret migrations removed (December 2026)

Core and Pro removed their one-time legacy migrations. A build from this
revision no longer moves old plaintext rows into the vault. Run the checks below
before you deploy such a build.

### What no longer migrates

Core stopped migrating these legacy columns at boot:

- `llm_gateway_providers.api_key_encr`
- `webhooks.secret`
- `notification_channels.config` (secret keys only)
- `settings` keys `google_client_secret`, `github_client_secret`,
  `metrics_token`

Pro stopped migrating these legacy tables:

| Old table | New table |
| --- | --- |
| `products` | `prod_products` |
| `plans` | `prod_plans` |
| `releases` | `prod_releases` |
| `customers` | `cust_customers` |
| `sessions` | `cust_sessions` |
| `auth_tokens` | `cust_auth_tokens` |
| `subscriptions` | `fin_subscriptions` |
| `transactions` | `fin_transactions` |
| `email_ais` | `ai_email_ais` |

### Check before you upgrade

Back up the database first. Then run each query and require a zero count.

Core vault rows:

```sql
SELECT COUNT(*) FROM llm_gateway_providers
 WHERE (vault_item_id IS NULL OR vault_item_id = 0) AND api_key_encr <> '';

SELECT COUNT(*) FROM webhooks
 WHERE (vault_item_id IS NULL OR vault_item_id = 0) AND secret <> '';

SELECT COUNT(*) FROM notification_channels
 WHERE (vault_item_id IS NULL OR vault_item_id = 0) AND config <> '';
```

Core instance settings:

```sql
SELECT COUNT(*) FROM settings
 WHERE key IN ('google_client_secret', 'github_client_secret', 'metrics_token')
   AND value <> '';
```

Pro legacy tables:

```sql
SELECT name FROM sqlite_master
 WHERE type = 'table'
   AND name IN ('products', 'plans', 'releases', 'customers', 'sessions',
                'auth_tokens', 'subscriptions', 'transactions', 'email_ais');
```

Replace the last query on Postgres:

```sql
SELECT table_name FROM information_schema.tables
 WHERE table_schema = 'public'
   AND table_name IN ('products', 'plans', 'releases', 'customers', 'sessions',
                      'auth_tokens', 'subscriptions', 'transactions', 'email_ais');
```

### If a check returns rows

Boot once with a build that still contains the migrations. Use a core build
before the removal and a Pro build before its table-prefix removal. The boot
migrates the rows, then clears the legacy columns or renames the tables. Re-run
every check. Require a zero count before you deploy the newer build.

If you skip this step, the old rows stay in place. The new build does not read
them.
