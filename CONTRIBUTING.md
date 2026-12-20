# 贡献指南（Contributing to TeamBoard）

欢迎为 **TeamBoard** 贡献代码、文档、Bug 反馈或功能建议！

---

## 本地开发环境

### 前置要求
- **Go** `1.25+`（纯 Go，无需 CGO / gcc）
- **Node.js** `22+` / `npm` `10+`
- （可选）**PostgreSQL 17** 或 Docker（用于双数据库回归测试）

### 启动开发服务

```bash
# 1. 启动后端（默认 SQLite：backend/data/teamboard.db）
cd backend
go run ./cmd/server serve

# 2. 另开终端启动前端（Vite 热更新代理 /api -> 127.0.0.1:8000）
cd frontend
npm ci
npm run dev
```

首次访问 `http://localhost:5173` 将自动进入 `/setup` 初始化向导创建管理员账号。

---

## 架构约定与扩展接缝

提交代码前请遵循以下核心边界，保持模块低耦合与跨数据库兼容：

1. **存储层接缝（`backend/internal/store/`）**
   - 业务 Handler 严禁直接写 SQL，所有持久化必须通过 `store.Store` 组合接口。
   - 新增表结构或字段时，**必须同时提供 SQLite 与 PostgreSQL 两份编号一致的迁移文件**（`internal/store/migrations/{sqlite,postgres}/00N_*.sql`）。
   - 注意 SQLite 限制：`ALTER TABLE ... ADD COLUMN` 带非空默认值时不要附加 `REFERENCES` 外键约束。
2. **事件与通知接缝（`internal/events/` & `internal/notify/`）**
   - 业务状态变更统一通过 `EventBus.Publish` 发出领域事件；SSE、站内通知、Webhook、无代码自动化规则均以独立订阅者挂载。
   - 新增外部通知渠道（如飞书、钉钉、企微、邮件）请实现 `notify.Notifier` 接口，并复用 SSRF 防护校验。
3. **权限边界（`internal/auth/`）**
   - 管理后台路由（`/api/admin/*`、模板/自动化/Webhook/审计/成员/空间写操作）统一使用 `auth.RequireAdmin`。
   - 前台工作台路由统一位于 `RequireAuth` + `RequireActive` 分组下。
4. **前端约定（`frontend/src/`）**
   - 统一样式变量定义在 `src/styles/main.css`（`--tb-*`），同时兼顾亮/暗色与移动端适配。
   - 新增页面路由请在 `src/router/index.js` 使用 `() => import(...)` 懒加载。

---

## 提交与 Pull Request 流程

1. Fork 本仓库并从 `main` 切出特性分支（如 `feat/feishu-notifier` 或 `fix/kanban-drag`）。
2. Commit 信息建议使用 [Conventional Commits](https://www.conventionalcommits.org/)（`feat:` / `fix:` / `docs:` / `refactor:` / `chore:`）。
3. 提交 PR 前请在本地通过以下检查（与 GitHub Actions CI 对齐）：

```bash
# 前端构建与依赖审计
npm --prefix frontend run build
npm --prefix frontend audit --omit=dev --audit-level=high

# 后端格式、静态检查与全量测试
cd backend
gofmt -l .
go vet ./...
go test -count=1 ./...
```

---

## 开源协议

向本项目提交的任何贡献均视为同意按项目根目录的 **[GNU AGPL-3.0](LICENSE)** 协议发布。
