#!/usr/bin/env bash
# Runs the API, the web server and the basic-auth proxy. If any of them exits,
# the script exits non-zero and Fly restarts the machine.
set -euo pipefail

: "${TRIPMATE_DATABASE_URL:?is required}"
: "${REVIEW_BASIC_AUTH_USER:?is required}"
: "${REVIEW_BASIC_AUTH_PASSWORD:?is required}"

REVIEW_BASIC_AUTH_HASH="$(caddy hash-password --plaintext "$REVIEW_BASIC_AUTH_PASSWORD")"
export REVIEW_BASIC_AUTH_HASH
unset REVIEW_BASIC_AUTH_PASSWORD

pids=()
TRIPMATE_HTTP_ADDR=127.0.0.1:8080 /app/api &
pids+=("$!")
(cd /app/web && HOSTNAME=127.0.0.1 PORT=3000 TRIPMATE_API_URL=http://127.0.0.1:8080 exec node server.js) &
pids+=("$!")
caddy run --config /app/Caddyfile --adapter caddyfile &
pids+=("$!")

stopping=0
stop_all() { kill -TERM "${pids[@]}" 2>/dev/null || true; }
trap 'stopping=1; stop_all' TERM INT
wait -n || true
stop_all
wait || true
[ "$stopping" = 1 ] || exit 1
