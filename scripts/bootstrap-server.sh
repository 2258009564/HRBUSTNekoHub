#!/usr/bin/env bash
# Prepare a new server (or rebuild after provider loss). Never writes secrets.
set -euo pipefail

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*"; }
die() { log "ERROR: $*" >&2; exit 1; }

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
DEPLOY_DIR="${DEPLOY_DIR:-/opt/hrbust-nekohub}"

[ "$(id -u)" -eq 0 ] || die "run as root (sudo bash scripts/bootstrap-server.sh)"

if command -v apt-get >/dev/null 2>&1; then
  log "installing base packages"
  apt-get update -y
  DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    ca-certificates curl jq rclone openssl rsync
else
  log "WARN: apt-get not found; install curl, jq, rclone, openssl manually"
fi

command -v docker >/dev/null 2>&1 || die "docker is required"
command -v rclone >/dev/null 2>&1 || log "WARN: rclone missing; backups cannot upload to R2"

mkdir -p "$DEPLOY_DIR"/{backups,snapshots,scripts,deploy}
chmod 700 "$DEPLOY_DIR/backups" "$DEPLOY_DIR/snapshots"

log "copying scripts and deploy assets to $DEPLOY_DIR"
cp -a "$SCRIPT_DIR"/. "$DEPLOY_DIR/scripts/"
if [ -d "$REPO_DIR/deploy" ]; then
  cp -a "$REPO_DIR/deploy"/. "$DEPLOY_DIR/deploy/"
fi
chmod 700 "$DEPLOY_DIR/scripts"/*.sh || true

if [ ! -f "$DEPLOY_DIR/backup.env" ]; then
  if [ -f "$REPO_DIR/deploy/backup.env.example" ]; then
    cp "$REPO_DIR/deploy/backup.env.example" "$DEPLOY_DIR/backup.env"
  else
    : >"$DEPLOY_DIR/backup.env"
  fi
  chmod 600 "$DEPLOY_DIR/backup.env"
  log "created $DEPLOY_DIR/backup.env template; fill in R2 credentials and passphrase"
fi

if [ -d "$REPO_DIR/deploy/systemd" ]; then
  log "installing systemd units"
  for unit in "$REPO_DIR"/deploy/systemd/*.service "$REPO_DIR"/deploy/systemd/*.timer; do
    [ -f "$unit" ] || continue
    sed "s#/opt/hrbust-nekohub#$DEPLOY_DIR#g" "$unit" >"/etc/systemd/system/$(basename "$unit")"
  done
  systemctl daemon-reload
  systemctl enable --now nekohub-backup.timer 2>/dev/null || log "WARN: enable nekohub-backup.timer failed"
fi

log "bootstrap complete. Next steps:"
cat <<EOF
  1. Restore $DEPLOY_DIR/backup.env from your password manager (mode 600).
  2. Restore .env and docker-compose.yml from the encrypted config archive.
  3. Start PostgreSQL and restore the newest database dump.
  4. Deploy the backend and static sites (GitHub Actions or local build).
  5. Point DNS at this server and reissue TLS.
  6. Run: bash $DEPLOY_DIR/scripts/release-verify.sh
EOF
