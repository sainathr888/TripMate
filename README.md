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

## Review apps

Each MR gets a preview at `https://tripmate-mr-<MR number>.fly.dev`, behind a shared username and password. Use the **View app** button in the MR. Each preview has its own Neon database branch. The preview is removed when the MR is merged or closed (ADR 0008).

One-time setup:

1. Fly.io: run `fly tokens create org --name gitlab-review-apps`. The token starts with `FlyV1 `; drop that prefix (flyctl accepts the token without it) so GitLab can mask it. Alternatively store the whole token base64-encoded (`| tr -d '\n' | base64 -w0`) as `FLY_API_TOKEN_B64`.
2. Neon: create a project in `AWS Asia Pacific (Singapore)`. That matches `primary_region` in `deploy/review/fly.toml`. Copy the project ID (Settings → General) and create an API key (Account → API keys).
3. GitLab → Settings → CI/CD → Variables: add the variables below. Mark them **Masked**, and leave **Protected** unticked, because MR branches aren't protected.

| Variable | Value |
| --- | --- |
| `FLY_API_TOKEN` | Fly org token from step 1, without the `FlyV1 ` prefix (or `FLY_API_TOKEN_B64`, base64-encoded) |
| `NEON_API_KEY` | Neon API key |
| `NEON_PROJECT_ID` | Neon project ID |
| `REVIEW_BASIC_AUTH_USER` | Shared username for previews |
| `REVIEW_BASIC_AUTH_PASSWORD` | Shared password for previews (at least 8 characters from letters, digits and `@:.~-_+/=`, so GitLab can mask it) |
| `FLY_ORG` (optional) | Fly organization slug, default `personal` |
| `REVIEW_TRIPMATE_FLAGS` (optional) | `TRIPMATE_FLAGS` JSON for previews |
| `NEON_DATABASE`, `NEON_ROLE` (optional) | Needed only if the Neon project has more than one database or role |

The review jobs are skipped until a Fly token and `NEON_API_KEY` are set.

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

Feature flags: `specs/flags/flags.json` (ADR 0006). Theming: Tailwind tokens (ADR 0007). Upgrades and rollback: ADR 0005. Review apps: ADR 0008.

Not built yet (tracked as GitLab issues): mutation testing, Playwright e2e, contract tests against a running API, load tests, Lean proofs, runtime monitors.

## Backlog

The backlog lives in this project's GitLab issues. Use the issue templates in `.gitlab/issue_templates/`. MRs close issues with `Closes #N`. Problem statements, ratings and PRDs follow [`docs/product/`](docs/product/README.md).
