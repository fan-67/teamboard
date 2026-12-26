#!/usr/bin/env bash
# TeamBoard one-line Linux installer (systemd + SHA-256 verified single binary)
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/fan-67/teamboard/main/deploy/install.sh | sudo bash
# Optional env vars:
#   VERSION=v0.3.3        Install a specific release tag (default: latest)
#   INSTALL_DIR=/opt/teamboard
#   PORT=8000
#   REPO=fan-67/teamboard

set -euo pipefail

REPO="${REPO:-fan-67/teamboard}"
INSTALL_DIR="${INSTALL_DIR:-/opt/teamboard}"
SERVICE_USER="${SERVICE_USER:-teamboard}"
PORT="${PORT:-8000}"
VERSION="${VERSION:-latest}"

log()  { printf '\033[1;34m[teamboard]\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m[teamboard]\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31m[teamboard]\033[0m %s\n' "$*" >&2; exit 1; }

[[ "$(uname -s)" == "Linux" ]] || die "This installer targets Linux (detected: $(uname -s))."
[[ "${EUID}" -eq 0 ]] || die "Please run as root (e.g. via sudo)."

for bin in curl sha256sum; do
  command -v "$bin" >/dev/null 2>&1 || die "Required tool not found: $bin"
done

case "$(uname -m)" in
  x86_64|amd64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) die "Unsupported CPU architecture: $(uname -m)" ;;
esac

if [[ "$VERSION" == "latest" ]]; then
  log "Resolving latest release from github.com/${REPO}..."
  VERSION="$(curl -fsSL -H 'Accept: application/vnd.github+json' "https://api.github.com/repos/${REPO}/releases/latest" \
    | sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
  [[ -n "$VERSION" ]] || die "Failed to resolve latest release tag."
fi

ASSET="teamboard-${VERSION}-linux-${ARCH}"
BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

log "Downloading ${ASSET} and SHA256SUMS.txt..."
curl -fsSL "${BASE_URL}/${ASSET}" -o "${TMP_DIR}/${ASSET}"
curl -fsSL "${BASE_URL}/SHA256SUMS.txt" -o "${TMP_DIR}/SHA256SUMS.txt"

log "Verifying SHA-256 checksum..."
(cd "$TMP_DIR" && grep -E "  ${ASSET}$" SHA256SUMS.txt | sha256sum -c -) || die "SHA-256 verification failed!"

if ! id -u "$SERVICE_USER" >/dev/null 2>&1; then
  log "Creating system user '${SERVICE_USER}'..."
  useradd --system --home-dir "$INSTALL_DIR" --shell /usr/sbin/nologin "$SERVICE_USER"
fi

mkdir -p "${INSTALL_DIR}/data" "${INSTALL_DIR}/backups" "${INSTALL_DIR}/uploads"

install -m 0755 "${TMP_DIR}/${ASSET}" "${INSTALL_DIR}/teamboard.new"
mv -f "${INSTALL_DIR}/teamboard.new" "${INSTALL_DIR}/teamboard"

ENV_FILE="${INSTALL_DIR}/.env"
if [[ ! -f "$ENV_FILE" ]]; then
  if command -v openssl >/dev/null 2>&1; then
    SECRET="$(openssl rand -hex 32)"
  else
    SECRET="$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')"
  fi
  log "Generating initial ${ENV_FILE}..."
  cat >"$ENV_FILE" <<EOF
APP_ENV=production
HOST=127.0.0.1
PORT=${PORT}
COOKIE_SECURE=true
SECRET_KEY=${SECRET}
DB_DRIVER=sqlite
SQLITE_DB_PATH=${INSTALL_DIR}/data/teamboard.db
BACKUP_ENABLED=true
BACKUP_DIR=${INSTALL_DIR}/backups
BACKUP_INTERVAL_HOURS=24
BACKUP_RETAIN_DAYS=14
UPLOAD_DIR=${INSTALL_DIR}/uploads
EOF
  chmod 0600 "$ENV_FILE"
else
  log "Preserving existing ${ENV_FILE}."
fi

chown -R "${SERVICE_USER}:${SERVICE_USER}" "$INSTALL_DIR"

if command -v systemctl >/dev/null 2>&1 && [[ -d /run/systemd/system ]]; then
  log "Installing systemd unit /etc/systemd/system/teamboard.service..."
  cat >/etc/systemd/system/teamboard.service <<EOF
[Unit]
Description=TeamBoard Collaboration & Approval Server
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=${SERVICE_USER}
Group=${SERVICE_USER}
WorkingDirectory=${INSTALL_DIR}
EnvironmentFile=-${ENV_FILE}
ExecStart=${INSTALL_DIR}/teamboard serve
Restart=on-failure
RestartSec=3s
LimitNOFILE=65536

NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=${INSTALL_DIR}/data ${INSTALL_DIR}/backups ${INSTALL_DIR}/uploads

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable --now teamboard
  systemctl restart teamboard
  log "Service started! Running health diagnostics..."
  su -s /bin/sh "$SERVICE_USER" -c "cd '${INSTALL_DIR}' && '${INSTALL_DIR}/teamboard' doctor" || true
else
  warn "systemd not detected; binary installed at ${INSTALL_DIR}/teamboard."
fi

log "TeamBoard ${VERSION} installed at ${INSTALL_DIR} (listening on 127.0.0.1:${PORT})."
log "Place Caddy or Nginx in front for HTTPS, or set COOKIE_SECURE=false for HTTP-only LAN testing."
log "To upgrade later: sudo ${INSTALL_DIR}/teamboard upgrade && sudo systemctl restart teamboard"
