# SPEC: `internal/server`

## Purpose

Top-level HTTP host composition: API mux, embedded SPA, dev proxy, static
plugin mounts (buyer portal etc.), edge middleware dispatch (rate limit,
metrics, request IDs, logging), and host-based dashboard gating.

## Routing

- `/api/*` and `/auth/*` → JSON API
- spec paths (`/openapi.json`, `/docs`, `/schemas/...`) → API reference
- `/admin/*`, `/status`, `/instance/*`, `/signup`, `/login`, `/robots.txt`
- Plugin static mounts registered via `plugin.Context.HandleStatic`
- On a dashboard host, `/` redirects to `/admin/`; on a tenant-serving host, `/` and every remaining root path go to `rootFallback` when registered, else `404`

## Static Mounts and Public Portals

Plugins register independent landing pages, customer portals, and white-label SPAs with `ctx.HandleStatic(prefix, fs)`. Every mount prefix must start with `/`, be clean without a trailing slash, be unique, and must not overlap a host-reserved prefix (`/api`, `/auth`, `/admin`, `/status`, `/instance`, `/login`, `/signup`, `/robots.txt`, `/docs`, `/schemas`, or the OpenAPI documents). The filesystem must contain `index.html`; unknown paths under a mount serve that index for client-side routing. Invalid mounts fail server construction.

A tenant-bound host that serves traffic cannot reach `/admin/*`; its root falls through to `rootFallback` so a portal or landing page can own `/`. Dashboard hosts keep the `/admin/` redirect and the three-surface admin shell. Workspace branding resolves through `GET /api/auth/config` (`appName`, `logoUrl`, `brandColor`, `brandColor2`) from the active session workspace or the request host.

## Key Types

- `StaticMount` — plugin-contributed SPA asset filesystem
- `Server` — combined handler
- `RuntimeSettings` — DB-backed runtime knobs for the edge middleware
  (`metrics token`, rate-limit thresholds)

## Composition

`New(cfg, db, apiHandler, rootFallback, webFS, mounts, rs)` builds the
combined handler. `webFS` is required in production (release) build; in dev
proxy mode a read failure is logged (no silent `_ =`).

## Concurrency

`ServeHTTP` delegates to `middleware.handle` which runs the edge middleware
chain then dispatches via `Server.route`. No shared mutable server state after
construction.

## Error Handling

- **Metrics Gate**: `/metrics` answers with a bearer token (`OCTARQ_METRICS_TOKEN`
  or the DB-backed instance metrics token) and nothing else. With no token
  configured the route answers `404`, as if metrics were disabled. A loopback
  peer is not a credential: a reverse proxy on the same host makes every remote
  client a loopback peer, so `RemoteAddr` never grants access.
- JSON body write failures in `writeRateLimited` and `serveMetrics` are now
  logged via `slog.Warn` instead of ignored.
- `fs.ReadFile` failure during dev-proxy mode is logged.
- Remaining `_ =` site: writing `/robots.txt` body (client disconnect) —
  documented benign.

## Non-Goals

- No user-facing help docs (internal package).
- No direct dependency on `internal/api` (avoids import cycle).
EOF
echo done