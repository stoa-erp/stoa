# Stoa Repository Rules

Tracker: seira-mahrus (project `STOA`)

## Project Identity & Architecture Boundaries

- **Product:** Stoa is an open-core modular ERP in Go (modular monolith), PostgreSQL (RLS), S3-compatible storage (RustFS default), and a React + TypeScript frontend.
- **License boundary:**
  - `backend/`, `frontend/`, and `deploy/` are licensed under AGPL-3.0 (`LICENSE`).
  - `sdk/` is licensed under MIT (`sdk/LICENSE`) so third-party developers can build open-source or commercial plugins freely. Never import AGPL-only internal packages into `sdk/`.
- **Modular monolith boundary:**
  - Packages under `backend/internal/modules/<name>` must not query another module's PostgreSQL tables directly. Cross-module calls go through explicit Go interfaces or transactional River domain events.
  - Plugins never alter or write directly to core tables. Core owns accounting and inventory truth.

## Non-Negotiable Engineering Invariants

1. **Tenant isolation:** Every tenant-owned table has `tenant_id UUID NOT NULL` with PostgreSQL `ENABLE ROW LEVEL SECURITY` and `FORCE ROW LEVEL SECURITY`, plus composite `(tenant_id, id)` foreign keys. The Go runtime must connect as a `NOSUPERUSER NOBYPASSRLS` role (`stoa_app`) and set `SET LOCAL app.current_tenant = '<uuid>'` inside each transaction.
2. **Append-only ledgers:** Posted `journal_entries`, `journal_lines`, `stock_moves`, and `audit_logs` are immutable. Corrections use reversal entries or compensating adjustment moves. Never `UPDATE`, `DELETE`, or `TRUNCATE` posted financial rows.
3. **Idempotency:** All write endpoints that POS or plugins call must accept and enforce `Idempotency-Key`.
4. **S3 portability:** Talk standard S3 API (`aws-sdk-go-v2`) only. Never couple application code to RustFS-specific internals.
5. **No Go native `plugin` package:** Plugins run exclusively via `wazero` (WASM) or out-of-process App Connectors (HTTP/gRPC + OAuth + Webhooks).
6. **Offline-safe licensing:** Ed25519 license verification runs locally. Never hard-lock or corrupt tenant financial data when a license expires.

## Documentation & Workflow Rules

- Write all documentation, code comments, commit messages, and ADRs in English.
- Update `CHANGELOG.md` for every user-facing, API, schema, or behavior change.
- Run `go test -race ./...` and security/slop checks before marking implementation tickets done.
