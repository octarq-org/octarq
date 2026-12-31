# Octarq 三仓：需求防漏与全景验证规范 (Acceptance & Testing Guard)

> 本文件在 `octarq` / `octarq-plugins` / `octarq-pro` 三仓同文维护，改动须同步三个仓库。

**目标**：杜绝“需求遗漏未实现、仅靠 Playwright 粗跑个大概”的质量漏洞，建立从需求拆解到 CI 门禁的闭环防护网。

---

## 1. 核心架构认知：测试金字塔与职责分工

E2E（Playwright）是**粗粒度全链路冒烟与黑天鹅反向拦截器**，绝不应承担“穷举业务需求分支”的职责。完整的验证闭环由四层构成：

```
┌─────────────────────────────────────────────────────────────┐
│ T4: Playwright E2E 核心用户旅程 + 全局安全网                  │
│    - 仅覆盖 3~5 条 Golden Paths (登录、主流程 CRUD、登出)   │
│    - 强制挂载 attachPageGuards (console.error / 500 / i18n 零容忍)│
├─────────────────────────────────────────────────────────────┤
│ T3: 前端组件状态矩阵测试 (Vitest + JSDOM)                   │
│    - 页面 100% 覆盖「四态」：Normal / Loading / Empty / 402 Pro Gate │
├─────────────────────────────────────────────────────────────┤
│ T2: 后端路由与契约集成测试 (Go Table-Driven Integration)    │
│    - 毫秒级内存 SQLite，穷举 100% 接口分支：401/403/404/402/400/200 │
│    - 强断言：多租户 org_id 隔离、审计日志 AuditLog 写入       │
├─────────────────────────────────────────────────────────────┤
│ T1: 架构守卫测试 (internal/archtest/ Fitness Functions)     │
│    - 静态与反射检查：Route Tier 标注、RBAC 检查、模型规范、菜单一致性 │
└─────────────────────────────────────────────────────────────┘
```

### 1.1 三仓承载体（CI 实测入口）

| 层 | 定义 | `octarq` | `octarq-plugins` | `octarq-pro` |
| :--- | :--- | :--- | :--- | :--- |
| **T1 架构守卫** | 静态、反射与漂移检查：路由 Tier、RBAC、模型规范、菜单一致性、模块边界 | `server/internal/archtest`，随 `Go test` job 执行 | `Core pin check`（8 个模块 pin 必须对齐 core `main`）+ `Core contract smoke`（8 个模块对当前 core 编译） | `internal/archtest`，随 `Go test (coverage + race)` job 执行 |
| **T2 后端契约** | Go 表驱动集成测试：分支穷举、租户隔离、审计日志 | `Go test` job：`go test -race -count=1 ./...`（覆盖率下限 90%） | `Go build, vet & test` job：`GOWORK=off go build/vet/test ./... -race` | `Go build, vet & OpenAPI` + `Go test (coverage + race)` job |
| **T3 前端状态矩阵** | Vitest + JSDOM：页面 Normal / Loading / Empty / 受控状态 | `Frontend build` job：`pnpm test` + `@octarq/plugin-sdk` 测试 | `Web type-check & tests` job：`pnpm test` | `Packages typecheck & build` job：`pnpm test` |
| **T4 Playwright E2E** | 核心用户旅程 + `attachPageGuards` 控制台零容忍 | `End-to-end (Playwright)` job：改动 `web/**` 或 `packages/**` 的 PR 自动触发，`push main` 与 `workflow_dispatch` 也运行 | 不单独搭 E2E：插件页面由 `octarq-pro` 的 `e2e/*.spec.ts` 覆盖（例：`e2e/dns-empty-state.spec.ts`） | `End-to-end (Playwright)` job：PR 加 `e2e` label 或改动 `e2e/**` 触发；`main` 每周定时（`0 18 * * 0`）与 `workflow_dispatch` 也运行 |

---

## 2. 需求拆解准则：DoD 强制前置表格

在开发任何新特性或重构模块时，**严禁未经矩阵拆解直接编码**。须在 `SPEC.md` 或 PR Description 包含如下验收矩阵：

| 需求 ID | 场景 / 业务行为 | 分支类型 | 预期响应 / UI 状态 | 验证层级 | 自动化测试文件 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **REQ-01** | 主流程操作 | Happy Path | 200/201，数据落库，记审计日志 | T2 (Go) | `*_test.go` |
| **REQ-02** | 角色越权 | RBAC Gate | 403 Forbidden | T2 (Go) | `*_test.go` |
| **REQ-03** | 跨租户 ID 访问 | 租户隔离 | 404 Not Found 或 403 | T2 (Go) | `*_test.go` |
| **REQ-04** | 未购 License | 402 Gate | 后端 402，前端渲染 `<LockedFeature />` | T2 + T3 | `*_test.go` + `*.test.tsx` |
| **REQ-05** | 空列表 / 无数据 | Empty State | 渲染 `<Empty />` 占位引导 | T3 (Vitest) | `*.test.tsx` |

---

## 3. Octarq 专属 8 项非功能性铁律清单 (The Invariants)

