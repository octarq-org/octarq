# `@octarq/plugin-sdk` Route Gate & Missing-State Contract (D-02)

Related tracking: `octarq-org/octarq-pro#903`, `PRODUCT.md`.

## 1. Codebase Audit & Self-Correction

Verified against `octarq` (`8a0473d12`) and `octarq-pro` (`16fbf71c1`):

- **Already present**:
  - `web/src/shell/AppRoutes.tsx:21` already mounts `<Route path="*" element={<PluginUnavailable />} />` as the shell catch-all route.
  - `@octarq/plugin-sdk` (`packages/plugin-sdk/src/ui/index.ts:4-5`) already exports `LockedFeature` (from `./locked`) and `LoadFailure` + `AccessDenied` (from `./load-failure`).
  - `web/src/plugins/PluginRoutes.tsx` already exports `PluginUnavailable` (line 47), `PluginDisabled` (line 60), and `AccessDenied` (line 82).

- **4 defects to fix in M2**:
  1. **`404` conflated with paid upsell (`402`)**:
     - `packages/plugin-sdk/src/ui/locked.tsx:21` evaluates `const locked = status === 402 || status === 404;`.
     - `packages/plugin-sdk/src/ui/load-failure.tsx:80` evaluates `if (resolved === 402 || resolved === 404)` and renders `<LockedFeature />`.
     - `packages/plugin-sdk/src/ui/load-failure.test.tsx:41-45` codifies this bug (`"treats 404 as a gated feature, not a load failure"`).
     - Consequence: an uninstalled plugin (`404`) falsely displays the paid upgrade upsell (`Upgrade to Pro` / `Upgrade to Elite`).
  2. **`AccessDenied` duplicated in 3 places**:
     - `packages/plugin-sdk/src/ui/load-failure.tsx:14-30`
     - `web/src/plugins/PluginRoutes.tsx:82-97`
     - `web/src/pages/instance/console.tsx:65-82`
  3. **Gate cards lack stable `data-testid` attributes**:
     - `LockedFeature` (`packages/plugin-sdk/src/ui/locked.tsx:26-29`), `AccessDenied` (`packages/plugin-sdk/src/ui/load-failure.tsx:18-21`), `FallbackCard` (`web/src/plugins/PluginRoutes.tsx:30-44`), and `AccessDenied` (`web/src/pages/instance/console.tsx:69-79`) emit no `data-testid` selectors.
  4. **`octarq-pro` pages bypassing `LoadFailure` with hand-rolled `402` / `404` branches**:
     - `packages/plugin-commerce/src/finance/components/FinanceErrorState.tsx:14,38` (`status === 402 || status === 404` → `LockedFeature`, and hand-rolled `403` / error card).
     - `packages/plugin-spend/src/page.tsx:119,139,195` (`gateStatus === 402` → `LockedFeature`, `gateStatus === 404` → hand-rolled `PageCard`, and hand-rolled `403` / error card).
     - `packages/plugin-ai/src/HarnessPage.tsx:178,183,343,363` (`err.status === 402 || err.status === 404` / `403` capture, `gateStatus === 402` → `LockedFeature`, and `gateStatus === 404` → hand-rolled `PageCard`).
     - `packages/plugin-whitelabel/src/page.tsx:33,86,111` (`res.status === 402 || res.status === 404` → `LockedFeature`).
     - `packages/plugin-governance/src/audit/page.tsx:75,128,147` (`errorStatus === 402 || errorStatus === 404` → `LockedFeature`, and hand-rolled `403` / error card).
     - `packages/plugin-infra/src/statuspage/page.tsx:265,282` (`error?.status === 402` → `LockedFeature`, and hand-rolled `403` / error card).
     - `packages/plugin-governance/src/roles/page.tsx:113,412,428,440` (`402` → `LockedFeature`, `403` / `404` → hand-rolled `Empty` cards).
     - `packages/plugin-infra/src/DatabasesPage.tsx:123,142` (`error.status === 402 || error.status === 404` → `LockedFeature`, and hand-rolled `403` / error card).

## 2. Navigation Single-Source Rule

