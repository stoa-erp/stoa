# Changelog

All notable changes to Stoa are documented in this file. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- Bootstrapped Stoa monorepo structure (`backend/`, `frontend/`, `sdk/`, `plugins/stoa-pos/`, `deploy/`, `docs/`, `assets/brand/`).
- Locked brand identity: **Stoa** V1 Sculpted Doric Rising Cut mark, **Cobalt Duo** palette (`#2563EB` / `#1E3A8A`), **Sora** + **Plus Jakarta Sans** typography, and standalone SVG assets.
- Added complete product, architecture, plugin SDK, Core ERP + POS blueprint, M1 technical RFC, and self-hosted setup documentation (`docs/01` through `docs/07`).
- Added initial M1 PostgreSQL migration (`backend/migrations/00001_m1_foundation.sql`) with Row-Level Security (RLS), immutable double-entry ledger triggers, append-only stock ledger, recipe BOM, and idempotency key store.
- Added minimal compiling Go bootstrap server (`backend/cmd/stoa/main.go`) with `/healthz`, `/readyz`, graceful `SIGTERM` shutdown, and typed tenant host resolution middleware.
- Added hardened self-hosted Docker stack (`deploy/Dockerfile`, `deploy/docker-compose.yml`, `deploy/Caddyfile`) targeting PostgreSQL 17, RustFS (S3), and Caddy On-Demand TLS.
- Added interactive UX & 7-step Guided Setup Wizard HTML prototype (`docs/ux-prototype.html`).
- Established dual licensing: AGPL-3.0 for `stoa-core` (`LICENSE`) and MIT for the Plugin SDK (`sdk/LICENSE`).
