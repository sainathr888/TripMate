#!/usr/bin/env bash
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
dir="backend/internal/adapters/postgres/migrations"
base="${MIGRATIONS_BASE_REF:-origin/main}"

if git -C "$root" rev-parse --verify --quiet "$base" >/dev/null; then
  edited="$(git -C "$root" diff --name-status --diff-filter=MDR "$base"...HEAD -- "$dir")"
  if [ -n "$edited" ]; then
    echo "Released migrations are append-only. Add a new migration instead of editing:" >&2
    echo "$edited" >&2
    exit 1
  fi
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
for f in "$root/$dir"/*.sql; do
  awk '/^-- \+goose Down/{exit} {print}' "$f" > "$tmp/$(basename "$f")"
done
npx --yes squawk-cli@2.74.0 --pg-version=17 --assume-in-transaction "$tmp"/*.sql