- Backend `MenuProvider` and `InstanceMenuProvider` (`server/plugin/menu.go:16-22`) served via `GET /api/menus` (`web/src/api/client.ts:260`) are the sole source of sidebar entries.
- Frontend plugins (`UIPlugin` in `packages/plugin-sdk/src/contract/types.ts:46-56`) declare `name`, `routes`, `instanceRoutes`, `widgets`, `areas`, `i18n`, `lockedFallback`, `onboarding`, and `replaces` only (no static sidebar menus). Hardcoding backend-announced paths in the shell is forbidden (`web/src/shell/navHardcoding.test.ts`).
- Every gated or missing route visited directly by URL or link resolves to one of 4 mutually exclusive states (`unlicensed`, `denied`, `unavailable`, `disabled`).

## 3. Canonical Component Contract

Exported from `@octarq/plugin-sdk` and consumed by both shell `PluginGate` (`web/src/plugins/PluginGate.tsx`) and plugin pages:

```ts
export type RouteGateState = "unlicensed" | "denied" | "unavailable" | "disabled";

export interface RouteGateCardProps {
  state: RouteGateState;
  feature?: string;
  pluginName?: string;
  description?: string;
  perks?: string[];
  icon?: ReactNode;
  tier?: "pro" | "elite";
  pricingHref?: string;
  canEnablePlugin?: boolean;
  backHref?: string;
  backLabel?: string;
  titleOverride?: string;
  bodyOverride?: string;
  className?: string;
}

export interface LoadFailureProps {
  error?: unknown;
  status?: number;
  state?: RouteGateState;
  feature: string;
  pluginName?: string;
  description?: string;
  perks?: string[];
  icon?: ReactNode;
  tier?: "pro" | "elite";
  pricingHref?: string;
  canEnablePlugin?: boolean;
  header?: ReactNode;
  onRetry?: () => void;
  errorText?: ReactNode;
  deniedTitle?: string;
  deniedBody?: string;
  className?: string;
}
```

### 4-State Matrix

Canonical `uiCommon.*` strings live in `web/src/i18n/pages/uiCommon.ts`.

| State | Trigger (internal) | `data-testid` | EN Title / Body (`uiCommon.*`) | ZH Title / Body (`uiCommon.*`) | Allowed Primary CTA |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `unlicensed` | License gate (`402`) | `octarq-gate-unlicensed` | Title: `{feature}` + `{tier}` pill<br>Body: `"This feature is part of the {{tier}} plan."` (`uiCommon.lockedIntro`) | Title: `{feature}` + `{tier}` 徽章<br>Body: `"这是 {{tier}} 功能。"` (`uiCommon.lockedIntro`) | `"Upgrade to {{tier}}"` (`uiCommon.upgradeTo`) → `/instance/license` (optional `"Compare plans"` / `"对比套餐"`) |
| `denied` | Role / permission check (`403`) | `octarq-gate-denied` | Title: `"Access denied"` (`uiCommon.accessDeniedTitle`)<br>Body: `"You don’t have permission to view this page. Ask a workspace owner or admin for access."` (`uiCommon.accessDeniedBody`) | Title: `"无权访问"` (`uiCommon.accessDeniedTitle`)<br>Body: `"你没有权限查看此页面。联系工作区所有者或管理员获取权限。"` (`uiCommon.accessDeniedBody`) | None by default; callers that supply both `backHref` and `backLabel` render a back link (instance console) |
| `unavailable` | Plugin absent or route unregistered (`404`) | `octarq-gate-unavailable` | Title: `"Not part of this build"` (`uiCommon.routeUnavailableTitle`)<br>Body: `"This installation does not include this plugin."` (`uiCommon.routeUnavailableBody`) | Title: `"此版本未包含"` (`uiCommon.routeUnavailableTitle`)<br>Body: `"当前安装未包含此插件。"` (`uiCommon.routeUnavailableBody`) | None (never show upgrade upsell) |
| `disabled` | Plugin/path disabled in workspace (`PluginGateContext` or disabled `404`) | `octarq-gate-disabled` | Title: `"Plugin disabled"` (`uiCommon.pluginDisabledTitle`)<br>Body (member): `"This plugin is disabled in this workspace. Ask a workspace owner or admin to enable it."` (`uiCommon.pluginDisabledBody`)<br>Body (admin): `"This plugin is disabled in this workspace."` (`uiCommon.pluginDisabledAdminBody`) | Title: `"插件已停用"` (`uiCommon.pluginDisabledTitle`)<br>Body (成员): `"此插件在此工作区已停用。联系工作区所有者或管理员开启。"` (`uiCommon.pluginDisabledBody`)<br>Body (管理员): `"此插件在此工作区已停用。"` (`uiCommon.pluginDisabledAdminBody`) | Admin/Owner only: `"Open Settings → Features"` (`uiCommon.pluginDisabledAdminLink`) → `/settings/plugins` |

