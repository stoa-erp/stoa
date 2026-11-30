# 02 · Hybrid SaaS, Tech Stack & Licensing Architecture

## Tech Stack (Boring, Maintainable, Single-Binary Core)

The primary constraint is **maintainability by a small team** while keeping self-hosted setup as simple as `docker compose up`.

| Layer | Choice | Why |
|---|---|---|
| **Backend** | **Go** (Modular Monolith) + `chi` + `huma` (OpenAPI 3.1) | Single compiled binary (~25–40 MB RAM idle), goroutine-level panic recovery, typed OpenAPI schemas generated directly from Go structs for SDKs and MCP |
| **Database** | **PostgreSQL 17+** + `pgx` + `sqlc` + `goose` | Strict ACID transactions for double-entry accounting, native Row-Level Security (RLS) for multi-tenancy, JSONB for custom fields, type-safe SQL with zero ORM magic |
| **Background Jobs & Events** | **River** (Postgres-backed queue in Go) | Zero extra broker infra on day 1; transactional outbox guarantees an event is never emitted unless the DB commit succeeds |
| **Object Storage** | **S3-compatible (`aws-sdk-go-v2`)**, **RustFS** as default | Portable storage layer. Self-hosted and VPS cells run RustFS; cloud/enterprise deployments can swap to Cloudflare R2 or AWS S3 with env vars only |
| **Frontend** | **React + TypeScript + Vite + TanStack Router/Query + Tailwind + shadcn/ui** | Clean Mekari-grade UX, SPA architecture fits offline-first POS (IndexedDB/PWA), largest Indonesian developer pool for Marketplace UI plugins |
| **Edge Proxy / TLS** | **Caddy** (default & self-hosted) / **Cloudflare for SaaS** (large scale) | Native On-Demand TLS for tenant custom domains without per-domain SSL fees early on |

---

## Hybrid 3-Mode Deployment (One Codebase, Zero Forks)

Running 1 container per tenant for every Rp 200k/month SMB destroys margins, complicates schema migrations across thousands of instances, and introduces cold-start lag for POS cashiers. Instead, Stoa runs the **exact same Go binary and Docker image** across three isolation modes:

```mermaid
flowchart TD
    Req["Incoming Request<br/>(app.stoa.id / erp.client.com)"] --> Edge["Edge Router (Caddy / CF for SaaS)"]
    Edge --> CP["Control Plane<br/>(Domain Map, Auth SSO, Billing, Cell Router)"]
    CP -->|"SMB / Growth Tenants"| Cell1["Shared Cell #1<br/>(Stateless Go Pool + PG RLS + RustFS)"]
    CP -->|"SMB / Growth Tenants"| Cell2["Shared Cell #2<br/>(Isolated Blast Radius)"]
    CP -->|"Enterprise Silo Tenants"| Silo["Dedicated Silo Container<br/>(1 Tenant = 1 Go + 1 PG + 1 Bucket)"]
    Self["Self-Hosted Client VPS<br/>(docker compose: Go + PG + RustFS + Caddy)"] -.->|"Optional 24h Heartbeat &amp; Plugin Pull"| CP
```

### Mode 1: Shared Multi-Tenant Cells (Default SaaS — SMB & Growth)
- Tenants are packed into **Cells** (e.g., 100–300 tenants per Cell, each Cell owning its own Go app pool, PostgreSQL cluster, and RustFS bucket).
- **Blast radius containment:** If Cell #2 suffers a database issue or traffic spike, Cell #1 and Cell #3 stay completely unaffected.
- **Database isolation:** Every core table carries `tenant_id UUID NOT NULL` and enforces **PostgreSQL Row-Level Security (RLS)**. Every DB transaction begins with `SET LOCAL app.current_tenant = '<uuid>'`. Even if an engineer forgets a `WHERE tenant_id = ?` clause, PostgreSQL blocks cross-tenant reads/writes.
- **Storage isolation:** Keys are strictly prefixed `tenants/{tenant_id}/{module}/{uuid}` with server-side path validation.

### Mode 2: Dedicated Silo Container (Enterprise SaaS)
- Identical Go binary deployed as a dedicated container + dedicated PostgreSQL instance + dedicated RustFS bucket (`STOA_DEPLOY_MODE=single_tenant`).
- Justified at enterprise margins (Rp 5jt+/month): supports pinned release versions, custom backup windows, heavy custom plugins, and contractual blast-radius isolation.

