# Changelog

All notable changes to this project are documented here.

## [1.0.2] - 2027-01-01

### 🚀 Features

- **resource**: Add relations and custom actions

- **boot**: Expose tier gates on boot options

- **sdk**: Localize resource page copy in five languages

- **app**: Enforce endpoint tiers on HTTP with a host gate


### 🐛 Bug Fixes

- **plugin**: Fail closed when quota checks are unavailable

- **web**: Resolve SDK built-in i18n keys in the audit

- **scaffold**: Default new applications to Octarq v1.0.1


### ⚙️ CI & Build

- Smoke-build reference apps and scaffolded applications


### 🧹 Chores

- **scaffold**: Target the current SDK release for v1.0.2

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]


## [1.0.1] - 2027-01-01

### 🐛 Bug Fixes

- **scaffold**: Use the current SDK release in generated apps


## [1.0.0] - 2027-01-01

### 🚀 Features

- **scaffold**: Default new applications to Octarq v1.0.0

- **examples**: Add official reference applications

- **cli**: Expand doctor production and live checks

- **site**: Add public portal layouts and workspace brand tokens

- **realtime**: Publish tenant events across replicas

- **db**: Add seeding and an app testkit

- **resource**: Add declarative full-stack resources

- **db**: Open plugin migrations and add octarq db migrate

- **cli**: Add octarq dev and a standalone app SPA

- **cli**: Generate typed API clients from OpenAPI

- **app**: Scaffold standalone octarq applications

- **auth**: Add verified login seam for passkey plugins