### Copy & Pre-v1.0 Rules

- **Zero HTTP status codes in user-visible copy**: Gate cards and `TableError` / `LoadFailure` user copy must never display raw `401`, `402`, `403`, `404`, or `500` strings. Replace the `HTTP ${resolved}` fallback at `packages/plugin-sdk/src/ui/load-failure.tsx:103` with `uiCommon.errStatus*` or `proTable.errorTitle`.
- **Pre-v1.0 Fail-Closed**: Keep no legacy `404 -> LockedFeature` fallback or compatibility shim in M2. `LockedFeature` handles `unlicensed` (`402`) only; `404` routes exclusively to `unavailable` or `disabled`.

## 4. M2 Migration Checklist & Acceptance Criteria

### Files to Modify in M2

- **`octarq`**:
  - `packages/plugin-sdk/src/ui/locked.tsx` — restrict `locked` strictly to `status === 402` (`unlicensed`); add `data-testid="octarq-gate-unlicensed"`.
  - `packages/plugin-sdk/src/ui/load-failure.tsx` — separate `402` (`unlicensed`), `403` (`denied`), `404` (`unavailable` / `disabled`), and transient failures; export canonical `RouteGateCard` / `AccessDenied` with `data-testid`; remove `HTTP ${resolved}` user-facing fallback.
  - `packages/plugin-sdk/src/ui/load-failure.test.tsx` — replace the `404 -> LockedFeature` test with `unavailable` assertion and test all 4 `data-testid` states plus zero HTTP codes in rendered text.
  - `web/src/plugins/PluginRoutes.tsx` — delegate `PluginUnavailable`, `PluginDisabled`, and `AccessDenied` to the canonical SDK component with `octarq-gate-*` `data-testid`s.
  - `web/src/plugins/PluginGate.tsx` — map `404` + disabled plugin to `disabled`, `404` + not disabled to `unavailable`, `403` to `denied`, `402` to `unlicensed`.
  - `web/src/pages/instance/console.tsx` — replace local `AccessDenied` with SDK `AccessDenied` (`data-testid="octarq-gate-denied"` and `instance.accessDenied*` copy).
- **`octarq-pro`**:
  - `packages/plugin-commerce/src/finance/components/FinanceErrorState.tsx`
  - `packages/plugin-spend/src/page.tsx`
  - `packages/plugin-ai/src/HarnessPage.tsx`
  - `packages/plugin-whitelabel/src/page.tsx`
  - `packages/plugin-governance/src/audit/page.tsx`
  - `packages/plugin-infra/src/statuspage/page.tsx`
  - `packages/plugin-governance/src/roles/page.tsx`
  - `packages/plugin-infra/src/DatabasesPage.tsx`

### Pass Criteria

1. Visiting the same plugin URL under `unlicensed`, `denied`, and `unavailable` produces:
   - 3 distinct user-visible title/body copy pairs matching the 4-State Matrix.
   - 3 distinct `data-testid` values (`octarq-gate-unlicensed`, `octarq-gate-denied`, `octarq-gate-unavailable`).
   - Zero raw HTTP status codes (`401`, `402`, `403`, `404`, `500`) anywhere in visible DOM text.
2. `packages/plugin-sdk/src/ui/load-failure.test.tsx` passes in Vitest with `404` asserted as `unavailable` (not `LockedFeature`).
3. 3 rendered Playwright screenshots captured via `pnpm ui:shot` in `octarq-pro` confirm visual rendering of `unlicensed`, `denied`, and `unavailable` on the same route.
