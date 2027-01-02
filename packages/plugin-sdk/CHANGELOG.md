# @octarq-org/plugin-sdk

## 0.36.0

### Minor Changes

- a9349e5: Add global integration config modal provider, hook, and imperative dispatcher.

## 0.35.0

### Minor Changes

- c2e5864: Display resolved relation labels in `ResourcePage` tables (for both single and `many` relations) via batched `id` `in` lookups, backed by new `in` and built-in `id` resource list filters in Octarq Core.

## 0.34.0

### Minor Changes

- 26d0299: Add `multiselect`, `time`, and `decimal` resource field types and `Relation.many` multi-select relation support in `ResourcePage`, types, and localized defaults.

## 0.33.0

### Minor Changes

- c6e072d: Add `email`, `url`, `date`, `color`, and `tags` resource field types with validation, controls, table previews, and localized defaults in all five languages.

## 0.32.0

### Minor Changes

- 1d967dc: Add `file` and `rich-text` resource field types, upload and sanitized preview controls in `ResourcePage`, and localized default labels across all five languages.

## 0.31.0

### Minor Changes

- 080810f: Add relation field metadata and custom action support to the resource primitive, including `ResourceRelation`, `ResourceAction`, `resourceApi.action`, `useResourceAction`, relation dropdown selection and custom action buttons in `ResourcePage`, and localized default strings across all five locales.

## 0.30.1

### Patch Changes

- 47b6681: Localize ResourcePage labels, validation copy, empty states, and confirmation dialogs in English, Chinese, Spanish, Portuguese, and Japanese, with built-in defaults that plugins and hosts can override.

## 0.30.0

### Minor Changes

- c9c9e4e: Add `useRealtimeEvent` and `parseRealtimeEnvelope` for tenant-scoped server-sent events published through the plugin realtime channel.
- 7fd3a43: Add `useWorkspaceBrand`, `brandAccentStyle`, `EMPTY_WORKSPACE_BRAND`, and workspace brand types for public portals and workspace-themed pages.

### Patch Changes

- 2a097da: Add `ResourcePage` plus `resourceApi` and resource hooks for schema-driven list, filter, sort, search, pagination, editing, deletion, and bulk actions.

## 0.29.0

### Minor Changes

- 28a8843: Export `routerBasename` from `@octarq/plugin-sdk` so the dashboard router and `appHref` share one base path. Remove the unused `LockedFallback` export.
- 7c7b0e2: Add `upgradeHref` and `onUpgrade` to `RouteGateCard` and `LoadFailure`. Stop linking denied pages to `/settings/members` unless the caller passes both `backHref` and `backLabel`.

  Reword the English locked-feature line to "This feature is part of the {{tier}} plan." so the Elite tier reads grammatically.

## 0.28.0

### Minor Changes

- e8a31f7: Add the canonical `RouteGateCard` four-state gate card (`unlicensed`, `denied`, `unavailable`, `disabled`) with per-state `data-testid` hooks. `LockedFeature` now renders the paid upsell for `402` only, `404` maps to `unavailable` or `disabled`, `LoadFailure` no longer prints raw `HTTP <status>` copy, and the unused `lockedFallback` plugin override is removed.

## 0.27.0

### Minor Changes

- 57ddb59: Add the `FormDialog` primitive and the `useFormDialog` hook so plugins can share the dashboard's form-dialog scaffolding.

## 0.26.0

### Minor Changes

- 57d792f: Remove the business `includeBot` argument from `fetchOverview`/`useOverviewData`, and drop the business fields from `OverviewData`. The overview endpoint is now a generic workspace aggregate.
- 278c759: Remove the alias badge tones `indigo`, `violet`, `green`, `amber`, `red`, `cyan`, and `neutral` from `Badge`. Each duplicated a semantic tone with the same tokens. Use `info`, `review`, `success`, `warning`, `danger`, and `default` instead. Use `StatusBadge` for lifecycle state.

## 0.25.0

### Minor Changes

- c82ceb4: Add optional `layout?: "default" | "full"` on `UIRoute` so plugins with their own full-viewport navigation can opt out of the host shell chrome.
- 4315ce8: Unify `PageShell` to always render full content width and remove `PageColumn` / `ShellWidth` / `width` prop so dashboard and plugin routes share consistent layout geometry.

## 0.24.1

### Patch Changes

- b7d9cfe: Add distinct `--review-*` status tokens, bind `StatusBadge` to semantic `tone` prop, replace hardcoded SVG chart RGB colors with CSS variables, and flatten remaining `GlassCard` error/locked/skeleton surfaces.

