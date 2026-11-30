# 01 · Product, Positioning & Open Core Model

## Positioning

Stoa sits in the gap between **legacy customizable ERPs** (Odoo, ERPNext — powerful, painful UX, fragile upgrades) and **closed Indonesian SaaS suites** (Mekari Jurnal, Accurate, Majoo — clean UX, zero real extensibility, vendor lock-in).

- **User-facing promise:** Mekari-level clarity and speed for Retail & F&B accounting, stock, and POS, with a guided setup that gets a business running in hours instead of months.
- **Builder-facing promise:** Open-core Go codebase, self-hostable in one `docker compose up`, and an isolated plugin marketplace where developers can ship and sell vertical modules without touching core tables.

## First Target ICP: Retail & F&B (Indonesia)

1. **Single-outlet to growing SMB (1–3 outlets):** Coffee shops, bakeries, mini-marts, specialty retail. Needs clean cashflow, stock tracking, simple P&L, and a fast POS that works when shop Wi-Fi drops. Often starts on **Self-Hosted Free** or **SaaS Starter**.
2. **Multi-outlet chains (4–30 outlets):** Central kitchen / warehouse distributing to branches, recipe BOM & COGS tracking, inter-branch stock transfers, shift-level POS reconciliation, PPN/PPh compliance. Sweet spot for **SaaS Growth** or **Self-Hosted Pro License**.
3. **Enterprise / Franchise groups (30+ outlets or strict data residency):** Needs dedicated container isolation, custom domain white-labeling, SSO, SLA, and custom ERP connectors. Sweet spot for **SaaS Dedicated Silo** or **Self-Hosted Enterprise**.

---

## Open Core Strategy & Licensing Choice

### Open-Source License for `stoa-core` (Locked)

- **`stoa-core` (`backend/`, `frontend/`, `deploy/`): GNU AGPL-3.0.** Anyone can self-host, audit, and modify Stoa for free inside their own business. If a third-party hosting vendor resells Stoa as a competing cloud SaaS without a commercial agreement, AGPL requires them to open-source their modified SaaS. (Same proven Open Core pattern as Grafana, Cal.com, and Plane.)
- **Plugin SDK, CLI, and OpenAPI/MCP specs (`sdk/`): MIT License.** Third-party developers and agencies can build open-source or commercial plugins for Stoa Market with zero AGPL friction.

---

## Recommended Free vs. Paid Boundaries (Self-Hosted & SaaS)

### Design Rule: Never Cripple Core Accounting Trust

If the Free / Open-Source edition feels like a broken demo (e.g., locking out Balance Sheet, hiding export CSV, or capping transactions at 50/month), neither SMBs nor developers will adopt it.

**The golden rule of healthy Open Core:**
- **Keep Core Competence FREE:** Full double-entry accounting, basic inventory, standard financial reports, data export, Plugin SDK, and community plugins. A single-outlet business must be able to run real operations on Free forever.
- **Charge for Scale, Multi-Branch Governance, Compliance Automation, and Official Ecosystem:** Features that matter once a business has multiple outlets, multiple staff roles, tax filings, or enterprise compliance.

### Concrete Limitation Matrix (Recommendation)

