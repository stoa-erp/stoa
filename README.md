<p align="left">
  <img src="assets/brand/stoa-mark-light.svg" alt="Stoa" width="56" height="56">
</p>

# Stoa

Open-core modular ERP in Go for Retail and F&B operations, with a 7-step guided setup, offline-first POS, and a sandboxed plugin marketplace.

Stoa starts with a lean double-entry Core ERP (accounting, inventory, recipe BOM, sales, purchasing, and onboarding), then builds Stoa POS as a first-party plugin on the same SDK. One Go binary runs multi-tenant SaaS Cells, dedicated Enterprise Silos, and self-hosted Docker Compose deployments.

## Product Suite

| Product | Role | License |
|---|---|---|
| Stoa Core | Multi-branch accounting, inventory, recipe BOM, tax presets, guided setup | AGPL-3.0 (Open Core) |
| Stoa POS | Offline-first Retail & F&B register, shift consolidation (1st-party plugin) | Open Core (1 register free) |
| Stoa Market | Verified plugin registry (`wazero` WASM + HTTP/Webhook App Connectors) | SDK is MIT |
| Stoa Pilot | MCP server gateway & human-in-the-loop AI setup assistant (low priority) | Open Core / Pro |

## Tech Stack

- **Backend:** Go 1.24 (modular monolith, `chi` + `huma` OpenAPI 3.1, `sqlc` + `pgx`)
- **Database:** PostgreSQL 17 with Row-Level Security (RLS) + River transactional job queue
- **Object Storage:** S3-compatible via `aws-sdk-go-v2` (RustFS by default; portable to R2 / S3)
- **Frontend:** React + TypeScript + Vite + TanStack Router/Query + Tailwind CSS + shadcn/ui
- **Edge & Custom Domains:** Caddy (On-Demand TLS) or Cloudflare for SaaS

## Repository Layout

```text
stoa/
├── assets/brand/        # Locked Stoa V1 Cobalt Duo SVG assets
├── backend/             # Go modular monolith (cmd/, internal/platform/, internal/modules/, migrations/)
├── frontend/            # React + TypeScript SPA workspace
├── sdk/                 # MIT-licensed Plugin SDK, manifest schemas, and example plugins
├── plugins/stoa-pos/    # First-party Stoa POS plugin workspace (dogfooding the SDK)
├── deploy/              # Hardened Dockerfile, docker-compose.yml (RustFS + PG + Caddy), Caddyfile
└── docs/                # Architecture, Open Core model, M1 RFC, setup guide & UX prototype
```

## Quick Start (Local Backend Skeleton)

```bash
cp .env.example .env
make test
make run-backend
```

For full self-hosted Docker Compose deployment (PostgreSQL + RustFS + Caddy), see [docs/07-self-hosted-setup-guide.md](docs/07-self-hosted-setup-guide.md). CI and the dev/production deploys are described in [docs/08-ci-cd.md](docs/08-ci-cd.md).

## Documentation

- [Documentation Index](docs/README.md)
- [01 · Product, Positioning & Open Core Limits](docs/01-product-and-open-core.md)
- [02 · Hybrid SaaS, Tech Stack & Licensing Architecture](docs/02-architecture-hybrid-saas.md)
- [03 · Plugin SDK, Marketplace & MCP Architecture](docs/03-plugin-sdk-and-marketplace.md)
- [04 · Core ERP & Stoa POS Plugin Blueprint](docs/04-core-erp-and-pos-blueprint.md)
- [05 · Stoa Brand Guidelines (V1 Cobalt Duo + Sora)](docs/05-brand-guidelines.md)
- [06 · Technical RFC: M1 Foundation, RLS & Append-Only Ledgers](docs/06-rfc-m1-foundation.md)
- [07 · Self-Hosted Setup Guide](docs/07-self-hosted-setup-guide.md)
- [Interactive UX & 7-Step Setup Prototype](docs/ux-prototype.html)

## License

- Core ERP (`backend/`, `frontend/`, `deploy/`): GNU Affero General Public License v3.0 ([LICENSE](LICENSE)). Commercial self-hosted Pro/Enterprise licenses cover multi-outlet scale, official Indonesia tax/delivery plugins, and dedicated SaaS silos.
- Plugin SDK (`sdk/`): MIT License ([sdk/LICENSE](sdk/LICENSE)).
