# Changelog

All notable changes to **TeamBoard** are documented in this file.

## [v0.3.3] - 2026-12-26

### Added
- **Self-Upgrade CLI (`teamboard upgrade`)**: Zero-dependency GitHub Release updater with automatic `GOOS/GOARCH` asset matching, mandatory `SHA256SUMS.txt` checksum verification, automatic pre-upgrade SQLite hot backup, and atomic binary swap (`--check`, `--dry-run`, `--version`, `--force`, `--no-backup`).
- **Diagnostics & Safe Backup Restore CLI**:
  - `teamboard doctor`: Live system health check covering DB connectivity, production mode, `SECRET_KEY` strength, `COOKIE_SECURE`, backup policy, upload directory writability, and storage usage.
  - `teamboard restore <snapshot.db>`: Verifies SQLite magic header, `PRAGMA integrity_check = ok`, and schema before saving a `.pre-restore-*.db` safety copy and atomically replacing the database.
- **Admin System Health & Runtime Logs Panel (`/admin/overview`)**:
  - Added admin-only `GET /api/admin/system` and `POST /api/admin/system/check-update` endpoints (with `UPDATE_CHECK_ENABLED=false` offline opt-out).
  - Displays cached/on-demand update status with 1-click copy for `teamboard upgrade`, uptime/memory/SSE/storage metrics, 6 security baseline badges, and a collapsible in-memory ring buffer viewer of recent `WARN`/`ERROR` logs with automatic secret redaction.
- **Linux 1-Line Installer & Upgrade Scripts**: Added `deploy/install.sh` (SHA-256 verified single-binary + hardened `systemd` setup), `deploy/upgrade.sh` (auto-detects `systemd` vs Docker Compose), `uploads` persistence in `deploy/teamboard.service` and `deploy/docker-compose.yml`, plus optional Watchtower `--profile autoupdate`.

## [v0.3.2] - 2026-12-25

### Added
- **Full `en-US` / `zh-CN` Localization (`vue-i18n`)**: Complete bilingual UI across Workspace, Admin Console, Auth, and Setup views, backed by `npm run check:i18n` (1:1 key parity + `@intlify/message-compiler` syntax validation in CI) and English-default repository docs (`README.md`, `CONTRIBUTING.md`, `SECURITY.md`, with `README.zh-CN.md`).
- **3-Role Workspace & Lightweight Task Review Workflow**:
  - 4-state task flow (`todo` → `doing` → `review` → `done`) with configurable `task_review_required` toggle in Admin Console (`GET /api/settings`, `PUT /api/admin/settings`).
  - Atomic compare-and-swap review transitions (`POST /api/tasks/{id}/submit-review`, `POST /api/tasks/{id}/review`) preventing double-review races, plus cross-project milestone validation and full PostgreSQL 17 smoke test coverage.
- **Milestones & Zero-Dependency Progress Dashboard (`/progress` & `/admin/overview`)**:
  - Milestones CRUD (`GET/POST/PUT/DELETE /api/milestones`) and `GET /api/stats/progress` analytics powering segmented project progress bars, milestone attainment cards, member completion breakdown, overdue/48h due-soon alerts, and an inline pending-review queue.
- **Automated Screenshot Workflow**: Zero-dependency Node 22+ headless Chromium CDP script (`scripts/capture-screenshots.mjs`) and `.github/workflows/screenshots.yml` (`workflow_dispatch`) backed by enriched `teamboard seed-demo` data.

### Improved
- **Portal Isolation & Flat 2-Column UX**: Login-time portal branching (`Workspace` vs `Admin Console`), strict portal isolation (dedicated `/admin/settings`, scoped `⌘K`, zero cross-console switch links), flattened pure left-right shell layout with fixed bottom-left account/settings footer, action-first Today home, and list-first Tasks view (`All` / `Assigned to me`).
- **Thin `internal/service` Layer & Flow-Task Unlocking**: Extracted task/role/analytics business logic into `backend/internal/service/` and lifted the legacy `source == "flow"` hard edit/delete lock on flow-derived tasks.