## 0.24.0

### Minor Changes

- 248a034: Refactor SDK primitives and admin shell around the 3-Surface Design System (`PageShell`, `PageSection`, `PageRows`, `PageRow`, `PageCard`, `PageEmpty`, `Separator`, `StatusBadge`) and single `--radius`/`--row-height` knobs.

## 0.23.0

### Minor Changes

- 4aa26d8: Add `NsgoMount` and `useNsgoBridge`: an nsgo web build runs inside a React element, with the host's startup parameters, appearance, locale and host-call answers. The manifest, loader and compiled WebAssembly are cached per app, so a second mount costs one call. A failed load renders the fallback (or an alert), never a blank frame.

## 0.22.0

### Minor Changes

- c19c8a6: Add one HTTP surface for plugins and the host: `req`, `ApiError`, `configurePluginHttp` and `pluginURL`. Add `usePluginData`, `usePluginMutation` and `usePluginStream` over the host's single react-query client. Add the `./testing` subpath with `TestHarness` and `mockPluginApi`. Add `UIWidget.requires` so a widget disappears with a disabled dependency, and `useExtensionSlotContext` for typed slot context. A crashed widget now logs its slot name in development.

## 0.21.0

### Minor Changes

- ba96f5d: Move the business plugin UI primitives into the SDK and publish CJS alongside ESM.

  - Add `AreaChart`, `BarList`, `ListSkeleton`, and the `SetupStep` family so plugin web packages do not carry private copies.
  - Export the shared hooks from the package root.
  - Emit CommonJS builds so the package works from both ESM and CJS consumers.

## 0.20.0

### Minor Changes

- 25752ef: Panel is now the one section primitive. It takes `description`, `action`, and `icon`, and its heading row matches PageHeader's title/description/action steps. A panel can render a heading alone, for a section that is a single control. The icon takes the accent color unless the caller sets its own. A caller's `className` spacing replaces the default `space-y-4` instead of adding a second utility.

  Empty takes the message in `reason` and the control in `action`. `children` is the icon glyph only, and it is optional.

## 0.19.0

### Minor Changes

- ff44ef2: Select accepts `aria-label`. A visible label beside the control cannot name it,
  because the trigger is a button.
  Dialog takes the close button name from the active language.
  Textarea passes `disabled` to the field control and to the text area.
  Pagination controls keep a 44px gap on touch screens.

## 0.18.0

### Minor Changes

- 41be099: Textarea now takes part in Field, and primary fill tokens changed.

  - `Textarea` renders Base UI's `Field.Control` with a textarea render target. A
    textarea inside a `Field` now receives the label and hint: the field was
    labelled on screen and nameless to a screen reader.
  - `Button variant="primary"` and the other filled primary surfaces use the new
    `--primary-solid` and `--primary-solid-hover` tokens. White text on the raw
    `--primary` seed measures 4.47:1 in dark mode, below the 4.5:1 minimum.

  Host requirement: the host stylesheet must declare `--primary-solid` and
  `--primary-solid-hover` in `:root`, in `.dark`, and through `@theme inline`.
  Without them a primary button renders with no background.

## 0.17.0

### Minor Changes

- e44d453: Add `LoadFailure`, a single surface for the four states every data-backed page has: 402/404 render the `LockedFeature` upsell, 403 renders `AccessDenied`, and anything else renders a retryable `TableError` with the error's own detail. Pages no longer need to re-derive those branches, which is how 500s and rejected fetches ended up dressed as "not in this build" or as an empty table.

  `AccessDenied` is exported on its own for inline sections, and `TableError` now renders the localized title once when it has no detail to show instead of printing the same sentence twice.

## 0.16.0

### Minor Changes

