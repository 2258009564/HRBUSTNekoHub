#!/usr/bin/env bash
# Encrypted PostgreSQL backup to Cloudflare R2.
# Requires: docker, openssl, rclone, flock, curl (optional healthcheck).
set -euo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
die() { log "ERROR: $*" >&2; exit 1; }

DEPLOY_DIR="${DEPLOY_DIR:-/opt/hrbust-nekohub}"
BACKUP_DIR="${BACKUP_DIR:-$DEPLOY_DIR/backups}"
BACKUP_ENV="${BACKUP_ENV:-$DEPLOY_DIR/backup.env}"
ENV_FILE="${ENV_FILE:-$DEPLOY_DIR/.env}"
POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-nekohub-postgres}"
BACKUP_KEEP_DAYS="${BACKUP_KEEP_DAYS:-14}"

[ -f "$BACKUP_ENV" ] || die "missing $BACKUP_ENV"
# shellcheck disable=SC1090
set -a
. "$BACKUP_ENV"
set +a

[ -n "${BACKUP_PASSPHRASE:-}" ] || die "BACKUP_PASSPHRASE is required"
if [ "${BACKUP_SKIP_UPLOAD:-0}" != "1" ]; then
  [ -n "${BACKUP_REMOTE:-}" ] || die "BACKUP_REMOTE is required (for example nbhubbackup:nekohub-backups)"
fi

read_env() {
  [ -f "$ENV_FILE" ] || return 0
  awk -F= -v key="$1" '$1 == key { sub(/^[^=]*=/, ""); print; exit }' "$ENV_FILE" | tr -d '\r'
}

POSTGRES_USER="${POSTGRES_USER:-$(read_env POSTGRES_USER)}"
POSTGRES_DB="${POSTGRES_DB:-$(read_env POSTGRES_DB)}"
POSTGRES_USER="${POSTGRES_USER:-nekohub}"
POSTGRES_DB="${POSTGRES_DB:-nekohub}"

mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"
LOCK_DIR="$BACKUP_DIR/.backup.lock.d"
if command -v flock >/dev/null 2>&1; then
  exec 9>"$BACKUP_DIR/.backup.lock"
  flock -n 9 || die "another backup is already running"
else
  mkdir "$LOCK_DIR" 2>/dev/null || die "another backup is already running"
fi

TS="$(date '+%Y%m%d-%H%M%S')"
YEAR="$(date '+%Y')"
MONTH="$(date '+%m')"
NAME="nekohub-$TS.dump.enc"
TMP_FILE="$(mktemp "$BACKUP_DIR/.nekohub-$TS.XXXXXX.dump.enc")"
trap 'rm -f "$TMP_FILE"; [ -n "${LOCK_DIR:-}" ] && rmdir "$LOCK_DIR" 2>/dev/null || true' EXIT

log "dumping database $POSTGRES_DB from container $POSTGRES_CONTAINER"
docker exec -u postgres "$POSTGRES_CONTAINER" \
  pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc \
  | openssl enc -aes-256-cbc -pbkdf2 -iter 200000 -md sha256 -salt \
      -pass env:BACKUP_PASSPHRASE >"$TMP_FILE"

SIZE="$(wc -c <"$TMP_FILE" | tr -d ' ')"
[ "$SIZE" -gt 1024 ] || die "dump is suspiciously small ($SIZE bytes)"
chmod 600 "$TMP_FILE"

log "verifying encrypted dump"
openssl enc -d -aes-256-cbc -pbkdf2 -iter 200000 -md sha256 \
  -pass env:BACKUP_PASSPHRASE -in "$TMP_FILE" \
  | docker exec -i -u postgres "$POSTGRES_CONTAINER" pg_restore -l >/dev/null \
  || die "dump verification failed"

if [ "${BACKUP_SKIP_UPLOAD:-0}" != "1" ]; then
  REMOTE_PATH="$BACKUP_REMOTE/db/$YEAR/$MONTH/$NAME"
  log "uploading to $REMOTE_PATH"
  rclone copyto "$TMP_FILE" "$REMOTE_PATH" || die "rclone upload failed"
  REMOTE_SIZE="$(rclone lsf --files-only --format s "$REMOTE_PATH" 2>/dev/null | tr -d ' ')"
  [ "$REMOTE_SIZE" = "$SIZE" ] || die "remote size mismatch (local=$SIZE remote=$REMOTE_SIZE)"
fi

# Keep a local encrypted copy for fast restore.
mv "$TMP_FILE" "$BACKUP_DIR/$NAME"
trap - EXIT

if [ -x "$(dirname "$0")/backup-config.sh" ] || [ -f "$(dirname "$0")/backup-config.sh" ]; then
  log "archiving encrypted configuration"
  bash "$(dirname "$0")/backup-config.sh" "$TS" || log "WARNING: config archive failed"
fi

prune_local() {
  local file base file_ts
  shopt -s nullglob
  for file in "$BACKUP_DIR"/nekohub-*.dump.enc; do
    base="$(basename "$file")"
    file_ts="$(printf '%s' "$base" | sed -E 's/^nekohub-([0-9]{8})-([0-9]{6})\.dump\.enc$/\1\2/')"
    [ "$file_ts" != "$base" ] || continue
    local age_day
    age_day="$(( ( $(date +%s) - $(date -d "${file_ts:0:8}" +%s) ) / 86400 ))"
    if [ "$age_day" -lt "$BACKUP_KEEP_DAYS" ]; then continue; fi
    if [ "$age_day" -lt 60 ] && [ "$(date -d "${file_ts:0:8}" +%u)" = "7" ]; then continue; fi
    if [ "$age_day" -lt 180 ] && [ "$(date -d "${file_ts:0:8}" +%d)" = "01" ]; then continue; fi
    log "removing local backup $base (age ${age_day}d)"
    rm -f "$file"
  done
}

prune_remote() {
  local path base file_ts age_day
  while IFS= read -r path; do
    [ -n "$path" ] || continue
    base="$(basename "$path")"
    file_ts="$(printf '%s' "$base" | sed -E 's/^nekohub-([0-9]{8})-([0-9]{6})\.dump\.enc$/\1\2/')"
    [ "$file_ts" != "$base" ] || continue
    age_day="$(( ( $(date +%s) - $(date -d "${file_ts:0:8}" +%s) ) / 86400 ))"
    local keep=0
    if [ "$age_day" -lt "$BACKUP_KEEP_DAYS" ]; then keep=1; fi
    if [ "$age_day" -lt 60 ] && [ "$(date -d "${file_ts:0:8}" +%u)" = "7" ]; then keep=1; fi
    if [ "$age_day" -lt 180 ] && [ "$(date -d "${file_ts:0:8}" +%d)" = "01" ]; then keep=1; fi
    if [ "$keep" -eq 0 ]; then
      log "removing remote backup $base (age ${age_day}d)"
      rclone deletefile "$BACKUP_REMOTE/db/$path" >/dev/null 2>&1 || true
    fi
  done < <(rclone lsf --files-only -R "$BACKUP_REMOTE/db" 2>/dev/null || true)
}

prune_local
if [ "${BACKUP_SKIP_UPLOAD:-0}" != "1" ]; then
  prune_remote || log "WARNING: remote retention cleanup skipped"
fi

if [ -n "${BACKUP_HEALTHCHECK_URL:-}" ]; then
  if ! curl -fsS -m 10 "$BACKUP_HEALTHCHECK_URL" >/dev/null; then
    log "WARNING: healthcheck ping failed"
  fi
fi

log "backup completed: $BACKUP_DIR/$NAME ($SIZE bytes)"
