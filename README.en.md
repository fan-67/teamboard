# TeamBoard

[简体中文](README.md) | **English**

A lightweight, single-binary, Linux-first, multi-database open-source team collaboration, Kanban board, and enterprise approval workflow platform (**Go `chi/v5` + Vue 3 + Tailwind v4 + SQLite / PostgreSQL**).

> **~20 MB single binary** · **44.8 MB Linux Docker image** · **~16 MiB RAM footprint** · **Zero external runtime dependencies (`CGO_ENABLED=0`)**

---

## Screenshots

### Workspace Dashboard (System-Follow Light & Dark Themes)
![Dashboard](docs/screenshots/dashboard-dark.png)

### Dedicated Admin Console Overview
![Admin Console](docs/screenshots/admin-overview-dark.png)

### Enterprise Approval Templates & Fixed Chains
![Approval Templates](docs/screenshots/admin-templates-dark.png)

---

## Key Features

- **Multi-Project Spaces & Kanban**: Zero-friction default space with instant multi-space isolation, HTML5 drag-and-drop Kanban (optimistic updates with rollback), tags, checklists, comments, and one-click Markdown weekly reports / UTF-8 BOM CSV exports (with OWASP CSV formula injection protection).
- **Dual Console & First-Run Setup (`/setup`)**: No hardcoded default credentials. Fresh deployments launch a 2-step setup wizard. Daily collaboration lives in `/dashboard`, `/tasks`, `/flows`, while system administration is strictly isolated in `/admin/*` (`auth.RequireAdmin`).
- **Enterprise Approval Workflows**: Multi-level sequential approvals, CC recipients, server-enforced `fixed` approval chains (anti-tamper), anti-self-approval guardrails, disabled-approver checks, and admin fallback override to prevent mid-flight deadlocks.
- **No-Code Automation & Realtime**: Declarative `Trigger → Condition → Action` engine with loop guard and execution logs, native SSE (`GET /api/events`) realtime sync, in-app notifications, and SSRF-safe HMAC-SHA256 Webhooks.
- **Linux Production Ops**: Built-in scheduled SQLite `VACUUM INTO` hot backups with retention rotation, Admin Backup Panel, hardened `systemd` unit, Caddy & Nginx (SSE-ready) templates, and pluggable SQLite / PostgreSQL 17 storage seam.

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
VERSION=v0.3.0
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

## Roadmap (`v0.4.0`)

- [x] ~~Unified notification channel abstraction (SMTP Email + OneBot v11 QQ + QQ Official + Feishu / DingTalk / WeCom)~~ (shipped in `v0.3.0`)
- [x] ~~Lightweight task/flow attachments, online Markdown editing & lazy-loaded DOCX/XLSX/PDF preview~~ (shipped in `v0.3.0`)
- [x] ~~Team Calendar, When2meet meeting time polls & `.ics` feed subscription~~ (shipped in `v0.3.0`)
- [ ] Enhanced global full-text search & mobile PWA offline shell
- [ ] Recurring tasks & drag-and-drop approval form builder

---

## License & Community

- License: **[GNU Affero General Public License v3.0 (AGPL-3.0)](LICENSE)**
- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md)
- Security Policy: [SECURITY.md](SECURITY.md)
