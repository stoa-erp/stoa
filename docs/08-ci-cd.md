# 08 · CI/CD

How code gets from a pull request to the dev and production deployments of Stoa.

| Branch | GitHub environment | Host dir | Compose project |
|---|---|---|---|
| `dev` | `dev` | `/opt/stoa-dev` | `stoa-dev` |
| `main` | `production` | `/opt/stoa` | `stoa` |

Flow: `feature/*` → PR to `dev` → PR to `main`. Both branches deploy automatically once CI passes. Both stacks can share one host, as long as each has its own `STOA_PORT`.

## Pipeline

`.github/workflows/ci.yml` runs on every PR into `dev` or `main`, and by hand. It has three jobs:

- **go**: checks the Go version matches `deploy/Dockerfile`, then runs `gofmt -s`, `go vet`, `go test -race` and `govulncheck`.
- **secrets**: gitleaks over the full git history (`.gitleaks.toml` allowlists only `replace_with_*` placeholder values).
- **image**: checks both compose files parse, runs `shellcheck` on the host scripts, and builds the Docker image.

Pull requests from forks run CI with a read-only token and no secrets. Nothing in `ci.yml` needs a secret.

`.github/workflows/deploy.yml` runs on push to `dev` or `main`:

1. **verify**: calls `ci.yml`.
2. **image**: builds once, pushes `ghcr.io/stoa-erp/stoa:sha-<commit>` and `:<branch>`, and outputs the digest.
3. **deploy**: a GitHub-hosted runner joins your Tailscale tailnet as `tag:ci`, then SSHes to `stoa-deploy@$DEPLOY_HOST`. stdin carries a short-lived GHCR read token and nothing else. The command is only `deploy <image@digest> <sha>`.
4. **smoke test**: `GET $PUBLIC_URL/healthz` must return 200.

Production is picked by `github.ref == 'refs/heads/main'`, not `ref_name`, so a tag named `main` can't select it.

Merging `dev` into `main` builds the image again, because the merge commit is a different commit. Promoting the exact dev digest would need fast-forward-only merges. Not worth it yet.

## Host side

### What CI can and cannot change

CI sends an image digest and a git sha on the command line, and a short-lived registry token on stdin. The migrations are embedded in the image. The compose files and Caddy config live root-owned in `/etc/stoa/deploy`, installed from a reviewed checkout by [`deploy/host/install.sh`](../deploy/host/install.sh).

