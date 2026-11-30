-- +goose Up
-- stoa_resolve_verified_host is SECURITY DEFINER and reads tenant_domains across
-- tenants, so only the runtime role may call it, not every role (PostgreSQL's default
-- EXECUTE for PUBLIC). `stoa migrate up` grants it to the runtime role.
REVOKE EXECUTE ON FUNCTION stoa_resolve_verified_host(text) FROM PUBLIC;

-- Functions created by later migrations (run as this same role) start with no EXECUTE
-- for PUBLIC. Trigger functions don't need it; anything the app calls directly goes in
-- appFunctions in internal/platform/migrate.
ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