每次提交必须自检勾选：
1. [ ] **多租户隔离**：所有 SQL 查询必须携带 `org_id`，杜绝水平越权。
2. [ ] **角色鉴权**：接口必须配置 `RoleBaselineGuard` 或对应的权限校验。
3. [ ] **商业 Tier 门禁**：Pro 专属特性声明 `entitlement.TierPro`，未授权返回 402。
4. [ ] **前端四态完整**：页面在 402 时呈现升级引导，在数据为空时呈现空状态，在报错时给出 Toast。
5. [ ] **审计日志写入**：增删改、权限调整、敏感配置导出必须记录 `AuditLog`。
6. [ ] **数据级联清除**：模块必须实现 `purge` 回调并声明 `module.json` 的 `tables`。
7. [ ] **双语与帮助文档**：UI 文本全量接入 i18n；帮助文档必须提供 `.md` 与 `.zh.md` 对照。
8. [ ] **E2E 安全网干净**：运行 `pnpm e2e` 零控制台报错、零 5xx 错误、零未翻译 key 泄漏。

---

## 4. 五行过关线：`PRODUCT.md` 契约

三仓根目录的 `PRODUCT.md` 是唯一的验收锚点。每条用户路径（`<n>. <路径>` 的 `##` 到 `####` 编号标题）必须写全五行：

| 行 | 要求 |
| :--- | :--- |
| **Entry criteria** | 用户如何进入这条路径：已登录角色、入口路由或前置配置。 |
| **Success state** | 用户可见的成功结果。 |
| **Failure state** | 写死至少一条引号包裹的用户可见文案（EN 与 ZH 成对；脚本查引号文案，双语成对由评审核对）；不得出现裸 4xx/5xx 状态码数字。 |
| **Exit criteria** | 路径结束时的状态，或失败后停在哪一步。 |
| **Evidence** | 至少一条反引号包裹、可直接复制的命令；可再加截图或人工产物。 |

`node scripts/acceptance-guard.mjs` 逐条校验，失败时报告 `PRODUCT.md:<行号>`：

1. 每条编号路径标题（`##` 到 `####`）五行齐全。
2. `Failure state` 至少含一段引号包裹的用户文案，且不含裸 4xx/5xx 状态码数字。
3. `Evidence` 至少含一条命令（`cd` / `go` / `pnpm` / `node` / `bash` / `sh` / `make`）。
4. 命令可复现：`cd` 目录、`pnpm <script>`（所在目录的 `package.json`）、命令里的文件路径、`go test ./<pkg>/...` 的包目录、`node` / `bash` / `sh` 的脚本路径、`make` 的 target（所在目录的 `Makefile`）都必须真实存在。兄弟仓名片段（`octarq` / `octarq-pro` / `octarq-plugins`）仅跳过紧随其后的一条命令，后续命令仍由本仓校验。

---

## 5. PR 证据门禁

PR 的描述必须带 `## User Path` 段（模板见 `.github/pull_request_template.md`）：

```markdown
## User Path (required)

- User: ___ (who, in what situation)
- Path: ___ (from entering the product to getting the result)
- Evidence: ___ (screenshot / log / curl output / e2e link)
- Cut or deferred by this change: ___
```

`scripts/acceptance-guard.mjs` 的校验规则（任一不满足即 CI 红灯）：

1. 存在 `## User Path` 标题段。
2. `User:`、`Path:`、`Evidence:` 三行都在，不留空，也不留 `___` 占位符。
3. 证据只校验 `Evidence:` 行（及其续行/代码块）：必须是可执行命令（`cd` / `go` / `pnpm` / `node` / `bash` / `sh` / `make` / `curl`）、仓库内真实存在的文件路径、Markdown 图片或至少含一行非空内容的代码块输出之一。单个裸反引号 token（例如 `` `x` ``）、裸 URL 或空代码块都不算证据。
4. 没有用户可见行为的改动，`User:` 填 `infra`，`Evidence:` 贴可执行命令或非空输出代码块。

豁免有两种，且都在 job 日志里留痕：

- PR 的 head 分支是 `changeset-release/*` 且作者类型是 Bot（changesets 发版 PR 的正文每次推送都会被重写，写不进 `## User Path`）。非 Bot 作者的 `changeset-release/*` 分支或其他 Bot PR 不豁免。
- PR 带 `evidence-exempt` label（兜底）；脚本仅记录 warning，不通过 API 自动校验评论，由 reviewer 在评审时人工核验原因。

执行入口 `.github/workflows/acceptance-guard.yml`，job 名 `Acceptance guard`，在 `opened` / `edited` / `synchronize` / `reopened` / `labeled` / `unlabeled` 与 `push main` 触发：PR 事件同时校验 `PRODUCT.md` 与 PR 描述，`push main` 只校验 `PRODUCT.md`。三仓的 workflow 文件除 `runs-on` 外逐字节相同：`octarq` 与 `octarq-plugins` 用 `ubuntu-latest`，`octarq-pro` 用 `[self-hosted, macmini]`（该仓所有 CI job 都跑在自托管 runner 上）。

---

## 6. 本地运行

```bash
node scripts/acceptance-guard.mjs                       # 只校验 PRODUCT.md 五行过关线
node scripts/acceptance-guard.mjs --pr-body-file pr.md  # 追加 PR 证据校验
pnpm check:acceptance                                   # 等价于第一条（三仓根 package.json）
```
