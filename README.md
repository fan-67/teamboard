# TeamBoard

**English** | [简体中文](README.zh-CN.md)

A lightweight, single-binary, Linux-first, multi-database open-source team collaboration, task management, enterprise approval workflow, and scheduling platform (**Go `chi/v5` + Vue 3 + Tailwind v4 + `vue-i18n` + SQLite / PostgreSQL**).

> **~20 MB single binary** · **44.8 MB Linux Docker image** · **~16 MiB RAM footprint** · **Zero external runtime dependencies (`CGO_ENABLED=0`)**

---

## Screenshots

### Workspace Today & Pending Actions (System-Follow Light & Dark Themes, EN / 中文)
![Workspace](docs/screenshots/dashboard-dark.png)

### Lead Project Progress, Milestones & Member Completion
![Project Progress](docs/screenshots/progress-dark.png)

### Dedicated Admin Console Overview & Review Policy
![Admin Console](docs/screenshots/admin-overview-dark.png)

### Enterprise Approval Templates & Fixed Chains
![Approval Templates](docs/screenshots/admin-templates-dark.png)

---

## Key Features

### 1. Action-First Workspace & Task Collaboration
- **Today / Inbox Home**: Actionable workspace entry with inline quick approve/reject, personal active tasks with one-click completion, and compact quick-launch flows.
- **List-First Tasks + Drag-and-Drop Kanban**: Linear-style scannable task list by default (`All` / `Assigned to me` scope, inline status toggle), with an optional HTML5 drag-and-drop Kanban view, tags, subtasks checklist, comments, and Markdown descriptions.
- **Multi-Project Spaces**: Zero-friction single-space default (space switcher stays hidden until multiple spaces exist), scaling cleanly to isolated department or project spaces.
- **Reports & Exports**: One-click Markdown weekly reports and UTF-8 BOM CSV exports with OWASP CSV formula injection protection.

### 2. Login Portal Branching, Dual Console & Enterprise Approvals
- **Direct Portal Branching at Login**: Switch between **Workspace** and **Admin Console** right on `/login` so admins/instructors land straight in `/admin/overview` while members enter their daily workspace directly.
- **First-Run Setup Wizard (`/setup`)**: No hardcoded default weak passwords. Fresh deployments launch a 2-step setup wizard to configure the initial admin account, workspace name, and starter members.
- **Tamper-Proof Approval Chains**: Admins configure per-template **Fixed Chains (`fixed`)** enforced strictly server-side or **Custom Chains (`custom`)** (1–5 sequential steps) with CC recipients, anti-self-approval guardrails, disabled-approver checks, and admin deadlock recovery.

### 3. Unified Notification Channels, Attachments & Team Calendar
- **Pluggable Multi-Channel Notifications (`/admin/channels`)**: Zero-dependency Go providers for **SMTP Email** (STARTTLS/SSL + CRLF guard), **OneBot v11 QQ**, **QQ Official OpenAPI**, **Feishu**, **DingTalk**, and **WeCom**, plus SSRF-safe HMAC-SHA256 Webhooks.
- **Lightweight Attachments & Lazy Document Preview**: Authenticated local file storage with strict extension allowlist, online `.md`/`.txt` editing with live Markdown preview, native image/PDF preview, and lazy-loaded browser preview for `.docx`, `.xlsx`, and `.csv`.
- **Team Calendar & Meeting Time Polls (`/calendar`)**: Unified month grid combining team events, task due dates, and approved leave flows, built-in When2meet-style availability heatmap polls with one-click finalize, and HMAC-signed RFC 5545 `.ics` calendar feeds.
- **No-Code Automation & Realtime Sync**: Declarative `Trigger → Condition (AND) → Action` automation engine with loop guard and execution logs, plus native SSE (`GET /api/events`) realtime updates.

### 4. Production-Ready Linux Engineering
- **Pluggable Storage Seam (`internal/store`)**: Default pure-Go **SQLite** (WAL mode, zero CGO) or one-env-var switch to **PostgreSQL 17** (`pgx/v5/stdlib`) via synchronized migrations.
- **Built-in Hot Backups & Linux Ops**: Scheduled SQLite `VACUUM INTO` online hot backups with retention rotation, Admin Backup Panel, hardened `systemd` unit, Caddy & Nginx (SSE-ready) configs, and bilingual UI (`en-US` / `zh-CN`).

