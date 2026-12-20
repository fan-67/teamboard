# TeamBoard

轻量级、单二进制、多数据库可扩展的开源团队协作与审批工作台（**Go `chi` + Vue 3 + SQLite / PostgreSQL**）。

## 特性

- **单二进制交付**：Vue 3 前端通过 `//go:embed` 内嵌进 Go 可执行文件，零外部运行时依赖（`CGO_ENABLED=0`）。
- **可插拔多数据库抽象层**：
  - `internal/store/store.go` 定义完整 `Store` 接口与驱动注册接缝（`store.Register(driver, factory)`），未来可扩展 MySQL / MSSQL 等任意数据库而不改业务层。
  - **默认 SQLite**（`modernc.org/sqlite`，纯 Go 零 CGO，WAL 模式 + **多读单写连接池**，避免写锁争用）。
  - **内置支持 PostgreSQL**（`pgx/v5/stdlib`，通过 `DB_DRIVER=postgres` + `DATABASE_URL` 一键切换）。
- **开箱即用的安全底座**：
  - 服务端不透明 Session Token（库内仅存 SHA-256 哈希），`HttpOnly; SameSite=Lax`（生产自动 `Secure`）Cookie + Bearer 支持。
  - `last_seen_at` 5 分钟节流更新，消除只读请求的写锁放大。
  - bcrypt 密码哈希 + 防计时枚举 dummy 校验 + IP/账号滑动窗口登录限流（429）+ 首次登录强制改密 + RBAC + 审计日志。
- **核心业务**：成员管理、任务管理（看板 Kanban + 列表双视图 + 归属权限）、动态模板流程审批（事务防并发 TOCTOU + 任务双向联动）、统计看板、审计日志。
- **可选 Python 胶水层**：预留 `ai-worker/` 目录用于后续 AI 任务拆解与周报汇总，主服务不强依赖 Python。

## 快速启动

```bash
# 1. 构建前端并编译 Go 单二进制
npm --prefix frontend install
npm --prefix frontend run build
cd backend && CGO_ENABLED=0 go build -o bin/teamboard ./cmd/server

# 2. 启动（默认 SQLite：data/teamboard.db，默认管理员 admin / admin123456）
./bin/teamboard serve

# 3. 切换为 PostgreSQL（无需重编译）
DB_DRIVER=postgres DATABASE_URL=postgres://user:pass@127.0.0.1:5432/teamboard?sslmode=disable ./bin/teamboard serve

# 4. 在线热备份（SQLite）
./bin/teamboard backup backups/teamboard.db
```

## 目录结构

```text
teamboard/
├── backend/
│   ├── cmd/server/main.go        # 入口（serve / init / backup / version）
│   └── internal/
│       ├── config/               # 环境变量与生产强校验
│       ├── store/                # 多数据库抽象接缝 + SQLite/PG 实现 + 内嵌迁移
│       ├── auth/                 # bcrypt、限流、Session 与 RBAC 中间件
│       ├── httpapi/              # chi 路由与业务 API
│       └── web/                  # embed.FS 托管前端产物
├── frontend/                     # Vite + Vue 3 SPA
├── ai-worker/                    # 可选 Python AI 胶水层预留
└── deploy/                       # Dockerfile、docker-compose.yml（含 PG profile）
```
