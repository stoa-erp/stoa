# 04 · Core ERP & Stoa POS Plugin Blueprint

## Phased Build Strategy

Do not build ERP and POS simultaneously from scratch. Build **Core ERP first** so accounting, inventory, and plugin contracts are rock-solid, then build **Stoa POS as the first first-party plugin** to dogfood the Plugin SDK under real retail and F&B pressure.

---

## Phase 0 — Platform Kernel & Guided Setup UX

What makes Stoa feel closer to Mekari than Odoo is **eliminating blank-screen paralysis**:

1. **Multi-Company, Multi-Branch & RBAC:**
   - Hierarchy: `Tenant -> Company (PT/CV/UMKM) -> Branch / Outlet -> Warehouse / Location`.
   - Pre-built Indonesian business role templates: `Owner`, `Finance/Accounting`, `Warehouse/Central Kitchen`, `Outlet Manager`, `Cashier`.
2. **Immutable Audit Trail & Document Sequences:**
   - Every ledger post, stock adjustment, void, and permission change records `actor_id`, `ip`, `before_hash`, `after_hash`, `timestamp`.
   - Configurable numbering (`INV/2026/11/0001`, `PO/JKT/2026/0012`) with gap-free fiscal sequences for posted tax invoices.
3. **Interactive Guided Setup Wizard (7-Step Onboarding Checklist):**
   - Step 1: Business Type Preset (**Retail**, **F&B / Cafe**, **Hybrid Retail + F&B**, or **General Trading**).
   - Step 2: Company Profile, NPWP (optional for UMKM), Fiscal Year, Base Currency (`IDR`).
   - Step 3: **1-Click Indonesian COA Template** (SAK EMKM UMKM vs. General Corporate) with plain-language Indonesian/English descriptions.
   - Step 4: Tax Presets (**PPN 11%**, **PB1 / Pajak Restoran 10%**, Service Charge 5–10%, PPh 21/23/Final UMKM 0.5%).
   - Step 5: Outlets & Warehouses (with automatic default stock location per outlet).
   - Step 6: Products & Opening Balances (smart CSV/Excel mapper with dry-run validation before import).
   - Step 7: Optional Plugin Activation (e.g., activate **Stoa POS** or connect **Bank/QRIS accounts**).

---

## Phase 1 — Core ERP Scope (Lean, Finance & Stock Solid)

### 1. Master Data
- **Contacts:** Customers, Vendors, Suppliers (with payment terms, NPWP, credit limits).
- **Catalog / Products:**
  - Simple SKU (barcodes, multiple UoM like `box -> pack -> pcs` with conversion factors).
  - **Variants** (for Retail: size, color, flavor).
  - **Recipe / Bill of Materials (BOM)** (for F&B: `Es Kopi Susu = 18g Espresso Bean + 120ml Milk + 25ml Aren Syrup + 1 Cup + 1 Lid`) — lives in Core Inventory so COGS stays accurate across both POS and wholesale orders!
- **Price Lists:** Per-outlet pricing, wholesale vs. retail tiers, channel pricing (dine-in vs. delivery apps).

### 2. Accounting & General Ledger (Append-Only Double-Entry)
- **Immutable Journals:** Draft → Posted. Once posted, **never `UPDATE` or `DELETE`**—corrections create a linked Reversal Entry + Adjustment Entry.
- **Sub-ledgers:** Accounts Receivable (AR), Accounts Payable (AP), Cash & Bank accounts with statement import (BCA/Mandiri/BRI/BSI CSV) and reconciliation matching.
- **Core Reports (Real-time, per-company & per-outlet filter):**
  - Trial Balance, General Ledger
  - Profit & Loss (Laba Rugi) — including per-outlet comparison
  - Balance Sheet (Neraca)
  - Cash Flow (Arus Kas)
  - AR/AP Aging
- **Period Closing:** Monthly/Annual soft-lock and hard-lock so past financial statements never silently drift.

### 3. Sales & Purchasing (Clean Order Flows)
- **Sales (Order-to-Cash):** Quote (optional) → Sales Order → Delivery Note → Customer Invoice → Payment Receipt.
- **Purchasing (Procure-to-Pay):** Purchase Order → Goods Receipt Note (GRN) → Vendor Bill → Outgoing Payment.
- Supports partial deliveries, partial payments, returns/credit notes, and landed cost allocation (delivery fees distributed into inventory unit cost).