- c1c5e23: Every component now follows one authoring contract: `forwardRef`, a `displayName`,
  an exported `*Props` type, and a `className` prop.

  The kit was already one surface — one definition per component, one import
  specifier, and a strict token palette — but the _way components were written_ was
  not uniform. Only `Alert`, `Badge` and `Button` forwarded refs, set a display
  name, and exported their props; the other 25 did none of it. Measured before
  changing anything:

  | convention          | before  | after   |
  | ------------------- | ------- | ------- |
  | `forwardRef`        | 3 / 28  | 28 / 28 |
  | `displayName`       | 3 / 28  | 28 / 28 |
  | exported `*Props`   | 8 / 28  | 28 / 28 |
  | accepts `className` | 25 / 28 | 28 / 28 |

  What that fixes in practice:

  - **`<Input ref>`, `<Textarea ref>`, `<Select ref>`, `<Table ref>` and the rest now
    work.** Previously only `<Button ref>` did, which is the kind of gap you only
    find when you need to focus a field.
  - **Components are named in React DevTools** instead of showing as anonymous.
  - **Prop types are importable** — `import type { InputProps } from "@octarq/plugin-sdk"`.
  - **`Modal`, `Toggle` and the Toaster are stylable by the caller** via `className`,
    which they previously ignored.

  Each ref is documented at its declaration and points at the element the component
  is named after — the input, the table, the switch control, the dialog card. The
  few multi-element wrappers (`Modal`, `Select`, `Tabs`, `Tooltip`, `Field`) forward
  to their primary element (popup, trigger, container), noted in place. Providers and
  hooks are deliberately excluded: they render no single element, so a ref would be
  meaningless.

  `LockedFeature` also stops hand-rolling `twMerge` and uses the shared `cn`, so
  class merging has one implementation the way everything else does.

  Purely additive — no existing call site changes.

- 4845d00: `Toggle` is removed. `Switch` is the one public switch component.

  The kit shipped two names for the same control: `Switch` (the Base UI wrapper with
  the conventional `checked`/`onCheckedChange` API) and `Toggle` (a 19-line forwarder
  over it with a bespoke `on`/`onChange` API). `Toggle` was never a second
  implementation — it rendered `<Switch checked={on} onCheckedChange={onChange} />`
  and nothing else. Both were public, which is dual-track API, and the project's
  pre-v1.0 rules forbid keeping it.

  `Switch` was only public by accident. `ui/index.ts` re-exports the whole `base/`
  implementation barrel, and `base/switch.tsx` happened to sit in it, so both names
  landed in the published `.d.ts`. `Switch` is now exported deliberately from
  `base/index.ts`.

  Migration is mechanical and covers the whole kit:

  | before                                        | after                                         |
  | --------------------------------------------- | --------------------------------------------- |
  | `<Toggle on={x} onChange={f} />`              | `<Switch checked={x} onCheckedChange={f} />`  |
  | `<Toggle on onChange={f} />`                  | `<Switch checked onCheckedChange={f} />`      |
  | `import { Toggle } from "@octarq/plugin-sdk"` | `import { Switch } from "@octarq/plugin-sdk"` |

  Two defects in `Switch` itself are fixed in the same release:

  - **`aria-label` now reaches the control.** It never did. The component destructured
    four props and spread no rest, and TypeScript does not report excess hyphenated
    JSX attributes — so `aria-label` type-checked, was dropped, and every switch
    using it had no accessible name.
  - **The track renders.** Base UI's `Switch.Root` renders a `<span>`, not a
    `<button>`, so `h-5 w-9` on it did nothing: an inline element ignores width and
    height, leaving the track a zero-size box. Only the 16px thumb was visible or
    clickable, and the checked background never painted. `inline-flex` gives the
    control a real box.

  The ref type also stops lying: it was `HTMLButtonElement` for an element that has
  always been a `<span>`.

## 0.15.1

### Patch Changes

- 94ede84: `TableError` no longer shows the literal string `pro_table` on its 402 upsell.

  The locked-feature heading was a raw snake_case identifier, so a user hitting a
  licensed-feature gate read "pro_table" as the heading. It now resolves
  `proTable.lockedFeature` from the host dictionary, like the rest of the
  component's copy — the host already supplies that namespace, so the new key
  (`lockedFeature`, in all five locales) is the only addition.

  Found while promoting this component into the SDK; the call site was carried over
  unchanged from the host app, where the same leak had been shipping.

## 0.15.0

### Minor Changes

