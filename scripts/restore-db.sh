#!/usr/bin/env bash
# Restore an encrypted backup into a temporary database for drills, or (explicitly)
# into the production database.
set -euo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
die() { log "ERROR: $*" >&2; exit 1; }
usage() {
  cat <<'EOF'
Usage: restore-db.sh --yes [--latest] <backup.dump.enc>
  --yes              required confirmation
  --latest           download the newest DB backup from R2 first
  TARGET_DB=name     restore target (default: nekohub_restore)
  ALLOW_PROD_RESTORE=1  allow restoring into the production database
EOF
}

CONFIRM=0
LATEST=0
DUMP=""
for arg in "$@"; do
  case "$arg" in
    --yes) CONFIRM=1 ;;
    --latest) LATEST=1 ;;
    -h|--help) usage; exit 0 ;;
    *) DUMP="$arg" ;;
  esac
done
[ "$CONFIRM" -eq 1 ] || { usage; exit 1; }

DEPLOY_DIR="${DEPLOY_DIR:-/opt/hrbust-nekohub}"
BACKUP_ENV="${BACKUP_ENV:-$DEPLOY_DIR/backup.env}"
ENV_FILE="${ENV_FILE:-$DEPLOY_DIR/.env}"
POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-nekohub-postgres}"
TARGET_DB="${TARGET_DB:-nekohub_restore}"

[ -f "$BACKUP_ENV" ] || die "missing $BACKUP_ENV"
# shellcheck disable=SC1090
set -a
. "$BACKUP_ENV"
set +a
[ -n "${BACKUP_PASSPHRASE:-}" ] || die "BACKUP_PASSPHRASE is required"

read_env() {
  [ -f "$ENV_FILE" ] || return 0
  awk -F= -v key="$1" '$1 == key { sub(/^[^=]*=/, ""); print; exit }' "$ENV_FILE" | tr -d '\r'
}
POSTGRES_USER="${POSTGRES_USER:-$(read_env POSTGRES_USER)}"
POSTGRES_USER="${POSTGRES_USER:-nekohub}"
POSTGRES_DB="${POSTGRES_DB:-$(read_env POSTGRES_DB)}"
POSTGRES_DB="${POSTGRES_DB:-nekohub}"

if [ "$TARGET_DB" = "${POSTGRES_DB:-nekohub}" ] && [ "${ALLOW_PROD_RESTORE:-0}" != "1" ]; then
  die "refusing to overwrite the production database; set ALLOW_PROD_RESTORE=1 to confirm"
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

if [ "$LATEST" -eq 1 ]; then
  [ -n "${BACKUP_REMOTE:-}" ] || die "BACKUP_REMOTE is required for --latest"
  REMOTE_FILE="$(rclone lsf --files-only -R "$BACKUP_REMOTE/db" | sort | tail -n 1)"
  [ -n "$REMOTE_FILE" ] || die "no backup found in $BACKUP_REMOTE/db"
  log "downloading $REMOTE_FILE"
  rclone copyto "$BACKUP_REMOTE/db/$REMOTE_FILE" "$TMP_DIR/latest.dump.enc"
  DUMP="$TMP_DIR/latest.dump.enc"
fi
[ -n "$DUMP" ] || { usage; exit 1; }
[ -f "$DUMP" ] || die "backup file not found: $DUMP"

log "recreating target database $TARGET_DB"
docker exec -u postgres "$POSTGRES_CONTAINER" \
  psql -U "$POSTGRES_USER" -v ON_ERROR_STOP=1 -d postgres -c "DROP DATABASE IF EXISTS \"$TARGET_DB\";" >/dev/null
docker exec -u postgres "$POSTGRES_CONTAINER" \
  createdb -U "$POSTGRES_USER" "$TARGET_DB"

log "restoring $DUMP"
openssl enc -d -aes-256-cbc -pbkdf2 -iter 200000 -md sha256 \
  -pass env:BACKUP_PASSPHRASE -in "$DUMP" \
  | docker exec -i -u postgres "$POSTGRES_CONTAINER" \
      pg_restore -U "$POSTGRES_USER" -d "$TARGET_DB" --clean --if-exists --no-owner

log "restored. row counts:"
docker exec -u postgres "$POSTGRES_CONTAINER" \
  psql -U "$POSTGRES_USER" -d "$TARGET_DB" -c \
  "SELECT 'users' AS table, COUNT(*) FROM users
   UNION ALL SELECT 'materials', COUNT(*) FROM materials
   UNION ALL SELECT 'comments', COUNT(*) FROM comments
   UNION ALL SELECT 'reports', COUNT(*) FROM reports
   UNION ALL SELECT 'audit_logs', COUNT(*) FROM audit_logs;"

log "restore completed into $TARGET_DB (verify before dropping)"
