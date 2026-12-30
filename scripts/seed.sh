#!/usr/bin/env bash
# Seeds the CoreLog database through cmd/seed.
#
#   SEED_PASSWORD=... ./scripts/seed.sh [--scenario demo|e2e|scale] [--issues N] [--force-reset]
#
# SEED_PASSWORD is required and is never printed. All other arguments are
# forwarded to cmd/seed unchanged.
set -euo pipefail

if [ -z "${SEED_PASSWORD:-}" ]; then
  echo "SEED_PASSWORD is required: set the password of the test accounts." >&2
  exit 1
fi

cd "$(dirname "$0")/.."
echo "==> Seeding the CoreLog database..."
go run ./cmd/seed "$@"