| Capability | Community / Free (Self-Hosted OSS) | Pro (Self-Hosted License / SaaS Growth) | Enterprise (Dedicated Silo / Enterprise License) |
|---|---|---|---|
| **Companies (Legal Entities)** | **1 company** | Up to **3 companies** | Unlimited + Inter-company consolidation |
| **Outlets / Branches / Warehouses** | **1 outlet / 1 warehouse** | Up to **10 outlets / warehouses** (add-on per extra outlet) | Unlimited |
| **Active Users** | Up to **3 users** (Owner, Admin, Cashier) | Up to **25 users** (or per-seat pack) | Unlimited + Custom RBAC policies |
| **Transactions / Invoices / SKUs** | **Unlimited** *(never cap basic volume on self-hosted)* | Unlimited | Unlimited |
| **Core Accounting & Reports** | Full double-entry, SAK EMKM COA, P&L, Balance Sheet, Cash Flow, CSV/PDF export | + Multi-branch P&L comparison, budgeting, scheduled auto-reports | + Consolidated group reporting, auditor read-only portal |
| **Inventory & Recipe BOM** | Basic stock ledger, stock opname, simple recipe BOM | + Multi-warehouse transfers, central kitchen production orders, batch/expiry tracking | + Auto-replenishment rules, multi-warehouse valuation |
| **Stoa POS Plugin** | **1 active register** (offline-first, basic receipt, cash + manual QRIS) | **Multi-register**, shift consolidation, split bill, dynamic QRIS/EDC, promo engine | + KDS (Kitchen Display), franchise royalty split, custom POS hardware bridge |
| **Approval Workflows & Audit Log** | Basic 30-day activity log, 1-step approval | **1-year immutable audit log**, multi-level approval rules | **Unlimited audit retention**, SIEM/webhook export |
| **Plugin Marketplace** | Install **community & self-built plugins** freely + full local SDK | + **1-click Verified & Official Indonesia Plugins** (e-Faktur Coretax, GoFood/GrabFood, WhatsApp receipts) | + Private internal plugin registry, priority plugin sandbox quota |
| **Custom Domain & White-Label** | Single self-hosted domain (Stoa badge in footer/receipt) | **Custom domain on SaaS** + remove "Powered by Stoa" branding | Full white-label (custom login, custom email domain, branded mobile/PWA) |
| **Auth & Security** | Email/password + 2FA (TOTP) | + Google/Microsoft OAuth, IP allowlist | + SAML 2.0 / OIDC SSO, SCIM provisioning |
| **MCP & AI Setup Assistant** | Basic read-only MCP endpoint (bring your own LLM key) | Full read/write MCP + Guided AI Setup Assistant | Custom AI guardrails + org-wide audit of MCP actions |
| **Deployment & Support** | Community (GitHub/Discord) | Managed Multi-Tenant Cell SaaS or Self-Hosted Pro Key + Email/Chat SLA | **Dedicated Isolated Container (Silo)** or On-Prem Enterprise + SLA & pinned releases |

### Why These Exact Limits Work

1. **1 Company · 1 Outlet · 3 Users · Unlimited Transactions** is generous enough that a small coffee shop, retail store, or freelance developer testing Stoa gets full value immediately—building word-of-mouth and plugin ecosystem momentum.
2. **The moment a business opens Outlet #2, adds a 4th staff member, or needs e-Faktur Coretax / GoFood sync**, they already have revenue and clear ROI to upgrade to Pro.
3. **Never cap transaction count on Self-Hosted Free.** Nothing kills open-source trust faster than an ERP halting mid-month because a busy coffee shop hit "500 invoices/month". Cap by **organizational scale (outlets, companies, seats, enterprise plugins)** instead.

### Indicative Pricing Guardrails (IDR — To Validate Against Market)

- **SaaS Starter (1 outlet, 3 users):** Free trial 14 days, then ~Rp 149.000–249.000/month *(covers hosting convenience, backups, SSL, updates for non-technical SMBs who don't want to manage a VPS)*.
- **SaaS Growth / Pro (per outlet model, Mekari/Majoo style):** ~Rp 299.000–450.000/outlet/month.
- **Self-Hosted Pro License:** ~Rp 1.500.000–3.000.000/month (flat bundle e.g. up to 5–10 outlets, billed annually for lower admin overhead).
- **SaaS Dedicated Silo / Self-Hosted Enterprise:** Starting ~Rp 5.000.000+/month (covers dedicated container + DB + RustFS + SLA).
- **Plugin Marketplace Revenue Share:** 80% developer / 20% Stoa (or 85/15 early on to attract Indonesian plugin builders).