`stoa-deploy` is in the `docker` group, which is root on the host. If CI could ship a compose file, anyone who can push to `dev` could mount `/opt/stoa` or the docker socket and take over prod. As it stands, a push controls only what runs inside `read_only`, `cap_drop: ALL` containers with no host mounts, for that branch's environment. One of those containers, `migrate`, connects to that environment's database as the Postgres superuser (see [Known limits](#known-limits)).

Each CI key is pinned in `~stoa-deploy/.ssh/authorized_keys` (owned by root, so the deploy user can't edit it). A line looks like this:

```
restrict,from="100.64.0.0/10,fd7a:115c:a1e0::/48",command="/usr/local/bin/stoa-deploy dev" ssh-ed25519 AAAA... gha-stoa-dev
```

The two ranges are Tailscale's address space. The dev key can't deploy to prod, neither key can open a shell, and logins from addresses outside Tailscale's ranges are refused.

After changing [`deploy/host/stoa-deploy`](../deploy/host/stoa-deploy), `deploy/*.yml`, `deploy/Caddyfile*`, or `deploy/caddy-common.caddy`, run this on the host as root, from the merged commit:

```bash
deploy/host/install.sh
```

Then re-run the latest deploy job so the stacks pick up the new config.

### What a deploy does

1. Checks that the image is a `ghcr.io/stoa-erp/stoa@sha256:…` digest and the sha is 40 hex characters. Extra arguments are rejected.
2. Writes the image reference to `<dir>/releases/<sha>/IMAGE`.
3. Pulls the image with a throwaway `DOCKER_CONFIG`, so the token never reaches `~/.docker`.
4. Points `<dir>/current` at the release, then runs `docker compose -p <project> -f docker-compose.yml -f compose.tunnel.yml up -d --wait` in `/etc/stoa/deploy`. The one-shot `migrate` service runs `stoa migrate up` first; `stoa` only starts if it exits 0.
5. Keeps the last 5 releases.

If the stack is not healthy within 180 s, the script prints `ps` and the last 50 log lines. It then restores whatever was live before (the previous release, or the previous image when the same sha was redeployed), deletes the bad release and exits non-zero. The workflow goes red.

Postgres and RustFS are not recreated on a normal deploy. Only `migrate` and `stoa` are recreated.

### Migrations

`stoa migrate up` applies the goose migrations embedded in the binary, connecting as the Postgres admin role (`STOA_MIGRATE_DATABASE_URL`, built from `POSTGRES_USER`/`POSTGRES_PASSWORD` in compose). It then creates or updates the runtime role `STOA_APP_DB_USER` as `NOSUPERUSER NOBYPASSRLS` and re-applies its grants, so new tables are covered without a separate step. The password is sent as a SCRAM-SHA-256 verifier, never in plaintext. An existing role that is a member of another role, or owns objects, is refused. `stoa` never gets the admin credentials; it connects as the runtime role. Because the admin password goes into a URL, `POSTGRES_USER` and `POSTGRES_PASSWORD` must be URL-safe (`openssl rand -hex 24`).

A database created before the runner existed (00001 applied by the old initdb mount) has no `goose_db_version` table. Record it once, then deploy as usual:

```bash
cd /etc/stoa/deploy && STOA_IMAGE=$(cat /opt/stoa/current/IMAGE) docker compose -p stoa \
  --env-file /opt/stoa/.env -f docker-compose.yml -f compose.tunnel.yml run --rm migrate migrate baseline
```

Use an image that has the `migrate` command (any image built after it was added). `baseline` refuses unless every 00001 tenant table has forced RLS and its `tenant_isolation` policy, so it can't mark an empty database as migrated. It doesn't take the migration lock, so run it while no deploy is in progress.

### Secrets

`<dir>/.env` (mode 600, owner `stoa-deploy`) holds every runtime secret. Generate it on the host and never put it in GitHub. To change a value, edit the file and re-run the latest deploy job.

Start from [`.env.example`](../.env.example) and add the tunnel settings:

- `STOA_BIND`: the private address the tunnel connector reaches.
- `STOA_PORT`: unique per stack.
- `STOA_TRUSTED_PROXY`: the connector's address as a CIDR.

### Tunnel mode

The deploy assumes the host is not exposed directly: a Cloudflare Tunnel (or another proxy that sets `Cf-Connecting-Ip`) terminates TLS and forwards to Caddy. [`deploy/compose.tunnel.yml`](../deploy/compose.tunnel.yml) swaps Caddy's public 80/443 and ACME for plain HTTP on `STOA_BIND:STOA_PORT`, using [`deploy/Caddyfile.tunnel`](../deploy/Caddyfile.tunnel).

Both Caddyfiles import [`deploy/caddy-common.caddy`](../deploy/caddy-common.caddy), so the security headers and the `/internal/*` and `/readyz` blocks can't drift apart. `X-Real-IP` comes from `Cf-Connecting-Ip`, which is trusted only from `STOA_TRUSTED_PROXY`. Requests from any other host get their own address.

## Operations

```bash
# What is live
sudo -u stoa-deploy stoa-deploy prod status

# Go back one release (code only, no DB rollback)
sudo -u stoa-deploy stoa-deploy prod rollback

# Logs
cd /etc/stoa/deploy && docker compose -p stoa --env-file /opt/stoa/.env -f docker-compose.yml -f compose.tunnel.yml logs -f stoa
```

To redeploy a commit, re-run its **deploy** job in GitHub Actions. A re-run reuses that run's image digest.

## Known limits

- **`migrate` runs as the Postgres superuser.** Whoever can push to a branch runs code with superuser rights on that environment's database during the deploy (for example `COPY ... TO PROGRAM` inside the postgres container, or disabling the ledger triggers). A dedicated non-superuser owner role for migrations would close this; it needs a one-time host step to create the role and move ownership.
- **Don't roll back to an image without `stoa migrate`.** Older binaries ignore the `migrate up` arguments and start the server, so the one-shot service never exits and the deploy times out.
- **Rollback is code only, and migrations are forward-only.** Rolling back to an image older than the schema works only while the old code tolerates the new schema; its `migrate up` reports no pending migrations and exits 0. Write migrations that the previous release can live with (add columns, don't rename or drop them in the same release).
- **Dev and prod on one host share one Unix user.** The boundary between them is the forced command plus the host-owned compose files, not file permissions. Give dev its own host or VM to make that separation real.
- **Old images are not pruned.** Run `docker image prune` when disk gets tight. Images for the 5 kept releases are needed for rollback.

## One-time setup

### Host (as root, from a checkout of `main`)

1. Create the user and give it docker access:
   ```bash
   useradd --system --create-home --home-dir /var/lib/stoa-deploy --shell /bin/bash stoa-deploy
   usermod -aG docker stoa-deploy
   passwd -l stoa-deploy
   ```
2. Run `deploy/host/install.sh`.
3. Create `/opt/stoa-dev/.env` and `/opt/stoa/.env` (mode 600, owner `stoa-deploy`, each dir with a `releases/` subdir).
4. Generate one ed25519 key pair per environment. Put the public halves in a root-owned `/var/lib/stoa-deploy/.ssh/authorized_keys`, pinned as shown above.
5. Route each public hostname through your tunnel to `STOA_BIND:STOA_PORT`.

### Tailscale

Add to the policy file, with your host's tailnet address:

```jsonc
"tagOwners": { "tag:ci": ["autogroup:admin"] },
"grants": [
  { "src": ["tag:ci"], "dst": ["<host tailnet IP>"], "ip": ["tcp:22"] }
]
```

Then create an OAuth client with the `auth_keys` (write) scope, limited to tag `tag:ci`. The ACL is the real gate: `from=` in `authorized_keys` admits any tailnet address.

### GitHub

Put every secret in an environment, not at repo level: a repo-level secret is readable by a workflow on any branch. `DEPLOY_HOST` and `DEPLOY_KNOWN_HOSTS` are secrets rather than variables because run logs of a public repo are public and only secrets are masked.

| Where | Name | Value |
|---|---|---|
| Environment `dev`, deployment branches: `dev` only | secret `DEPLOY_HOST` | host's tailnet IP |
| | secret `DEPLOY_KNOWN_HOSTS` | `ssh-keyscan -t ed25519 <DEPLOY_HOST>` output line |
| | secret `DEPLOY_SSH_KEY` | dev private key |
| | secrets `TS_OAUTH_CLIENT_ID`, `TS_OAUTH_SECRET` | Tailscale OAuth client |
| | variable `PUBLIC_URL` | dev site URL |
| Environment `production`, deployment branches: `main` only (no tags) | secrets `DEPLOY_HOST`, `DEPLOY_KNOWN_HOSTS` | same as dev |
| | secret `DEPLOY_SSH_KEY` | prod private key |
| | secrets `TS_OAUTH_CLIENT_ID`, `TS_OAUTH_SECRET` | Tailscale OAuth client |
| | variable `PUBLIC_URL` | production site URL |

Then:

- Settings → Actions → General: set workflow permissions to "Read repository contents", and require approval for workflows from outside collaborators.
- Protect `dev` and `main` so these CI checks must pass: `Go fmt, vet, test, vulncheck`, `Secret scan (gitleaks)` and `Docker image and compose config`. Protection on `dev` is effectively a deploy gate, since every push to `dev` goes live.
- After the first image push, set the `stoa` package in GHCR to public so self-hosters can pull it.
