#!/usr/bin/env bash
# TeamBoard universal Linux upgrade helper (auto-detects systemd binary vs Docker Compose)
# Usage:
#   sudo bash deploy/upgrade.sh [--version v0.3.3]

set -euo pipefail

INSTALL_DIR="${INSTALL_DIR:-/opt/teamboard}"
SERVICE_NAME="${SERVICE_NAME:-teamboard}"
COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.yml}"

log() { printf '\033[1;34m[teamboard-upgrade]\033[0m %s\n' "$*"; }
die() { printf '\033[1;31m[teamboard-upgrade]\033[0m %s\n' "$*" >&2; exit 1; }

if [[ -x "${INSTALL_DIR}/teamboard" ]] && command -v systemctl >/dev/null 2>&1 && systemctl list-unit-files | grep -q "^${SERVICE_NAME}\.service"; then
  log "Detected systemd single-binary installation at ${INSTALL_DIR}/teamboard."
  cd "$INSTALL_DIR"
  "${INSTALL_DIR}/teamboard" upgrade "$@"
  log "Restarting ${SERVICE_NAME}.service..."
  systemctl restart "$SERVICE_NAME"
  sleep 2
  systemctl is-active --quiet "$SERVICE_NAME" || die "Service failed to start! Check: journalctl -u ${SERVICE_NAME} -n 50"
  log "Upgrade complete! Current version: $("${INSTALL_DIR}/teamboard" version)"
  exit 0
fi

if [[ -f "$COMPOSE_FILE" ]] && command -v docker >/dev/null 2>&1; then
  log "Detected Docker Compose deployment (${COMPOSE_FILE})."
  docker compose -f "$COMPOSE_FILE" pull
  docker compose -f "$COMPOSE_FILE" up -d
  log "Docker Compose upgrade complete."
  exit 0
fi

die "No supported systemd (${INSTALL_DIR}/teamboard) or Docker Compose (${COMPOSE_FILE}) installation detected."
