# API stability and deprecation policy

From v1.0.0, Octarq follows SemVer for its Go Host SPI and database upgrade protocol. `@octarq/plugin-sdk` is currently at 0.30.0 on the pre-1.0 line; its public exports are frozen by the committed API baseline described below, and it adopts the same SemVer rules when it reaches 1.0.0.

## Go Host SPI

`github.com/octarq-org/octarq/server/plugin`, `server/boot`, `server/resource`, and `server/testkit` are the supported Go surface for applications and official plugins.

- Removing an exported identifier, changing a function signature, changing an interface method, or making a compatible change incompatible is a major change.
- Adding an exported identifier or an optional interface method on a sealed plugin contract is a minor change.
- `server/internal/...` packages are implementation details and can change in any release.

A committed snapshot of the exported API of all four supported Go packages lives in `server/internal/archtest/testdata/public-api-baseline.json`. The test `TestPublicAPIBaseline` fails when the surface changes, including additions, so every change is reviewed explicitly. Regenerate it after approval:

```
cd server
UPDATE_API_BASELINE=1 go test ./internal/archtest -run TestPublicAPIBaseline -count=1
```

## TypeScript SDK

`@octarq/plugin-sdk` follows the same rules for its root exports, UI primitives, SDK hooks, resource page components, and `@octarq/plugin-sdk/testing` helpers. A committed baseline in `packages/plugin-sdk/testdata/sdk-api-baseline.json` is checked by `src/apiSurface.test.ts`; regenerate it with `UPDATE_SDK_API_BASELINE=1 pnpm test -- src/apiSurface.test.ts` from `packages/plugin-sdk` after review.

## Database upgrade protocol

Plugin migrations use `plugin.Migration` identifiers prefixed with the plugin name. Applied migrations are recorded in `plugin_migrations` and are never rewritten. Schema upgrades run before the HTTP server starts, take a pre-migration backup when user tables exist, and refuse irreversible migrations unless `octarq db migrate up --allow-irreversible` is run explicitly. These guarantees are the compatibility contract for database upgrades.

## Deprecations

Every public deprecation is announced in the release notes, kept for at least one minor release, and carries a `Deprecated:` notice in Go documentation or a `@deprecated` JSDoc tag. Breaking removal waits for the next major release.
