#!/usr/bin/env bash
# Install (or update) the host side of the Stoa deploy, as root, from a reviewed checkout:
#   sudo deploy/host/install.sh
# CI never ships these files. Run this again whenever deploy/host/stoa-deploy,
# deploy/*.yml, deploy/Caddyfile*, deploy/caddy-common.caddy or deploy/postgres-init/ change.
set -euo pipefail
[[ $(id -u) -eq 0 ]] || { echo "run as root" >&2; exit 1; }
src=$(cd "$(dirname "$0")/.." && pwd)
dst=/etc/stoa/deploy

install -o root -g root -m 755 "$src/host/stoa-deploy" /usr/local/bin/stoa-deploy
install -o root -g root -m 755 -d "$dst" "$dst/postgres-init"
install -o root -g root -m 644 -t "$dst" \
  "$src/docker-compose.yml" "$src/compose.tunnel.yml" \
  "$src/Caddyfile" "$src/Caddyfile.tunnel" "$src/caddy-common.caddy"
install -o root -g root -m 755 -t "$dst/postgres-init" "$src/postgres-init/02-create-app-role.sh"
echo "installed stoa-deploy and $dst from $src"