---

## Constrained Linux Docker Benchmarks

Measured inside Linux Docker containers (`APP_ENV=production`, SQLite WAL, 16-worker HTTP Keep-Alive client over Docker bridge, 8,000 requests per tier, **0 errors / 0 OOM**):

| Tier | Recommended For | Read-Only QPS (P50 / P99.9) | Mixed 70R/30W QPS (P50 / P99.9) | Pure-Write QPS (P50 / P99.9) | RAM (Idle → Peak) |
| :--- | :--- | :---: | :---: | :---: | :---: |
| **Minimum: `0.25C / 64M`** (`GOMEMLIMIT=48MiB`) | 10–50 users / Raspberry Pi / micro container | 483.9 (4.38ms / 191.0ms) | 355.6 (6.29ms / 581.6ms) | 232.6 (91.3ms / 295.1ms) | `5.4 → 49.4 MiB` |
| **Sweet Spot: `0.5C / 128M`** (`GOMEMLIMIT=96MiB`) | **50–300 users (Best ROI)** | **1,032.8** (3.70ms / 91.9ms) | **767.7** (4.87ms / 225.8ms) | **487.4** (19.6ms / 106.0ms) | `5.7 → 49.0 MiB` |
| **Standard: `1C / 256M`** | 300–1,000+ users / high burst | 1,777.7 (4.25ms / 68.7ms) | 1,300.5 (4.70ms / 103.7ms) | 805.5 (11.74ms / 89.4ms) | `5.0 → 49.2 MiB` |

---

## Quick Start

### Option 1: 1-Line Multi-Arch Docker (GHCR, Fastest)

Multi-arch images (`linux/amd64` + `linux/arm64`) are automatically published on every release:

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

> Remove `-e COOKIE_SECURE=false` when serving behind HTTPS (Caddy/Nginx).
> To evaluate with pre-populated sample data on a fresh database (strict no-op if users already exist):
> ```bash
> docker exec teamboard teamboard seed-demo
> ```

### Option 2: Prebuilt Single Binary

Download from [Releases](../../releases) (`linux-amd64`, `linux-arm64`, `darwin-arm64`, `windows-amd64`):

```bash
VERSION=v0.3.3
chmod +x "teamboard-${VERSION}-linux-amd64"
APP_ENV=production SECRET_KEY="$(openssl rand -hex 32)" "./teamboard-${VERSION}-linux-amd64" serve
```

Open `http://<your-server>:8000` to complete the `/setup` first-run wizard.

### Option 3: Docker Compose (SQLite or PostgreSQL 17)

```bash
# SQLite (default)
SECRET_KEY="$(openssl rand -hex 32)" docker compose -f deploy/docker-compose.yml up -d --build

# PostgreSQL 17
DB_DRIVER=postgres \
DATABASE_URL="postgres://teamboard:your-strong-pass@postgres:5432/teamboard?sslmode=disable" \
POSTGRES_PASSWORD="your-strong-pass" \
SECRET_KEY="$(openssl rand -hex 32)" \
docker compose -f deploy/docker-compose.yml --profile postgres up -d --build
```

Full Linux production deployment (`systemd`, Caddy, Nginx SSE, disaster recovery) is documented in [deploy/DEPLOYMENT.md](deploy/DEPLOYMENT.md).

---

## Roadmap

- [x] Unified notification channel abstraction (SMTP + OneBot v11 QQ + QQ Official + Feishu / DingTalk / WeCom)
- [x] Lightweight task/flow attachments, online Markdown editing & lazy-loaded DOCX/XLSX/PDF preview
- [x] Team Calendar, When2meet meeting time polls & `.ics` feed subscription
- [x] Full `en-US` / `zh-CN` localization (`vue-i18n`) & action-first workspace UX
- [ ] Enhanced global full-text search & mobile PWA offline shell
- [ ] Recurring tasks & drag-and-drop approval form builder

---

## License & Community

- License: **[GNU Affero General Public License v3.0 (AGPL-3.0)](LICENSE)**
- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md)
- Security Policy: [SECURITY.md](SECURITY.md)
- Chinese Documentation: [README.zh-CN.md](README.zh-CN.md)