### Fixed
- Escaped `@` characters in `frontend/src/i18n/locales/admin.js` that caused `vue-i18n` linked-message parse errors when opening the Edit/Add/Reset drawers in `/admin/members`.

## [v0.3.1] - 2026-12-21

### Security
- **Zero-Vulnerability Spreadsheet Preview**: Replaced `xlsx` (affected by high-severity Prototype Pollution & ReDoS advisories GHSA-4r6h-8v6p-xvw6 / GHSA-5pgg-2g8v-p4x9) with `read-excel-file/browser` (0 vulnerabilities, ~7x smaller lazy chunk: 21 kB vs 143 kB gzip) and a built-in zero-dependency RFC 4180 CSV parser.

## [v0.3.0] - 2026-12-21

### Added
- **Unified Notification Channel Abstraction (`/admin/channels`)**: Pluggable `ChannelProvider` architecture with 6 zero-dependency Go stdlib providers: **SMTP Email** (STARTTLS/SSL + CRLF injection guard), **QQ Bot (OneBot v11)**, **QQ Official OpenAPI**, **Feishu**, **DingTalk**, and **WeCom** (SSRF-protected, secret masking/preservation, per-channel event filters, and 1-click test delivery).
- **Lightweight Attachments & Document Preview**:
  - Authenticated local disk storage (`UPLOAD_DIR`, `MAX_UPLOAD_MB`) with strict extension allowlist, `crypto/rand` filenames, and path-traversal protection for tasks and approval flows.
  - Safe Markdown rendering (`marked` + `DOMPurify`) in task descriptions/comments and **online editing + live preview** for `.md` / `.txt` attachments.
  - Lazy-loaded sidebar preview for **DOCX (`docx-preview`)**, **XLSX/CSV (`xlsx` multi-sheet)**, **PDF**, and **Images** with zero main-bundle bloat (~60 kB gzip entry).
- **Team Calendar, Meeting Time Poll & `.ics` Subscription (`/calendar`)**:
  - 3-layer monthly calendar unifying task due dates, team events/meetings/milestones, and approved leave requests.
  - Lightweight When2meet-style **Meeting Time Polls** with vote-ratio heatmap bars, best-slot highlighting, and 1-click "Finalize into Meeting" (with notification dispatch).
  - Standard RFC 5545 **`.ics` calendar subscription feed** (`/api/calendar/feed.ics`) protected by per-user HMAC-SHA256 tokens for native iOS, Android, macOS, and Outlook calendar sync.

### Improved
- **Multi-Arch Docker Build Speed**: Upgraded `deploy/Dockerfile` to `FROM --platform=$BUILDPLATFORM` with native Go cross-compilation (`GOOS=$TARGETOS GOARCH=$TARGETARCH`), eliminating QEMU emulation overhead for `linux/arm64` releases.

## [v0.2.3] - 2026-12-21

### Added
- **Multi-Arch GHCR Container Publishing**: Release workflow now builds and pushes `linux/amd64` and `linux/arm64` images to `ghcr.io/fan-67/teamboard:latest` and version tags for 1-line `docker run` deployment.
- **One-Command Demo Seeding (`teamboard seed-demo`)**: Idempotent CLI command to populate a fresh database with sample spaces, roles, tasks, subtasks, comments, approval flows, and an automation rule (strict no-op if users already exist).
- **Bilingual Documentation**: Added `README.en.md` and top-level language switcher.

## [v0.2.2] - 2026-12-21

### Fixed
- **Version Single-Source Alignment**: Converted backend `Version` to a build-time `-ldflags`-injectable `var`, wired automatic Git tag injection in `release.yml` and `deploy/Dockerfile`, and updated `AppShell` / `AdminShell` to display the live runtime version from `/api/setup/status` (eliminating hardcoded `v0.2` badges and stale doc links).
- **CSV Formula Injection Protection**: Neutralized exported CSV cells starting with `=`, `+`, `-`, `@`, `\t`, or `\r` in `GET /api/export/csv` per OWASP CSV Injection guidelines.
- **Disabled Approver Edge Cases**:
  - Rejected creating new approval flows assigned to already-disabled users (`422` / `400`) to prevent dead-on-arrival flows.
  - Added System Admin fallback override (both API and store transaction level, tagged `[管理员代处理]`) when a flow's current approver is disabled mid-flight, preventing permanent approval deadlocks while keeping active-approver flows strictly protected (`403`).

