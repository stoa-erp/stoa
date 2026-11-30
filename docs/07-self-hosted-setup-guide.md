# 07 · Self-Hosted Setup Guide

Deploy Stoa (Go backend, PostgreSQL 17, RustFS, and Caddy) on one Linux VPS with Docker Compose.

## Minimum Hardware Requirements

| Scale | CPU | RAM | Disk (SSD) |
|---|---|---|---|
| Community (1 outlet, 3 users) | 2 vCPU | 2 GB | 20 GB |
| Pro (up to 10 outlets, 25 users) | 4 vCPU | 4–8 GB | 50 GB+ |

Software required: Docker Engine 26+ and Docker Compose v2.

## 1. Configure Environment

```bash
git clone https://github.com/stoa-erp/stoa.git
cd stoa
cp .env.example .env
```

Edit `.env` and replace every placeholder secret:

```bash
openssl rand -hex 32    # STOA_SESSION_SECRET
openssl rand -base64 24 # POSTGRES_PASSWORD, STOA_APP_DB_PASSWORD, RUSTFS_SECRET_KEY
```

Set your domain:

```env
STOA_BASE_DOMAIN=erp.yourcompany.id
STOA_ACME_EMAIL=ops@yourcompany.id
```

Keep `POSTGRES_USER` (`stoa_admin`) separate from `STOA_APP_DB_USER` (`stoa_app`) so the Go runtime connects as a non-superuser role with Row-Level Security enforced. Make sure `STOA_APP_DB_PASSWORD` matches the password inside `STOA_DATABASE_URL`, and `RUSTFS_SECRET_KEY` matches `STOA_S3_SECRET_KEY`.

## 2. Point DNS & Start Stack

1. Create an `A` record pointing `erp.yourcompany.id` to your VPS public IPv4 address.
2. Allow inbound TCP 80 and 443 on the firewall. Do not expose PostgreSQL (5432) or RustFS (9000) publicly; both stay on the internal `stoa-data` Docker network with no outbound internet access.
3. Start Stoa:

```bash
make compose-up
```

Caddy automatically obtains and renews Let's Encrypt TLS certificates for `STOA_BASE_DOMAIN`.

4. Verify health:

```bash
curl -fsS https://erp.yourcompany.id/healthz
# Expected: {"status":"ok"}
```

## 3. Complete the 7-Step Guided Setup Wizard

Open `https://erp.yourcompany.id` in your browser to run first-time onboarding:
1. Choose your preset (Retail, F&B / Cafe, Hybrid Retail + F&B, or General Trading).
2. Enter company profile and fiscal year.
3. Apply the 1-click Indonesian SAK EMKM Chart of Accounts template.
4. Enable tax presets (PPN 11%, PB1 10%, Service Charge).
5. Create your first outlet and default warehouse.
6. Import products and opening balances (CSV/Excel dry-run validator).
7. Activate Stoa POS (1 register included free in Community Open Core).

## 4. Activating a Self-Hosted Pro or Enterprise License

Community Open Core works without a license key (1 company, 1 outlet, 3 users, 1 POS register, unlimited transactions).

When you expand beyond 1 outlet or need official Indonesia tax/delivery plugins:
1. Place your signed Ed25519 key in `.env`:
   ```env
   STOA_LICENSE_KEY=stoa_lic_v1.<payload>.<signature>
   ```
2. Restart the `stoa` container:
   ```bash
   docker compose --env-file .env -f deploy/docker-compose.yml up -d stoa
   ```
3. Stoa verifies the signature locally offline. Your POS and accounting stay online even if your VPS loses internet access.

## 5. Backups & Disaster Recovery

Financial records and uploaded receipts live in two Docker volumes: `pgdata` (PostgreSQL) and `rustfs-data` (S3 objects). Back up both daily to an off-server location.

### Automated Daily Backup Example

```bash
#!/usr/bin/env bash
set -euo pipefail
STAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR=/var/backups/stoa
mkdir -p "$BACKUP_DIR"

# 1. Consistent logical PostgreSQL dump (runs via admin role)
docker compose --env-file /opt/stoa/.env -f /opt/stoa/deploy/docker-compose.yml \
  exec -T postgres pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB" \
  > "$BACKUP_DIR/stoa_db_${STAMP}.dump"

# 2. Sync RustFS bucket to off-server S3/B2/R2 using rclone or restic
# rclone sync stoa-rustfs:stoa-files offserver-backup:stoa-files/
```

### Restore Test

Test restores on a staging VPS at least once per quarter:

```bash
docker compose --env-file .env -f deploy/docker-compose.yml \
  exec -T postgres pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists \
  < stoa_db_YYYYMMDD_HHMMSS.dump
```

## 6. Swapping RustFS for Cloudflare R2 or AWS S3

Stoa talks standard S3 API (`aws-sdk-go-v2`). To move object storage off your VPS:
1. Update `STOA_S3_ENDPOINT` (HTTPS), `STOA_S3_REGION`, `STOA_S3_BUCKET`, `STOA_S3_ACCESS_KEY`, `STOA_S3_SECRET_KEY`, and `STOA_S3_USE_PATH_STYLE=false` in `.env`.
2. Sync existing files from RustFS to the target bucket.
3. Restart `stoa` and remove the local `rustfs` service.