### 4. Inventory (Append-Only Stock Ledger)
- Every movement creates an immutable `stock_move` (`from_location`, `to_location`, `qty`, `unit_cost`, `ref_doc`).
- **Valuation:** Weighted Average Cost (default for Indonesian Retail & F&B — simple, accurate, accountant-approved) with FIFO option later.
- **Operations:** Inter-warehouse transfers (Central Kitchen → Outlet with in-transit state), Stock Opname / Cycle Count (auto-generates variance journal to Shrinkage/COGS), Minimum Stock alerts.

---

## Phase 2 — Stoa POS as the First First-Party Plugin

Building **Stoa POS** strictly through the Stoa Plugin SDK validates our platform boundaries before inviting external developers.

### Core Design Requirements Prepared Early for POS

1. **Offline-First Local Register (Zero Downtime When Shop Wi-Fi Dies):**
   - POS runs as a fast **React PWA** (tablet/desktop browser or wrapped lightweight Electron/Tauri shell for USB thermal printers).
   - Stores product catalog, prices, tax rules, and pending receipts in local **IndexedDB / SQLite**.
   - When internet drops, cashiers keep selling uninterrupted. When internet returns, the local queue syncs orders with **UUID Idempotency Keys** to `stoa-core`.
2. **Shift-Level Journal Consolidation (Preventing Ledger Bloat):**
   - A busy coffee shop prints 800 receipts/day. Posting 800 separate accounting journals clogs the General Ledger.
   - Instead, Stoa POS records individual tickets in `plugin_pos.orders` (full auditability down to the cup) and **posts 1 consolidated Journal Entry per Register Shift Close** to Core Accounting:
     - Debit: Cash Drawer, QRIS Clearing, EDC Clearing, GoFood/GrabFood Receivable
     - Credit: Sales Revenue (by category), PB1/PPN Tax Payable, Service Charge Payable
     - Plus consolidated **COGS & Stock Deduction** batch (exploding F&B Recipe BOMs into raw ingredient stock moves).
3. **Retail vs. F&B Capabilities (Phased Inside POS Plugin):**
   - **POS v1 (Retail + Quick-Service F&B):** Fast barcode scan + touch grid, product variants & modifiers (`Less Ice`, `Oat Milk +6k`), discounts/promos, split payments (Cash + QRIS + EDC), shift open/close with blind cash count & variance report, ESC/POS thermal receipt printing (58mm/80mm) + WhatsApp digital receipt hook.
   - **POS v2 (Full-Service F&B Add-on):** Table layout & open bills, Kitchen Display System (KDS) / kitchen ticket routing (Bar vs. Kitchen), order-type pricing (Dine-In / Takeaway / Delivery).
4. **Hardware Bridge (Local Lightweight Agent):**
   - Optional tiny Go binary (`stoa-print-bridge`) running on the cashier PC/Raspberry Pi to talk directly to USB/LAN/Bluetooth ESC/POS thermal printers and cash drawers without browser WebUSB permission headaches.

---

## Suggested MVP Execution Sequence (Parallel Long-Term Pace)

| Milestone | Deliverable | Exit Criteria |
|---|---|---|
| **M1 · Foundation** | Go modular monolith skeleton, Postgres RLS, Auth/RBAC, RustFS storage, Setup Wizard shell, Docker Compose self-host | Single `docker compose up` boots Stoa with working multi-tenant RLS & guided setup |
| **M2 · Core Ledger & Stock** | Master Data, Double-Entry Accounting (SAK EMKM), Sales/Purchase flows, Append-Only Inventory + Recipe BOM | Real Indonesian UMKM can record daily purchases, sales, stock opname, and export accurate P&L + Balance Sheet |
| **M3 · Plugin Engine v1** | `wazero` WASM runner, App Connector OAuth + River Webhooks, UI slots, `stoa-cli` dev harness | Sample 1st-party tax/receipt plugin installs in 1 click without touching core code |
| **M4 · Stoa POS v1** | Offline-first Retail & Quick-Service F&B POS plugin with shift consolidation to Core Ledger | Live pilot in 1–2 real cafes/retail shops handling full daily shifts including offline recovery |
| **M5 · Hybrid SaaS & Market** | Control Plane, Caddy On-Demand TLS Custom Domains, Ed25519 Pro Licensing, Public Marketplace + MCP Setup Assistant | First paying SaaS & Self-Hosted Pro tenants live |
