#!/bin/sh
set -euo pipefail

echo "[run.sh] Starting service"

echo "[run.sh] Running DB migrations"
goose -dir ./db/migrations postgres "${DATABASE_URL}" up

echo "[run.sh] Starting Go app"
/app/bin/app &

echo "[run.sh] Starting Caddy (entry point)"
exec caddy run --config /etc/caddy/Caddyfile
