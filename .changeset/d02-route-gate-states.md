---
"@octarq/plugin-sdk": minor
---

Add the canonical `RouteGateCard` four-state gate card (`unlicensed`, `denied`, `unavailable`, `disabled`) with per-state `data-testid` hooks. `LockedFeature` now renders the paid upsell for `402` only, `404` maps to `unavailable` or `disabled`, `LoadFailure` no longer prints raw `HTTP <status>` copy, and the unused `lockedFallback` plugin override is removed.
