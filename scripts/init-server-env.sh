#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="$ROOT/.env.server"
BIND_ADDRESS="${GR33N_BIND_ADDRESS:-127.0.0.1}"
HTTP_PORT="${GR33N_HTTP_PORT:-80}"
ORIGIN="${GR33N_ORIGIN:-http://${BIND_ADDRESS}:${HTTP_PORT}}"

if [[ -e "$ENV_FILE" || -L "$ENV_FILE" ]]; then
  if [[ ! -f "$ENV_FILE" || -L "$ENV_FILE" ]]; then
    printf 'Refusing non-regular or symlinked server environment.\n' >&2
    exit 1
  fi
  chmod 600 "$ENV_FILE"
  if ! grep -q '^GR33N_APP_DB_PASSWORD=' "$ENV_FILE"; then
    printf 'GR33N_APP_DB_PASSWORD=%s\n' "$(openssl rand -hex 32)" >> "$ENV_FILE"
  fi
  printf 'Server environment already exists; leaving it unchanged.\n'
  exit 0
fi

command -v openssl >/dev/null
if [[ ! "$BIND_ADDRESS" =~ ^[0-9.]+$ || ! "$HTTP_PORT" =~ ^[0-9]+$ || ! "$ORIGIN" =~ ^https?://[a-zA-Z0-9.:-]+$ ]]; then
  printf 'Invalid bind address, HTTP port, or origin.\n' >&2
  exit 1
fi

DB_PASSWORD="$(openssl rand -hex 32)"
APP_DB_PASSWORD="$(openssl rand -hex 32)"
JWT_SECRET="$(openssl rand -hex 48)"
umask 077
set -o noclobber
printf 'GR33N_DB_PASSWORD=%s\nGR33N_APP_DB_PASSWORD=%s\nGR33N_JWT_SECRET=%s\nGR33N_BIND_ADDRESS=%s\nGR33N_HTTP_PORT=%s\nGR33N_ORIGIN=%s\nGR33N_REGISTRATION_MODE=invite\n' \
  "$DB_PASSWORD" "$APP_DB_PASSWORD" "$JWT_SECRET" "$BIND_ADDRESS" "$HTTP_PORT" "$ORIGIN" > "$ENV_FILE"
printf 'GR33N_ADMIN_BIND_USER_ID=00000000-0000-0000-0000-000000000000\n' >> "$ENV_FILE"
printf 'Created server environment with fresh secrets and owner-only permissions.\n'