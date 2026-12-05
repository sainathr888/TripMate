#!/usr/bin/env bash
# Creates or updates the review app for one merge request:
# a Neon branch for its database and a Fly app that runs deploy/review/Dockerfile.
set -euo pipefail

: "${CI_MERGE_REQUEST_IID:?run from a merge request pipeline}"
: "${FLY_API_TOKEN:?set the FLY_API_TOKEN or FLY_API_TOKEN_B64 CI/CD variable}"
: "${NEON_API_KEY:?set the NEON_API_KEY CI/CD variable}"
: "${NEON_PROJECT_ID:?set the NEON_PROJECT_ID CI/CD variable}"
: "${REVIEW_BASIC_AUTH_USER:?set the REVIEW_BASIC_AUTH_USER CI/CD variable}"
: "${REVIEW_BASIC_AUTH_PASSWORD:?set the REVIEW_BASIC_AUTH_PASSWORD CI/CD variable}"

app="${FLY_APP_PREFIX}-${CI_MERGE_REQUEST_IID}"
branch="mr-${CI_MERGE_REQUEST_IID}"
neon=(--project-id "$NEON_PROJECT_ID")

if ! neonctl branches get "$branch" "${neon[@]}" >/dev/null 2>&1; then
  neonctl branches create --name "$branch" "${neon[@]}" >/dev/null
fi
conn=(connection-string "$branch" "${neon[@]}")
[ -n "${NEON_DATABASE:-}" ] && conn+=(--database-name "$NEON_DATABASE")
[ -n "${NEON_ROLE:-}" ] && conn+=(--role-name "$NEON_ROLE")
database_url="$(neonctl "${conn[@]}")"

if ! flyctl status --app "$app" >/dev/null 2>&1; then
  flyctl apps create --name "$app" --org "$FLY_ORG"
fi

secrets=(
  "TRIPMATE_DATABASE_URL=$database_url"
  "REVIEW_BASIC_AUTH_USER=$REVIEW_BASIC_AUTH_USER"
  "REVIEW_BASIC_AUTH_PASSWORD=$REVIEW_BASIC_AUTH_PASSWORD"
)
if [ -n "${REVIEW_TRIPMATE_FLAGS:-}" ]; then
  secrets+=("TRIPMATE_FLAGS=$REVIEW_TRIPMATE_FLAGS")
elif grep -qw TRIPMATE_FLAGS <<<"$(flyctl secrets list --app "$app")"; then
  flyctl secrets unset --stage --app "$app" TRIPMATE_FLAGS >/dev/null
fi
flyctl secrets set --stage --app "$app" "${secrets[@]}" >/dev/null

flyctl deploy . \
  --app "$app" \
  --config deploy/review/fly.toml \
  --dockerfile deploy/review/Dockerfile \
  --remote-only --ha=false --yes --wait-timeout 10m
