# Stoa POS (First-Party Plugin)

**Stoa POS** is built as the first first-party plugin on top of the Stoa Plugin SDK (`app_connector` + offline-first React PWA) to dogfood every platform boundary before external developers build on Stoa Market.

## Core Design Principles

- **Offline-first cashier register:** Catalog, tax rules, and pending receipts live in local IndexedDB/SQLite so outlets keep selling when shop Wi-Fi drops.
- **Idempotent sync:** Every ticket carries a client-generated UUID `Idempotency-Key` so retries never duplicate sales or double-deduct stock.
- **Shift-level journal consolidation:** Individual receipts stay in `plugin_pos.orders` for item-level audit; closing a shift posts **1 consolidated Journal Entry + COGS/Recipe BOM stock batch** to `stoa-core`.

Full blueprint: [../../docs/04-core-erp-and-pos-blueprint.md](../../docs/04-core-erp-and-pos-blueprint.md).
