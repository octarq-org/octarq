# Upgrading and rollback

Octarq applications upgrade in place from one binary and database to the next. Follow this procedure for standalone applications and for platform deployments.

## Before you upgrade

1. Read the release notes and confirm the target version satisfies the SemVer contract in [API-STABILITY.md](API-STABILITY.md).
2. Take a database backup. The built-in migration command also writes a pre-migration backup to `backups/octarq-premigrate-<timestamp>.db` for SQLite or the matching `.sql` dump for PostgreSQL and MySQL whenever a schema upgrade is pending and application tables already exist.
3. Inspect pending work without writing to the database:

```bash
./server db migrate status
./server db migrate up --dry-run
```

4. Review any migration marked `[irreversible]`. Startup refuses irreversible plugin migrations so an automatic restart can never apply one silently.

## Apply an upgrade

```bash
./server db migrate up
```

For an approved irreversible migration, run it explicitly:

```bash
./server db migrate up --allow-irreversible
```

Then start the new binary and confirm health:

```bash
curl -fsS http://127.0.0.1:8080/api/health
octarq doctor --live
```

The migration transaction records each applied plugin migration in `plugin_migrations` and the schema version after all core and plugin migrations succeed. If any migration or seeder fails, the transaction rolls back to the pre-migration state.

After a schema upgrade, do not start the previous release on the upgraded database. The schema upgrade prints `schema upgrade applied. Do not start the previous release on this database. Restore the backup to roll back.` An older release such as 0.8.x does not refuse the newer schema and rewrites the database. Restore the pre-migration backup before starting the previous release.

## Roll back

1. Stop the new binary.
2. Restore the backup written before the upgrade:

```bash
cp backups/octarq-premigrate-<timestamp>.db octarq.db
```

For PostgreSQL or MySQL restore the matching `.sql` dump with your database client.
3. Start the previous binary and run `./server db migrate status` to confirm the reported schema version matches that release.

Irreversible migrations cannot be rolled back by restoring only the database if they also changed external state. Keep the previous binary and backup until verification completes.

## Automated rehearsal

The repository script `scripts/verify-upgrade.sh` rehearses the full path: it checks out the previous Core and Pro releases, upgrades to the current tree, verifies the pre-migration backup exists, confirms the schema version, restores the old release, and re-runs the baseline.

Run it from the repository root after changing migration or upgrade code. The script requires the sibling repositories `../octarq-pro` and `../octarq-plugins` and network access to fetch tags; set `P07_SKIP_FETCH=1` for an offline rehearsal. It verifies the Core revision pinned by `octarq-pro/go.mod`, not uncommitted edits in the local `octarq` working tree.

```bash
scripts/verify-upgrade.sh
```

## Compatibility policy

- Go public packages `server/plugin`, `server/boot`, `server/resource`, and `server/testkit` follow SemVer from v1.0.0.
- `@octarq/plugin-sdk` is at 0.31.0 on the pre-1.0 line; its public exports are guarded by the committed API baseline and it adopts the same SemVer removal policy when it reaches 1.0.0. Published deprecation notices precede removals by at least one minor release.
- Database changes use additive migrations. A destructive migration must be marked `Irreversible` and needs an explicit `--allow-irreversible` run.
- `server/internal` is not a public API.
