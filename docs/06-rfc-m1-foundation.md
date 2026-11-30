# 06 · Technical RFC: M1 Foundation, RLS & Append-Only Ledgers

Status: approved for M1 implementation.

## 1. Go Modular Monolith Structure

Stoa starts as a single Go binary (`backend/cmd/stoa`) with explicit internal package boundaries so modules stay decoupled without microservice overhead.

```text
backend/
├── cmd/stoa/                    # Binary entrypoint, wiring, HTTP server, graceful shutdown
├── internal/
│   ├── platform/                # Shared kernel (no business domain logic)
│   │   ├── config/              # Typed env configuration & validation
│   │   ├── db/                  # pgxpool + RLS transaction wrapper (WithTenantTx)
│   │   ├── storage/             # Standard S3 client (aws-sdk-go-v2) for RustFS / R2 / S3
│   │   ├── tenant/              # HTTP Host -> TenantInfo resolution middleware
│   │   ├── auth/                # Argon2id password hashing, sessions, TOTP 2FA, RBAC
│   │   ├── license/             # Ed25519 offline license verification & tier gates
│   │   ├── audit/               # Immutable audit log writer
│   │   ├── idempotency/         # HTTP Idempotency-Key middleware backed by PostgreSQL
│   │   ├── jobs/                # River transactional job queue & outbox dispatcher
│   │   └── mcp/                 # Streamable HTTP MCP gateway over typed Core commands
│   └── modules/                 # Domain modules (isolated vertical slices)
│       ├── setup/               # 7-step Guided Setup Wizard & preset seeders (SAK EMKM)
│       ├── master/              # Companies, Branches, Warehouses, Contacts, Products, BOM
│       ├── ledger/              # COA, Fiscal Periods, Journals, Reversals, Financial Reports
│       ├── trade/               # Quotes, SO, DO, Invoices, PO, GRN, Vendor Bills, Payments
│       ├── inventory/           # Stock Moves, Weighted Avg Valuation, Transfers, Opname
│       └── plugins/             # Plugin Registry, wazero WASM host, Webhook/OAuth Apps
└── migrations/                  # Forward-only SQL migrations (goose)
```

### Hard Dependency Rules
1. `internal/platform/*` never imports `internal/modules/*`.
2. `internal/modules/A` never queries SQL tables owned by `internal/modules/B`.
   - Synchronous cross-module calls go through narrow Go service interfaces (e.g., `ledger.Poster` called by `trade` when posting an invoice).
   - Asynchronous side effects go through transactional River events inside the same Postgres transaction.
3. `sdk/` (MIT licensed) never imports any package from `backend/` (AGPL-3.0).

## 2. PostgreSQL Row-Level Security (RLS) Contract

Every tenant-owned table in [00001_m1_foundation.sql](../backend/migrations/00001_m1_foundation.sql) enables both `ENABLE ROW LEVEL SECURITY` and `FORCE ROW LEVEL SECURITY`, and uses composite `(tenant_id, id)` foreign keys so PostgreSQL referential checks cannot link rows across tenants.

### Mandatory Database Role Hygiene
- Never connect the Go app as a PostgreSQL `SUPERUSER` or `BYPASSRLS` role. Superusers silently bypass RLS even with `FORCE ROW LEVEL SECURITY`.
- Migrations run under the admin role (`stoa_admin`).
- Runtime application connections use `stoa_app` (`NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE`), created or updated by `stoa migrate up` after each migration run, with `SELECT, INSERT, UPDATE, DELETE` on mutable tables, `SELECT, INSERT` only on `stock_moves` and `audit_logs`, and no `TRUNCATE` grants.
- Pre-auth host lookup in `shared_cell` mode calls `stoa_resolve_verified_host(hostname)`, a narrow `SECURITY DEFINER` function returning only `(tenant_id, deploy_mode)` for verified domains.

### Transaction Wrapper Pattern (`db.WithTenantTx`)
Every tenant-scoped handler executes inside a short transaction that pins `app.current_tenant`:

```go
tx, err := pool.Begin(ctx)
// Transaction-scoped setting; cleared automatically when connection returns to the pool.
_, err = tx.Exec(ctx, "SELECT set_config('app.current_tenant', $1, true)", tenantInfo.TenantID)
```

