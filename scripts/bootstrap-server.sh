#!/usr/bin/env bash
set -euo pipefail
umask 077

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
source "$ROOT/.env.server"
: "${GR33N_APP_DB_PASSWORD:?Run scripts/init-server-env.sh first}"
COMPOSE=(docker compose --env-file "$ROOT/.env.server" -f "$ROOT/docker-compose.server.yml")

psql_server() {
  "${COMPOSE[@]}" exec -T db psql -X -U gr33n -d gr33n -v ON_ERROR_STOP=1 "$@"
}

"${COMPOSE[@]}" up -d --wait db
if [[ "$(psql_server -Atc "SELECT count(*) FROM pg_type JOIN pg_namespace ON pg_namespace.oid = pg_type.typnamespace WHERE nspname = 'gr33ncore' AND typname = 'farm_scale_tier_enum';")" == '0' ]]; then
  printf 'Applying initial schema.\n'
  psql_server --single-transaction < "$ROOT/db/schema/gr33n-schema-v2-FINAL.sql"
fi

for migration in "$ROOT"/db/migrations/*.sql; do
  printf 'Applying %s\n' "$(basename "$migration")"
  psql_server < "$migration"
done

"${COMPOSE[@]}" exec -T -e GR33N_APP_DB_PASSWORD="$GR33N_APP_DB_PASSWORD" db \
  psql -X -U gr33n -d gr33n -v ON_ERROR_STOP=1 <<'SQL'
\getenv app_password GR33N_APP_DB_PASSWORD
SELECT 'CREATE ROLE gr33n_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION'
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'gr33n_app')
\gexec
ALTER ROLE gr33n_app PASSWORD :'app_password';
GRANT CONNECT ON DATABASE gr33n TO gr33n_app;
DO $$
DECLARE
  schema_name text;
BEGIN
  FOR schema_name IN SELECT nspname FROM pg_namespace WHERE nspname = 'auth' OR nspname LIKE 'gr33n%' LOOP
    EXECUTE format('GRANT USAGE ON SCHEMA %I TO gr33n_app', schema_name);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO gr33n_app', schema_name);
    EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO gr33n_app', schema_name);
    EXECUTE format('GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA %I TO gr33n_app', schema_name);
    EXECUTE format('ALTER DEFAULT PRIVILEGES FOR ROLE gr33n IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO gr33n_app', schema_name);
    EXECUTE format('ALTER DEFAULT PRIVILEGES FOR ROLE gr33n IN SCHEMA %I GRANT USAGE, SELECT ON SEQUENCES TO gr33n_app', schema_name);
  END LOOP;
END
$$;
SQL

if [[ ! -e "$ROOT/.first-invite" ]]; then
  psql_server -qAtc "WITH invite AS (INSERT INTO auth.registration_invites (code, expires_at) SELECT 'gr33n-' || replace(gen_random_uuid()::text, '-', ''), now() + interval '1 day' WHERE NOT EXISTS (SELECT 1 FROM auth.users) RETURNING code) SELECT code FROM invite;" > "$ROOT/.first-invite"
fi

printf 'Database bootstrap complete. First-use invitation is stored in .first-invite.\n'