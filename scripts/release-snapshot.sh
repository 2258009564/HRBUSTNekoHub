#!/usr/bin/env bash
# Snapshot the current backend image, static sites and database before a deploy.
set -euo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
die() { log "ERROR: $*" >&2; exit 1; }

DEPLOY_DIR="${DEPLOY_DIR:-/opt/hrbust-nekohub}"
BACKUP_DIR="${BACKUP_DIR:-$DEPLOY_DIR/backups}"
SNAPSHOT_DIR="${SNAPSHOT_DIR:-$DEPLOY_DIR/snapshots}"
WEB_SITE_DIR="${WEB_SITE_DIR:-/opt/1panel/www/sites/hrbustnekohub.vodyanitsa.top/index}"
ADMIN_SITE_DIR="${ADMIN_SITE_DIR:-/opt/1panel/www/sites/hrbustnekohubadmin.fiacloud.top/index}"

TS="$(date '+%Y%m%d-%H%M%S')"
mkdir -p "$SNAPSHOT_DIR/backend" "$SNAPSHOT_DIR/static"
chmod 700 "$SNAPSHOT_DIR"

IMAGE_ID="$(docker inspect -f '{{.Image}}' nekohub-backend 2>/dev/null || true)"
[ -n "$IMAGE_ID" ] || die "backend container not found"

ROLLBACK_TAG="hrbust-nekohub-backend:rollback-$TS"
log "tagging $IMAGE_ID as $ROLLBACK_TAG"
docker tag "$IMAGE_ID" "$ROLLBACK_TAG"

if [ "${SNAPSHOT_SAVE_IMAGE:-0}" = "1" ]; then
  log "saving image to $SNAPSHOT_DIR/backend/backend-$TS.tar.gz"
  docker save "$ROLLBACK_TAG" | gzip -6 >"$SNAPSHOT_DIR/backend/backend-$TS.tar.gz"
  chmod 600 "$SNAPSHOT_DIR/backend/backend-$TS.tar.gz"
  ls -1t "$SNAPSHOT_DIR/backend"/backend-*.tar.gz 2>/dev/null | tail -n +3 | xargs -r rm -f
fi

snapshot_static() {
  local site="$1" name="$2" src="$site/dist"
  [ -d "$src" ] || { log "WARN: $src not found"; return 0; }
  log "archiving $src"
  tar czf "$SNAPSHOT_DIR/static/$name-$TS.tar.gz" -C "$site" dist
  chmod 600 "$SNAPSHOT_DIR/static/$name-$TS.tar.gz"
  ls -1t "$SNAPSHOT_DIR/static/$name"-*.tar.gz 2>/dev/null | tail -n +4 | xargs -r rm -f
}
snapshot_static "$WEB_SITE_DIR" web
snapshot_static "$ADMIN_SITE_DIR" admin

log "creating pre-release database backup"
bash "$(dirname "$0")/backup-db.sh"

cat >"$SNAPSHOT_DIR/release-$TS.json" <<EOF
{"ts":"$TS","image_id":"$IMAGE_ID","rollback_tag":"$ROLLBACK_TAG","web":"$WEB_SITE_DIR","admin":"$ADMIN_SITE_DIR"}
EOF
chmod 600 "$SNAPSHOT_DIR/release-$TS.json"
log "snapshot ready: $SNAPSHOT_DIR/release-$TS.json"
