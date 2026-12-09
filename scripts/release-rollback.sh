#!/usr/bin/env bash
# Roll back the backend image and static sites to a previous snapshot.
set -euo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
die() { log "ERROR: $*" >&2; exit 1; }

TS="${1:-}"
[ -n "$TS" ] || die "usage: release-rollback.sh <snapshot-ts>"

DEPLOY_DIR="${DEPLOY_DIR:-/opt/hrbust-nekohub}"
SNAPSHOT_DIR="${SNAPSHOT_DIR:-$DEPLOY_DIR/snapshots}"
WEB_SITE_DIR="${WEB_SITE_DIR:-/opt/1panel/www/sites/hrbustnekohub.vodyanitsa.top/index}"
ADMIN_SITE_DIR="${ADMIN_SITE_DIR:-/opt/1panel/www/sites/hrbustnekohubadmin.fiacloud.top/index}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:18086}"

ROLLBACK_TAG="hrbust-nekohub-backend:rollback-$TS"
if ! docker image inspect "$ROLLBACK_TAG" >/dev/null 2>&1; then
  TAR="$SNAPSHOT_DIR/backend/backend-$TS.tar.gz"
  [ -f "$TAR" ] || die "no rollback image or archive for $TS"
  log "loading $TAR"
  gzip -dc "$TAR" | docker load
fi

log "starting backend with $ROLLBACK_TAG"
cd "$DEPLOY_DIR"
BACKEND_IMAGE="$ROLLBACK_TAG" docker compose up -d --remove-orphans

for _ in $(seq 1 60); do
  if curl -fsS -m 3 "$HEALTH_URL/api/ready" >/dev/null 2>&1; then
    log "backend ready"
    break
  fi
  sleep 1
done
curl -fsS -m 5 "$HEALTH_URL/api/ready" >/dev/null || die "backend failed to become ready after rollback"

restore_static() {
  local site="$1" name="$2" tar="$SNAPSHOT_DIR/static/$name-$TS.tar.gz"
  [ -f "$tar" ] || { log "WARN: static snapshot $tar not found"; return 0; }
  local stage="$site/.rollback-$TS"
  rm -rf "$stage"
  mkdir -p "$stage"
  tar xzf "$tar" -C "$stage"
  [ -d "$stage/dist" ] || die "invalid static snapshot $tar"
  if [ -d "$site/dist" ]; then
    rm -rf "$site/dist.failed-$TS"
    mv "$site/dist" "$site/dist.failed-$TS"
  fi
  mv "$stage/dist" "$site/dist"
  rmdir "$stage" 2>/dev/null || true
  log "restored static site $name"
}
restore_static "$WEB_SITE_DIR" web
restore_static "$ADMIN_SITE_DIR" admin

bash "$(dirname "$0")/release-verify.sh"
