#!/bin/sh
# Quick install of CoreLog with Docker Compose (docker-compose.yaml). Run it from anywhere:
#   sh scripts/install.sh
#
# First run: creates .env from .env.example and generates the secrets (database password, JWT secret and the two
# encryption keys). A secret that already has a value is never changed, so running it again is safe. Then it builds
# and starts db, migrate, api and ui, and waits until the API is ready. Environment variables such as
# CORELOG_WEB_PORT or COMPOSE_PROJECT_NAME override the values of .env.
set -eu

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

if ! command -v docker >/dev/null 2>&1; then
  echo "docker was not found. Install Docker Engine (Linux) or Docker Desktop (Windows, macOS)." >&2
  exit 1
fi
if ! docker compose version >/dev/null 2>&1; then
  echo "The Docker Compose v2 plugin was not found (docker compose version failed)." >&2
  exit 1
fi

umask 077
if [ ! -f .env ]; then
  cp .env.example .env
  echo "Created .env from .env.example."
fi

random_hex() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex "$1"
  else
    od -An -N"$1" -tx1 /dev/urandom | tr -d ' \n'
    echo
  fi
}

random_base64_32() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -base64 32
  else
    head -c 32 /dev/urandom | base64 | tr -d '\n'
    echo
  fi
}

# set_if_empty KEY VALUE: writes KEY=VALUE into .env unless KEY already has a value.
set_if_empty() {
  key=$1
  value=$2
  if grep -q "^${key}=." .env; then
    return 0
  fi
  if grep -q "^${key}=" .env; then
    sed "s|^${key}=.*|${key}=${value}|" .env > .env.tmp
  else
    cp .env .env.tmp
    printf '%s=%s\n' "$key" "$value" >> .env.tmp
  fi
  mv .env.tmp .env
  chmod 600 .env
  echo "Generated ${key}."
}

set_if_empty DB_PASSWORD "$(random_hex 24)"
set_if_empty JWT_SECRET "$(random_hex 32)"
set_if_empty TWO_FACTOR_ENCRYPTION_KEY "$(random_base64_32)"
set_if_empty APP_ENCRYPTION_KEY "$(random_base64_32)"

echo "Building and starting the stack (the first build takes several minutes)..."
docker compose up -d --build --wait

port=$(grep '^CORELOG_WEB_PORT=' .env | cut -d= -f2 || true)
port=${CORELOG_WEB_PORT:-${port:-5173}}
url=$(grep '^CORELOG_PUBLIC_URL=' .env | cut -d= -f2- || true)
url=${CORELOG_PUBLIC_URL:-${url:-http://localhost:$port}}

cat <<EOF

CoreLog is running at $url

First administrator: open the address above and register the first account. The first account created on an empty
installation becomes the platform administrator; later accounts are ordinary users. Do this before anyone else can
reach the site.

Useful commands (run from $ROOT):
  docker compose ps                 status of the services
  docker compose logs -f api        API logs
  docker compose down               stop (keeps the data volumes)
  docker compose down -v            stop and DELETE all data (database, attachments, avatars, logos, imports)

Video meetings are disabled until LIVEKIT_URL, LIVEKIT_API_KEY and LIVEKIT_API_SECRET are set in .env
(see docs/meetings.md), then run: docker compose up -d
EOF