- **sdk**: Canonical four-state route gate card (D-02 core) (#998)

- **ai,web**: AI-native Copilot HITL, Spend default account, and UX polish (#991)

- **cli**: Add doctor preflight check command (#990)

- **deploy**: One-command local demo with official plugins (#987)

- **help**: List categories, not every article, in the help sidebar (#954)

- **db**: Version core data migrations and add a plugin migration contract (#948)

- **routes**: Share one canonical route key across menus, help docs, and web routes (#947)

- **help**: Make the drawer the main documentation entry (#923)

- **cron**: Manage scheduled tasks from the instance console (#905)

- **platform**: Add org_hosts registry and plugin-declared unscoped routes (#890)

- **plugin-sdk**: Add copilot tool card and artifact editor extension points (#886)

- **help**: Render server-highlighted code tokens and theme them (#883)

- **help**: Ask AI about a doc and static action cards (#878)

- **help**: Server-side search, living docs, and render cache (#874)

- **help**: Ambient help drawer with deep links (#876)

- **help**: Render docs as React components instead of DOM patching (#873)

- **help**: Hub landing and document search UI (#872)

- **help**: Add routes to help doc frontmatter (#871)

- **help**: Add doc descriptions, routes, and placeholder contract (#870)

- **web**: Display cache-read and cache-write price columns in gateway settings (#864)

- **gateway**: Price models from models.dev with cache rates (#865)

- **billing**: Carry cache-read and cache-write tokens through the agent turn (#863)

- **web**: Render model prices as a six-column table with provider/model ids (#862)

- **gateway**: Show cache prices and let the price list filter and page (#861)

- **llmgateway**: Read model prices from the bundled AICostBudget catalog (#855)

- **web**: Let users hide the Personal area (#853)

- **web**: Add Personal area and free the personal nav alias (#852)

- **core**: Mark personal orgs and expose them to plugins (#851)

- **vault**: Unified Core OSS Credential & Secrets Vault base (#850)

- **ui**: Unify dashboard content area to full-width layout (#849)

- **web**: Group and indent CommandPalette items under collapsible sections (#848)

- **web**: Adopt 52px area rail + 200px sub-panel dual-rail sidebar (#847)

- **web**: Let a plugin route own the viewport (#845)

- **ui**: Adopt 3-surface design system, PageShell layout, and unified shell (#841)

- **plugin-sdk**: Mount an nsgo workbench inside the dashboard (#839)

- **plugin-sdk**: One HTTP surface, query hooks and a test harness (#837)

- **web**: List the Gemini routes in the coding agent panel (#836)

- **llmgateway**: Serve Gemini CLI its own wire format (#835)

- **llmgateway**: Let opencode configure itself from the workspace (#834)

- **llmgateway**: Serve the OpenAI Responses API so Codex works (#828)

- **llmgateway**: Read an Anthropic key's model list for the console (#825)

- **llmgateway**: Serve Claude Code on the Anthropic Messages API (#824)

- **llmgateway**: Serve the workspace model to coding agents on /v1 (#823)

- **examples**: A data-only plugin example, and the module API in the guide (#817)

- **ontology**: Publish a record writer for modules (#815)

- **ontology**: Expose the init form at package level (#813)

- **ontology**: Let an entity belong to a member, not only a workspace (#812)

- **ontology**: Let a module declare entities in Go (#811)

- **web**: One page for every declared entity (#808)

- **ontology**: Serve declared entities over REST and MCP (#806)

- **plugin**: Validate plugins on every boot path (#805)

- **ontology**: Load declarations and reconcile generated schema (#803)

- **ontology**: Add the declarative entity model and its SQL builders (#800)

- **crypto**: Add AAD and per-subject DEKs to CryptoVault (#798)
- **BREAKING**: add AAD and per-subject DEKs to CryptoVault (#798)

- **plugin**: Expose the configured LLM provider to plugins (#796)

- **release**: Stop publishing container images (#794)
- **BREAKING**: stop publishing container images (#794)

- **plugin**: Expose the agent ledger as plugin.Workforce (#790)

- **harness**: Keep a stored turn's rounds and wall clock (#788)

- **harness**: Export NewPendingCall so a host can rebuild an approval (#787)

- **harness**: Bind an approval to the call that was approved (#785)

- **harness**: Bound a turn by tokens, cost and wall time (#784)

- **app**: Validate plugins in dependency order (#783)

- **plugin**: Add Stopper so plugins can drain on shutdown (#782)

- **auth**: Make the sign-in throttle configurable (#780)

- **menu**: Let a menu item open a page outside the dashboard (#777)

- **webhook**: Support dedicated webhook listener port

- **web**: Show the running build on the status page (#774)

- **api**: Report the running build in /api/status (#773)

- **db**: Refuse a newer schema and back the database up before an upgrade (#771)

- **crypto**: Derive a labelled subkey per signing purpose (#769)

- **plugin**: Let a plugin route admit an API bearer token (#763)

- **agent,llmprovider**: Upstream enhancements for ProfileWorker and tool call/cache metering

- **ai**: Make AG-UI the single chat transport (#759)

- **copilot**: Show members which agent pays for their chat turn (#757)

- **workforce**: Bill chat turns to a workspace default agent (#756)

- **web**: Show the spend ledger on the Budgets tab (#749)

- **ai**: Bill chat turns to a workforce agent from the Copilot drawer (#745)

- **workforce**: Bill agent turns from a price table and spend ledger (#741)

- **web**: Restyle every module on one warm-paper UI system (#740)

- **spi,workforce**: Bridge DNS/SMTP to Host LookupCredential SPI, enforce OSS purity, add AI Workforce persistence (#738)

- **integrations**: Unify credentials in hub, clean cut dual-track shims, and standardize tabs (#737)

- **web**: Unify alert channels and routing preferences tabs, clarify provider dispatch targets (#736)

- **ai,notify,dns**: Redesign ai workforce control plane and integrate communication providers with hub (#735)

- **web**: Normalize horizontal projection tabs in notifications and links modules (#734)

- **web**: Promote integrations to standalone navigation group and link dns providers to hub (#733)

- **core**: Unify integrations nav, eliminate webhooks mock, absorb slack, add links mcp and hitl approval (#731)

- **copilot**: Converge AI mail triage, briefing v2 drawer, and tiered notification routing (#730)

- **copilot**: Implement OpenHuman split canvas and 8 knowledge action cards (#729)

- **copilot**: Implement generative UI domain tool action cards and registry (#727)

- **copilot**: Converge web copilot client on AG-UI streaming protocol (#726)

- **sse**: Add bounded multi-tenant SSE hub with drop protection (#725)

- **db**: Implement SQLite 1-writer / N-reader dual pool with WAL pragmas (#723)

- **agent**: Implement substrate safety preamble, scope sovereignty, and lifecycle mail tools (#722)

- **mcp**: Enforce license tiers on MCP tools (#721)


### 📦 Other

- **help**: Drop the duplicated start category and document runtime contracts (#882)


### 🐛 Bug Fixes

- **release**: Harden the v1.0.0 release workflow and examples

- **examples**: Build reference app images from the repository root

- **resource**: Remove unused plugin field

- **codegen**: Write generated mutations through fmt.Fprintf

- **codegen**: Write generated query hooks through fmt.Fprintf

- **web**: Reset DOM between tests

- **web**: Align invite role field and collapse 2FA disable details

- **sdk**: Use grammatical tier copy on the locked-feature gate

- Close review findings across acceptance guard, upgrade, and gates

- Harden acceptance guard, verify-upgrade, and SDK gate fallbacks (#1004)

- **scripts**: Read the schema version from source in verify-upgrade.sh (#1003)

- **demo**: Show the build version in the demo dashboard footer (#988)

- **vault**: Migrate legacy rows with NULL vault_item_id (#955)

- **cache**: Fail startup when a configured Redis is unusable (#952)

- **help**: Give the documentation hub its own scroll container and page padding (#922)

- **plugins**: Do not hand the raw DB to third-party plugins (#918)

- **config**: Seed env settings once and gate legacy data rewrites (#917)

- **queue**: Return an error for an invalid redis URL (#916)

- **queue**: Fail closed when a Redis enqueue or the memory buffer rejects a task (#913)

- **files**: Deny downloads when the session workspace is unresolved (#909)

- **cron**: Reject an unknown job before writing its settings (#907)

- **web**: Keep the shell build footer at the bottom of the first screen (#906)

- **help**: Snap search snippets to word boundaries (#881)

- **web**: Fail closed when a manifest plugin is missing (#868)

- **llmgateway**: Bill virtual-key turns safely across agent protocols (#867)

- **auth**: Give every user a personal workspace (#860)

- **api**: Point the pricing refusal at the bundled dataset (#858)

- **vault**: Restore dashboard auth and serve one workspace vault (#854)

- **ui**: Enforce review status tokens, semantic StatusBadge tone, and remaining PageShell surfaces (#843)

- **mcp**: Leave the process streams open when a stdio boot ends (#833)

- **api**: Keep bearer identity visible to plugin routes (#826)

- **plugins**: Put a page on the card whose toggle governs it (#822)

- **ontology**: An entity follows the switch of the plugin that declared it (#821)
- **BREAKING**: ontology.Register and ontology.MustRegister take the declaring plugin's name as their first argument. Nothing outside this repo consumes the package yet.

- **sdk**: The locked line names the tier, not the product (#820)

- **i18n-audit**: Resolve a plugin dictionary that borrows another one (#818)

- **data**: Name the locked feature on the 402 upsell card (#816)

- **ontology**: Delete a workspace's declared rows when the workspace goes (#814)

- **server**: Allow WebAssembly to compile under the CSP (#804)

- **plugin**: Enforce RequireRole on the MCP surface (#801)

- **build**: Compose plugins in the frontend, openapi and mcp paths (#793)

- **harness**: Record the calls a batch dropped for approval (#789)

- **web**: Load a page the dashboard does not serve after sign-in (#781)

- **auth**: Respect safe ?next= redirect on login (#779)

- **mcp**: Hide a disabled plugin's tools from the agent tool list (#778)

- **api**: Stop the boot when the configured counter store is unreachable (#772)

- **crypto**: Stop a boot that creates a DEK over plugin ciphertext (#770)

- **server**: Require the metrics token for /metrics on every peer (#768)

- **mail**: Fail closed when the send budget cannot be read (#767)

- **api**: Count failed sign-ins per account and fail closed on counter errors (#766)

- **api**: Require a session for the monitor health report (#765)

- **health**: Make the liveness probe independent of the database (#764)

- **config**: Keep the admin password out of the log (#762)

- **auth**: Stop sign-in from minting a workspace membership (#760)

- **links**: Keep one create button on an empty links page (#758)

- **web**: Compile the utilities Pro plugin source uses in `make dev` (#755)

- **workforce**: Bill a replayed runtime turn once (#754)

- **billing**: Keep the counter, the ledger, and the provider split honest (#750)

- Close the gaps an adversarial review found in the HIG pass (#746)

- **web**: Meet HIG contrast, target, and naming rules on every page (#742)

- **web**: Translate the Budgets page strings (#739)

- **core**: Fail-closed approval cards, route slack integration id, and dedup preferences route (#732)

- **copilot**: Pure switch to agui transport, map 404 to locked, and wire custom card actions (#728)

- **tenantsql**: Eradicate TenantDB.UnscopedDangerous backdoor and add AST architecture guard (#724)

- **help**: Skip HTTP routes when the MCP mount has no huma API (#720)

- **crypto**: Refuse a new DEK while encrypted values remain (#719)


### ♻️ Refactor

- Extract LLM gateway from core and move spend contracts to plugins/contracts

- Fold micro internal packages into their owners (#979)

- **web**: Share the CRUD form-dialog scaffolding (#969)

- **api**: Share auth, scope, paging, and not-found helpers (#968)

- **app**: Share one bootstrap between HTTP and MCP (#967)

- **web**: Share common i18n vocabulary (#966)

- **llmgateway**: Share SSE, estimation, and error plumbing (#965)

- **vault**: Drop boot-time legacy secret migration (#960)

- **server**: Replace stdlib log with log/slog (#953)

- **sdk**: Delete the unused copilot extension contract (#950)

- **api**: Resolve workspace capabilities once per request (#946)

- **ui**: Collapse badge tones onto the semantic vocabulary (#943)

- **api**: Split plugin listing from the enable toggle (#942)

- **api**: Split token and webhook reads from writes (#941)

- **api**: Split ai_stream.go by concern (#939)

- **api**: Split notification channel reads from writes (#940)

- **web**: Keep settings routes and nav in one table (#938)

- **plugin**: Route tenant SQL through the plugin facade (#937)

- **web**: Derive shell route ownership from the route table (#936)

- **llmgateway**: Split agent.go by concern (#935)

- **vault**: Split the 922-line routes file by responsibility (#934)

- **config**: Make rate limits config-owned and fail closed (#933)

- **notification**: Drop the internal/notify forwarding package (#932)

- **core**: One redaction policy, configured metrics, no dead packages (#928)

- **app**: Mount plugins through one loop for HTTP and MCP (#930)

- **notify**: Share the communication integration loader (#931)

- **web**: Delete the orphaned copilot module and its dead copy (#927)

- **web**: Drop dead forwarding modules and narrow health statuses (#929)

- **settings**: Derive plugin and vault category labels from the backend (#925)

- **shell**: Route plugin menus by their declared area (#924)

- **core**: Derive SQL guard and help categories from plugin declarations (#919)

- **web**: Drop business-domain residue from the core dashboard (#914)

- **notify**: Remove legacy function-based notifier SPI (#912)

- **core**: Report mail readiness from the messaging service (#903)

- **core**: Drop the second mail-send path and the business-table backfills (#902)

- **core**: Drop business vocabulary from the plugin SPI (#900)

- **host**: Expose trust proxy as host state (#899)

- **plugin**: Generalize messaging services and the event spine (#898)

- **plugin**: Move commercial token format and proxy trust out of core (#897)

- **ai**: Remove business AI assist handlers from core (#895)

- **geo**: Remove MaxMind auto-download and trust CF-IPCountry (#894)

- **abuse**: Move abuse reports and link attribution into the links plugin (#896)

- **web**: Resolve copilot cards and artifacts through the plugin SDK (#892)

- **core**: Remove business settings and overview bot flag (#893)

- **mcp**: Remove business resources from core (#889)

- **tools**: Move agent-lab to independent Go module (#888)

- **api,web**: Make workspace export plugin-driven (#887)

- **core**: Remove dead plugin code, SPIs, and business copy (#884)

- **web**: Remove dead workbench page (#885)

- **plugin,llmgateway,web**: Replace workforce SPI with spend ledger contract and virtual key auth (#866)

- **ontology**: Move the declaration package out of internal (#810)

- Move AI Workforce into a plugin, add a core model gateway (#809)

- **harness**: Fail closed when a step budget exceeds its profile (#797)

- Move business plugins out of core into octarq-plugins (#791)

- **web**: Unify page sections on the Panel primitive (#751)


### 📚 Documentation

- **db**: Document schema rollback and v1.0 compatibility
- **BREAKING**: schema upgrades are not backward-compatible; restore the pre-migration backup before starting the previous release.

- Install the CLI under the octarq binary name

- Add the application developer guide

- **sdk**: Match the gate spec to the locked-feature and denied gates

- **product**: Add the v0.8.0 upgrade path and verify-upgrade.sh (#1000)

- **product,sdk**: Add 5-line pass criteria and D-02 route gate contract (#996)

- Lead the README with a demo and current screenshots (#989)

- **deploy**: Document the legacy-secret migration removal and the checks to run first (#981)

- **help**: Give each documented route exactly one owner (#945)

- Correct core docs to match current code (#911)

- **core**: Finish the plugin-SPI cleanup the seam removal left behind (#904)

- **help**: Stop listing plugin-owned webhook events in core (#901)

- **llmgateway**: Show how to point opencode at the workspace (#831)

- **website**: Render the aside blocks instead of their markers (#830)

- **website**: Add a coding agent connection guide (#829)

- **llmgateway**: Point the Claude Code model at the console list (#827)

- Describe Octarq as a framework, not a product with plugins (#799)

- **site**: Stop calling the plugins bundled (#795)


### 🧪 Testing

- **api**: Freeze boot, resource, and testkit public APIs

- **api**: Freeze the plugin and SDK public API surface

- **replicatest**: Cover multi-replica sessions, cron locks, and queues

- **boot**: Cover boot and IPC helpers

- **web**: Fold duplicated render fixtures and table-driven cases (#975)

- **llmgateway**: Fold duplicated fixtures and table-driven cases (#973)

- **api**: Fold duplicated fixtures and table-driven cases (#974)

- **app**: Fold duplicated fixtures and table-driven cases (#972)

- **plugin**: Fold duplicated fixtures and table-driven cases (#971)

- **infra**: Fold duplicated fixtures and table-driven cases (#970)

- Stop reading website assets from core brand guard (#962)

- **routes**: Check help doc routes at build time (#951)

- **contract**: Pin plugin UI routes and published services (#949)

- **e2e**: Guard menu entries against unrouted pages (#944)

- **e2e**: Cover document search results, anchors, and empty states (#880)

- **e2e**: Cover the page-aware help drawer and deep links (#879)

- **e2e**: Cover the help hub and article reading path (#875)

- **archtest**: Keep workforce tables and routes out of core (#819)

- **tenantsql,api**: Cover the tenant write guards and export helpers (#761)

- **web**: Guard the section and empty-state contracts (#753)


### ⚙️ CI & Build

- Pin the links and mail plugin smoke build to the gateway-registry versions

- Exempt changeset-release PRs from the evidence gate by head branch (#1002)

- **guard**: Share the four-tier acceptance guard and PR evidence gate (#997)

- Compile the official plugins and check their host i18n keys (#986)

- **sdk**: Keep package publishes out of the Latest release slot (#985)

- **sdk**: Require a changeset when packages/ source changes (#982)

- Remove the docs deploy bridge (#978)

- Add a one-off docs deploy bridge (#977)

- **release**: Publish openapi.json as a release asset (#961)

- Gate help doc edits, and check every builtin plugin's docs (#832)

- **release**: Publish the SDK with npm trusted publishing (#748)


### 🧹 Chores

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **go**: Bump toolchain to 1.27.5 and clear govulncheck findings (#995)

- **web**: Refresh embedded dashboard build [auto]

- Add a security policy and issue templates (#984)

- **server**: Drop dependencies left behind by the plugin extraction (#980)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- Move the website to octarq-org/octarq-website (#964)

- **web**: Refresh embedded dashboard build [auto]

- Remove demo hello plugin from the production binary (#959)

- Remove solopreneur tutorial content from core (#958)

- Move the notes example plugin to octarq-plugins (#963)

- **web**: Remove dev-only component workbench (#957)

- Remove offline agentlab tool and its CI job (#956)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **i18n**: Drop dead link and domain command actions (#926)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **i18n**: Drop business menu group labels from core (#921)

- **web**: Refresh embedded dashboard build [auto]

- **i18n**: Drop product menu labels from core; plugins own them (#920)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **server**: Drop the unused internal/safego alias package (#910)

- **web**: Remove a stray comment from a shell test (#908)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- Finish the source comment removal in packages, website and examples (#859)

- **web**: Refresh embedded dashboard build [auto]

- **server**: Remove comments from Go source (#857)

- **web**: Remove comments from frontend source (#856)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- Add the pull request template (#776)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **api**: Remove the unused writeJSON helper (#775)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **sdk**: Record the HIG conformance bump for @octarq/plugin-sdk (#743)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]


## [0.8.0] - 2026-10-21

### 🚀 Features

- **web**: Support draft staging, proposals, and lessons ledger in harness admin (#707)

- **agent/lab**: Emit importable draft proposal JSON from harness lab (#704)

- **plugin**: Expose the workspace's published harness to plugins (#702)

- **harness**: Stage drafts, import proposals and keep the improvement ledger (#701)

- **agent/lab**: Offline deterministic harness lab and agent-lab CLI (#699)

- **web**: Add the agent harness admin page (#700)

- **harness**: Expose the tool section on its own (#697)

- **harness**: Publish, list and roll back the workspace harness spec (#696)

- **harness**: Add the versioned harness spec and compile prompts from it (#695)

- **harness**: Compile the agent tool catalog and system prompt from the registry (#694)

- **plugin-sdk**: Add a single load-failure surface (#692)

- **export**: Support one-click tenant data zip export and gdpr compliance (#683)

- **backup**: Support automated encrypted remote backups to S3 and Cloudflare R2 (#685)

- **telemetry**: Enable zero-config standard prometheus metrics format by default (#684)

- **web**: Add command palette quick actions and inline AI copilot drawer (#682)

- **mcp**: Support agent service accounts with allowed tools whitelist (#681)


### 📦 Other

- **links**: Surface a failed list load instead of "no links yet" (#690)

- **web**: Surface failed overview and inbox loads (#689)

- **webhooks**: Add loading and error states to outbound webhook list (#686)


### 🐛 Bug Fixes

- **api**: Return the harness spec in full (#718)

- **harness/lab**: One name per proposal, and evidence that names the imported spec (#713)

- **harness**: Let the database refuse a second live version (#711)

- **harness**: Report what the agent could not do (#710)

- **harness**: Enforce the published harness instead of advertising it (#709)

- **auth**: Stop the sign-up page from revealing which addresses have an account (#708)

- **harness**: Keep harness version numbers unique per workspace (#703)

- **harness**: Name the author of a published harness version (#698)

- **deps**: Bump Go to 1.26.9 and x/net, x/text, grpc, otlptracegrpc to clear govulncheck (#691)

- **ci**: Authenticate the dist refresh with PAT_GITHUB and gate CI on it (#688)

- **ci**: Fail loudly when a repository rule blocks the dist refresh (#687)


### ♻️ Refactor

- **i18n**: Simplify the remaining page copy (#716)

- **i18n**: Simplify personal, overview, and copilot page copy under ASD-STE100 (#717)

- **web**: Simplify settings and instance console copy to ASD-STE100 (#715)

- **i18n**: Simplify common copy to state and action under ASD-STE100 (#714)


### 📚 Documentation

- **help**: Add the agent harness help page (#712)


### 🧪 Testing

- **harness**: Cover the store's refusals, the lab's helpers and the API's error paths (#706)

- **harness**: Pin the lab proposal to the import contract (#705)


### 🧹 Chores

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]


## [0.7.0] - 2026-10-17

### 🚀 Features

- **account**: Expose GDPR account erasure in UI and api client (AUD-P3-03) (#647)

- **members**: Expose resend invite endpoint and button for pending members (AUD-P2-12) (#644)


### 📦 Other

- **notify,mail,dns,readiness**: Polish notification, readiness, and ops message copy (#680)

- **emails**: Polish transactional email copy and unify brand casing (#679)

- **web**: Refine remaining settings pages and top-level locale residuals (#678)

- **mail,links,dns**: Refine user-facing copy for COPY_STYLE consistency (AGY-COPY-PLUGIN-MAIL-LINKS) (#677)

- **plugins,app**: Refine user-facing error wording for COPY_STYLE consistency (#676)

- **web**: Refine user-facing strings for COPY_STYLE consistency (#674) (#674)

- **dns/help**: Rewrite DNS and DDNS help docs for clarity (EN/ZH) (#672)

- **links/help**: Rewrite short-links copy for clarity (EN/ZH) (#670)

- **auth**: Tighten login/reset copy for clarity and consistency (#669)

- **utils**: Log db restore mkdir, notify registration, idempotency writes, openapi setenv failures; add SPEC/REFINE-LOGs (#667)

- **server**: Log JSON response write failures; add SPEC.md and REFINE-LOG.md (#666)

- **eventbus**: Audit pass + add SPEC.md and REFINE-LOG.md (#665)

- **api**: Split 5 test God files into cohesive sub-files <=450 LOC (#657)

- **harness,help,mcp,notify,tenantquery**: Small-module hardening and swallowed-error fixes (#654)

- **app,auth**: Composition-root decomposition and auth hardening with characterization locks (#653)

- **origin,dns,notification,mail,queue**: God-file decomposition and fail-closed characterization locks (#651)

- **links,mail**: Fail-closed tenant sender, edge-test decomposition and zero swallowed errors (#655)

- **api**: Eliminate 7 god files, fail-closed hardening and route-security characterization (#650)

- **core**: Decompose plugin/models/tenantsql god files, fail-closed guards and characterization locks (#649)

- **web**: Decompose 12 core web God files <=450 LOC and eliminate any (#648)


### 🐛 Bug Fixes

- Fail-closed stored notification config parsing; surface db instrumentation failures (#662)

- **web**: Parse OAuth routes from the whole internal/api package after the split (#660)

- **personal**: Handle token deletion errors and show toasts (AUD-P3-02) (#646)

- **boundary**: Remove pro licensing concepts and exit redirects from OSS root App.tsx (AUD-P3-01) (#645)

- **auth**: Establish session cookie on invite accept and remove hardcoded admin login default (AUD-P2-11) (#643)

- **app**: Fail closed when OCTARQ_GEOIP_DB is invalid or unreadable (AUD-P2-07) (#642)

- **origin**: Reject untrusted host header in origin resolver fallback (AUD-P2-03) (#638)

- **cache**: Enforce tenant organization namespace isolation in ScopedCache (AUD-P2-01) (#637)

- **api**: Remove /api/v1/ compatibility shim (AUD-P1-05) (#636)

- **ui**: Resolve upgrade routing to /instance/license in LockedFeature and Settings (AUD-P1-04) (#635)

- **cron**: Enforce strict fail-closed distributed lock without local fallback (AUD-P1-01) (#634)

- **web**: Comply with web interface guidelines for accessibility, focus states, and transitions (#633)

- **auth**: Enforce enterprise SSO domain guard during OAuth callback (SEC-10) (#632)

- **sec**: Resolve OAuth route dropout and files cross-tenant MD5 leak (SEC-01, SEC-02) (#631)


### ♻️ Refactor

- **api**: Refine user-facing error copy according to copy guidelines (#675)

- **arch**: Buffer squeeze tenantdb, app, tenant_members, files to <=450 LOC (AGY-BUFF-A) (#664)

- **test**: Squeeze 9 buffer-zone test files to <=450 LOC (AGY-BUFF-B) (#663)

- **plugin**: Split plugin.go into focused files (770→179) (#661)

- **tests**: Split oversized test god files <=450 LOC (AGY-PT) (#658)

- Split god files in server middleware, db, and cli (#656)

- **core**: Refine 11 internal packages (authz, cache, cleanup, cron, crypto, geo, ipc, monitor, readiness, safego, usagemetric) (#652)

- **notification**: Eliminate legacy notifier adapter downgrade shim (AUD-P2-06) (#641)


### 📚 Documentation

- **mail**: Refine mailboxes help docs for task-first clarity and Apple style (#673)

- **help**: Rewrite core help docs to follow task-oriented COPY_STYLE (#671)

- **help**: Sanitize exploit mitigations and internal mechanics in user help docs (AUD-P2-05) (#640)

- **tenantquery**: Add module engineering specification SPEC.md (AUD-P2-04) (#639)


### 🧪 Testing

- **core**: Lift aggregate coverage margin above the 90% ratchet (#659)


### ⚙️ CI & Build

- **release**: Make server module tagging idempotent


### 🧹 Chores

- Ignore REFINE-LOG.md (local-only audit logs) (#668)


## [0.6.0] - 2026-09-29

### 🚀 Features

- **core**: Unify MCP tools, audit filters, and outbound webhooks docs (PD-178) (#630)

- **web**: Overview activity feed over notifications plus audit with five-locale copy (PD-91) (#628)

- **mcp**: Unify domain namespaces with tenant guardrails (PD-88) (#625)

- **notify**: Add a core notify MCP tool (#621)

- **cli**: Cobra command tree, MCP prompt-injection guard, IPC console, copilot fail-closed (PD-66) (#607)

- **sdk**: Promote the presentational table parts into the SDK (#PD-75) (#597)

- **web**: Add the UI workbench — SDK catalog, token inspector, seed colour editor (#PD-75) (#596)

- **sdk**: Expose the design-token set as data (#PD-75) (#593)

- **core**: 落地 TenantDB 真实生产调用并终结空转假接缝 (#580)

- **web**: Integrate AI Copilot sidecar drawer and Action Diff approval cards (#578)

- **blueprints**: Add autonomous solopreneur blueprint, executable scaffold and agent guidelines (#568)

- **mcp**: Add OTP extraction, email desensitization tools, and read-only resources (#569)


### 📦 Other

- Refactor(tenantsql): add TenantDB scope handle and remove unused datascope seam (#572)


### 🐛 Bug Fixes

- **tenantsql**: Explicit table-shape guard rejecting non-view non-subquery FROM items (PD-93) (#627)

- **web**: Exempt @octarq-org/* from the release-age gate so the Pro dashboard resolves current plugins (#622)

- **web**: Scope sidebar active state to whole path segments (#617)

- **mail**: Sanitize metadata in list_emails and get_latest_otp (#616)

- **ci**: Unbreak deploy-website.yml's stale pnpm pin (#614)

- **ci**: Approve esbuild's build script in the root workspace (#612)

- **ci**: Unbreak the SDK publish workflow's stale pnpm pin (#611)

- **web**: Stop the UI workbench freezing, and give each preview a boundary

- **mail,cli**: Close MCP metadata injection bypass, harden framing-tag filter, backup setup --force (#608)

- **sdk**: TableError no longer renders the literal string "pro_table" (#PD-75) (#601)

- **plugin**: Check ResolvePerm in host adapter and fail closed on setting write without store (#586)

- **notification**: Eliminate SendDirect hardcoded tenant and enforce fail-closed isolation (#PD-57) (#581)

- **notify**: Add email channel provider, form widget, and register inbox in menu (#566)


### ⚡ Performance

- **api**: Optimize test suite with bcrypt MinCost and SQLite schema templating (#575)

- **ci**: Optimize workflow triggers, fix setup-go cache and parallelize Go jobs (#574)


### ♻️ Refactor

- **web**: Standardize remaining core forms on the SDK components (#620)

- **web**: Standardize mail & dns plugin forms on the SDK components (#619)

- **web**: Standardize settings & auth forms on the SDK components (#618)

- **sdk**: One public switch — remove Toggle, fix Switch's box and aria-label
- **BREAKING**: one public switch — remove Toggle, fix Switch's box and aria-label

- **sdk**: One authoring contract for every component — ref, displayName, Props, className (#605)

- **web**: One import specifier for UI — collapse the ../ui barrels (#PD-75) (#598)

- **web,sdk**: Promote Code/Guide/timeAgo, shrinking the app facade to one hop (#PD-75) (#592)

- **web,sdk**: Promote Alert/FormError/RouteFallback into the SDK (#PD-75) (#590)

- **web,sdk**: Collapse the duplicated Button into one SDK definition (#PD-75) (#588)

- **arch**: Eliminate legacy plugin closures in favor of pure Host SPI and add Validator hook (#587)

- **plugin**: Complete Host migration for core plugins and restore Deprecated markers (#585)

- **arch**: Deprecate legacy plugin.Context closures & enrich notification OrgID (PD-60) (#584)

- **web,server**: Drive navigation tree area placement from menu metadata and drop keyword heuristics (#PD-59) (#582)

- **notification**: Retire legacy notify calls and shim downgrade branches (#579)

- **web**: Replace areas.tsx string matching with NavigationTree domain model (#576)

- **notify**: Converge internal/notify into notification.Router and unify SPI (#573)

- **core**: Converge plugin.Context closures into Host contracts and unify app.go constructors (#571)


### 📚 Documentation

- **readme**: Fix Go version badge and pkg.go.dev reference links

- **readme**: Refresh MCP tool inventory to namespaced names, bilingual (PD-94) (#629)


### 🧪 Testing

- **tenantsql**: Adversarial exploit verdicts for UNION/ATTACH/PRAGMA/CTE/TVF vectors (PD-89) (#626)

- **e2e**: Backfill core user journeys and zero-leak page guards (#570)


### 🧹 Chores

- **ci**: Push dist refresh straight to main, no PR (#615)

- **web**: Refresh embedded dashboard build [auto] (#610)

- **web**: Refresh embedded dashboard build [auto] (#603)

- **web**: Lock vite 5.4.21 resolution, exempt @octarq scope from release-age gate (#606)

- **web**: Support pnpm 11 and unify vite to ^5.4.21 (#604)

- **web**: Refresh embedded dashboard build [auto] (#600)

- **web**: Refresh embedded dashboard build [auto] (#591)

- **web**: Refresh embedded dashboard build [auto] (#583)

- **web**: Refresh embedded dashboard build [auto] (#577)

- **web**: Refresh embedded dashboard build [auto] (#567)


## [0.5.0] - 2026-09-14

### 🚀 Features

- **server**: Add OCTARQ_DEV_WEB_PROXY support and optimize CI path filters (#563)


### 🐛 Bug Fixes

- **deps**: Upgrade clickhouse-go and ch-go to resolve GO-2025-3603 (#565)


### ♻️ Refactor

- Relocate Go backend into server/ directory and update module path (#561)


### 📚 Documentation

- **website**: Refine copy, align tone, and purge commercial references (#564)

- Update website documentation, scaffold templates, and release workflow for server/ directory (#562)


## [0.4.4] - 2026-09-13

### 🚀 Features

- **dns**: Email reputation health score dashboard and one-click DNS auto-fix (PD-30) (#535)

- **web**: Notification preferences matrix and in-app inbox (PD-26) (#532)

- **web**: Dashboard health monitor cards consuming /api/monitor/health (PD-25) (#531)

- **web**: PD-24 implement ProTable component and useProTable hook with TanStack Query (#530)

- **core**: PD-20 unified notification router engine and SPI (#525)

- **storage**: Implement MD5 deduplication and temporary signed download tokens (PD-17) (#524)

- **core**: Pluggable health monitoring framework and HealthProvider SPI (PD-19) (#523)

- **cron**: PD-18 in-process cron engine and plugin.CronService SPI (#522)

- **core**: Implement DataScope SPI contract and default org_id filter (PD-16) (#521)

- **core**: Implement SSE realtime stream and plugin StorageService SPI with local fallback (#520)


### 🐛 Bug Fixes

- **help**: Support space-separated titles in aside container directives (#559)

- **web**: Remove redundant '+' prefixes from button texts and i18n labels (#558)

- **core**: Align member removal audit metadata and enforce tenant check in mailbox deletion (SEC-04, SEC-05) (#557)

- **geo**: Manage background autoDownload goroutine lifecycle in geo resolver (#513)

- Address quota bypass in createDeclarativeLink (#519)

- **ci**: Use PAT_GITHUB to automatically trigger CI on automated PRs (#510)


### ⚡ Performance

- Fix N+1 query in mail send endpoint for contact upserts (#554)

- Optimize mail suppression check to prevent N+1 query (#553)

- **dns**: Batch domain creates and updates in syncDomains (#534)

- Batch mail storage deletions during purge (#529)

- Optimize data migration loop to eliminate N+1 autocommits (#506)


### 📚 Documentation

- Implement Three-Tier living specs and enrich doc-plugin (#526)

- **plugin**: Document supported host window (#493)


### 🧪 Testing

- **notification**: Add unit test coverage for dispatcher, channels, and router (#556)

- Add test suite for TableError component (#542)

- Add tests for cleanParams utility in pro-table (#537)

- **api**: Add endpoint test coverage for tenant menu and organizations (#518)

- Add tests for VerifySQLiteIntegrity (#515)

- **dnsprovider**: Add dedicated test for MarshalCreds (#509)

- **db**: Table-driven test suite for MySQL and PostgreSQL DSN parsers (#508)

- **apierror**: Consolidate unit test suite and clean up coverage extra (#507)

- **dnsprovider**: Add tests for Register and New (#500)


### 🧹 Chores

- **web**: Refresh embedded dashboard build [auto] (#560)

- **web**: Refresh embedded dashboard build [auto] (#536)

- **web**: Refresh embedded dashboard build [auto] (#533)

- **web**: Refresh embedded dashboard build [auto] (#490)


## [0.4.3] - 2026-09-03

### 🚀 Features

- **web**: Add instance system mail test modal and optimize personal settings auth state sync (#489)

- **core**: Support admin email change, email verified correction, instance mail test API, and SMTP deadline (#488)


### 🐛 Bug Fixes

- **auth,mail**: Decouple admin password verification for email change and add test rate limiting (#491)

- **ci**: Use PAT_GITHUB for changelog push to bypass branch protection (#487)


## [0.4.2] - 2026-09-01

### 🚀 Features

- **mail**: Folders, contacts auto-complete, drafts, and 1-click unsubscribe

- **dns**: Email DNS blueprint & one-click apply


### 🐛 Bug Fixes

- **links,server**: Support plaintext link password and direct robots.txt access (#481)

- **links**: Accept routingRules in create/update DTO (#479)

- **mail,links,ui**: Postgres strftime error, reply html validation, modal 60-80vw (#477)

- **webhook**: Desensitize webhook secret in model and API responses (#475)

- **api**: Expand notify channel config secret redaction keywords (#473)


### ♻️ Refactor

- **links**: Centralize PG vs sqlite day bucket to prevent 42883 (#480)


### 📚 Documentation

- Streamline AGENTS.md and CLAUDE.md to index authoritative docs

- Add developer conventions and enhance quickstart, plugin guide, and architecture

- **audit**: Fix claims around SAML and invoice PDF extraction (#474)


### 🧪 Testing

- Boost coverage across core packages to exceed 90% ratchet (#486)

- **web**: Add unit and interaction tests for auth and settings forms (#484)

- **web**: Add unit and interaction tests for core resource forms (#483)


### 🧹 Chores

- **web**: Refresh embedded dashboard build [auto] (#485)

- **web**: Refresh embedded dashboard build [auto] (#482)

- **web**: Refresh embedded dashboard build [auto] (#478)

- **web**: Refresh embedded dashboard build [auto] (#476)


## [0.4.1] - 2026-08-29

### 🚀 Features

- **web**: Add post-login 12-screen onboarding questionnaire flow

- **web**: Add AI agent MCP connection card and polish onboarding DX (#468)

- **settings**: Add UI for public CORS origins, system SMTP sender, and reserved slugs (#464)

- **eventbus**: Add declarative EventReactor registry and worker pool (#436)

- **web**: Add CommandPalette chat mode, thinking chain collapsible, and A2UI container (#434)

- **harness,api**: Add streaming consumption and SSE chat stream endpoint (#433)

- **tenantsql**: Implement tenant view layer engine and core views (#431)

- **llmprovider**: Add StreamProvider interface and streaming support (#430)

- **webhooks,mail**: Test-verification endpoints for webhook endpoints and SMTP senders (#429)

- **tenantsql**: Add secure tenant SQL validation layer (#428)

- **plugin**: Add RiskLevel and RequireApproval to EndpointSpec with MCP metadata (#426)

- **eventbus**: Add in-process event spine — Envelope, Subscribe, backpressure (#425)

- **harness**: Add micro-kernel skeleton (types, profile, runner, guard, tracer) (#424)


### 📦 Other

- Consolidated batch (14 PRs) — perf, security & code health (#460)


### 🐛 Bug Fixes

- **e2e**: Only fallback-dismiss onboarding when UI was present (#471)

- **e2e**: Make onboarding dismiss robust via storage fallback

- **e2e**: Auto-dismiss post-login onboarding in test helpers

- **links**: Prioritize title over slug, split tags into badges, and include title/tags in topLinks (#470)

- **ci**: Resolve cloudflare account id dynamically if secret is unset in cleanup steps

- **ci**: Use dynamic deployment URL for preview comments (#465)

- **harness,api**: Halt on ErrApprovalRequired, ignore client system prompt, enforce read-only web chat tools (#442)

- **auth,eventbus**: Implement HTTP RequireRole check and non-blocking reactor dispatcher (#441)

- **tenantsql**: Wrap view materialization with redacted values to prevent alias bypass (#440)

- **core**: Resolve recent review findings (concurrency, cache, postgres tx, tracer) (#438)

- **lint**: Address QF1003 and QF1008 staticcheck findings (#437)

- **ci**: Remove go.mod cache-bust comment that broke workflow parsing (#432)

- **db**: Silence record-not-found SQL logs in production; drop stale landing-page MCP tag (#421)

- **release**: Set up buildx containerd builder before goreleaser (#420)


### ♻️ Refactor

- **web**: Migrate onboarding to Pro plugin hook (5-screen) (#472)


### 📚 Documentation

- **website**: Publish pre-launch checklist, un-orphan backup-restore (#422)


### ⚙️ CI & Build

- **website**: Remove old deployments cleanup step

- **website**: Loop-delete all pages of old deployments

- **website**: Avoid # in wrangler --message to prevent shell comment truncation

- **website**: Remove redundant cleanup-preview job and delete trigger

- **website**: Switch preview deploy to wrangler versions upload (#467)

- **website**: Cleanup preview on branch delete (#463)

- **release**: Keep latest/major.minor image tags on stable releases only (#419)

- **release**: Replace hand-rolled release jobs with goreleaser (#418)


### 🧹 Chores

- **web**: Refresh embedded dashboard build [auto] (#469)

- **web**: Refresh embedded dashboard build [auto] (#466)

- **web**: Refresh embedded dashboard build [auto] (#461)

- **web**: Refresh embedded dashboard build [auto] (#435)

- Remove stale research working notes from repo root (#423)


## [0.4.0] - 2026-08-24

### 🔒 Security

- **security**: Suppress internal error leaks, wire trust proxy, and add mail idempotency (#371)

- **security**: Hash invite tokens, rate-limit the completion endpoints, audit sensitive actions (#324)

- **security**: Verify DNS provider-account ownership before usage probe (#66)

- **security**: Harden MCP auth against org-0 fail-open + cross-org regression tests (#65)


### 🚀 Features

- **oct-1**: Architecture evolution — 6 borrowings (contract/EventBus/cache/CLI/config) (#417)

- **config**: Export LoadDotEnv for env loading before app.New (#403)

- **web**: Refactor DNS, links, and mail detail layouts for streamlined UX (#401)

- **web, settings**: Unify toasts, format buildinfo short sha, and add sharedHosts settings (#398)

- **sdk**: Integrate sonner as app-wide toast system and format validation errors (#396)

- **settings**: Support configuring sharedHosts in instance settings and origin resolver (#395)

- **plugin,endpoint**: Add unified declarative dual endpoints (HTTP + MCP) (#388)

- **plugin,cache**: Add AgentError and ScopedCache for plugin isolation and agent guidance (#386)

- **telemetry**: Integrate OpenTelemetry distributed tracing and metrics (#385)

- **website**: Add X profile link to landing footer (#379)

- **db**: Add MySQL 8 driver support, backup/restore, and documentation (#377)

- **docs**: Generate openapi at build time and bind website deploy to release tags (#372)

- **eventbus,app**: Make outbound webhooks replay-safe and reliably delivered (#368)

- **web**: Carry the workspace brand colour into the favicon and theme-color (#346)

- **plugin**: Notify member-removal hooks when a member is removed (#343)

- **web**: Broaden i18n audit to copy attributes and JSX expr literals (#341)

- Instance-scope plugin routes and menus (InstanceMenuProvider + instanceRoutes) (#332)

- **instance**: Standalone operator console with a first-run setup wizard (#321)

- **plugin-sdk**: Add UIPlugin.replaces — the enhanced-edition replacement seam (#317)

- **instance**: System mail sender, readiness API, instance-admin gating (#316)

- **api**: Authenticated instance build info endpoint (#274)

- **cors**: Allowlist-based CORS for public GET endpoints (#263)

- **tenant**: Auto-provision each org's <slug>.<base> subdomain (#261)

- **auth**: Fix signup entry — /signup & /login routes, email verification on by default, optional orgName (#258)

- **origin**: Declare instance-wide shared hosts so tenants on a shared entry host get an origin (#257)

- **website**: Plausible analytics + cross-host campaign forwarding (#249)

- **website**: Give the API explorer the whole screen (#248)

- **website**: Destinations on the left, tools on the right (#247)

- **website**: Make the API explorer actually render, and stop calling a CDN (#243)

- **links**: Stop counting clicks once a free org's monthly quota is up — never stop the redirect (#234)

- **plugin**: Add a quota-checker seam for the Cloud build to enforce (#233)

- **website**: Rebuild the landing page on the Nocturne design, with motion per section (#232)

- **security**: Guard every cookie-authed write, and add a CSRF token (#230)

- **account**: Self-serve account deletion (GDPR) (#217)

- **settings**: Add settings-workspace extension slot on the workspace settings page (#211)

- **origin**: Add OwnerOf to resolve host ownership by org (#206)

- **config**: Validate OCTARQ_BASE_URL and report startup readiness (#199)

- **web**: Open a topbar-right extension slot (#196)

- Reserve retired org slugs in OrgSlugHistory to prevent squatting (#194)

- **org**: Let an owner choose the workspace address (#188)

- **auth**: Key external logins on (issuer, subject), not on email (#187)

- **org**: Allocate org slugs at random through one entry point (#186)

- Handle plugin disabled state (#184)

- **mail**: Suppress hard bounces and complaints with tenant isolation (#178)

- **links**: Add UTM tracking, referrer channel classification, and PV/UV analytics depth (#174)

- **links**: Weighted A/B split routing with sticky assignment (#172)

- **coreschema**: Expose the core schema so plugins can check their mirrors (#171)

- **website**: Serve the site on octarq.org instead of docs.octarq.org (#170)

- **mail**: Route raw originals through a storage seam (#165)

- **links**: Add click pipeline batching, rate limiting, and quick create link endpoint (#164)

- **mail**: Add provider-agnostic generic inbound email webhook (#163)

- **help**: Align help categories with navigation areas and rename docs (#161)

- **plugin**: Permission seam so Pro RBAC can reach core resources (#160)

- **web**: Persist filter conditions in URL query for Links and DNS records (#158)

- **ui**: Table density preference, and four hand-rolled tables onto the shared primitives (#157)

- **ui**: Global create in the top bar, actions in the command palette (#153)

- **plugin**: ActionProvider contract and GET /api/actions (#152)

- **website**: Build a real landing page from the pitch nobody could read (#129)

- **app**: Refuse to start when two plugins share a name (#127)

- **auth**: Unify account identity on email, add self-service email change (#115)

- **docs**: Add interactive OpenAPI API Reference page

- **tokens**: Let an API token's scope be changed without rotating its secret (#105)

- **auth**: Make API tokens act as their holder instead of as the workspace (#101)

- **login**: Render the errors that redirects have always been sending (#100)

- **auth**: Scope API bearer tokens to a role (P2-18) (#93)

- **authz**: Give member a role that cannot delete the workspace's data (#91)

- **notify**: Encrypt notification channel configs at rest (#89)

- **core**: Make LLM resolver org-aware with SetLLMResolverForOrg (#85)

- **usage**: Add RecordUsage context seam and wiring for metered consumption (#84)

- **api**: Make account purge and export actually complete (#82)

- **auth**: Revoke sessions on member removal, add per-org branding + authz hooks (#80)

- **notify**: Unify alert channels into one provider list (#77)

- **help**: Make in-app docs a core capability plugins contribute to (#75)

- **brand**: Adopt the Keystone Arch mark (#74)

- **plugins**: Separate instance registration from workspace enablement, guard dependencies (#70)

- **brand**: Give Octarq a real mark, and let white-label override it (#71)

- Extension seams (auth-method registry + 3 settings/login slots) (#62)

- **ui**: Semantic component layer (fixes light-mode readability) + color-lint guard (#59)

- **status**: Public status page + /api/status subsystem health (#58)

- **i18n**: Add Portuguese (pt) and Japanese (ja) locales (#57)

- **i18n**: Upgrade SDK i18n infrastructure to Partial<Resources> with English fallback and add Spanish (es) localization (#54)

- **onboarding**: Add setup checklist and dismissal persistence on Overview (#53)

- **db**: Add database backup and restore commands and admin backup endpoint (#52)

- **auth**: Add password reset flow and registration email verification (#51)

- **dns**: Add Dynamic DNS (DDNS) support with dyndns2 update protocol (#50)

- **notify**: Pluggable notification channel providers (#45)

- **brand**: Runtime white-label logo + accent colors (#44)

- **plugin**: LoginByEmail hook on plugin.Context (T7 core foundation) (#39)

- **cli**: `octarq plugin new <name>` scaffolds a plugin skeleton (T3) (#37)

- **config**: Zero-config boot — auto-generate & persist secret key + admin password (T2) (#35)

- **sdk**: Rename to @octarq/plugin-sdk and publish to public npm (#33)


### 📦 Other

- **docs**: Remove editions comparison table from open source readmes (#382)

- Make the docs directory the convention, not a Go literal (#122)

- Bring the platform docs into the OSS build (#121)


### 🐛 Bug Fixes

- **auth**: Invalidate same-org sessions on member role change (#413)

- **links**: Isolate instance-scope link settings and routing boundaries (#411)

- **plugins**: Close gaps in mail storage cleanup, link security, and quota enforcement (#405)

- **dns**: Return 404 for missing domain records and backfill legacy owner_id (#404)

- **dns**: Preserve domain metadata on host updates and improve error handling (#400)

- **router**: Exempt instance administration and public routes from per-workspace plugin gate

- **i18n**: Handle hardening and secret-key detail translations in instance console (#394)

- **links**: Fix detail view horizontal overflow and adopt UI SDK tabs (#392)

- **i18n**: Localize instance console readiness check details (#391)

- **db**: Drop sqlite-only blob type tags on MailRawBlob and Record for Postgres compatibility (#387)

- **links,db**: Make SQL tag filter match tagsContain and cap SQLite to one conn (#383)

- **links,db**: Push tag filter down to SQL and configure SQLite WAL resilience (#380)

- **ui**: Harmonize StatCard delta colors and remove misleading positive/danger states (#378)

- **website**: Require Go toolchain for openapi generation with strict error exit (#373)

- **plugin**: Clamp over-limit pagination, collapse the duplicate DNS service name, and finish the named-contract pattern (#363)

- **auth**: Stop bearer tokens minting sessions, invite-token leak, SSO password reset, and webhook secrets in logs (#365)

- **openapi**: Generate the published spec from the live handler registrations (#362)

- **api**: Retire active workspace slug during account purge (#361)

- **mcp**: Remove raw-SQL tool that read across tenants (#357)

- **purge,mail,dns**: Propagate plugin purge errors, add cross-org tests, and fix slug exhaustion fallback (#360)

- **settings**: Report real join dates, and give display preferences a home (#359)

- **ui,api**: Remove duplicate plus in workspace menu and report unconfigured mail on verification resend (#347)

- **links**: Give each cloud tenant its own short-link host namespace (#344)

- **help**: Remove spinner animation from doc viewer loading state (#340)

- **console**: Consolidate instance console overview and wizard into single home page (#339)

- **auth**: Make token role cap a hard ceiling on the perm seam; revoke tokens on member removal (#338)

- **web**: Consolidate empty states and surface backend errors (#326)

- **ops**: Configurable log level, and a CSP that actually mitigates XSS (#325)

- **auth**: Require 2FA on OAuth callbacks, carry the challenge in a cookie (#318)

- **mcp**: Guard the mcp_export service contract (#315)

- **deps**: Upgrade react-router-dom to v7.18 (#310)

- **plugin-sdk**: Surface UIPlugin name collisions instead of dropping them (#309)

- **plugin**: Guard the remaining 5 cross-plugin service contracts (#300 follow-up) (#307)

- **web**: Close UX consistency gaps in loading, i18n and copy (#306)

- **auth**: Unblock sign-up and invites on mail-less instances (#304)

- **deps**: Bump go 1.25.13 and grpc v1.82.1 to clear govulncheck (#305)

- **release**: Correct ship-blocking docs, image tags and /data perms (#303)

- **plugin**: Guard cross-plugin service contracts at compile time (#300)

- **abuse**: Attribute reported slugs by host, not by slug alone (#298)

- **web,api**: Mobile OS detection in the session list, and simpler geo joining (#297)

- **links**: Resolve redirect hosts via origin, refuse contested hosts (#296)

- **web**: Move settings auth route under /instance (#294)

- **web**: Don't claim geo is unavailable when there are simply no clicks (#292)

- **web**: Re-read the brand when the workspace changes (#289)

- **web**: Make white-label branding reach the whole dashboard (#285)

- **sdk**: Single Badge implementation in SDK — restore children rendering, merge app styles (#280)

- **server**: Serve public status page at /status (#281)

- **api**: Stop minting a duplicate org per admin login and attribute login/register audits (#282)

- **colors**: Stop ui-color-ok markers from leaking into rendered text (#269)

- **cors**: Match concrete request paths against parameterized public routes (#265)

- **mail**: Align usage metric names with quota keys (#259)

- **website**: Reserve the header's full height on /api-reference/ to stop 1px page scroll (#256)

- **website**: Publish the current core spec, and keep it current (#253)

- **website**: Fold the landing subnav into the shared header (#242)

- **sdk**: Use brand css variables for primary colors and fix lint violations (#241)

- **openapi-gen**: Stop writing into a sibling private repo (#240)

- **website**: Serve this site on docs.octarq.org, and let the deploy see its token (#239)

- **website**: Restore the path to pricing, and say what actually costs money (#237)

- **admin**: Four places the back office sent people into a wall (#236)

- **api**: Give every huma response body its own schema name (#235)

- **web**: Distinguish plugin-disabled from plugin-unavailable on 404 (#223)

- **origin**: Namespace the resolver cache and wire domain invalidation (#224)

- GDPR, caching, cleanup hardening and legal pages (#222)

- **settings**: Mask the inbound webhook token (#219)

- **cleanup**: Prune audit logs by retention setting (#218)

- **mail**: Scope email handlers by org in the query itself (#216)

- Harden org scoping (abuse update, settings org guard, links event cleanup, session revocation on role change) (#215)

- **sdk**: Point locked-feature upsell at the license page (#213)

- **mail**: Delete raw eml blobs from storage provider on mail purge (#210)

- **i18n**: Update email auth provider description to reflect email registration (#209)

- **config**: A registered domain makes the secret-key floor fatal again (#207)

- **auth**: Don't hand out a session when sign-up needs email verification (#202)

- **api**: Stop swallowing write errors in the recovery flows (#197)

- **api**: Restore /api/v1/ as an alias, with its rate-limit normalization (#195)

- **auth**: An identity provider cannot hand out the owner role (#191)

- **mail**: Require admin role for createMailbox and updateMailbox (#183)

- **dns**: Require admin to change DNS records, and stop echoing provider errors (#182)

- **i18n**: Exempt the S3 region and bucket examples from the copy audit (#181)

- **mail**: Put the generic inbound token in the path, and audit rejections (#179)

- **mail**: Stop the MIME parser from silently dropping parts (#175)

- **api**: Inventory the endpoints reachable without a session, and stop one leaking in by prefix (#176)

- **panic-isolation**: Isolate plugin and worker panics with safego (#173)

- **i18n**: Translate untranslated area titles/nav items and extend i18n audit gate (#162)

- **web**: Setup checklist counted only half its steps, and one step our ICP can never finish (#154)

- **nav**: An area's title is display text, not a routing key (#148)

- **mobile**: Make admin pages mobile responsive and adapt dialog modal layout (#138)

- **help,account**: Repair in-app doc links, and make account settings self-service (#132)

- **i18n**: Shorten the sidebar footer links and stop two of them colliding (#128)

- **dev**: Make OCTARQ_PORT actually move the backend (#126)

- **help**: Key the docs cache by plugin, not by plugin name (#125)

- **shell**: Stop rendering Help twice in the sidebar footer (#123)

- **plugins**: List core plumbing in the plugin manager as locked-on (#118)

- **web**: Skip rendering widgets from disabled plugins in ExtensionSlot and defer mail setup checks (#114)

- **mail,notify**: Append config flag hint to SSRF guard errors

- **mail**: Guard outbound SMTP at dial time, not just at write time (#108)

- **dns**: Scope the DNSManager seam to the org it acts for (#107)

- **mail,links**: Stop one tenant's host config affecting another's (#106)

- Deliver mail notifications again, and erase a workspace's namespaced settings on purge (#104)

- Keep legacy DNS migration per-tenant, and gate audit/abuse reads at admin (#103)

- **links**: Enforce host ownership validation for short links (#102)

- **auth**: End an outstanding reset link when the password is changed (#99)

- **settings**: Gate inboundToken through callerHoldsRole (P2-10) (#94)

- **mcp**: Stop defaulting an unknown org to the bootstrap tenant (#90)

- **authz**: Fail closed when a request carries no org (#88)

- **brand**: Make the brand glyph a single source of truth in the SDK (#86)

- **mcp**: Stop one tenant's MCP connection from repointing every tenant's requests (#83)

- **auth**: Rate-limit password reset, and stop it starving the login budget (#81)

- **changeset**: Name the workspace package, not Pro's dependency alias (#78)

- **help**: Place Help in the footer rail, not a new nav group (#76)

- **i18n**: Translate sidebar group headings and plugin menu labels (#73)

- **auth**: Persist the active org when switch-org refreshes an existing session (#72)

- **ui**: Localize verify-email banner keys, center thin-banner alignment, un-cramp language switcher (#61)

- **ci**: Add tag guard to release docker job and concurrency group to ci.yml (#55)

- **web**: Alias published @octarq-org/plugin-sdk to the app SDK copy (#48)

- **deps**: Bump golang.org/x/text to v0.39.0 (GO-2026-5970) (#38)


### ⚡ Performance

- **origin**: Cache OwnerOf answers on the Resolver (#208)


### ♻️ Refactor

- **links**: Split plugin.go and stats.go to eliminate SIZE_OK exemptions (rebased onto 411) (#412)

- Split 6 oversized modules to meet 250 pure LOC limit (#409)

- Deslop for PR #405 — deduplicate helpers, name magic numbers, mark debt (#408)

- Modularize large files across core and plugins (#375)

- **safehttp**: Promote the SSRF guard to plugin/safehttp (#364)
- **BREAKING**: promote the SSRF guard to plugin/safehttp (#364)

- **links**: Scope reserved-slug settings to the instance console (#336)

- **web**: Flatten auth pages, strip decorative glows (#267)

- Promote origin to an importable package (#205)

- Derive absolute URLs from the request, drop three env vars (#204)

- **org**: Drop the email-derived slug warning (#192)

- **help**: Two-tier doc navigation with the category taxonomy owned by the backend (#116)

- **overview**: Move links/mail panels out of the shell into plugin slots (#69)

- **core**: Remove infra asset placeholders (moved to Pro infra plugin) (#64)

- De-led core Overview + copy audit (pure-core P2) (#63)


### 📚 Documentation

- **research**: Go frameworks for octarq — rebuild stages 1-2, add Stage 3 guard (#416)

- Remove License MIT badge and trim license description (#390)

- Add test coverage badge to readme (#389)

- Add editions comparison table and align open-core commercial funnel (#381)

- **readme**: Lead with the logo, a screenshot and the pitch (#358)

- Correct claims the code does not implement (#331)

- Retire repo-root docs/, consolidate onto two surfaces (#329)

- **env**: Classify every OCTARQ_* var and document backup/restore (#323)

- **mcp**: Stdio always runs as the bootstrap tenant (#322)

- **plugin**: Stop enumerating cross-repo providers in contract comments (#311)

- Add a self-hosted pre-launch checklist (#266)

- **website**: Track code copy button clicks with Plausible (#254)

- Add privacy policy links to 404 and api reference pages (#250)

- **plugins**: Settings pages belong under /settings/<menu id> (#229)

- Refresh stale documentation (account deletion, token masking, retention) (#221)

- Drop four refactor journals, repoint their references (#146)

- De-jargon the docs site, and fix a env var that never existed (#142)

- **help**: Rewrite help documentation to align with UI paths and remove AI tone (#141)

- Update stale plugin SDK registry and plugin repo references (#130)

- **app**: Separate the core-mount rule from the org-0 public-route rule (#120)

- **guides**: Add launch article 'Why I Rewrote a SaaS Stack as a Go Plugin Framework'

- Add OCTARQ_ALLOW_PRIVATE_SMTP documentation for self-hosted mail relays

- **ci**: Correct the stale claim that main is a protected branch (#98)

- **website**: Order the sidebar explicitly, put Quickstart second (#68)

- **website**: Replace Nimbus scaffold homepage with real Octarq landing

- Adopt Nimbus, replace Starlight docs site (#56)

- **website**: Purify open-source docs (remove pricing, buy CTAs, and sales pitch) (#47)

- **packages**: Add README.md for npm packages (#46)

- **website**: Add What is Octarq + Configuration to the Start section (#42)

- **website**: Migrate core feature docs into the public docs site (#41)

- **website**: Add Architecture + Guides sections (system & plugin design) (#40)

- **readme**: Embed agent-native demo GIF at the top of both READMEs (T1) (#34)

- Astro Starlight documentation site (T4) (#36)

- Point plugin links to the octarq-plugins monorepo (#32)


### 🧪 Testing

- **mail**: Cover getAttachment/extractAttachment to restore 90% threshold (#407)

- **infra**: Raise statement coverage to >= 90% across infra packages (#356)

- **plugin,origin,server,config,models**: Raise coverage to 90% (#354)

- **app,auth,cmd**: Raise coverage to 90% (#352)

- Assert the outcomes the new coverage tests only called (#353)

- **dns,db,geo**: Raise coverage to 90% (#351)

- **links,mail**: Raise plugin coverage to 90% (#350)

- **api**: Raise coverage to 90% (#349)

- **api**: Lock tenant/instance scope boundary (#333)

- **web**: Block real network in vitest so dry mocks fail loudly, not by hanging (#301)

- **web**: Self-booting Playwright e2e harness, wired into CI (#271)

- **web**: Guard the core settings paths that plugin packages link to (#264)

- Raise coverage to 70.1% and ratchet CI against regressions (#166)

- **app,api**: Pin two implicit contracts (P3-21, P3-19) (#95)


### ⚙️ CI & Build

- Path-filter jobs, drop docs-surface, run e2e in parallel (#384)

- **deploy**: Isolate production deployment, add preview deployment, and update DB docs (#376)

- Raise the coverage floor from 69% to 90% (#355)

- Add production url to deploy-website environment (#255)

- Stop stale main pushes from opening an empty dist PR (#201)

- Deploy website/ to Cloudflare from GitHub Actions (#169)

- Refresh webembed/dist after the merge instead of on the PR branch (#117)

- Refresh webembed/dist on the PR branch instead of pushing to main (#92)

- Move govulncheck from per-PR to a weekly schedule (#67)


### 🧹 Chores

- **ecosystem**: Neutralize OSS docs for plugin ecosystem (#415)

- **web**: Refresh embedded dashboard build [auto] (#414)

- **web**: Refresh embedded dashboard build [auto] (#406)

- Exempt links plugin/stats with SIZE_OK (360/256 cohesive, split would fragment) (#410)

- **web**: Refresh embedded dashboard build [auto] (#402)

- **web**: Refresh embedded dashboard build [auto] (#397)

- **web**: Refresh embedded dashboard build [auto] (#393)

- **website**: Untrack generated openapi.json and add to gitignore (#374)

- **web**: Refresh embedded dashboard build [auto] (#348)

- **web**: Refresh embedded dashboard build [auto] (#345)

- **web**: Refresh embedded dashboard build [auto] (#342)

- **web**: Refresh embedded dashboard build [auto] (#337)

- **web**: Refresh embedded dashboard build [auto] (#335)

- **web**: Refresh embedded dashboard build [auto] (#328)

- **comments**: Drop restating comments, fix ones that no longer match the code (#330)

- **web**: Refresh embedded dashboard build [auto] (#320)

- **web**: Refresh embedded dashboard build [auto] (#319)

- **web**: Refresh embedded dashboard build [auto] (#313)

- **web**: Refresh embedded dashboard build [auto] (#308)

- Strip AI-slop comments and doc noise (#302)

- **web**: Refresh embedded dashboard build [auto] (#299)

- **web**: Refresh embedded dashboard build [auto] (#295)

- **web**: Refresh embedded dashboard build [auto] (#293)

- **web**: Refresh embedded dashboard build [auto] (#291)

- **web**: Align the colour lint with octarq-pro (#288)

- **web**: Refresh embedded dashboard build [auto] (#287)

- **web**: Refresh embedded dashboard build [auto] (#284)

- **web**: Refresh embedded dashboard build [auto] (#268)

- **web**: Human copy for empty/error states — five-locale i18n, build stamp, request-id error surfaces (#279)

- **web**: Font role split — machine values go mono; Badge gains shape slot (#278)

- **web**: De-AI public status page and plugin fallbacks (#277)

- **web**: De-AI plugin pages — flat help surfaces, token AI boxes, tighter empty states (#276)

- **sdk**: Flatten SDK surfaces, inline brand halo, tighten density (#275)

- **web,sdk**: De-AI pages, shell, and locked state (Batch 5) (#273)

- **web**: De-AI shell surfaces — shared popup styles, solid topbar, token skip link (#272)

- **web**: Align design tokens — flat surfaces, 4px radius, Inter only (#270)

- **web**: Refresh embedded dashboard build [auto] (#262)

- **web**: Refresh embedded dashboard build [auto] (#260)

- **web**: Refresh embedded dashboard build [auto] (#252)

- Remove empty privacy policy and terms of service pages (#251)

- **website**: Upgrade nimbus-docs to 0.9.0 (#246)

- **web**: Refresh embedded dashboard build [auto] (#245)

- **web**: Refresh embedded dashboard build [auto] (#238)

- **web**: Refresh embedded dashboard build [auto] (#231)

- **web**: Refresh embedded dashboard build [auto] (#228)

- **settings**: Name the instance slot System Settings, not Infrastructure (#227)

- **web**: Refresh embedded dashboard build [auto] (#225)

- Remove legacy compatibility shims (OSS) (#226)

- **web**: Refresh embedded dashboard build [auto] (#220)

- **web**: Refresh embedded dashboard build [auto] (#214)

- **web**: Refresh embedded dashboard build [auto] (#212)

- **web**: Refresh embedded dashboard build [auto] (#203)

- **web**: Refresh embedded dashboard build [auto] (#198)

- **web**: Refresh embedded dashboard build [auto] (#193)

- **web**: Refresh embedded dashboard build [auto] (#190)

- **web**: Refresh embedded dashboard build [auto] (#189)

- **web**: Refresh embedded dashboard build [auto] (#185)

- **web**: Refresh embedded dashboard build [auto] (#180)

- Drop three aliases that were duplicates of routes that already exist (#177)

- **web**: Refresh embedded dashboard build [auto] (#167)

- **web**: Refresh embedded dashboard build [auto] (#159)

- **web**: Refresh embedded dashboard build [auto] (#156)

- **web**: Refresh embedded dashboard build [auto] (#155)

- Cleanup navigation key discrepancies and docs (#151)

- **web**: Refresh embedded dashboard build [auto] (#149)

- **web**: Refresh embedded dashboard build [auto] (#147)

- **web**: Refresh embedded dashboard build [auto] (#139)

- **comments**: Cut narrative from frontend comments, keep the contract (#145)

- **comments**: Cut narrative from Go comments, keep the reasons (#144)

- **i18n**: Unify ui copy across 5 languages (#143)

- Drop committed agent scratch files (#140)

- **web**: Refresh embedded dashboard build [auto] (#136)

- **web**: Refresh embedded dashboard build [auto] (#131)

- **web**: Refresh embedded dashboard build [auto] (#124)

- **web**: Refresh embedded dashboard build [auto] (#119)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **sdk**: Changeset — publish i18n locales (es/pt/ja)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]


## [0.3.0] - 2026-07-20

### 🚀 Features

- **links**: Expose a links.create service for plugins (#30)

- **build**: Xcaddy-style plugin composition (make plugin-build) (#26)


### 🐛 Bug Fixes

- **build**: Compose plugins as &Plugin{} so stateful/MCP plugins work (#29)


### 📚 Documentation

- Sync README_ZH with the reframed English README (#28)

- Reframe README as a plugin framework for one-person companies (#27)

- Reframe plugin system as community-first (Pro is just one plugin set) (#25)


## [0.2.0] - 2026-07-20

### 🔒 Security

- **security**: Instance-admin flag, public-route metadata, redirect/MCP hardening

- SSRF-guard outbound webhook and notification delivery

- Port missing hardening from security-hardening to main

- **security**: Restrict instance-level settings to instance admin

- **security**: Bump pgx to v5.9.2 (GO-2026-5004 SQL injection)

- **security**: Store only the SHA-256 hash of session tokens

- **security**: Ignore X-Forwarded-For unless LED_TRUST_PROXY is set

- **security**: Enforce LED_SECRET_KEY minimum length

- **security**: Constant-time secret comparisons and escape password-gate path

- **security**: Prevent SMTP header injection and bound inbound-mail parsing

- **security**: Scope abuse reports and their notifications per org

- **security**: Scope inbound-mail notifications to the mailbox's org

- **security**: Require owner/admin role to update instance settings

- **security**: Enforce org ownership on link analytics, QR, and provider accounts

- **security**: Scope DNS records provider to owner_id to prevent cross-tenant IDOR

- **security**: Harden P2 bounce webhook and stop leaking the 2FA secret

- Add request body size limit, move idParam helper, and enforce HTTP security headers

- **security**: Secure attribute on the session cookie

- **security**: Force SMTP From + rate-limit outbound mail

- **security**: SSRF guard on server-side URL fetches (title preview)


### 🚀 Features

- **web**: Visual polish pass — brand-gradient actions, glass depth, contrast & tactility (#18)

- **webhooks**: Generic plugin-extensible event registry with grouped picker UI (#14)

- **plugin**: Enrich plugin descriptions, declare menu order, reactive toggle, and member status (#13)

- **plugin**: EnabledByDefault (opt-out features); hello example on by default (#12)

- **web**: Advisory role gating — requiredRole on routes/menus, 403 AccessDenied

- **geo**: Auto-download GeoLite2-City with OCTARQ_MAXMIND_LICENSE_KEY

- **plugin**: Inter-plugin service registry (Provide/Lookup) on Context

- **web**: Plugin widgets via ExtensionSlot, ProGate route boundary, data-driven areas

- **app**: Preflight table-collision check before the delayed AutoMigrate

- **web**: Resolve @xterm/* in dev-from-source via web devDependencies

- **web**: OCTARQ_DEV_ALIASES to resolve an edition's plugin deps in dev-from-source

- **web**: Support composing plugins from external source for dev-from-source HMR

- **web**: Install manifest plugins at build time; manifest is the source of truth

- **web**: Compose @octarq-org/plugin-infra; drop local vps/ssh-keys pages

- Migrate API to Huma OpenAPI schema (#3)

- **web**: Manifest-driven plugin composition + editions

- **plugin-sdk**: Self-contained i18n, brand, and locked-state UI

- **plugin-sdk**: Back Field with Base UI + a11y fixes

- **app**: Add WithWebFS to override the embedded dashboard

- **web**: Theme tokens, tw-animate-css wiring, a11y audit

- **plugin-sdk**: Extract @led/plugin-sdk workspace package

- **web**: Back shared UI primitives with shadcn/Base UI

- **web**: Wire app to the plugin registry; move licenses page into a UIPlugin

- **web**: Add frontend plugin SDK contract, registry, and injection seam

- **openapi**: Generate openapi spec at build time via subcommand

- Split instance settings and workspace settings in API and frontend

- **ai**: Single-step AI assists — slug suggestions + on-demand email summary

- **web**: Gate workspace switcher to Pro + i18n shell (en/zh, auto-detect)

- **web**: Top area switcher + ⌘K command palette

- **web**: Collapsible second-level area panel

- **dns**: Drop global Cloudflare token, sync onboarding, link-host verify

- **dns**: Verify SPF/DKIM/DMARC per mail host, fix always-green status

- Per-workspace plugin management (opt-in, routes + menus gated)

- Env-driven app name (LED_APP_NAME) and unified Pro feature mask

- Self-serve registration, unified Pro-lock UI, device fingerprint dedup

- Optimize overview layout, unify feature gates, update billing page, separate export workspace data, and refactor customer portal forms

- **billing**: Show org-scoped claim success URL in settings

- **finance**: Surface pending OCR transactions with confirm action

- Migrate Redis task queue backend to hibiken/asynq

- Integrate optional Redis cache & task queue with memory/DB fallbacks

- Migrate to stateful DB-backed sessions with per-session revocation

- Active session listing and per-session revoke

- **web**: Co-locate and embed settings directly inside Links, Mail, AI Inbox, and DNS feature views

- **web**: Re-architect sidebar layout and settings panel for solopreneur and self-media use cases

- **web**: Remove user-customizable sidebar menu and support automatic grouping based on plugin category

- **app**: Warn at startup when secure cookies are on but base URL is not https

- **compliance**: Add CSP headers, API versioning rewrite, email bounce webhook, audit logging, and EU cookie consent

- **auth**: Operator 2FA (TOTP), session revocation, and invite emails

- **server**: Security headers, global rate limiting, metrics, request IDs

- **app**: Add Notify method to compositions root App struct

- Implement OpenAPI specification generator and Makefile target

- **webhook**: Unify inbound email under /api/webhook/{orgSlug}/... with per-org token

- **plugin**: Add SendMail seam for plugin transactional email

- **frontend**: Implement onboarding, GDPR danger zone, DNS status, and accept invite pages

- **frontend**: Declare API client endpoints and route mapping for user activation

- **backend**: Add /api/health database ping check and tests

- **backend**: Implement SPF/DKIM/DMARC DNS record lookup and health verification

- **backend**: Implement invited-member password activation flow

- Support client portal embedding and dual Vite build pipeline

- **account**: Data export + account purge (GDPR/CCPA portability)

- **crypto**: Envelope encryption (DEK/KEK) for painless key rotation

- **web**: Gate Finance page behind 402 LockedFeature

- **storefront**: Add Licenses, Storefront, Billing, and refactor VPS/SSH pages with upsell gating

- **settings**: Refactor settings pages, webhooks UI, and add LLM Providers registry

- **api**: Define API types and client methods for license, storefront, billing, and LLM providers

- **ui**: Add LockedFeature component and update ProPill

- Implement Webhook Event Bus in core, add autoWrapLinks outbound email tracking, and build webhooks management settings UI

- **mcp**: Close the DNS write loop; fix plugin deps in mcp mode

- Implement dynamic MCP tool registration, refactor SQL guardrails, and update frontend Finance page to use real Transaction APIs

- Implement AI roadmap P5 foundation (multi-provider support, MCP query DB, email hook/classification/OTP, AI audit logs)

- Support 2-level sidebar customization, expand static Assets with storage and databases, and add flow filter to Finance page

- Support recurring income and editing individual occurrences of recurring transactions

- Merge subscriptions and ledger transactions into a unified FinanceWorkspace layout with cycle filters

- Connect SaaS subscriptions and transaction ledger data in FinanceWorkspace

- Align settings inner layout with general pages sidebar (AreaPanel), resolve form alignment, implement closed-loop finance ledger, and add React body portal to Modal

- Support workspace rename, integrate Billing & Plan demo, and optimize sidebar layout groups

- Migrate to magicpatterns design system with aurora gradient, glassmorphism components, and double-sidebar layout

- Implement multi-tenant switcher, dynamic plugin menus, and personal settings redesign

- **plugin**: 在 plugin.Context 中提供 Audit 审计日志记录方法

- 补全所有模型的 audit 覆盖 (link/domain update, smtp/sshkey/vps/notify 全 CRUD)

- Complete goal items (auth, audit, abuse, rate limits)

- **audit**: AuditLog — actor/action/target/meta trail for sensitive operations

- **email**: SPF/DKIM/DMARC authentication result badges

- **abuse**: Public /abuse report endpoint + admin list/update

- **retention**: Data retention cron — auto-purge old click events

- **privacy**: Anonymize IP before storing LinkEvent (GDPR/CCPA)

- **analytics**: Bot traffic toggle — retain events, filter by tag

- **multi-tenant**: Org-scoped data isolation, OAuth login, security tests

- **finance**: Add Finance UI — subscription list, summary cards, CRUD modal


### 📦 Other

- Base UI CommandPalette + migrate all native selects; SDK toast changeset

- Toast system, in-app workspace switch, Base UI menus, mobile, a11y

- **shell**: Smooth collapsing rail + stable scroll gutter

- Translate login, coming-soon, and workspace shell strings

- Translate all remaining pages + shared ui (en/zh)

- Wire Domains + Mail pages, stage 8 more page namespaces


### 🐛 Bug Fixes

- **members**: Only an unredeemed invite marks a member pending (#16)

- **web**: Fix plugin toggle switch state and styling compilation

- **web**: Self-heal stale .manifest-bak snapshots left by a killed install

- **web**: Add -w so pnpm add targets the web workspace root

- **web**: Correct pnpm add flags and fail loudly on plugin install errors

- **web**: Plugin-infra published as 0.2.0, widen optional dep range

- **docker**: Copy example plugin workspace member into web build

- **sdk**: Remove nested pnpm-workspace/lock from plugin-sdk

- **test**: Correct stale Jungley8/led import in safehttp_test

- Address security compliance issues (P0/P1)

- **examples**: Point plugin-hello at the octarq-org/led module path

- **api**: Fix missing closing braces in API handlers

- **settings**: Fix wrong confirmation dialog translation key for clearing metrics token

- **i18n, audit**: Unify abuse nav labels and record redacted metadata for updates

- **web**: Guard verify-dns render against missing hosts array

- **web**: Stop seeding mock transactions into the Finance DB

- **web**: Hide empty sidebar areas when a feature is disabled

- **race**: Guard InMemoryQueue.handlers with a mutex

- Unconditionally delete legacy empty-UA sessions on startup

- SwitchOrg uses SetSessionFromRequest to retain IP/UA and deduplicate sessions; add periodic session cleanup

- Add name attributes to login inputs so Enter triggers native form submit

- Explicit onKeyDown Enter handler on all login inputs

- Show only location name in sessions list, fall back to IP

- Login Enter submit, deduplicate sessions by IP+UA fingerprint, hide IP for Localhost

- Resolve IPv6 loopback brackets in active sessions location mapping

- Rename Session table name to user_sessions to avoid conflict with customer.Session

- Resolve SQLite no such column sessions.id migration limitation

- **web**: Unify sidebar fallback names, fix search placeholder overlap, and clean up duplicate plus symbol in mailbox action

- **ratelimit**: Normalize /api/v1/ prefix before tier classification; add API tests

- **mail**: Handle AWS SNS wrapped SES payloads and auto-confirm subscription

- **web**: Resolve pre-existing type errors so the frontend builds

- **openapi**: Make output path relative and portable

- **web**: Remove legacy duplicate Telegram Alerts settings and align sidebar menu item selector width via grid

- **tenant**: Return empty array instead of null for members and add fallback to prevent page crash

- **web**: Increase workspace switcher popup opacity for readability

- **web**: Align logo box center when expanded

- **web**: Apply navigation sidebar layout fix and build assets

- **tenant**: Enforce role checks on org member management

- Improve menu customizer layout parsing safety in App and PersonalSettings

- 移除 Abuse.tsx 中不存在的 Button import，改用原生 button

- BootstrapOrgID 按 slug 精确查找 admin org，防止 OAuth 用户先登录导致 admin org 错误绑定


### ⚡ Performance

- Route-level code splitting + vendor chunks (#6)


### ♻️ Refactor

- **core**: UIArea.groups seam; drop Commerce shell + VPS/issued api dead weight (#20)

- **core**: Decouple Overview, portal, commercial api & Pro nav from OSS core (#19)

- **plugins**: Move feature menus, settings pages, and descriptions out of the core (#17)

- **core**: Remove Pro/commercial surface, backend-driven menus, compose hello demo (#11)

- **core**: Unify Core plugin composition with Pro (opt-in, drop build tags) (#10)

- **core**: Plugin composability — deps contract, build-tag exclusion, frontend self-containment (Phase 3) (#9)

- **core**: Move models, redirect engine, and mail webhooks into plugins (Phase 2) (#8)

- **core**: Extract links, mail, and dns into core plugins (Phase 1) (#7)

- Rename led_ wire formats to octarq branding (clean cut)
- **BREAKING**: rename led_ wire formats to octarq branding (clean cut)

- **web**: Demote core business pages to UIPlugins; shell owns no business routes

- **web**: Audit is a core page, not a Pro plugin

- **web**: Consume @led/plugin-sdk, inverting the UI dependency

- Remove LED_SECRET_KEY_OLD and old master key rotation logic

- Split org-level settings into workspace_settings table

- **config**: Migrate runtime-tunable env keys to DB settings

- **web**: Split ui.tsx into ui/ modules behind a barrel

- **web**: Split Mail, Finance, and Links pages into modules

- **web**: Split Domains.tsx into pages/domains/ modules

- **web**: Split Settings.tsx into pages/settings/ modules

- **web**: Split App.tsx shell into src/shell/ modules

- **plugins**: Group features + core plumbing; license-independent menus

- **config**: Make default app name a build-time overridable var

- Address UI and copy tweaks, unify labels, resolve locations in sessions

- Replace custom DNS HTTP clients with official Cloudflare and Tencent Cloud Go SDKs

- Replace custom telegram notify and rate limiting with nikoksr/notify and ulule/limiter

- **web**: Restructure settings — global settings trimmed to 3 groups, business settings as module tabs

- **web**: Plain-language section descriptions across settings

- **web**: Restore "Danger Zone" heading (a standard destructive-action pattern)

- **web**: Plain-language copy for data, privacy, and security settings

- **core**: 将 VPS 和 SSH key 迁移至 pro plugins，并在前端支持优雅降级/未激活状态


### 📚 Documentation

- Update README, add Chinese translation, Mermaid architecture diagram and OSS credits

- Fix stale plugin refs (ProGate→PluginGate, dropped vite.portal.config.ts) (#23)

- Stale-logic audit — align comments, docs and examples with the plugin architecture

- Plugin architecture + commercialization design & status handoff

- Add plugin development guide and CONTRIBUTING

- **examples**: Add plugin-hello, a full-stack community plugin template

- **mail**: Update inbound email webhook URL to use the versioned /api/v1 prefix in docs and settings

- **web**: Remove legally unnecessary cookie consent component and rebuild frontend assets

- **web**: Make dashboard menu and page headers more concise

- **web**: Rewrite dashboard copy with benefit-oriented language and industry-standard terms

- GeoIP sourcing + Docker/k8s deploy, Pro-page note, P5 roadmap

- 修正 README 中关于 bootstrap org 的错误描述


### 🧪 Testing

- **plugin-sdk**: Vitest coverage for the plugin registry and ExtensionSlot

- Update settings api tests and openapi-gen schemas for settings split

- **api**: Cover tokens CRUD, domain sync, and CRUD error branches

- **api**: Cover event-webhook CRUD and notification-channel test send

- **api**: Cover read endpoints, link stats/QR, and DNS records CRUD

- **backend**: Integrate API routing and add tests for invitation flow and DNS verification

- Add eventbus delivery and signature tests, and mail outbound link wrapping parser tests

- Add comprehensive tests and fix code issues found in code review


### ♿ Accessibility & Privacy

- Raise the faintest muted text to the AA contrast floor

- Reduced-motion, keyboard-operable Code, Guide aria-expanded

- Add htmlFor/id to login form labels and inputs

- Mask IP server-side before JSON response; raw IP never leaves server

- Hide IP from sessions/portal devices; mask IP fallback when no geo location


### ⚙️ CI & Build

- **sdk**: Enable changesets release on push to main

- Fix Docker web build for the plugin-sdk workspace; gate SDK publish

- **web**: Make dashboard outDir overridable via OCTARQ_WEBEMBED_OUT

- **sdk**: Add changesets + GitHub Packages publish pipeline for @led/plugin-sdk

- Auto-generate changelog and release notes via git-cliff

- **frontend**: Recompile bundle with server-side 2FA QR

- **frontend**: Compile production bundle and update embedded assets

- **frontend**: Compile production bundle and update embedded assets

- Add vulnerability scanning job and vulncheck target


### 🧹 Chores

- **web**: Refresh embedded dashboard build [auto]

- **core**: Finish the commercial api.ts sweep; mark audit items done (#22)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Drop ProGate compat aliases and commercial copy from OSS core; add decoupling audit doc (#15)

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **sdk**: Tailwind v4 data-attribute variant syntax in Switch/Tabs

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Consume Pro UI plugins as published packages, drop local copies

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- **sdk**: Add initial-release changeset for @octarq-org/plugin-sdk

- **web**: Refresh embedded dashboard build [auto]

- **web**: Refresh embedded dashboard build [auto]

- Fix stray led -> octarq in ci.yml auto-commit comment

- **web**: Refresh embedded dashboard build [auto]

- Gofmt files touched by recent commits (CI gofmt gate)

- Update translations, minor fixes, and test updates

- **rebrand**: Fix ghcr owner to octarq-org and rebuild embedded dashboard

- **rebrand**: Rename led -> octarq across the repo

- Gofmt import ordering after octarq-org module migration

- **sdk**: Add publish fields to @led/plugin-sdk + root lockfile

- **examples**: Tidy plugin-hello go.mod/go.sum after rebase

- **migration**: Migrate repository and module paths to octarq-org

- **web**: Rebuild embedded bundle for grouped plugin manager

- Gofmt

- **dist**: Rebuild webembed after settings refactor

- Add CLAUDE.md dev conventions and bind dev servers to --host

- Unify all pages styling using ui.tsx design system components (ScreenWrap, PageHeader, GlassCard, Badge, Button, StatCard)

- Group default navigation menus into 4 categories from Scheme 1

- Apply default navigation grouping categories based on Scheme 1


## [0.1.1] - 2026-06-26

### 🐛 Bug Fixes

- Correct module path to github.com/Jungley8/led


## [0.1.0] - 2026-06-26

### 🚀 Features

- **plugin**: Expose Notify hook and Starter interface in plugin.Context

- Add vps and ssh keys management with web terminal

- **ui**: Integrate new APIs, settings, and pagination

- Migrate settings to DB and add API pagination

- Implement database-backed notification channels

- Add advanced shortlink routing rules and bot detection

- Support configuring multiple SMTP senders

- Change settings to a multi-page layout with a sub-menu

- Normalize DNS providers to ProviderAccount model

- Mount dashboard under /admin; runtime settings (reserved slugs/mailboxes, CF token)

- Overview dashboard with charts + DNS/Cloudflare setup guides

- Multiple link/mail hosts per domain (subdomains)

- **links**: Per-domain short-link host (subdomain), expressed end-to-end

- Cloudflare zone sync, service-aware pickers, deeper link/mail/dns

- **p4**: API tokens, DNSPod provider, Telegram notify, unit tests

- Led MVP — self-hosted link/email/domain service (P0–P3)


### 🐛 Bug Fixes

- **analytics**: Add region support and fix empty stats crash

- **dns**: Surface provider errors as 400 (not 502); add MX priority; clearer host UI

- **geo**: Load mmdb via FromBytes to avoid mmap ENODEV on mounted volumes

- **db**: Drop sqlite-only blob type on Email.Raw so Postgres migrates


### ♻️ Refactor

- Plugin architecture with deferred AutoMigrate (Core-as-Library)

- **domains**: Drop the link/mail toggles — host lists are always visible


### 📚 Documentation

- Prepare documentation for open source release and clean up deprecated env vars

- **compose**: Clearer GeoIP mount (absolute host path, /geoip target, must exist)

- **compose**: Document GeoIP mmdb mount; make DB driver/DSN env-overridable


### ⚙️ CI & Build

- Pin pnpm version in action-setup (packageManager lives in web/, not root)

- Use pnpm 9 to avoid the pnpm-10+ ignored-builds gate

- GitHub Actions for test/lint and multi-arch image publish

- Verifiable Docker images; binary-only scratch image


### 🧹 Chores

- Gofmt -w (fix CI gofmt check)

- Update web build artifacts

- Optimize UI and interactions according to modern web guidance

- Drop LED_BASE_URL, make docker host port configurable, trim README



