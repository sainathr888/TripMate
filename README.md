# TripMate

Monorepo for TripMate: Go API, Next.js/React web app, PostgreSQL. It is built so that humans and AI agents get fast, deterministic feedback. Rules are enforced by tools, not by prose.

| Path | What lives there |
| --- | --- |
| `specs/statecharts/` | Statechart JSON. **Single source of truth** for lifecycles; generates Go, TS and Mermaid. |
| `specs/tla/` | TLA+ models that read the same statechart JSON and are model-checked with TLC. |
| `api/openapi.yaml` | HTTP contract. Generates the Go server stubs and the TS client types. |
| `backend/` | Go module, onion architecture (`internal/domain` → `internal/app` → `internal/adapters` → `cmd`). |
| `web/` | Next.js app, onion architecture (`src/domain` → `src/application` → `src/infrastructure` / `src/ui` → `app/`). |
| `docs/adr/` | Architecture decision records. |
| `docs/statecharts/` | Generated Mermaid diagrams. |

## Quick start

```bash
make db-up                    # postgres:17 on :5432
cp .env.example .env          # values used by the commands below
make hooks                    # enable the repo's pre-commit hook
make web-install
make check                    # everything CI runs
```

Run the stack locally:

```bash
cd backend && TRIPMATE_DATABASE_URL=... go run ./cmd/api
cd web && TRIPMATE_API_URL=http://localhost:8080 pnpm dev
```

## Make targets

| Target | Does |
| --- | --- |
| `make gen` | Regenerate code from `specs/` and `api/` (statecharts, feature flags, oapi-codegen, sqlc, openapi-typescript). Fails on expired flags. |
| `make migrations` | Migrations are append-only (vs `origin/main`), and squawk lints every Up section. |
| `make security` | `govulncheck` and `pnpm audit --prod`. |
| `make drift` | Fail if generated code differs from what is committed. |
| `make lint` | golangci-lint (depguard import bans, forbidigo API bans, gosec, exhaustive, …). |
| `make arch` | Go AST architecture tests and web dependency-cruiser layer rules. |
| `make test` | All Go tests with `-race` (needs Postgres). |
| `make coverage` | Go coverage with per-package thresholds (`backend/coverage.json`). |
| `make tla` | TLC model check of `specs/tla/TripLifecycle.tla`. |
| `make web-check` | Typecheck, ESLint, dependency-cruiser, Vitest with coverage thresholds. |

## Verification matrix

| Layer | Go | Web |
| --- | --- | --- |
| Static | golangci-lint, depguard, forbidigo, AST arch test | `tsc --strict`, ESLint (functional, bans), dependency-cruiser |
| Unit | domain + app tests | domain + application tests |
| Property | `rapid` | `fast-check` |
| Fuzz | `go test -fuzz` | — |
| Statechart | conformance test vs JSON | XState model, every simple path replayed through the domain |
| Functional | `httptest` against the real handler | Testing Library against `TripBoard` |
| Integration | repository contract against Postgres; migrations Up → Down → Up | — |
| Upgrade safety | expand-only, reversible migrations (archtest); squawk; previous release's contract against the new schema (`backend:rollback-compat`) | — |
| Coverage | `covergate` per package | Vitest thresholds per layer |
| Formal | TLC: no lost updates, legal steps, absorbing final states, monotonic versions | — |
| Security | GitLab SAST, Secret Detection, Dependency Scanning, gosec, govulncheck | GitLab SAST, Dependency Scanning, `pnpm audit` |

Feature flags: `specs/flags/flags.json` (ADR 0006). Theming: Tailwind tokens (ADR 0007). Upgrades and rollback: ADR 0005.

Not built yet (tracked as GitLab issues): mutation testing, Playwright e2e, contract tests against a running API, load tests, Lean proofs, runtime monitors.

## Backlog

The backlog lives in this project's GitLab issues. Use the issue templates in `.gitlab/issue_templates/`. MRs close issues with `Closes #N`. Problem statements, ratings and PRDs follow [`docs/product/`](docs/product/README.md).