- 6be7d58: The presentational table parts are now part of the SDK: `TableEmpty`,
  `TableError`, `TableSkeleton` and `TablePagination`.

  These lived only in the host app's `pro-table`, so a plugin rendering a table had
  no way to reach them: ten Pro plugins and the `twofa` plugin all hand-roll raw
  `<table>` markup with no empty/loading/error state at all.

  Deliberately **not** the whole concern: `ProTable` itself is a data grid built on
  `@tanstack/react-table` + `react-query` + `zod`, and it stays app-side. Moving it
  would push three heavy dependencies into this package — which holds seven — and
  into consumer plugins that need none of it: none of the ten hand-rolled tables
  sorts, and not one of them uses a table library. These four parts depend on
  nothing beyond what the SDK already ships.

  - Icons are drawn inline, keeping the package icon-library-free (same reasoning
    as `LockedFeature`'s key glyph); `TableEmpty` accepts an `icon` override.
  - Copy resolves from the host dictionary (`proTable.*`) through the SDK's own
    i18n context — the host-fed contract `LockedFeature` and `FormError` already use.
  - `TableError` also drops an `as any` cast when reading an axios-style
    `{ response: { status } }`, narrowing it properly.

## 0.14.0

### Minor Changes

- 38e5bbc: Design tokens are now enumerable as data (`TOKENS`, `SEED_TOKENS`,
  `tokensByGroup`, `tokenByName`, `themeAlias`, `readTokenValues`).

  The token set previously existed only as CSS custom properties in the host
  stylesheet, so nothing could enumerate it: picking the right token meant reading
  `styles.css`, and building any kind of token inspector meant scraping it or
  reading computed styles off the DOM.

  The inventory carries **names, groups and roles — not values**:

  - `TokenDef.root` / `.dark` / `.themed` record which of the three blocks
    (`:root`, `.dark`, `@theme inline`) declares the token, so a consumer can tell
    theme-invariant tokens from ones with a dark override.
  - `seed` marks the three literals a white-label rebrand overrides — the entire
    rebrand write surface; everything brand-tinted derives from `--primary`.
  - `readTokenValues()` resolves live values from the DOM, which is the only source
    that reflects a runtime rebrand and the active light/dark mode.

  Values are deliberately not copied here: a duplicated brand hex is what the
  colour lint forbids, and a static copy would go stale against a rebrand. The set
  is held in lockstep with the stylesheet by a fail-closed parity test in the host
  (`web/src/test/tokensParity.test.ts`) asserting set equality in both directions
  for all three blocks.

## 0.13.0

### Minor Changes

- 70f4560: Code, Guide and timeAgo are now part of the SDK's UI surface.

  These were the last three app-coupled extras the host's facade had to union in
  (`web/src/plugin-sdk/ui.tsx`), which is why a published plugin package could not
  use them — a Pro plugin rendering a copy-to-clipboard value or a collapsible
  guidance panel had no equivalent to reach for.

  All three turned out to be pure:

  - `Code` / `Guide` only needed `useTranslation`, which the SDK already owns and
    the host already feeds the `uiCommon.*` dictionary into.
  - `timeAgo` has no dependencies at all.

  Promoting them lets the host's facade shrink to a single hop, so the SDK is now
  the only UI surface in the product rather than one of two.

  `timeAgo` keeps its existing English-only strings: it is a plain function with no
  i18n context to read, so localizing it is a `useTimeAgo()` hook (a change to
  every call site), not a move. That is deliberately left for a separate change.

## 0.12.0

### Minor Changes

- 00bd8f9: Alert, FormError and RouteFallback are now part of the SDK's UI surface.

  All three lived only in the host app (`web/src/components/ui/`), so a plugin
  package could not render them: a Pro plugin showing an inline status message had
  to approximate one with a Badge, and a plugin's own `<Suspense>` boundary had no
  spinner to fall back on.

  - `Alert` (+ `alertVariants`, `AlertProps`) — tones read the `--{info,success,warning,danger}-*`
    tokens, so no literal brand hue is involved.
  - `FormError` (+ `formErrorMessage`, `formErrorStatusKeys`) — reads the SDK's own
    i18n context; the `uiCommon.*` keys it resolves are supplied by the host
    dictionary, exactly as `LockedFeature` already does.
  - `RouteFallback` — the shared route-chunk spinner.

  Removing the app-local copies also removes the second `cn` implementation
  (`web/src/lib/utils.ts`), which existed only to serve them.

- 67a7e67: Button is now the single Button definition for the whole product.

  It previously existed twice: this package shipped a gradient (indigo→violet)
  `primary`, while the host app carried a flat one in
  `web/src/components/ui/Button.tsx` that its barrel re-exported _in place of_
  this one — an explicit named export beats `export *`. Core pages therefore
  rendered the flat button, every plugin rendered the gradient one, and `size`
  and `secondary` existed on only one of them.

  - `primary` is now FLAT (`bg-primary` / `hover:bg-primary-hover` / `text-primary-foreground`).
    A gradient end is a hardcoded hue that cannot follow the `--primary` seed, so
    it stayed indigo on a white-label rebranded instance.
  - New `size` axis: `sm | md | lg` (default `md`), exported as `ButtonSize`.
  - New `secondary` variant: `bg-muted` + `border-border`.
  - `danger` derives from the `--danger-*` tokens instead of a literal `rose`.
  - `Button` forwards its ref to the underlying `<button>`.
  - `ButtonProps` is now exported as an interface (was inline).

  Visual change for consumers on the previous gradient primary: it is flat now.

## 0.11.0

### Minor Changes

- 8995bec: Add `UIPlugin.instanceRoutes?: UIRoute[]` and `uiInstanceRoutes()` — the
  frontend half of the instance-scope plugin seam. Routes registered here render
  under the `/instance` console basename instead of `/admin`, paired with the Go
  `plugin.InstanceMenuProvider` interface whose entries the instance-admin-gated
  `GET /api/instance/menus` endpoint serves. The console renders a plugin rail
  entry only when the backend announces it AND the frontend registers a route for
  the same path, mirroring the tenant sidebar's trust in `/api/menus`.

  `instanceRoutes` goes through the same `replaces` filtering as `routes`: a
  replaced plugin's instance pages disappear with it, so a superseded plugin can
  never keep a page in the instance console.

## 0.10.1

### Patch Changes

- f0c1aa5: Fix the `LockedFeature` upgrade button's navigation target: it pointed at
  `/admin/license`, which only worked because the host app happened to redirect
  `/license` to `/settings/license` — a fragile coupling that would strand the
  paywall button on "Not part of this build" if that redirect were ever removed.
  Point it directly at the license-activation page (`/admin/settings/license`,
  i.e. router path `/settings/license` under the app's `/admin` basename), the
  path the Pro licensing plugin actually registers.

## 0.10.0

### Minor Changes

- 00f1ca0: Add `UIPlugin.replaces?: string[]` — the plugin-market "enhanced edition" seam:
  a plugin declares which other plugins it supersedes, and the registry excludes
  the replaced plugins wholesale (routes, widgets, areas, i18n all stop applying)
  so an enhanced edition can take over a feature from the OSS/vanilla plugin.

  Replacement is derived at read time from the full registry — never applied at
  registration — so the composed result is order-independent. Invalid
  declarations are composition errors surfaced like name collisions: two plugins
  replacing the same target throws in dev / console.errors in prod (neither
  wins), a `replaces` name matching no composed plugin warns in dev and is
  silently ignored in prod, self-replacement and replace chains are rejected.

## 0.9.6

### Patch Changes

- a992213: Surface `UIPlugin` name collisions instead of dropping the second registration
  in silence. A duplicate name now throws in development and logs an error in
  production, mirroring the backend's `preflightNameCollisions`, which refuses to
  start on duplicate plugin names.

  Silence was how the Pro audit page went unrendered since its first release: it
  shared a name with the core audit plugin, and the registry returned early
  without a word. A plugin name is an identity, and two plugins claiming one is a
  composition mistake the author needs to see.

## 0.9.5

### Patch Changes

- 86a6d8a: Add `useBrandRefresh()`, the host callback that re-reads and re-applies the
  operator's branding. A plugin that changes the branding can now tell the shell to
  catch up instead of leaving the sidebar mark, page title and accent colours on
  the old brand until a manual reload.

## 0.9.4

### Patch Changes

- f6b9107: Form primitives now take their focus ring, checked fill and info accent from
  the brand tokens instead of hardcoded indigo, so white-label branding reaches
  the settings pages.

## 0.9.3

### Patch Changes

- 6390377: Badge 合并为 SDK 唯一实现：修复 children 渲染丢失的回归，variant/tone 双 prop 均保留

## 0.9.2

### Patch Changes

- b85cdb7: 主按钮/焦点环/Pro 徽标改为读取品牌 CSS 变量

## 0.9.1

### Patch Changes

- 424ae69: Improve Dialog layout responsiveness on mobile viewports with bottom-sheet presentation.

## 0.9.0

### Minor Changes

- 435eeb4: Add `PasswordConfirmProvider` / `usePasswordConfirm` / `confirmPassword` — a
  shared password re-authentication dialog, mirroring the existing confirm dialog.
  It resolves the password the user typed (or `null` if dismissed) so a sensitive
  action can hand it straight to the server call that verifies it, instead of each
  page growing its own password field.

## 0.8.0

### Minor Changes

- 3c521b8: Add `confirmDialog()` / `useConfirm()` / `ConfirmProvider`, and remove the
  `UIPlugin.menu` field along with the `uiMenus()` helper.

  **New — `confirmDialog()`.** The imperative replacement for `window.confirm()`,
  mirroring how `toast` replaced `alert()`. Native `confirm()` renders unstyled OS
  chrome and blocks the event loop; this resolves a promise against the same
  dialog the rest of the dashboard uses. Mount `ConfirmProvider` once near the
  root — outside a provider the promise resolves `false`, so a missing provider
  denies rather than silently confirms.

  One hazard the native call did not have: this returns a promise, and a promise
  is truthy, so a forgotten `await` makes every guard pass. That is why the
  singleton is named `confirmDialog` and not `confirm` — `if (!confirm(...))`
  keeps working by accident, `if (!confirmDialog(...))` does not compile away
  quietly.

  **Breaking — `UIPlugin.menu` and `uiMenus()` are gone.** Sidebar placement now
  comes only from the Go plugin's `MenuProvider` (`Menus()` → `/api/menus`). The
  host already dropped any entry whose path the backend did not announce — that is
  the mechanism that makes a disabled feature's menu disappear — so a
  frontend-declared menu never stood alone; it was a hand-maintained copy, and the
  copies had drifted (one plugin's category read `Operations` on the Go side and
  `Marketing` on the frontend). Plugins that declared `menu` should delete it and
  declare the entry in their Go `Menus()`; the field's only remaining merit,
  painting the sidebar before the API answers, is handled by the host caching the
  last `/api/menus` response.

## 0.7.0

### Minor Changes

- 57caeef: Export OctarqMark and BrandGlyph components and ARCH_PATH from brand module.

## 0.6.0

### Minor Changes

- 12cfa13: Add `NotificationChannelFormContext` and `useNotificationChannelForm`.

  A plugin that registers a notification channel provider can now contribute its
  config form to `settings-notification-channel:<type>` and read/write the
  channel's config through the hook, instead of shipping a separate settings card
  of its own. Core's own telegram and webhook forms go through the same slot.

## 0.5.0

### Minor Changes

- 9d1b981: Publish accumulated i18n infrastructure: `Partial<Resources>` with English fallback (#54) plus Spanish, Portuguese, and Japanese locales and the `Lang`/`LANGS` additions (#54/#57). Needed by the Cloud dashboard for multi-language support.

## 0.4.0

### Minor Changes

- 9d42864: Add optional `groups?: string[]` to `UIArea`. A plugin-declared area can now
  carry ordered group shells, and a menu whose `category` matches one of those
  group labels routes into the area (in addition to matching the area's id or
  title). This lets a Pro edition own a whole multi-group area — e.g. Commerce
  with Sales/Billing/Finance — after the OSS core stopped shipping an empty shell
  and keyword routing for it.

## 0.3.0

### Minor Changes

- e5f4576: Add a toast notification system to the shared UI surface: `ToastProvider`,
  the `useToast()` hook, and an imperative `toast` singleton (`toast.success` /
  `toast.error` / `toast.info`). Non-blocking, glass-themed, `aria-live`
  announced — the intended replacement for native `alert()` in dashboards and
  plugins. Mount `<ToastProvider>` once at the app root; call `toast.*` (or
  `useToast()`) anywhere below it.

## 0.2.0

### Minor Changes

- 070d953: Make the SDK self-contained so plugins can ship as independent packages.

  - **i18n**: `I18nProvider` + `useTranslation`/`useI18n` (the host feeds resource
    dictionaries; the SDK folds in composed-plugin namespaces).
  - **brand**: `BrandProvider` + `useAppName` (the host feeds the product name).
  - **locked-state UI**: `LockedFeature` and `LockedFallback` move into the
    published package, driven by the SDK's own i18n + brand context instead of the
    host app's — so a plugin can render the 402/404 upsell without importing
    anything app-internal.

  The package root (`.`) now re-exports the full plugin surface (contract + ui +
  i18n + brand); the pure component set is still available under `./ui`.

## 0.1.0

### Minor Changes

- 54c0214: Initial release of the octarq frontend plugin SDK.

  Ships the `UIPlugin` contract and build-time registry (routes, menus, i18n,
  locked-state fallback) plus the shadcn/Base-UI-backed shared component library
  (cn, Button, Badge, GlassCard, Modal, Toggle, Field, Input, Textarea, Select,
  Tabs, Tooltip, Table, Skeleton, …) that plugin pages build against.
