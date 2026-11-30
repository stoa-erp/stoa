-- Stoa M1 Foundation Migration (PostgreSQL 17+)
-- Enforces:
--   1. Multi-tenant Row-Level Security (RLS) on every tenant-owned table.
--   2. Composite (tenant_id, id) foreign keys so PostgreSQL FK checks cannot link across tenants.
--   3. Append-only immutable General Ledger (draft-only insert, balanced double-entry on post,
--      immutable posted/reversed entries, and protected journal_lines).
--   4. Append-only Stock Ledger and Audit Logs (blocking UPDATE, DELETE, and TRUNCATE).
--   5. Idempotency key store for offline-first POS and plugin write retries.

-- +goose Up

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Returns the active tenant UUID from session config (SET LOCAL app.current_tenant = '...').
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION stoa_current_tenant_id() RETURNS uuid AS $$
    SELECT NULLIF(current_setting('app.current_tenant', true), '')::uuid;
$$ LANGUAGE sql STABLE;
-- +goose StatementEnd

-- 1. Platform kernel (tenants, custom domains, org hierarchy, users, audit, idempotency)

CREATE TABLE tenants (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            text NOT NULL UNIQUE,
    name            text NOT NULL,
    tier            text NOT NULL DEFAULT 'community' CHECK (tier IN ('community', 'pro', 'enterprise')),
    deploy_mode     text NOT NULL DEFAULT 'self_hosted' CHECK (deploy_mode IN ('self_hosted', 'shared_cell', 'dedicated_silo')),
    primary_domain  text NOT NULL CHECK (primary_domain = lower(primary_domain)),
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tenant_domains (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    hostname        text NOT NULL UNIQUE CHECK (hostname = lower(hostname)),
    verify_token    text NOT NULL,
    verified_at     timestamptz,
    is_primary      boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now()
);

-- Narrow pre-auth host resolver for shared_cell mode: exposes only verified (tenant_id, deploy_mode)
-- without granting the runtime role bypass access to tenant_domains or verify_token.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION stoa_resolve_verified_host(p_hostname text)
RETURNS TABLE(tenant_id uuid, deploy_mode text)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    SELECT td.tenant_id, t.deploy_mode
    FROM public.tenant_domains td
    JOIN public.tenants t ON t.id = td.tenant_id
    WHERE td.hostname = lower(p_hostname)
      AND td.verified_at IS NOT NULL
    LIMIT 1;
$$;
-- +goose StatementEnd

CREATE TABLE companies (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    code            text NOT NULL,
    legal_name      text NOT NULL,
    npwp            text,
    base_currency   char(3) NOT NULL DEFAULT 'IDR',
    fiscal_start_mm smallint NOT NULL DEFAULT 1 CHECK (fiscal_start_mm BETWEEN 1 AND 12),
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, code)
);

CREATE TABLE branches (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    code            text NOT NULL,
    name            text NOT NULL,
    branch_type     text NOT NULL DEFAULT 'outlet' CHECK (branch_type IN ('hq', 'outlet', 'central_kitchen', 'warehouse')),
    is_active       boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, company_id, code),
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE warehouses (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    branch_id       uuid,
    code            text NOT NULL,
    name            text NOT NULL,
    is_active       boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, company_id, code),
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, branch_id) REFERENCES branches(tenant_id, id) ON DELETE RESTRICT
);

CREATE TABLE users (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    email           text NOT NULL CHECK (email = lower(email)),
    full_name       text NOT NULL,
    password_hash   text NOT NULL,
    role            text NOT NULL CHECK (role IN ('owner', 'finance', 'warehouse', 'outlet_manager', 'cashier')),
    is_active       boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, email)
);

