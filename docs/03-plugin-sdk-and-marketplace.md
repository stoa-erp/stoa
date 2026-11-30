# 03 · Plugin SDK, Marketplace & MCP Architecture

## Why Most ERP Plugin Systems Fail (and What Stoa Does Instead)

- **Odoo's trap:** Plugins directly `ALTER TABLE` core tables and monkey-patch core Python classes. Result: every major ERP upgrade breaks 40% of client modules.
- **Go's trap:** Go's built-in `plugin.Open` package is Linux-only, breaks if the Go compiler version or a single dependency hash differs, cannot unload memory, and panics crash the entire host process. **Stoa will never use Go's native `plugin` package.**

### Stoa's Core Contract
1. **Core owns the truth:** Accounting ledgers, stock movements, contacts, products, and auth belong strictly to `stoa-core` and are mutated only through versioned typed service APIs.
2. **Isolated plugin storage:** A plugin gets either its own Postgres schema (`plugin_<slug>.*`, provisioned automatically on install for self-hosted/silo) or a scoped Key-Value / Document API via Core (for multi-tenant SaaS cells). Plugins never touch `core.*` tables directly.
3. **Crash & resource isolation:** A buggy plugin cannot panic, OOM, or stall the Go core host.

---

## Hybrid Plugin Runtime (2 Extension Tiers)

Different plugins have very different needs. A PPN tax formatter should not need its own Docker container; a GoFood real-time order bridge cannot run cleanly inside a tiny sandbox. Stoa supports two unified tiers under **one manifest format (`stoa-plugin.json`)**:

### Tier 1 — Embedded WASM Plugins (`wazero` in Go)
Best for: **Business rules, tax calculators, invoice/receipt templates, custom validators, light webhooks, approval hooks.**
- Compiled to WebAssembly (developers write in **Go / TinyGo, Rust, or TypeScript/AssemblyScript**).
- Runs inside `wazero` (pure Go, zero CGo) with strict CPU instruction limits, memory cap (e.g., 32 MB), and execution timeout (e.g., 200 ms).
- **Installation:** True 1-click install from Marketplace—download signed `.wasm` + `stoa-plugin.json` into RustFS, activate per tenant in <1 second, zero container restart!

### Tier 2 — Out-of-Process App Connectors (HTTP / gRPC + Webhooks + OAuth)
Best for: **Heavy modules & external integrations** — e.g., **Stoa POS**, GoFood/GrabFood sync, Tokopedia/Shopee sync, Midtrans/Xendit QRIS, WhatsApp Business CRM, hardware printer bridges.
- Runs as an independent service (hosted by the plugin vendor for SaaS, or spun up as a sidecar container via `stoa-cli` for Self-Hosted).
- Language-agnostic: developers can build in **Go, TypeScript/Node, Python, or Rust**.
- Communicates with `stoa-core` via:
  - **OAuth 2.0 scoped tokens** (explicit permission grant on install, e.g., `inventory:read`, `pos.shift:write`, `journal:create_draft`).
  - **Signed Events / Webhooks** pushed reliably from Core's River transactional outbox (`order.completed`, `stock.below_min`, `invoice.posted`, `shift.closed`).
  - **Idempotent REST/OpenAPI APIs** (generated directly from Go `huma` structs).

---

## Frontend UI Extension Model

Good UX dies if every plugin renders an ugly, inconsistent iframe. Stoa provides **two clean UI levels**:

1. **Declarative UI Extensions (Preferred for 80% of plugins):**
   - Plugins declare structured UI slots in `stoa-plugin.json`: sidebar menu entries, invoice detail action buttons, product form custom tabs, settings forms, and dashboard KPI widgets.
   - Core renders them natively with Stoa's **shadcn/ui + Tailwind** components—guaranteed consistent UX, dark/light compatibility, and zero XSS risk.
2. **Sandboxed Custom Views (For rich apps like Stoa POS or Kitchen Display):**
   - Full React/JS bundle mounted into a dedicated workspace route (`/apps/<plugin-slug>/*`) inside a sandboxed origin/iframe with a typed **Stoa Bridge SDK** (`@stoa/ui-sdk`) for auth context, theme tokens, toast notifications, and navigation.

---

## Plugin Manifest (`stoa-plugin.json`) Example

```json
{
  "id": "id.stoa.efaktur-coretax",
  "name": "e-Faktur & Coretax Indonesia",
  "version": "1.2.0",
  "runtime": "wasm",
  "entry": "dist/plugin.wasm",
  "permissions": [
    "invoices:read",
    "contacts:read",
    "storage:write_plugin_bucket"
  ],
  "hooks": [
    "invoice.before_post",
    "tax.export_monthly"
  ],
  "ui_slots": [
    { "slot": "sidebar.plugins", "label": "e-Faktur Coretax", "route": "/plugins/coretax" },
    { "slot": "invoice.actions", "label": "Export Coretax XML", "action": "export_xml" }
  ],
  "mcp_tools": [
    "coretax.validate_npwp",
    "coretax.generate_monthly_xml"
  ]
}
```

---

## Marketplace Governance & Developer Experience (DX)

For third-party developers to actually build on Stoa:
1. **`stoa-cli` local dev harness:** `stoa plugin init my-plugin` → scaffolds a Go or TypeScript template + starts a local hot-reloading Stoa Core sandbox in 30 seconds.
2. **Signed packages & verification tiers:**
   - **Community / Unverified:** Installable freely on Self-Hosted (via URL or `.stoa-pkg` archive) with clear permission prompts.
   - **Verified Marketplace:** Code/manifest reviewed, Ed25519-signed by Stoa Registry, installable with 1 click on both SaaS and Self-Hosted.
   - **Official (1st-Party):** Maintained by Stoa (e.g., `Stoa POS`, `e-Faktur Coretax`, `Indonesian Bank Statement Parser`).
3. **Permission review screen:** Just like mobile app stores or GitHub Apps, admins see exact scopes requested (`Read Invoices`, `Create Draft Journals`) before enabling a plugin for their tenant.

---

## MCP & AI Setup Assistant (Low Priority — Designed-In Early)

We will **not** spend MVP months building AI chatbots. Instead, we design the service layer cleanly so MCP is almost free to turn on later:

1. **Shared Typed Command Layer:** Every Core ERP mutation (`company.configure`, `coa.apply_template`, `warehouse.create`, `product.bulk_import`, `tax.configure_ppn`) is a single typed Go command with JSON Schema validation and RBAC checks.
2. **Built-in MCP Server (Streamable HTTP):** Exposes approved Core commands + plugin-declared `mcp_tools` over MCP, authenticated via user/API OAuth token—inheriting the exact same RBAC and Postgres RLS isolation!
3. **AI Setup Assistant (Future Phase):**
   - Reads the tenant's **Guided Setup Checklist** state (`3/7 complete`).
   - Helps non-technical retail/F&B owners onboard via conversation or file upload: *"Here is my menu price list Excel and 3 outlet addresses—set up my products, SAK EMKM COA, and PB1 10% tax."*
   - **Strict Human-in-the-Loop rule:** AI only prepares a **Preview Plan / Draft Batch**. The owner clicks **Approve & Apply** before any master data or opening balance is committed to the ledger.