### Verified
- Passed 13-case Linux Docker (`0.5C / 128M`, `APP_ENV=production`) Behavioral Stress & Edge-Case Chaos Suite covering 10x `/api/setup/init` race, 20x concurrent approve/reject race, immediate session invalidation on disable, RBAC & fixed-chain anti-tamper, automation loop-bomb guard, SSRF & backup path-traversal defense, CSV injection defense, disabled-approver deadlock recovery, and 60 concurrent SSE + 80 writes + 3 simultaneous `VACUUM INTO` hot backups (0 errors, 4,800/4,800 SSE events delivered).

## [v0.2.1] - 2026-12-20

### Added
- **Built-in Automatic SQLite Hot Backup & Rotation**: Scheduled background `VACUUM INTO` hot backups (`BACKUP_ENABLED`, `BACKUP_INTERVAL_HOURS`, `BACKUP_RETAIN_DAYS`, `BACKUP_DIR`) with automatic pruning of expired snapshots.
- **Admin Backup Panel**: One-click manual hot backup, snapshot listing, download, and deletion inside `/admin/overview` (with strict path-traversal protection and audit logging).
- **Linux Production Ops Suite**: Added hardened `deploy/teamboard.service` (`systemd`), `deploy/Caddyfile.example`, `deploy/nginx.conf.example` (SSE-ready `proxy_buffering off`), and `deploy/DEPLOYMENT.md`.
- **Open-Source Governance**: Added official GNU **AGPL-3.0** `LICENSE`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, GitHub Issue/PR templates, and UI screenshots in `docs/screenshots/`.

### Improved
- Added `.dockerignore` reducing Linux Docker build context from ~87 MB to ~8 KB.
- Made `deploy/docker-compose.yml` `.env` file optional (`required: false`) for zero-friction fresh deployments.

## [v0.2.0] - 2026-12-20

### Added
- **First-Run Setup Wizard (`/setup`)**: Eliminated hardcoded default credentials; fresh deployments guide the admin through creating a custom account, strong password, workspace name, and initial members.
- **Dual Console Architecture**: Separated end-user collaboration workspace (`/dashboard`, `/tasks`, `/flows`) from dedicated Admin Console (`/admin/*`) protected by strict `auth.RequireAdmin` RBAC.
- **Multi-Project Spaces**: Independent project workspaces with a zero-friction default space.
- **Task Collaboration**: Inline editing in slide drawer, tags, subtask checklists with progress sync, and task comments.
- **Enterprise Approval Workflows**: Multi-level sequential approval steps, CC (`抄送给我`), admin flow template management (`/admin/templates`), server-enforced fixed approval chains, mandatory CC recipients, and anti-self-approval guardrails.
- **No-Code Automation Engine (`/admin/automations`)**: Declarative `Trigger → Condition → Action` rules with loop guard, preset templates, test runner, and execution logs.
- **Realtime & Notifications**: Native SSE (`GET /api/events`), in-app notification bell, and SSRF-safe HMAC-SHA256 generic Webhooks (`/admin/webhooks`).
- **One-Click Exports**: Markdown weekly report preview/copy/download and UTF-8 BOM CSV task export.
- **Weak-Network & Mobile Optimizations**: Go Gzip compression (excluding SSE), `immutable` hashed asset caching, Vue route lazy loading, `AbortController` timeouts + idempotent `GET` retries, optimistic Kanban/subtask updates, and mobile bottom-tab / swipe-Kanban UX.

## [v0.1.0] - 2026-12-20

### Added
- Initial pure-Go (`chi/v5`, `CGO_ENABLED=0`) + Vue 3 single-binary architecture with pluggable multi-database seam (SQLite WAL read/write pool split & PostgreSQL `pgx/v5`).
- Full CI/CD pipeline: Gitleaks secret scan, `npm audit`, `gofmt`/`go vet`/`go test -race`, performance regression gate, `govulncheck`, PostgreSQL 17 smoke test, and multi-platform release automation.
