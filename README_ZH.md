<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.png">
    <img src="assets/banner-light.png" alt="Octarq" width="620">
  </picture>
</p>

<p align="center">
  <b>用单个 Go 二进制构建多租户、AI-native 的 B2B SaaS。生成类型安全的 React 客户端，声明带审计的资源，并把每个模块暴露为 MCP 工具。</b>
</p>

<p align="center">
  <a href="https://github.com/octarq-org/octarq/actions/workflows/ci.yml"><img src="https://github.com/octarq-org/octarq/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/octarq-org/octarq/actions/workflows/ci.yml"><img src="https://img.shields.io/badge/coverage-≥90%25-brightgreen.svg" alt="Coverage: ≥90%"></a>
  <a href="server/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/octarq-org/octarq?filename=server%2Fgo.mod&logo=go&label=Go" alt="Go version"></a>
  <a href="https://pkg.go.dev/github.com/octarq-org/octarq/server"><img src="https://pkg.go.dev/badge/github.com/octarq-org/octarq/server.svg" alt="Go Reference"></a>
  <a href="https://modelcontextprotocol.io"><img src="https://img.shields.io/badge/MCP-enabled-8b5cf6.svg" alt="MCP enabled"></a>
</p>

<p align="center">
  <a href="https://octarq.org">官网</a> ·
  <a href="https://docs.octarq.org">文档</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#插件扩展开发编写一个插件">编写插件</a> ·
  <a href="https://github.com/octarq-org/octarq-plugins">插件仓库</a> ·
  <a href="README.md">English</a>
</p>

<p align="center">
  <img src="assets/screenshot-overview.png" alt="Octarq 管理后台。侧栏列出概览、收件箱、邮件、短链与滥用举报。" width="880">
</p>

---

## Octarq 是什么？

Octarq 是**面向 B2B SaaS 与 AI-native 后台应用的垂直全栈框架**。它融合 Laravel、Filament 与 PocketBase 的工程约定，内置 Model Context Protocol 服务器，并以无 CGO 的单个 Go 二进制交付。

**框架提供的能力：**

| 层 | 你会拿到 |
| --- | --- |
| 应用开发 | `octarq new <app>`、`octarq codegen` 生成 TypeScript 客户端、Zod Schema 与 TanStack Query Hooks、`octarq dev` 集成 Air、Vite 与实时类型刷新 |
| 身份与租户 | 登录、Passkey 与 TOTP、API Token、工作区、角色、权限、签名会话与租户隔离数据访问 |
| 数据 | `server/resource` 声明式 CRUD（同时提供 HTTP 与 MCP 端点）、筛选、排序、搜索、批量操作、审计日志、版本化插件迁移与事务式 Seeder |
| 业务契约 | 配额与用量校验、破坏性操作审批、共享计费与定价契约、工作区品牌、公网门户，以及基于 SSE 或 Redis Pub/Sub 的租户隔离实时事件 |
| Agent | MCP 服务器、按工具的风险等级、审批门禁、只读租户 SQL 与分级门禁 |
| 平台 | Go Host SPI、`@octarq/plugin-sdk` React UI 与测试工具、嵌入式后台、OpenAPI 生成，以及 `octarq doctor` 生产体检 |

从脚手架开始，再按需引入官方插件或参考应用：

