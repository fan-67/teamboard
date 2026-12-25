# Contributing to TeamBoard

Thank you for your interest in contributing to **TeamBoard**! Code, documentation, bug reports, and feature ideas are all welcome.

---

## Local Development Setup

### Prerequisites
- **Go** `1.25+` (pure Go, `CGO_ENABLED=0`, no gcc required)
- **Node.js** `22+` / **npm** `10+`
- *(Optional)* **PostgreSQL 17** or Docker for dual-database regression testing

### Running Locally

```bash
# 1. Start the Go backend (default SQLite at backend/data/teamboard.db)
cd backend
go run ./cmd/server serve

# 2. In another terminal, start the Vite dev server (proxies /api -> 127.0.0.1:8000)
cd frontend
npm ci
npm run dev
```

Visit `http://localhost:5173` on a fresh database to complete the `/setup` first-run initialization wizard.

---

## Architecture Conventions & Extension Seams

Please respect the following boundaries so the codebase stays modular and database-portable:

1. **Storage Seam (`backend/internal/store/`)**
   - HTTP handlers must never execute raw SQL; all persistence goes through the composed `store.Store` interface.
   - Schema changes **must provide matching migrations for both SQLite and PostgreSQL** (`internal/store/migrations/{sqlite,postgres}/00N_*.sql`).
   - SQLite gotcha: never combine `ALTER TABLE ... ADD COLUMN ... DEFAULT <non-null>` with an inline `REFERENCES` constraint.
2. **Events & Notifications (`internal/events/` & `internal/notify/`)**
   - Publish domain state transitions through `EventBus.Publish`; SSE, in-app notifications, Webhooks, notification channels, and no-code automations subscribe independently.
   - New outbound channels should implement `notify.ChannelProvider` and reuse SSRF protection.
3. **Authorization Boundaries (`internal/auth/`)**
   - Admin routes (`/api/admin/*` and write operations on templates, automations, channels, webhooks, audit logs, members, and projects) must use `auth.RequireAdmin`.
   - Workspace routes stay under `RequireAuth` + `RequireActive`.
4. **Frontend Conventions (`frontend/src/`)**
   - Use theme tokens from `src/styles/main.css` (`--tb-*`) to preserve light/dark themes and mobile responsiveness.
   - Keep route components lazy-loaded (`() => import(...)`) in `src/router/index.js`.
   - Add all UI copy to both `en` and `zh` in `src/i18n/locales/{core,workspace,admin}.js`.

---

## Pull Request Checklist

1. Fork the repository and create a feature branch from `main` (e.g. `feat/slack-channel` or `fix/list-toggle`).
2. Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `refactor:`, `chore:`).
3. Run the local verification checks before opening a PR (build frontend **before** running Go tests so embedded assets are fresh):

```bash
# Frontend dependency audit & production build
npm --prefix frontend audit --omit=dev --audit-level=high
npm --prefix frontend run build

# Backend formatting, static checks, and race-enabled tests
cd backend
gofmt -l .
go vet ./...
go test -race -count=1 ./...
```
