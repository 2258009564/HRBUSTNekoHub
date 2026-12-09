#!/usr/bin/env bash
# Local security/dependency scan. Does not modify code.
set -uo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FAILED=0

log() { printf '\n=== %s ===\n' "$*"; }

log "go vet"
if (cd "$ROOT_DIR/backend" && go vet ./...); then
  echo "PASS go vet"
else
  echo "FAIL go vet"
  FAILED=1
fi

log "govulncheck"
if (cd "$ROOT_DIR/backend" && go run golang.org/x/vuln/cmd/govulncheck@latest ./...); then
  echo "PASS govulncheck"
else
  echo "FAIL govulncheck"
  FAILED=1
fi

for app in frontend admin; do
  log "npm audit ($app, production dependencies)"
  if [ -f "$ROOT_DIR/$app/package-lock.json" ]; then
    if (cd "$ROOT_DIR/$app" && npm audit --omit=dev --audit-level=high); then
      echo "PASS npm audit $app"
    else
      echo "WARN npm audit $app reported findings"
    fi
  else
    echo "SKIP $app (no package-lock.json)"
  fi
done

if [ "$FAILED" -ne 0 ]; then
  echo "security check failed"
  exit 1
fi
echo "security check passed"
