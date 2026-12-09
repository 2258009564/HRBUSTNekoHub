#!/usr/bin/env bash
# Pre-release checks. Run on the server before a risky deploy.
set -euo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
fail() { log "FAIL: $*"; exit 1; }

DEPLOY_DIR="${DEPLOY_DIR:-/opt/hrbust-nekohub}"
BACKUP_DIR="${BACKUP_DIR:-$DEPLOY_DIR/backups}"
SNAPSHOT_DIR="${SNAPSHOT_DIR:-$DEPLOY_DIR/snapshots}"
ENV_FILE="${ENV_FILE:-$DEPLOY_DIR/.env}"
BACKUP_ENV="${BACKUP_ENV:-$DEPLOY_DIR/backup.env}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:18086}"

mkdir -p "$SNAPSHOT_DIR"
TS="$(date '+%Y%m%d-%H%M%S')"
STATE_FILE="$SNAPSHOT_DIR/release-state-$TS.txt"

{
  echo "release_preflight $TS"
  echo "deploy_dir=$DEPLOY_DIR"
  echo "image_id=$(docker inspect -f '{{.Image}}' nekohub-backend 2>/dev/null || echo unknown)"
  echo "image_tags=$(docker inspect -f '{{join .RepoTags \",\"}}' nekohub-backend 2>/dev/null || echo unknown)"
  echo "disk_avail=$(df -Pk "$DEPLOY_DIR" | awk 'NR==2 {print $4}')"
} >"$STATE_FILE"

[ -f "$ENV_FILE" ] || fail "missing $ENV_FILE"
[ -f "$BACKUP_ENV" ] || fail "missing $BACKUP_ENV"
for f in "$ENV_FILE" "$BACKUP_ENV"; do
  mode="$(stat -c '%a' "$f")"
  [ "$mode" = "600" ] || log "WARN: $f mode is $mode, expected 600"
done

AVAIL_KB="$(df -Pk "$DEPLOY_DIR" | awk 'NR==2 {print $4}')"
if [ "$AVAIL_KB" -lt 1048576 ]; then
  fail "less than 1 GiB free on $DEPLOY_DIR"
fi

LATEST_BACKUP="$(find "$BACKUP_DIR" -maxdepth 1 -name 'nekohub-*.dump.enc' -printf '%T@ %p\n' 2>/dev/null | sort -n | tail -n 1 | cut -d' ' -f2-)"
[ -n "$LATEST_BACKUP" ] || fail "no local backup found in $BACKUP_DIR"
AGE_MIN="$(( ( $(date +%s) - $(stat -c %Y "$LATEST_BACKUP") ) / 60 ))"
[ "$AGE_MIN" -le 480 ] || fail "latest backup is ${AGE_MIN}m old (expected < 8h): $LATEST_BACKUP"
log "latest backup: $LATEST_BACKUP (${AGE_MIN}m old)"

curl -fsS -m 5 "$HEALTH_URL/api/health" >/dev/null || fail "backend /api/health failed"
curl -fsS -m 5 "$HEALTH_URL/api/ready" >/dev/null || fail "backend /api/ready failed"

docker compose -f "$DEPLOY_DIR/docker-compose.yml" --project-directory "$DEPLOY_DIR" ps >/dev/null 2>&1 \
  || log "WARN: docker compose ps failed"

log "preflight passed; state written to $STATE_FILE"
