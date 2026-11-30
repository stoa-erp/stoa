#!/usr/bin/env bash
set -euo pipefail

# Creates the least-privilege, non-superuser runtime role (stoa_app) so PostgreSQL RLS
# is strictly enforced. Never connect the Go application as POSTGRES_USER (superuser).
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    DO \$\$
    BEGIN
        IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '${STOA_APP_DB_USER}') THEN
            EXECUTE format(
                'CREATE ROLE %I LOGIN PASSWORD %L NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION',
                '${STOA_APP_DB_USER}',
                '${STOA_APP_DB_PASSWORD}'
            );
        END IF;
    END
    \$\$;

    GRANT USAGE ON SCHEMA public TO ${STOA_APP_DB_USER};
    GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ${STOA_APP_DB_USER};
    REVOKE UPDATE, DELETE, TRUNCATE ON TABLE stock_moves, audit_logs FROM ${STOA_APP_DB_USER};
    REVOKE TRUNCATE ON ALL TABLES IN SCHEMA public FROM ${STOA_APP_DB_USER};
    GRANT EXECUTE ON FUNCTION stoa_current_tenant_id() TO ${STOA_APP_DB_USER};
    GRANT EXECUTE ON FUNCTION stoa_resolve_verified_host(text) TO ${STOA_APP_DB_USER};
EOSQL
