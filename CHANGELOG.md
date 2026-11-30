# Changelog

All notable changes to Stoa are documented in this file. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- CI on GitHub Actions (`.github/workflows/ci.yml`): gofmt, go vet, `go test -race`, govulncheck, gitleaks, shellcheck, a compose config check and a Docker build. All actions are pinned to commit SHAs.
- Automatic deploys (`.github/workflows/deploy.yml`): `dev` goes to the dev environment and `main` to production. Each commit's image goes to GHCR (`ghcr.io/stoa-erp/stoa`). It is deployed by digest over Tailscale SSH through a forced-command host script (`deploy/host/stoa-deploy`) that waits for health checks and restores the previous release on failure.
- Host-owned deploy config: `deploy/host/install.sh` installs the compose files, Caddy config and Postgres init into root-owned `/etc/stoa/deploy`. CI ships only the image digest and the migration SQL, so a push can't change container config.
- Cloudflare Tunnel mode for the compose stack (`deploy/compose.tunnel.yml`, `deploy/Caddyfile.tunnel`): Caddy serves plain HTTP on a private bind and trusts `Cf-Connecting-Ip` only from `STOA_TRUSTED_PROXY`.
- `docs/08-ci-cd.md`: pipeline, host layout, operations, known limits and one-time setup.
- Contributor License Agreement (`CLA.md`), signed through CLA Assistant on the first pull request.
- Bootstrapped Stoa monorepo structure (`backend/`, `frontend/`, `sdk/`, `plugins/stoa-pos/`, `deploy/`, `docs/`, `assets/brand/`).
- Locked brand identity: **Stoa** V1 Sculpted Doric Rising Cut mark, **Cobalt Duo** palette (`#2563EB` / `#1E3A8A`), **Sora** + **Plus Jakarta Sans** typography, and standalone SVG assets.
- Added complete product, architecture, plugin SDK, Core ERP + POS blueprint, M1 technical RFC, and self-hosted setup documentation (`docs/01` through `docs/07`).
- Added initial M1 PostgreSQL migration (`backend/migrations/00001_m1_foundation.sql`) with Row-Level Security (RLS), immutable double-entry ledger triggers, append-only stock ledger, recipe BOM, and idempotency key store.
- Added minimal compiling Go bootstrap server (`backend/cmd/stoa/main.go`) with `/healthz`, `/readyz`, graceful `SIGTERM` shutdown, and typed tenant host resolution middleware.
- Added hardened self-hosted Docker stack (`deploy/Dockerfile`, `deploy/docker-compose.yml`, `deploy/Caddyfile`) targeting PostgreSQL 17, RustFS (S3), and Caddy On-Demand TLS.
- Added interactive UX & 7-step Guided Setup Wizard HTML prototype (`docs/ux-prototype.html`).
- Established dual licensing: AGPL-3.0 for `stoa-core` (`LICENSE`) and MIT for the Plugin SDK (`sdk/LICENSE`).

### Changed
- Contributors now branch from and open pull requests against `dev` (`CONTRIBUTING.md`).
- Builder image moved from Go 1.24.4 (out of support; govulncheck found 36 reachable stdlib vulnerabilities) to Go 1.26.11.
- The `stoa` compose service runs `${STOA_IMAGE:-stoa:local}`, and the migrations mount reads `${STOA_MIGRATIONS_DIR:-../backend/migrations}`, so the same file works for local builds and for CI deploys.
- The internal-path block and security headers moved into `deploy/caddy-common.caddy`, which both Caddyfiles import.

### Fixed
- The `stoa` healthcheck in `deploy/docker-compose.yml` was missing `CMD`, so `docker compose` refused to start the stack.
- RustFS crash-looped on `chmod /data` under `cap_drop: ALL`. It now gets back only `CHOWN`, `FOWNER`, `SETUID` and `SETGID`, the four its entrypoint needs.