CREATE TABLE setup_progress (
    tenant_id       uuid PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
    business_preset text NOT NULL DEFAULT 'hybrid_retail_fnb',
    completed_steps jsonb NOT NULL DEFAULT '[]'::jsonb,
    completed_at    timestamptz,
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    actor_user_id   uuid,
    action          text NOT NULL,
    entity_type     text NOT NULL,
    entity_id       uuid,
    payload_hash    text NOT NULL,
    metadata        jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE idempotency_keys (
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    key             text NOT NULL,
    request_hash    text NOT NULL,
    response_status int NOT NULL,
    response_body   jsonb NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    expires_at      timestamptz NOT NULL,
    PRIMARY KEY (tenant_id, key)
);

-- 2. Core accounting (double-entry append-only ledger)

CREATE TABLE accounts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    code            text NOT NULL,
    name            text NOT NULL,
    account_type    text NOT NULL CHECK (account_type IN ('asset', 'liability', 'equity', 'revenue', 'cogs', 'expense')),
    parent_id       uuid,
    is_active       boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, company_id, code),
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, parent_id) REFERENCES accounts(tenant_id, id) ON DELETE RESTRICT
);

CREATE TABLE fiscal_periods (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    name            text NOT NULL,
    starts_on       date NOT NULL,
    ends_on         date NOT NULL,
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'soft_closed', 'locked')),
    CHECK (ends_on >= starts_on),
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies(tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE journal_entries (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    branch_id       uuid,
    entry_number    text NOT NULL,
    entry_date      date NOT NULL,
    source_module   text NOT NULL DEFAULT 'ledger', -- ledger | trade | inventory | plugin:stoa-pos
    source_ref_id   text,
    memo            text NOT NULL DEFAULT '',
    status          text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'posted', 'reversed')),
    reversed_by_id  uuid,
    posted_at       timestamptz,
    posted_by       uuid,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, company_id, entry_number),
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, branch_id) REFERENCES branches(tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, reversed_by_id) REFERENCES journal_entries(tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, posted_by) REFERENCES users(tenant_id, id) ON DELETE RESTRICT
);

-- Fixed-point numeric(20, 4) prevents floating-point rounding drift across currencies and unit costs.
CREATE TABLE journal_lines (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    journal_entry_id uuid NOT NULL,
    account_id       uuid NOT NULL,
    branch_id        uuid,
    description      text NOT NULL DEFAULT '',
    debit            numeric(20, 4) NOT NULL DEFAULT 0 CHECK (debit >= 0),
    credit           numeric(20, 4) NOT NULL DEFAULT 0 CHECK (credit >= 0),
    CHECK ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0)),
    FOREIGN KEY (tenant_id, journal_entry_id) REFERENCES journal_entries(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, account_id) REFERENCES accounts(tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, branch_id) REFERENCES branches(tenant_id, id) ON DELETE RESTRICT
);

CREATE INDEX idx_journal_lines_entry ON journal_lines(tenant_id, journal_entry_id);
CREATE INDEX idx_journal_lines_account ON journal_lines(tenant_id, account_id);

