# TeamBoard

[English](README.md) | **简体中文**

轻量级、单二进制、Linux 优先、多数据库可扩展的开源团队协作、任务白板与审批工作台（**Go `chi/v5` + Vue 3 + Tailwind v4 + SQLite / PostgreSQL**）。

> **单二进制 ~20 MB** · **Linux Docker 镜像仅 44.8 MB** · **实测内存占用 ~16 MiB** · **零外部运行时依赖（`CGO_ENABLED=0`）**

---

## 界面预览

### 前台协作工作台 · 今日待办与快捷验收（支持跟随系统亮/暗色、中英双语）
![今日待办](docs/screenshots/dashboard-dark.png)

### 负责人专属 · 项目整体进度、里程碑与成员完成度
![项目进度](docs/screenshots/progress-dark.png)

### 独立管理后台 · 全局进度大盘与任务验收策略
![管理后台概览](docs/screenshots/admin-overview-dark.png)

### 独立管理后台 · 企业级审批模板与固定审批链
![审批模板管理](docs/screenshots/admin-templates-dark.png)

---

## 核心特性

### 1. 团队协作与任务白板
- **多项目 / 空间隔离**：默认预置「默认空间」，小团队可零感知直接使用，多课题/多部门可随时新建并切换独立空间。
- **拖拽看板 + 列表双视图**：支持 HTML5 拖拽（乐观更新 + 失败自动回滚）、行内快速创建、优先级与逾期标记。
- **深度任务协作**：右侧抽屉支持行内编辑、标签管理、子任务清单（Checklist 进度联动）与评论区。
- **一键周报与数据导出**：支持按空间与时间窗口预览/复制/下载 **Markdown 团队周报**，以及带 UTF-8 BOM 的 **CSV 任务表**（Excel 直开不乱码）。

### 2. 双工作台、首次初始化与企业级审批
- **前台工作台 vs 独立管理后台**：
  - **前台协作工作台（`/dashboard` `/tasks` `/flows`）**：面向日常协作，界面清爽聚焦，不混入系统管理菜单；
  - **独立管理后台（`/admin/*`）**：仅「系统管理员 / 指导老师（`is_admin`）」可进入，集中管控成员与权限、空间管理、审批模板与审批链、自动化规则、Webhook 集成与审计日志。
- **首次部署可视化初始化（`/setup`）**：空库启动无默认弱口令，打开页面自动进入两步初始化向导，由管理员自定义账号、强密码、默认空间名称并快速添加首批成员。
- **模板级审批链管控与防绕过**：管理员可在「管理后台 → 审批模板」中为每个模板配置：
  - **固定审批链（`fixed`）**：后端强制按模板预配的多级串行审批人与强制抄送人生成流程，完全忽略前端篡改；
  - **发起人自选（`custom`）**：支持 1–5 级串行审批链，并内置**防自审底线**（普通成员禁止将自己设为审批人）。
- **抄送（CC）与节点时间线**：审批节点逐级流转，详情抽屉展示完整审批节点时间线（Approval Stepper）与抄送人列表。

### 3. 可视化无代码自动化 & 实时通知
- **声明式无代码规则引擎**：基于 `Trigger → Condition (AND) → Action` 编排，零服务端任意代码执行风险，内置**防死循环保护**与执行日志：
  - 支持事件：`task.created/updated/commented`、`flow.created/step_approved/approved/rejected`、`project.created`；
  - 支持动作：发送站内通知、任务打标签、自动指派成员、审批通过自动创建执行任务、触发指定 Webhook。
- **实时同步与通用 Webhook**：
  - 原生 **SSE（`GET /api/events`）** 推送，多人同时操作看板/审批/通知秒级同步，断网自动重连；
  - 通用 Webhook 内置 **SSRF 内网拦截**、重定向安全校验与 **HMAC-SHA256 签名**（`X-TeamBoard-Signature`）。

### 4. 工程底座与弱网优化
- **可插拔多数据库接缝**：`internal/store` 通过 `Store` 组合接口 + `store.Register(driver, factory)` + 方言抽象 + 分驱动内嵌迁移实现零侵入切换，默认 **SQLite**（纯 Go `modernc.org/sqlite`，WAL + 多读单写连接池），一行环境变量即可切换 **PostgreSQL**（`pgx/v5/stdlib`）。
- **弱网与移动端体验**：Go 原生 Gzip 压缩（排除 SSE）、`/assets/*` 强缓存（`immutable`）、Vue 路由懒加载（主包 ~59 kB gzip）、`AbortController` 超时 + 幂等 `GET` 自动重试、移动端底部 Tab 与抽屉适配。
- **内置自动热备份 & Linux 生产运维套件**：主进程内置 SQLite 定时在线热备份（`VACUUM INTO`，默认每 24 小时备份、自动清理 14 天前旧快照）与管理后台一键手动备份/下载；`deploy/` 开箱提供 `systemd` 加固配置、`Caddyfile`、`nginx.conf`（已适配 SSE）与完整部署手册。
- **安全与 CI/CD 门禁**：不透明 Session（SHA-256 存库、`HttpOnly; SameSite=Lax`）、bcrypt + 防计时枚举、登录滑动窗口限流（429）、成员停用即时吊销会话、审计日志；CI 集成 Gitleaks 防泄露、`govulncheck`、`-race` 竞态检测、性能回归门禁与真实 PostgreSQL 17 冒烟测试。

