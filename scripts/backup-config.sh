#!/usr/bin/env bash
# Encrypted archive of the deployment configuration (.env, compose, deploy assets).
set -euo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
die() { log "ERROR: $*" >&2; exit 1; }

DEPLOY_DIR="${DEPLOY_DIR:-/opt/hrbust-nekohub}"
BACKUP_DIR="${BACKUP_DIR:-$DEPLOY_DIR/backups}"
BACKUP_ENV="${BACKUP_ENV:-$DEPLOY_DIR/backup.env}"

[ -f "$BACKUP_ENV" ] || die "missing $BACKUP_ENV"
# shellcheck disable=SC1090
set -a
. "$BACKUP_ENV"
set +a
[ -n "${BACKUP_PASSPHRASE:-}" ] || die "BACKUP_PASSPHRASE is required"
if [ "${BACKUP_SKIP_UPLOAD:-0}" != "1" ]; then
  [ -n "${BACKUP_REMOTE:-}" ] || die "BACKUP_REMOTE is required"
fi

TS="${1:-$(date '+%Y%m%d-%H%M%S')}"
YEAR="$(date '+%Y')"
MONTH="$(date '+%m')"
NAME="config-$TS.tar.gz.enc"

mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"
TMP_FILE="$(mktemp "$BACKUP_DIR/.config-$TS.XXXXXX.tar.gz.enc")"
trap 'rm -f "$TMP_FILE"' EXIT

INCLUDE=()
[ -f "$DEPLOY_DIR/.env" ] && INCLUDE+=(".env")
[ -f "$DEPLOY_DIR/docker-compose.yml" ] && INCLUDE+=("docker-compose.yml")
[ -f "$DEPLOY_DIR/backup.env.example" ] && INCLUDE+=("backup.env.example")
[ -f "$DEPLOY_DIR/backup.env" ] && INCLUDE+=("backup.env")
[ -d "$DEPLOY_DIR/deploy" ] && INCLUDE+=("deploy")
[ "${#INCLUDE[@]}" -gt 0 ] || die "nothing to archive in $DEPLOY_DIR"

log "archiving configuration: ${INCLUDE[*]}"
tar czf - -C "$DEPLOY_DIR" "${INCLUDE[@]}" \
  | openssl enc -aes-256-cbc -pbkdf2 -iter 200000 -md sha256 -salt \
      -pass env:BACKUP_PASSPHRASE >"$TMP_FILE"

SIZE="$(wc -c <"$TMP_FILE" | tr -d ' ')"
[ "$SIZE" -gt 64 ] || die "config archive is too small ($SIZE bytes)"
chmod 600 "$TMP_FILE"

if [ "${BACKUP_SKIP_UPLOAD:-0}" != "1" ]; then
  REMOTE_PATH="$BACKUP_REMOTE/config/$YEAR/$MONTH/$NAME"
  log "uploading to $REMOTE_PATH"
  rclone copyto "$TMP_FILE" "$REMOTE_PATH" || die "rclone upload failed"
  REMOTE_SIZE="$(rclone lsf --files-only --format s "$REMOTE_PATH" 2>/dev/null | tr -d ' ')"
  [ "$REMOTE_SIZE" = "$SIZE" ] || die "remote size mismatch (local=$SIZE remote=$REMOTE_SIZE)"
fi

mv "$TMP_FILE" "$BACKUP_DIR/$NAME"
trap - EXIT

# Keep config archives for 180 days locally and remotely.
find "$BACKUP_DIR" -maxdepth 1 -name 'config-*.tar.gz.enc' -mtime +180 -delete 2>/dev/null || true
if [ "${BACKUP_SKIP_UPLOAD:-0}" != "1" ]; then
  rclone delete --min-age 180d "$BACKUP_REMOTE/config" >/dev/null 2>&1 || true
fi

log "config archive completed: $BACKUP_DIR/$NAME ($SIZE bytes)"