-- Enforce draft-only insertion, balanced double-entry posting, and immutability of posted/reversed entries.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION enforce_journal_invariants() RETURNS trigger AS $$
DECLARE
    total_debit   numeric(20, 4);
    total_credit  numeric(20, 4);
    line_count    int;
    rev_valid     boolean;
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.status <> 'draft' THEN
            RAISE EXCEPTION 'journal entries must be inserted as draft and posted after lines are added';
        END IF;
        RETURN NEW;
    END IF;

    IF TG_OP = 'DELETE' THEN
        IF OLD.status IN ('posted', 'reversed') THEN
            RAISE EXCEPTION 'posted or reversed journal entries are immutable and cannot be deleted';
        END IF;
        RETURN OLD;
    END IF;

    IF TG_OP = 'UPDATE' THEN
        IF OLD.status = 'reversed' THEN
            RAISE EXCEPTION 'reversed journal entries are permanently immutable';
        END IF;

        IF OLD.status = 'posted' THEN
            IF NOT (
                NEW.status = 'reversed'
                AND NEW.reversed_by_id IS NOT NULL
                AND NEW.reversed_by_id <> OLD.id
                AND NEW.id = OLD.id
                AND NEW.tenant_id = OLD.tenant_id
                AND NEW.company_id = OLD.company_id
                AND NEW.branch_id IS NOT DISTINCT FROM OLD.branch_id
                AND NEW.entry_number = OLD.entry_number
                AND NEW.entry_date = OLD.entry_date
                AND NEW.source_module = OLD.source_module
                AND NEW.source_ref_id IS NOT DISTINCT FROM OLD.source_ref_id
                AND NEW.memo = OLD.memo
                AND NEW.posted_at IS NOT DISTINCT FROM OLD.posted_at
                AND NEW.posted_by IS NOT DISTINCT FROM OLD.posted_by
                AND NEW.created_at = OLD.created_at
            ) THEN
                RAISE EXCEPTION 'posted journal entries cannot be mutated (link a posted reversal entry instead)';
            END IF;

            SELECT EXISTS (
                SELECT 1
                FROM journal_entries je
                WHERE je.id = NEW.reversed_by_id
                  AND je.tenant_id = OLD.tenant_id
                  AND je.company_id = OLD.company_id
                  AND je.status = 'posted'
            ) INTO rev_valid;

            IF NOT rev_valid THEN
                RAISE EXCEPTION 'reversal link must reference a posted journal entry in the same tenant and company';
            END IF;

            RETURN NEW;
        END IF;

        IF NEW.status = 'reversed' AND OLD.status = 'draft' THEN
            RAISE EXCEPTION 'draft journal entries cannot transition directly to reversed';
        END IF;

        IF NEW.status = 'posted' AND OLD.status = 'draft' THEN
            SELECT COUNT(*), COALESCE(SUM(debit), 0), COALESCE(SUM(credit), 0)
            INTO line_count, total_debit, total_credit
            FROM journal_lines
            WHERE tenant_id = NEW.tenant_id
              AND journal_entry_id = NEW.id;

            IF line_count < 2 THEN
                RAISE EXCEPTION 'cannot post journal entry % with fewer than 2 lines', NEW.entry_number;
            END IF;
            IF total_debit <> total_credit OR total_debit <= 0 THEN
                RAISE EXCEPTION 'journal entry % is unbalanced: debit=% credit=%', NEW.entry_number, total_debit, total_credit;
            END IF;
            NEW.posted_at := COALESCE(NEW.posted_at, now());
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_journal_entries_invariants
BEFORE INSERT OR UPDATE OR DELETE ON journal_entries
FOR EACH ROW EXECUTE FUNCTION enforce_journal_invariants();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_posted_journal_line_mutation() RETURNS trigger AS $$
DECLARE
    old_status text;
    new_status text;
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.journal_entry_id <> OLD.journal_entry_id THEN
        RAISE EXCEPTION 'journal_lines cannot be reassigned to another journal entry';
    END IF;

    IF TG_OP IN ('UPDATE', 'DELETE') THEN
        SELECT status INTO old_status
        FROM journal_entries
        WHERE tenant_id = OLD.tenant_id AND id = OLD.journal_entry_id;
        IF old_status IN ('posted', 'reversed') THEN
            RAISE EXCEPTION 'cannot modify lines of a posted or reversed journal entry';
        END IF;
    END IF;

    IF TG_OP IN ('INSERT', 'UPDATE') THEN
        SELECT status INTO new_status
        FROM journal_entries
        WHERE tenant_id = NEW.tenant_id AND id = NEW.journal_entry_id;
        IF new_status IN ('posted', 'reversed') THEN
            RAISE EXCEPTION 'cannot add or update lines on a posted or reversed journal entry';
        END IF;
    END IF;

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_journal_lines_immutable
BEFORE INSERT OR UPDATE OR DELETE ON journal_lines
FOR EACH ROW EXECUTE FUNCTION prevent_posted_journal_line_mutation();

-- 3. Master data, recipe BOM, and append-only inventory ledger

CREATE TABLE products (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sku             text NOT NULL,
    barcode         text,
    name            text NOT NULL,
    product_type    text NOT NULL DEFAULT 'storable' CHECK (product_type IN ('storable', 'recipe_bom', 'service')),
    base_uom        text NOT NULL DEFAULT 'pcs',
    sell_price      numeric(20, 4) NOT NULL DEFAULT 0 CHECK (sell_price >= 0),
    avg_unit_cost   numeric(20, 4) NOT NULL DEFAULT 0 CHECK (avg_unit_cost >= 0),
    metadata        jsonb NOT NULL DEFAULT '{}'::jsonb,
    is_active       boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, sku)
);