### Mode 3: Self-Hosted (Open Core & Licensed)
- Distributed as a minimal `docker-compose.yml`: `stoa-app`, `postgres`, `rustfs`, and `caddy`.
- Because tenant data is logically clean, moving a customer from **SaaS Shared Cell → Dedicated Silo → Self-Hosted** (or the reverse) is a single logical tenant export/import tool (`stoa-cli tenant export/import`).

---

## Six Scalability Foundations Required on Day 1

1. **Zero local filesystem state:** The Go container must be disposable. Uploads go straight to S3 (RustFS), sessions live in Postgres/Redis, scheduled tasks run via River.
2. **Idempotency keys on every write endpoint:** POS terminals in retail/F&B outlets drop Wi-Fi constantly. Clients attach `Idempotency-Key: <uuid>`; the server stores key + response hash for 24h so retries never duplicate sales or double-deduct stock.
3. **Append-only ledgers (Accounting & Inventory):** Never run blind `UPDATE accounts SET balance = balance + X` or `UPDATE stock SET qty = qty - 1` across concurrent POS registers. Write immutable `journal_lines` and `stock_moves`, backed by periodic balance snapshots and row-level locks only on stock reservation when strict negative-stock blocking is enabled.
4. **Control Plane vs. Data Plane split:** Keep signup, billing, tenant-to-cell routing, custom domain registry, and license signing in a thin **Control Plane** separate from the core ERP **Data Plane**.
5. **Per-tenant rate limits & query timeouts:** Prevent one tenant bulk-importing 50,000 SKUs or running a 5-year unindexed report from starving other tenants in the same Cell (`statement_timeout`, token-bucket rate limiter per `tenant_id`).
6. **Sandboxed plugin execution:** Third-party plugins never run in-process inside the Go host runtime (see [03-plugin-sdk-and-marketplace.md](03-plugin-sdk-and-marketplace.md)).

---

## Custom Domain Architecture (`erp.kopinusantara.id`)

1. **Tenant DNS setup:**
   - Tenant adds `CNAME erp.kopinusantara.id -> edge.stoa.id`.
   - Tenant adds `TXT _stoa-verify.erp.kopinusantara.id -> <token>` to prove ownership and prevent subdomain takeover.
2. **Automated SSL/TLS:**
   - **Stage 1 (VPS / low cost):** Caddy **On-Demand TLS** calling our internal `/internal/tls/verify?domain=...` endpoint (`ask` directive). Caddy only issues Let's Encrypt certs for verified active tenant domains, blocking rate-limit abuse.
   - **Stage 2 (High scale):** **Cloudflare for SaaS (Custom Hostnames)** for global edge TLS, DDoS protection, and caching.
3. **Tenant resolution middleware in Go:**
   - Read `Host` header → check local LRU / Redis cache → resolve `{tenant_id, cell_url, primary_domain}` → inject into `context.Context`.
4. **Critical custom-domain edge cases to handle early:**
   - **Auth/Session isolation:** Scope cookies per origin (`erp.kopinusantara.id`), using a short-lived one-time OAuth/token handoff if a user logs in from `accounts.stoa.id`.
   - **Dynamic URL generation:** Never hardcode `app.stoa.id` in password reset emails, WhatsApp invoice links, or thermal receipt QR codes—always read `tenant.PrimaryDomain`.
   - **POS PWA offline cache:** Browser IndexedDB is bound to the origin URL. Warn admins before switching custom domains and provide a guided cashier re-sync flow.

---

## Self-Hosted Licensing Mechanics (Ed25519 Offline-First)

To enforce Open Core Pro/Enterprise boundaries cleanly without hostile DRM:

1. **Offline Cryptographic Verification:**
   - Control Plane signs a JSON license payload using an **Ed25519 private key**.
   - Go ERP binary embeds only the **Ed25519 public key** and validates `STOA_LICENSE_KEY` (or `/etc/stoa/license.json`) locally on startup and periodically in memory.
   - Payload includes: `org_name`, `tier`, `max_companies`, `max_outlets`, `max_users`, `enabled_features[]`, `registry_access`, `issued_at`, `expires_at`, `grace_days`.
2. **Zero-downtime resilience:** Because verification is local, a Control Plane outage or lost store internet never shuts down a client's self-hosted ERP or POS.
3. **Optional 24h heartbeat:** Pulls revocation lists and authenticates the instance against the **Official Stoa Plugin Registry** (tax/Coretax updates, verified plugins, security patches).
4. **Graceful expiry (never lock client accounting data):**
   - Days 1–14 past expiry: warning banner for admins only; everything keeps running.
   - After grace period: block adding new outlets/users beyond Community caps and pause official plugin auto-updates. **Existing transactions, POS operation on existing data, and full CSV/PDF ledger exports stay accessible forever.**
