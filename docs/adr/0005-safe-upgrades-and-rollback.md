# ADR 0005: Safe upgrades and rollback without data loss

## Status
Accepted

## Context
A release can fail after deploy. Rolling back must be fast and must never lose data. Reverting the database (running Down migrations in production) destroys any data written since the upgrade, so it can't be the rollback plan.

## Decision
1. **Rollback means redeploying the previous binary. The database is never rolled back.** This only works if release N-1 can run against schema N.
2. **Expand/contract migrations.**
   - *Expand* (release N): add tables, nullable columns, defaults and indexes. Release N writes both the old and new shapes.
   - *Contract* (release N+2 or later): remove the old shape once no deployable release reads it. The file must carry the `-- tripmate:contract` marker so reviewers see it.
3. **Enforced, not documented:**
   - `archtest/migrations_test.go`: names are contiguous, every migration has a Down section, and the Up section is expand-only unless the file is marked contract.
   - `scripts/lint-migrations.sh`: released migrations are append-only (no edits or deletes compared with the target branch), and squawk lints every Up section for locking or unsafe DDL on Postgres 17.
   - `tests/integration`: Up → Down → Up round trip in an isolated schema.
   - CI `backend:rollback-compat`: migrates to HEAD, then runs the repository contract tests from the **tip of the target branch** (the release being replaced) against that schema.
   - goose ignores database versions it doesn't know about, so an older binary starts cleanly on a newer schema.
4. **Behaviour changes ship dark behind feature flags** (ADR 0006). Rollback is usually a flag flip.
5. **Supply chain:** `govulncheck`, `pnpm audit --prod`, GitLab Dependency Scanning, SAST and Secret Detection run on every MR. Toolchain and dependency versions are pinned (`go.mod` tool directives, `pnpm-lock.yaml`, CI image tags).

## Consequences
- Renames take three releases (add the new column, dual-write and backfill, then drop the old one). That's the price of zero-data-loss rollback.
- Down migrations exist for local development and tests. They are not part of the production rollback plan.