CREATE TABLE recipe_bom_items (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    finished_product_id   uuid NOT NULL,
    ingredient_product_id uuid NOT NULL,
    qty_per_unit          numeric(20, 6) NOT NULL CHECK (qty_per_unit > 0),
    uom                   text NOT NULL,
    UNIQUE (tenant_id, finished_product_id, ingredient_product_id),
    FOREIGN KEY (tenant_id, finished_product_id) REFERENCES products(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, ingredient_product_id) REFERENCES products(tenant_id, id) ON DELETE RESTRICT
);

CREATE TABLE stock_moves (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    warehouse_id    uuid NOT NULL,
    product_id      uuid NOT NULL,
    move_type       text NOT NULL CHECK (move_type IN ('receipt', 'sale_out', 'pos_bom_out', 'transfer_in', 'transfer_out', 'opname_adj')),
    qty_delta       numeric(20, 6) NOT NULL CHECK (qty_delta <> 0),
    unit_cost       numeric(20, 4) NOT NULL DEFAULT 0 CHECK (unit_cost >= 0),
    source_ref      text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, company_id) REFERENCES companies(tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, warehouse_id) REFERENCES warehouses(tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, product_id) REFERENCES products(tenant_id, id) ON DELETE RESTRICT
);

CREATE INDEX idx_stock_moves_lookup ON stock_moves(tenant_id, warehouse_id, product_id, created_at);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_append_only_mutation() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'table % is append-only; insert a compensating adjustment row instead', TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_ledger_truncate() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'TRUNCATE is forbidden on ledger/audit table %', TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_stock_moves_append_only
BEFORE UPDATE OR DELETE ON stock_moves
FOR EACH ROW EXECUTE FUNCTION prevent_append_only_mutation();

CREATE TRIGGER trg_audit_logs_append_only
BEFORE UPDATE OR DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_append_only_mutation();

CREATE TRIGGER trg_stock_moves_no_truncate
BEFORE TRUNCATE ON stock_moves
FOR EACH STATEMENT EXECUTE FUNCTION prevent_ledger_truncate();

CREATE TRIGGER trg_audit_logs_no_truncate
BEFORE TRUNCATE ON audit_logs
FOR EACH STATEMENT EXECUTE FUNCTION prevent_ledger_truncate();

CREATE TRIGGER trg_journal_entries_no_truncate
BEFORE TRUNCATE ON journal_entries
FOR EACH STATEMENT EXECUTE FUNCTION prevent_ledger_truncate();

CREATE TRIGGER trg_journal_lines_no_truncate
BEFORE TRUNCATE ON journal_lines
FOR EACH STATEMENT EXECUTE FUNCTION prevent_ledger_truncate();

-- 4. Plugin registry (metadata and granted scopes; plugins own separate schemas)

CREATE TABLE installed_plugins (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    plugin_id       text NOT NULL,
    version         text NOT NULL,
    runtime         text NOT NULL CHECK (runtime IN ('wasm', 'app_connector')),
    granted_scopes  text[] NOT NULL DEFAULT '{}',
    manifest        jsonb NOT NULL,
    is_enabled      boolean NOT NULL DEFAULT true,
    installed_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, plugin_id)
);

-- 5. Row-Level Security (mandatory multi-tenant isolation)

-- +goose StatementBegin
DO $$
DECLARE
    tbl text;
    tenant_tables text[] := ARRAY[
        'tenant_domains', 'companies', 'branches', 'warehouses', 'users',
        'setup_progress', 'audit_logs', 'idempotency_keys',
        'accounts', 'fiscal_periods', 'journal_entries', 'journal_lines',
        'products', 'recipe_bom_items', 'stock_moves', 'installed_plugins'
    ];
BEGIN
    FOREACH tbl IN ARRAY tenant_tables LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (tenant_id = stoa_current_tenant_id()) WITH CHECK (tenant_id = stoa_current_tenant_id())',
            tbl
        );
    END LOOP;
END $$;
-- +goose StatementEnd