## 3. Financial & Inventory Invariants

PostgreSQL triggers enforce four invariants regardless of application bugs:

1. **Draft-Only Insert & Balanced Posting:** Direct inserts into `journal_entries` must have `status = 'draft'`. Transitioning `draft -> posted` runs `enforce_journal_invariants()`, rejecting entries with fewer than 2 lines or where `SUM(debit) <> SUM(credit)`.
2. **Immutable Posted & Reversed Journals:** `DELETE` is blocked on posted/reversed entries, `UPDATE` is blocked on reversed entries, and `posted -> reversed` allows changing only `status` and `reversed_by_id` (pointing to a posted entry in the same tenant and company). `journal_lines` blocks inserts, updates, deletes, and `journal_entry_id` reassignment on posted/reversed entries.
3. **Decimal Precision:** All monetary amounts use `numeric(20, 4)` (never `float64`) and quantities use `numeric(20, 6)` so F&B recipe gram/milliliter deductions (`0.018 kg` espresso beans) avoid rounding drift.
4. **Append-Only Stock & Audit Logs:** `stock_moves` and `audit_logs` block `UPDATE`, `DELETE`, and `TRUNCATE`. Current on-hand stock per `(warehouse_id, product_id)` is derived from `SUM(qty_delta)` (accelerated later via periodic snapshot tables without mutating history).

## 4. API & Idempotency Conventions

- **Base path:** `/api/v1/<module>/<resource>` (OpenAPI 3.1 auto-generated by `huma` at `/api/v1/openapi.json`).
- **Error format:** RFC 9457 Problem Details (`application/problem+json`) with machine-readable `code` (e.g., `LEDGER_UNBALANCED`, `LICENSE_OUTLET_LIMIT_REACHED`, `STOCK_INSUFFICIENT`).
- **Idempotency:** All `POST`/`PUT` endpoints accepting financial, stock, or POS shift payloads honor the `Idempotency-Key` header:
  - Same key + same SHA-256 request body hash within 24h returns the cached `response_status` and `response_body`.
  - Same key + different body hash returns `409 Conflict` (`IDEMPOTENCY_PAYLOAD_MISMATCH`).
- **Pagination:** Keyset/cursor pagination (`cursor`, `limit <= 100`) on ledgers, stock moves, and audit logs.

## 5. S3 / RustFS Object Key Policy

All file uploads (company logos, vendor bill PDFs, tax XMLs, WASM plugin bundles) go through `internal/platform/storage` using `aws-sdk-go-v2`:

- Key format: `tenants/{tenant_id}/{category}/{yyyy}/{mm}/{uuid}.{ext}`
- Categories: `branding`, `documents`, `exports`, `plugins`
- Never trust client-supplied filenames for S3 keys.
- Enforce max upload size and content-type sniffing before writing.
- Serve private financial attachments via short-lived presigned URLs (5-minute TTL) or an authenticated streaming proxy; keep buckets private.

## 6. M1 Candidate Go Dependencies

Every third-party Go module must pass `dependency-check` before entering `backend/go.mod`:

| Purpose | Candidate Package | Notes |
|---|---|---|
| HTTP Router + OpenAPI 3.1 | `github.com/go-chi/chi/v5` + `github.com/danielgtaylor/huma/v2` | Typed structs -> OpenAPI + MCP schema generation |
| PostgreSQL Driver | `github.com/jackc/pgx/v5` | Native Postgres protocol, `pgxpool`, `numeric` support |
| Migrations | `github.com/pressly/goose/v3` | SQL migrations embedded in the binary, `stoa migrate up\|status\|baseline`, Postgres advisory lock |
| Transactional Queue | `github.com/riverqueue/river` | Postgres-backed jobs & outbox, zero Redis/Kafka required |
| S3 Storage (RustFS) | `github.com/aws/aws-sdk-go-v2/service/s3` | Pure standard S3 API with `UsePathStyle: true` for RustFS |
| WASM Plugin Sandbox | `github.com/tetratelabs/wazero` | Pure Go WebAssembly runtime, zero CGo |
| Password Hashing | `golang.org/x/crypto/argon2` | Argon2id + stdlib `crypto/ed25519` for license signing |