---

## 架构概览

```mermaid
flowchart LR
    UI["Vue 3 + Tailwind v4 SPA<br/>(embedded via //go:embed)"] -->|HTTP + Gzip / SSE| Router["Go chi/v5 HTTP API"]
    Router --> Auth["Auth / RequireAdmin / RateLimit"]
    Router --> Store["Store Seam (组合接口)"]
    Store --> SQLite["SQLite (WAL 读写分离)"]
    Store --> PG["PostgreSQL (pgx/v5)"]
    Router -->|Publish| Bus["EventBus (internal/events)"]
    Bus --> SSE["SSEBroker (实时推送)"]
    Bus --> InApp["InAppNotifier (站内通知)"]
    Bus --> WH["WebhookNotifier (SSRF+HMAC)"]
    Bus --> Auto["Automation Engine (无代码规则)"]
```

---

## 实测性能与部署规格推荐（Linux Docker 限额实测）

以下数据均在 **Linux Docker 生产容器（`APP_ENV=production` + SQLite WAL + Gzip + 审计日志 + EventBus + 桥接网络）** 下，使用独立 Go 16 并发 Keep-Alive 客户端压测 **8,000 次请求（纯读 3,000 + 80%读/20%写混合 3,000 + 纯写 2,000）** 实测获得，**全档位 0 错误、0 OOM**：

### 1. 不同配额下的部署档位对比

| 部署档位 | 适用规模 | 纯读 QPS (P50 / P99.9) | 混合读写 QPS (P50 / P99.9) | 纯写 QPS (P50 / P99.9) | 内存（空载 → 压测峰值） |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **极限最低：`0.25C / 64M`**<br/>（配 `GOMEMLIMIT=48MiB`） | 10–50 人小团队 / 树莓派 / 微型容器 | 483.9 (4.38ms / 191.0ms) | 355.6 (6.29ms / 581.6ms) | 232.6 (91.3ms / 295.1ms) | `5.4 MiB → 49.4 MiB` |
| **甜品推荐：`0.5C / 128M`**<br/>（配 `GOMEMLIMIT=96MiB`） | **50–300 人团队（性价比最高）** | **1,032.8** (3.70ms / 91.9ms) | **767.7** (4.29ms / 185.1ms) | **487.4** (11.0ms / 172.5ms) | `5.7 MiB → 49.0 MiB` |
| **标准生产：`1C / 256M`** | 300–1,000 人高频协作 / 1C VPS | **1,777.7** (4.25ms / 68.7ms) | **1,300.5** (4.70ms / 103.7ms) | **805.5** (11.7ms / 89.4ms) | `5.0 MiB → 49.2 MiB` |

### 2. 1C / 256M 完整延迟分布明细（16 并发 · 0 错误）

| 测试场景 | 请求数 | QPS | P50 | P95 | P99 | P99.9 |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| 纯读（看板 / 统计 / 空间） | 3,000 | **1,777.7** | 4.25 ms | 53.05 ms | 59.68 ms | 68.68 ms |
| 读写混合（80% 读 / 20% 写） | 3,000 | **1,300.5** | 4.70 ms | 59.39 ms | 82.92 ms | 103.71 ms |
| 纯写（50% 新建 / 50% 更新） | 2,000 | **805.5** | 11.74 ms | 56.83 ms | 73.18 ms | 89.35 ms |

- **镜像体积**：Linux 运行时镜像仅 **`44.8 MB`**（`alpine:3.21`，非 root 运行）；前端首屏主包仅 **`~59.6 kB`（Gzip）**。
- **CI 性能门禁**：每次提交均自动跑 `TestConcurrentMixedLoad` 回归测试（要求无锁冲突、低延迟、0 错误）。

---

## 快速部署（Linux 优先）

### 方式一：一条命令跑起多架构 Docker 镜像（GHCR，最快）

官方 Release 同步发布 `linux/amd64` 与 `linux/arm64` 多架构镜像，无需拉源码即可启动：

```bash
docker run -d --name teamboard --restart unless-stopped \
  -p 8000:8000 \
  -v teamboard_data:/app/data \
  -v teamboard_backups:/app/backups \
  -e APP_ENV=production \
  -e COOKIE_SECURE=false \
  -e SECRET_KEY="$(openssl rand -hex 32)" \
  ghcr.io/fan-67/teamboard:latest
```

