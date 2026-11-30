# Stoa Documentation

Complete architecture, product, brand, and engineering documentation for **Stoa**.

| Document | Audience | What it covers |
|---|---|---|
| [01-product-and-open-core.md](01-product-and-open-core.md) | Product, Founders | Positioning, Retail & F&B ICP, AGPL-3.0 + MIT Open Core strategy, Free/Pro/Enterprise limits, pricing guardrails |
| [02-architecture-hybrid-saas.md](02-architecture-hybrid-saas.md) | Architects, Infra | Go modular monolith, Postgres RLS, RustFS (S3), Hybrid 3-mode SaaS (Cells / Silos / Self-Hosted), Custom Domains, Ed25519 licensing |
| [03-plugin-sdk-and-marketplace.md](03-plugin-sdk-and-marketplace.md) | Plugin Devs, Core Eng | Hybrid runtime (`wazero` WASM + App Connectors), DB isolation, UI slots, Marketplace signing, MCP & AI Setup Assistant |
| [04-core-erp-and-pos-blueprint.md](04-core-erp-and-pos-blueprint.md) | Product, Full-Stack | Phase 1 Core ERP domain model, Guided 7-step Setup Wizard, Phase 2 Stoa POS plugin (offline-first, shift consolidation), M1–M5 roadmap |
| [05-brand-guidelines.md](05-brand-guidelines.md) | Design, Frontend | Locked V1 Sculpted Doric mark, Cobalt Duo palette, Sora + Plus Jakarta Sans typography, endorsed suite rules |
| [06-rfc-m1-foundation.md](06-rfc-m1-foundation.md) | Backend Engineers | M1 technical RFC: module dependency rules, Postgres RLS role setup, append-only ledger triggers, idempotency contract, API conventions |
| [07-self-hosted-setup-guide.md](07-self-hosted-setup-guide.md) | Operators, Self-Hosters | 5-minute Docker Compose deployment, RustFS setup, custom domain + Caddy TLS, backup/restore, upgrades, Pro license activation |
| [08-ci-cd.md](08-ci-cd.md) | Maintainers, Ops | GitHub Actions CI, GHCR images, Tailscale + forced-SSH deploys of `dev` and `main`, rollback, one-time setup |
| [ux-prototype.html](ux-prototype.html) | Product, Design | Interactive browser prototype of the 7-step Guided Setup Wizard, Core ERP Dashboard, Stoa POS, and Plugin Marketplace |
