# Engineering Specification — internal/cache

## 1. Overview
`internal/cache` provides the unified caching provider for Octarq Core and plugins, offering Redis-backed distributed caching with OpenTelemetry metrics/tracing or bounded in-memory caching with TTL eviction.

## 2. Invariants & Multi-Tenant Scoping
- **Scoped Tenant Namespacing**: `ScopedCache` prefixes keys by tenant organization ID (`org:<orgID>:<prefix>:<key>`) whenever `plugin.OrgIDFromContext(ctx)` is present, preventing cross-tenant cache collisions or data bleeding.
- **Configured Redis Is Required**: An empty `OCTARQ_REDIS_URL` selects the bounded in-memory cache. A configured URL that cannot be parsed or reached fails startup; the process does not silently fall back to per-process memory.
- **Fail-Open Read / Fail-Safe Write**: After startup, a Redis read error returns `false` to trigger the authoritative database query, and write errors are returned to the caller.
- **Telemetry Instrumentation**: Redis client instances configure OpenTelemetry tracing and metrics instrumentation without silently discarding setup errors.

## 3. Verification
- Validated via `cache_test.go` and `cache_characterization_test.go` under `-race`.