> 生产环境挂 HTTPS 反代（Caddy/Nginx）时请去掉 `-e COOKIE_SECURE=false`（默认启用 `Secure` Cookie）。
> 想快速体验带完整演示数据的看板，可在首次空库时运行一次性初始化命令：
> ```bash
> docker exec teamboard teamboard seed-demo
> ```
> （仅用于本地体验；若数据库已有用户，命令会自动安全跳过。）

### 方式二：下载 Release 单二进制

从 [Releases](../../releases) 下载对应平台产物（`linux-amd64` / `linux-arm64` / `darwin-arm64` / `windows-amd64`）并校验 `SHA256SUMS.txt`：

```bash
VERSION=v0.3.2
chmod +x "teamboard-${VERSION}-linux-amd64"
# 生产环境请配置强随机 SECRET_KEY（>=32 字符）
APP_ENV=production SECRET_KEY="$(openssl rand -hex 32)" "./teamboard-${VERSION}-linux-amd64" serve
```

启动后浏览器访问 `http://<你的服务器>:8000`，将自动进入 **`/setup` 初始化向导** 创建首个系统管理员。

### 方式三：Linux Docker Compose（SQLite / PostgreSQL 17）

```bash
# 1. SQLite 模式（单容器开箱即用）
SECRET_KEY="$(openssl rand -hex 32)" docker compose -f deploy/docker-compose.yml up -d --build

# 2. PostgreSQL 17 模式
DB_DRIVER=postgres \
DATABASE_URL="postgres://teamboard:your-strong-pass@postgres:5432/teamboard?sslmode=disable" \
POSTGRES_PASSWORD="your-strong-pass" \
SECRET_KEY="$(openssl rand -hex 32)" \
docker compose -f deploy/docker-compose.yml --profile postgres up -d --build
```

> 完整 Linux 生产部署（`systemd` 安全加固、Caddy 自动 HTTPS、Nginx SSE 反代与 SQLite/PG 灾难恢复）见 [deploy/DEPLOYMENT.md](deploy/DEPLOYMENT.md)。

### 方式四：源码构建与运维命令

```bash
# 构建前端并编译 Go 单二进制
npm --prefix frontend ci && npm --prefix frontend run build
cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/teamboard ./cmd/server

# （可选）本地体验一键灌入演示数据（空库生效，不覆盖已有数据）
./bin/teamboard seed-demo

# SQLite 在线热备份（VACUUM INTO，无需停服）
./bin/teamboard backup backups/teamboard-$(date +%F).db
```

---

## 目录结构

```text
teamboard/
├── backend/
│   ├── cmd/server/main.go        # 入口（serve / init / backup / seed-demo / version）
│   └── internal/
│       ├── config/               # 环境变量与生产强校验
│       ├── store/                # 多数据库接缝 + SQLite/PG 实现 + 内嵌迁移 (001~004)
│       ├── auth/                 # bcrypt、限流、Session 与 RequireAdmin/RBAC 中间件
│       ├── events/               # 领域事件总线 EventBus + SSEBroker
│       ├── notify/               # 可插拔 Notifier 接缝（站内通知 + SSRF/HMAC Webhook）
│       ├── automation/           # 声明式无代码自动化规则引擎
│       ├── httpapi/              # chi 路由、业务 API、首次初始化与 Markdown/CSV 导出
│       └── web/                  # embed.FS 托管前端静态产物
├── frontend/                     # Vite + Vue 3 + Tailwind v4 SPA（工作台 + 独立管理后台）
├── deploy/                       # Dockerfile、docker-compose.yml（含 PG17 profile）
└── .github/workflows/            # CI 门禁（安全/竞态/压测/PG17）与多平台 Release
```

---

## Roadmap（v0.4.0 规划）

- [x] ~~统一通知渠道抽象层（SMTP 邮件 + OneBot v11 QQ + QQ 官方 + 飞书/钉钉/企微）~~（已在 `v0.3.0` 完成）
- [x] ~~任务/审批轻量附件上传、在线 Markdown 编辑与 DOCX/XLSX/PDF 懒加载预览~~（已在 `v0.3.0` 完成）
- [x] ~~三层团队日历、When2meet 开会时间投票与 `.ics` 日历订阅~~（已在 `v0.3.0` 完成）
- [ ] 全局全文搜索增强与移动端 PWA 离线缓存
- [ ] 周期性重复任务与审批自定义表单拖拽设计器

---

## 开源协议与社区文档

- 协议：**[GNU Affero General Public License v3.0 (AGPL-3.0)](LICENSE)**
- 贡献指南：[CONTRIBUTING.md](CONTRIBUTING.md)
- 安全策略：[SECURITY.md](SECURITY.md)
- 更新日志：[CHANGELOG.md](CHANGELOG.md)