1. **创建应用** —— 安装 CLI，运行 `octarq new my-saas`，再启动 `octarq dev`。
2. **研究参考应用** —— [examples/helpdesk-saas](examples/helpdesk-saas) 与 [examples/agent-ops](examples/agent-ops) 展示多租户资源、审批队列、用量账本、MCP 工具与 Kubernetes 打包。
3. **加入官方插件** —— 短链、邮件、DNS、Passkey、模型网关等模块位于 [octarq-plugins](https://github.com/octarq-org/octarq-plugins)。

SemVer 契约见 [docs/API-STABILITY.md](docs/API-STABILITY.md)，SaaS 业务构件见 [docs/B2B-SAAS.md](docs/B2B-SAAS.md)，升级与回滚流程见 [docs/UPGRADING.md](docs/UPGRADING.md)。

---

## 快速开始

### 创建独立应用

```bash
go install github.com/octarq-org/octarq/server@latest
mv "$(go env GOPATH)/bin/server" "$(go env GOPATH)/bin/octarq"
octarq new my-saas
cd my-saas
go mod tidy
(cd web && pnpm install)
octarq dev
```

打开 `http://localhost:8680/admin/`、`http://localhost:8680/app/`，以及 Vite HMR 地址 `http://localhost:5173/app/`。生成的应用包含 Go 组合根、带 HTTP 端点与 MCP 工具的示例模块、嵌入二进制的 React SPA、`octarq.yaml` 与 Dockerfile。

端点变化后生成类型安全的 API 客户端：

```bash
octarq codegen
```

构建并运行单二进制：

```bash
cd web && pnpm install && pnpm build
cd .. && go build ./cmd/server
OCTARQ_SECRET_KEY=… OCTARQ_ADMIN_PASSWORD=… ./server
```

数据库迁移与 Seeder 同样内置于应用二进制：

```bash
./server db migrate status
./server db migrate up
./server db seed
```

### 评估平台演示

本地演示包含官方短链、邮件与 DNS 插件、演示数据和公开密码：

```bash
git clone https://github.com/octarq-org/octarq && cd octarq
docker compose -f docker-compose.demo.yml up -d --build
deploy/demo/seed.sh
```

打开 `http://localhost:18080/admin/`，用 `admin` / `octarq-demo-admin` 登录。演示仅供评估：无 TLS、无备份、不对外发信。详见 [deploy/demo/README.md](deploy/demo/README.md)。

### 自托管平台构建

Octarq 不发布容器镜像：有用的构建要带上你选的插件，所以由你自己构建。只含基础设施的构建：

```bash
docker compose up -d --build
```

未设置环境变量时，首次启动 Octarq 会生成密钥与初始 `admin` 密码，两者都保存在 `/data` 卷里。取出密码：

```bash
docker compose cp octarq:/data/octarq-admin-password.txt .
cat octarq-admin-password.txt
```

打开 `http://localhost:8080` 登录。不用 Docker 时直接构建二进制：

```bash
make release
OCTARQ_SECRET_KEY=… OCTARQ_ADMIN_PASSWORD=… ./octarq
```

默认构建只含基础设施。用 `OCTARQ_PLUGINS='[...]' make plugin-build` 加入 [octarq-plugins](https://github.com/octarq-org/octarq-plugins) 中的业务插件，或用 `octarq plugin new` 编写自己的模块。只想打包现成二进制的最小镜像见 [`deploy/Dockerfile.binary`](deploy/Dockerfile.binary)。

---

## 为什么选择 Octarq

- **一个二进制，一个下午。** 构建、运行与扩展。无需安装运行时，无需拼接服务，构建也不含 CGO。
- **核心是基础设施。** 鉴权、工作区、审计日志、通知、Webhooks、任务队列、MCP —— 每个后台都要用的部分，没有多余功能。
- **业务功能由模块与资源承载。** 声明一次资源即可获得 HTTP CRUD、MCP 工具、审计记录与 React 后台页面；也可在构建时加入 [octarq-plugins](https://github.com/octarq-org/octarq-plugins) 中的官方插件。
- **原生面向 Agent。** 每个插件的能力无需额外胶水即可通过 MCP 交给你的 AI Agent 驱动。
- **完全属于你。** 你的服务器、你的数据库、你的域名，MIT 协议。

---

## 与同类项目的比较

| | Octarq | PocketBase | Supabase | Appwrite | NocoDB |
| --- | --- | --- | --- | --- | --- |
| 运行形态 | 单个 Go 二进制 | 单个 Go 二进制 | 托管平台；自托管为 Docker 栈 | Docker 栈 | Docker 或 Node 服务 |
| 后台界面 | 内置，并承载你的业务功能 | 自身集合的管理界面 | SQL 编辑器与仪表盘 | 自身服务的控制台 | 基于 SQL 数据库的免代码表格 |
| 扩展业务功能 | Go 接口 + React 页面，编译期组合 | Go 或 JS hooks | SQL、RLS 与 Edge Functions | Functions | 视图与自动化 |
| AI Agent 接入 | 内置 MCP 服务器，工具按租户隔离 | 需另加 | MCP 服务器或客户端 | 需另加 | 需另加 |
| 默认数据库 | SQLite（支持 Postgres） | SQLite | Postgres | MariaDB | 你现有的 SQL 数据库 |
| 协议 | MIT | MIT | Apache-2.0 | BSD-3-Clause | AGPL-3.0 |

Octarq 比这些项目小，开箱能力也更少，这是有意的：核心只是基础设施，每个业务功能都是你能读懂的插件。

---

## 业务插件

从 [octarq-plugins](https://github.com/octarq-org/octarq-plugins) 安装：

| 插件 | 能力 |
| --- | --- |
| **🔗 短链接 Links** | 自定义/随机 slug，地理/设备/OS/语言动态分流路由，过期机制与点击上限，过期 URL 兜底，带机器人过滤的时序数据分析，UTM 构造器，二维码，标签管理（支持可选 MaxMind GeoIP）。 |
| **✉️ 邮箱路由 Mail** | 基于 Cloudflare Email Routing 的 Serverless 邮件接收（无需开启 25 端口，无垃圾邮件守护进程），Catch-all 自动建箱，完整邮件客户端（读件/回复/通过自定义 SMTP relays 发信，下载原始 `.eml`），按需 AI 邮件摘要（BYO key）。 |
| **🌐 DNS 管理** | Cloudflare 与 DNSPod CRUD 操作，短链接与邮件认证 presets（MX/SPF/DKIM），原生备注/注释映射。 |
| **🔐 2FA 保险库** | 共享基础设施账号（云厂商、域名注册商、GitHub）的 TOTP 验证码，AES-256-GCM 静态加密，带审计轨迹与 MCP 工具。 |
| **🧩 Mail Links** | 「看看插件能做什么」的演示：邮件到达后 Octarq 自动缩短其中第一个链接，AI Agent 经 MCP 取用。 |

<p align="center">
  <img src="assets/screenshot-links.png" alt="短链插件 —— 短链列表，含目标地址与点击次数" width="880">
  <br><br>
  <img src="assets/screenshot-mail.png" alt="邮件插件 —— 邮箱切换、文件夹，以及 hello@demo.example.com 的空收件箱" width="880">
  <br><br>
  <img src="assets/screenshot-domains.png" alt="DNS 插件 —— 域名列表，含服务商标记与短链、邮件开关" width="880">
</p>

鉴权、工作区、审计日志、通知、任务队列、Webhooks、备份属于核心，且对你编写的每一个插件开放。

---

## Agent-Native：你的插件即 MCP 工具

Octarq 内置了 **MCP 服务器**（`octarq mcp` 走 stdio；服务器自身在 `/api/mcp/sse` 与 `/api/mcp/stream` 提供 SSE 与 Streamable HTTP），AI 助手（如 Claude Code）可以直接读取并查询你的实例能力。核心提供 `octarq_infra__describe_tenant_schema`、`octarq_infra__query_db_readonly`、`octarq_infra__export_data` 与 `octarq_infra__notify`；已安装的插件会加入自己的命名空间工具，例如 `octarq_network__list_links`。所有工具均通过 `org_id` 严格限定在调用方自己的工作区内；SQL 访问仅允许 SELECT 且敏感列会被脱敏，同名工具重复注册会直接失败而非静默覆盖。

实现可选 `MCPProvider` 接口的插件会自动将其工具暴露给所有连接的 AI Agent。你编写插件，Agent 驱动它。

```
📬 收到新的 OTP 验证码邮件 ──▶ 你编写的 10 行插件 (OnEmail hook)
                                ├─ 自动生成短链接 (links 服务)
                                └─ 暴露为 MCP 工具 ──▶ Claude Code 直接消费使用
```

<p align="center">
  <img src="assets/octarq-demo.gif" alt="Octarq agent-native 演示 —— 在终端里通过 MCP 驱动每一个插件" width="720">
</p>

<details>
<summary>Claude Desktop MCP 配置</summary>

```json
{ "mcpServers": { "octarq": {
  "command": "/path/to/octarq", "args": ["mcp"],
  "env": { "OCTARQ_DB_DSN": "/path/to/octarq.db" }
}}}
```
</details>

---

## 插件扩展开发（编写一个插件）

一个插件是一个包含前后端两个半边的仓库，在**编译期组合**（类似 `xcaddy` 模型 —— 选择插件，编译为一个二进制）。公开的 `plugin` 包就是全部契约，核心的其它部分都不打算被导入。

```go
// backend: 实现包含 3 个方法的接口，免费获得 DB/鉴权/审计/DNS/发信/缓存等能力
func (Plugin) Name() string          { return "hello" }
func (Plugin) Models() []any         { return nil }
func (Plugin) Mount(mux plugin.Mux, ctx *plugin.Context) {
    mux.Handle("GET /api/hello/ping", ctx.Guard(http.HandlerFunc(pong)))
}
```

```ts
// frontend: 基于共享 SDK 编写 React 页面 — 样式与应用统一，自带无障碍支持
export const helloPlugin: UIPlugin = {
  name: "hello",
  routes: [{ path: "/hello", Component: lazy(() => import("./Page")) }],
};
```

- **绝不 Fork，绝不 import `internal/*`** —— 一切能力尽在 `plugin.Context`（DB, Guard, Encrypt, Audit, Notify, SendMail, OnEmail, DNS, cache, geo, webhooks, job queue…），且支持向下兼容演进。
- **路由自动门禁**（未启用时响应 404），**插件间通过 Service Registry 通信**（无直接 Cross-Import），**模型自动 AutoMigrate**。
- **无须修改代码即可组合自定义二进制** —— xcaddy 式驱动：
  ```bash
  OCTARQ_PLUGINS='[{"go":"github.com/you/octarq-plugin-foo","npm":"@you/octarq-plugin-foo"}]' make plugin-build
  ```

**几秒生成骨架** —— `octarq plugin new <name>` 直接生成可构建的 Go + web 插件骨架作为起点。

**官方插件与起步模板** → [octarq-plugins](https://github.com/octarq-org/octarq-plugins)（links、mail、DNS、2FA 保险库、agent-native 的 Mail Links demo，以及可复制的 `_template`） · **详细开发指南** → [插件编写指南](https://docs.octarq.org/writing-a-plugin/)

*Octarq 自己的商业 Pro 版也只是基于这同一套公开接口构建的另一组插件 —— 没有任何社区做不到的事情。*

---

## 配置指南

- **通过 Cloudflare Worker 接收邮件** —— 安装邮件插件，部署 [`deploy/cloudflare-email-worker.js`](deploy/cloudflare-email-worker.js)，配置 catch-all 路由，并开启 *Accept email*。
- **GeoIP 地理位置统计** —— 安装 links 插件，并把 `OCTARQ_GEOIP_DB` 设为 GeoLite2-City `.mmdb` 路径。启用可信代理时，Octarq 也会读取 `CF-IPCountry` 请求头。参阅 [`deploy/GEOIP.md`](deploy/GEOIP.md)。
- **Claude Desktop 配置 MCP** —— 在 `claude_desktop_config.json` 中指向 `octarq mcp`（配置见上）。
- **备份与恢复** —— `octarq backup` / `octarq restore` 备份数据库。请备份整个 `/data` 目录（数据库 **以及** 自动生成的 `octarq.secret` / `octarq-admin-password.txt` 密钥文件），并注意 Postgres 备份需要宿主机上的 `pg_dump`。参见 [备份与恢复](https://docs.octarq.org/backup-restore/)。

---

## 本地开发

```bash
make dev                                                  # 后端 (Air 热重载) + Vite 前端开发服务
# 或分别单独启动:
(cd server && OCTARQ_SECRET_KEY=dev OCTARQ_ADMIN_PASSWORD=dev-admin-password go run .)
(cd server && go test ./... -race)
```

欢迎贡献代码 —— 参见 [CONTRIBUTING.md](CONTRIBUTING.md)。

---

## 开源协议

基于 [MIT 协议](LICENSE) 开源。
