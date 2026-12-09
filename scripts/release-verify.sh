#!/usr/bin/env bash
# Verify a release end to end: health, readiness, version, static sites, DB rows,
# container health and backup freshness.
set -euo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
FAILED=0
check() {
  local name="$1"
  shift
  if "$@"; then
    log "PASS  $name"
  else
    log "FAIL  $name"
    FAILED=1
  fi
}

DEPLOY_DIR="${DEPLOY_DIR:-/opt/hrbust-nekohub}"
BACKUP_DIR="${BACKUP_DIR:-$DEPLOY_DIR/backups}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:18086}"
WEB_URL="${WEB_URL:-https://hrbustnekohub.vodyanitsa.top/}"
ADMIN_URL="${ADMIN_URL:-https://hrbustnekohubadmin.fiacloud.top/}"
ENV_FILE="${ENV_FILE:-$DEPLOY_DIR/.env}"
POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-nekohub-postgres}"

read_env() {
  [ -f "$ENV_FILE" ] || return 0
  awk -F= -v key="$1" '$1 == key { sub(/^[^=]*=/, ""); print; exit }' "$ENV_FILE" | tr -d '\r'
}
POSTGRES_USER="${POSTGRES_USER:-$(read_env POSTGRES_USER)}"
POSTGRES_USER="${POSTGRES_USER:-nekohub}"
POSTGRES_DB="${POSTGRES_DB:-$(read_env POSTGRES_DB)}"
POSTGRES_DB="${POSTGRES_DB:-nekohub}"

container_status() {
  docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' nekohub-backend 2>/dev/null || echo missing
}

check "backend health" curl -fsS -m 5 "$HEALTH_URL/api/health"
check "backend ready" curl -fsS -m 5 "$HEALTH_URL/api/ready"
check "backend version" curl -fsS -m 5 "$HEALTH_URL/api/version"
check "web index" curl -fsS -m 10 -o /dev/null "$WEB_URL"
check "admin index" curl -fsS -m 10 -o /dev/null "$ADMIN_URL"
check "container healthy" test "$(container_status)" = healthy

check "database query" docker exec -u postgres "$POSTGRES_CONTAINER" \
  psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atc "SELECT COUNT(*) FROM users" >/dev/null

LATEST_BACKUP="$(find "$BACKUP_DIR" -maxdepth 1 -name 'nekohub-*.dump.enc' -printf '%T@ %p\n' 2>/dev/null | sort -n | tail -n 1 | cut -d' ' -f2-)"
if [ -n "$LATEST_BACKUP" ]; then
  AGE_H="$(( ( $(date +%s) - $(stat -c %Y "$LATEST_BACKUP") ) / 3600 ))"
  log "latest backup: $LATEST_BACKUP (${AGE_H}h old)"
  [ "$AGE_H" -le 8 ] || { log "FAIL  backup freshness (${AGE_H}h > 8h)"; FAILED=1; }
else
  log "FAIL  backup freshness (no local backup)"
  FAILED=1
fi

if [ "$FAILED" -ne 0 ]; then
  log "release verification FAILED"
  exit 1
fi
log "release verification passed"
