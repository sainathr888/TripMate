# ADR 0002: Statecharts and OpenAPI are the source of truth

Status: accepted

## Context
Lifecycle logic copied into Go, TypeScript, SQL and docs drifts apart.

## Decision
`specs/statecharts/*.json` is validated (deterministic, reachable, no exits from final states) and generates the Go table, the TS table and a Mermaid diagram. `api/openapi.yaml` generates the Go server and the TS client types. The TLA+ model reads the same JSON. CI fails when generated code drifts.

## Consequences
A lifecycle change is a one-file edit plus `make gen`. Tests are checked against the statechart rather than against hand-written expectations.
