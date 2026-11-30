# 05 · Stoa Brand Guidelines

Locked: 2026-11-30.

## Identity Core

- **Name:** Stoa (from Ancient Greek *Στοά*, the colonnaded commercial gallery of Athens).
- **Mark:** V1 (Sculpted Doric Rising Cut). A flat abacus slab and flared Doric capital flow into three arched vertical flutes, cut along a `-0.52` upward diagonal plane with a curved two-tone shadow facet.
- **Suite Architecture (Mekari pattern):** One shared mark and parent wordmark with product labels:
  - `Stoa Core`: double-entry accounting, inventory, tax, and master data.
  - `Stoa POS`: offline-first retail & F&B register (first-party plugin).
  - `Stoa Market`: third-party plugin marketplace and developer SDK.
  - `Stoa Pilot`: MCP server and guided AI setup assistant.

## Color System (Cobalt Duo)

Use two flat colors per surface: no gradients, drop shadows, or third accent colors inside the mark.

### Logo Tokens

| Context | Color 1 (Lit Plane) | Color 2 (Shadow Facet) | SVG Asset |
|---|---|---|---|
| Light surfaces (white, slate-50, B2B invoices) | `#2563EB` (Bright Cobalt) | `#1E3A8A` (Deep Cobalt) | [stoa-mark-light.svg](../assets/brand/stoa-mark-light.svg) |
| Dark surfaces (Dark Navy `#0B1528` sidebar) | `#FFFFFF` (Pure White) | `#60A5FA` (Sky Cobalt) | [stoa-mark-dark.svg](../assets/brand/stoa-mark-dark.svg) |
| App Icon / Favicon (on `#1D4ED8` tile) | `#FFFFFF` (Pure White) | `#93C5FD` (Ice Cobalt) | [stoa-favicon.svg](../assets/brand/stoa-favicon.svg) |
| Monochrome (thermal receipts, stamps, 1-color print) | `currentColor` | `currentColor` | [stoa-mark-mono.svg](../assets/brand/stoa-mark-mono.svg) |

### UI & Semantic Tokens

| Role | Token | Hex | Usage |
|---|---|---|---|
| Primary Action | `--stoa-primary` | `#1D4ED8` | Primary buttons, active navigation, links |
| Primary Hover | `--stoa-primary-deep` | `#1E3A8A` | Hover states, deep emphasis, shadow facet |
| Primary Soft Tint | `--stoa-primary-soft` | `#EFF6FF` | Selected rows, active chips, callouts |
| Sidebar / Chrome Ink | `--stoa-navy` | `#0B1528` | Dark ERP sidebar, POS top bar, dark header blocks |
| Body Text | `--stoa-ink` | `#0F172A` | Primary headings and financial figures |
| Muted Text | `--stoa-muted` | `#475569` | Secondary labels, helper copy |
| Surface Background | `--stoa-bg` | `#F8FAFC` | Workspace canvas behind white cards |
| Border | `--stoa-line` | `#E2E8F0` | Cards, table dividers, inputs |
| Semantic Success | `--stoa-ok` | `#10B981` | Posted journals, synced POS, positive cashflow |
| Semantic Warning | `--stoa-warn` | `#F59E0B` | Low stock alerts, expiring licenses, due bills |
| Semantic Danger | `--stoa-bad` | `#EF4444` | Overdue invoices, negative stock errors, voids |

## Typography

| Role | Font Family | Weights | Styling Rules |
|---|---|---|---|
| Wordmark & Display Headings | Sora | `700`, `800` | Wordmark: `Stoa` (`font-weight: 800`, `letter-spacing: -0.03em`). Endorsed module label in `700` `#1D4ED8` (e.g., `Stoa Core`). |
| UI Body, Forms & Tables | Plus Jakarta Sans | `400`, `500`, `600`, `700` | Enable `font-variant-numeric: tabular-nums` on every Rupiah amount, SKU quantity, and ledger column so digits align vertically. |
| Document IDs & Code | `SF Mono` / `JetBrains Mono` | `500`, `600` | Invoice numbers (`INV/2026/11/0412`), SKUs, API keys, custom domain hostnames. |

## Usage Rules

1. **Clearspace:** Keep at least `0.25 × mark height` clear around the pillar mark on all four sides.
2. **Minimum Size:** Digital minimum `16×16 px` (use [stoa-favicon.svg](../assets/brand/stoa-favicon.svg) on browser tabs); print minimum `8 mm` height.
3. **Geometry lock:** Do not add a rectangular base beneath the flutes, rotate the mark, or add a third color inside the pillar silhouette.
4. **White-label SaaS & Self-Hosted:** On Pro/Enterprise custom domains, tenant company logos replace the sidebar header mark; Stoa branding remains only inside System Info and Plugin Marketplace unless fully white-labeled on Enterprise.
