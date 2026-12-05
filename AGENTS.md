# AGENTS.md

Instructions for AI coding agents (and humans) working in this repo. Read this before editing.

## Definition of done

`make check` passes. CI runs the same checks. Do not weaken a check to make it pass: fix the root cause, or open an issue explaining why the rule is wrong.

## Where things go

| Change | Edit | Then |
| --- | --- | --- |
| Lifecycle states, events or transitions | `specs/statecharts/*.json` | `make gen`, update TLA+ invariants if needed, `make tla` |
| HTTP endpoint or DTO | `api/openapi.yaml` | `make gen`, implement the generated interface in `backend/internal/adapters/httpapi` |
| SQL schema or query | new goose file in `backend/internal/adapters/postgres/migrations`, queries in `queries/` | `make gen` (sqlc), `make migrations`. Expand/contract only (ADR 0005) |
| Business rule | `backend/internal/domain` and `web/src/domain` | pure functions plus tests; property tests for invariants |
| Use case | `backend/internal/app`, `web/src/application` | depend on ports (interfaces/types), never on adapters |
| Feature flag | `specs/flags/flags.json` (owner and expiry required) | `make gen`, then use the typed `app.Flags` / `Flags` field (ADR 0006) |
| Colours, radii, fonts | tokens in `web/app/globals.css` | use token classes such as `bg-panel`; no inline styles, arbitrary colours or raw palette (ADR 0007) |
| Product problem, rating or PRD | `type::problem` issue, `docs/product/problems.md`, `docs/product/prd/` | see `docs/product/README.md` |
| I/O (DB, HTTP, clock, IDs, env) | adapters / `web/src/infrastructure` | wire in `backend/cmd/*` or `web/app/` only |

Never hand-edit generated files (`*_gen.go`, `*.gen.go`, `*.gen.ts`, `sqlcgen/`, `docs/statecharts/*.md`, `flags_gen.go`).

## Layer rules (enforced)

- Go: `domain` imports only pure stdlib; `app` imports `domain` + `context`; adapters never import each other; only `cmd/` wires things. Enforced by `backend/archtest` and depguard in `backend/.golangci.yml`.
- Web: `domain` → nothing but `domain` (and `xstate`); `application` → `domain`; `infrastructure` and `ui` never import each other; nothing in `src/` imports `app/`. Enforced by `web/.dependency-cruiser.cjs`.

## Banned on purpose

Each ban gives an error message that says what to do instead.

- Go core: `panic`, `time.Now`/timers, `os.Getenv`/`os.Exit`, `context.Background` outside `cmd/`, `math/rand`, package-level mutable vars (except `Err*`), goroutines/channels in domain/app, pointer receivers in domain/app, comments other than `//go:` directives.
- Web: `useEffect`/`useLayoutEffect`, class components, timers, `fetch`/`process.env` outside `app/`, `Date.now`/`new Date`/`Math.random`, `let`, mutation, loops, `throw`/`try`, `enum`, default exports outside `app/`, `default` switch cases, `any`, non-null `!`, `as unknown as`, comments, and all `eslint-disable` directives.

## Upgrade and rollback rules (enforced)

- Migrations are append-only, expand-only and reversible. `backend/archtest/migrations_test.go` rejects DROP, RENAME, type changes, `SET NOT NULL`, TRUNCATE and DELETE in Up unless the file is marked `-- tripmate:contract`. squawk (`make migrations`) rejects locking or unsafe DDL.
- Every release must run against the schema of the next one. CI `backend:rollback-compat` runs the previous release's repository contract against the new schema.
- New behaviour ships dark behind a feature flag and is enabled at runtime. Rolling back means turning the flag off, not reverting the database.

## API design rules

- Parse, don't validate: raw input becomes a domain value object (`ParseName`, `parseEvent`) once, at the edge.
- Return typed errors (`Result`, sentinel `Err*`), never stringly-typed failures.
- One way to do each thing: state changes go only through `Apply` / `applyEvent` driven by the statechart table.
- Concurrency is explicit: every write carries `expectedVersion`; conflicts are `409 version_conflict`.

## Workflow

1. Open or pick a GitLab issue.
2. Branch, write the failing test first, implement.
3. `make check`, push, open an MR with `Closes #N`.
