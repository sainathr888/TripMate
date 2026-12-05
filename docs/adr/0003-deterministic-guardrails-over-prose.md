# ADR 0003: Deterministic guardrails over prose rules

Status: accepted

## Context
Nuanced APIs (effects, ambient time, mutable state, ad-hoc errors) are where humans and agents both make mistakes. Rules written only in docs get ignored.

## Decision
Every recurring review correction becomes a lint rule, an arch test or a type. Errors explain the fix. Inline suppressions are disabled (`noInlineConfig`, no `//nolint` exceptions in core). Comments are banned in source; intent goes in names, types, tests and ADRs.

## Consequences
New rules need a config change and a short reason in the error message. Rules are cheap to add and run fast enough for pre-commit.
