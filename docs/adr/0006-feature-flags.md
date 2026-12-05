# ADR 0006: Feature flags through OpenFeature, declared in one spec

## Status
Accepted

## Context
Safe releases (ADR 0005) need behaviour changes to ship dark and to be turned off without a deploy. Free-form string keys scattered through the code rot: typos fail silently, and stale flags pile up.

## Decision
- **One source of truth:** `specs/flags/flags.json`. Each flag has a kebab-case `key`, a `description`, a `default`, an `owner` (a GitLab handle), an `expires` date and its `surfaces` (`backend`, `web`).
- **Generated typed access:** `cmd/flaggen` generates `internal/app/flags_gen.go` (the `app.Flags` snapshot and `FlagSource` port), `internal/adapters/flags/flags_gen.go` (OpenFeature evaluation) and `web/src/application/flags.gen.ts`. Code never sees a raw flag key.
- **Expiry is enforced:** `make gen` (and so CI drift) fails once a flag is past `expires`. The fix is to delete the flag and the losing code path, or extend it in an MR with a reason.
- **Vendor-neutral:** OpenFeature SDKs (`go-sdk`, `@openfeature/server-sdk`). Today the provider is in-memory, with overrides from `TRIPMATE_FLAGS` (a JSON object; unknown keys are rejected at startup). Swapping to GitLab Feature Flags (Unleash-compatible) or flagd only changes the composition roots.
- **Layering:** domain and app never import OpenFeature (depguard). Use cases take a `FlagSource` and read `app.Flags` fields. The web reads flags only in `app/`.
- **Failure mode:** evaluation errors fall back to the spec default.

## Consequences
- Adding a flag means editing the spec, running `make gen`, and using the typed field. The compiler finds every use when the flag is removed.
