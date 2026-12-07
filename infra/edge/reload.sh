#!/bin/sh
# Validate and apply sites/ changes without dropping connections.
set -eu
cd "$(dirname "$0")"
docker compose exec -T caddy caddy validate --config /etc/caddy/Caddyfile
docker compose exec -T caddy caddy reload --config /etc/caddy/Caddyfile
