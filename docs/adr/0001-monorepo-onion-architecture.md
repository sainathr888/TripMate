# ADR 0001: Monorepo with onion architecture

Status: accepted

## Context
Go API, Next.js web and PostgreSQL change together around shared contracts. Agents work best when the directory tree says where code belongs.

## Decision
One GitLab repository. Each app uses onion layers: domain (pure) → application (use cases and ports) → adapters/infrastructure → composition root (`cmd/`, `app/`). Layer rules are enforced by depguard, an AST test (`backend/archtest`) and dependency-cruiser. Rules are not left to review.

## Consequences
Cross-cutting changes land in one MR with one pipeline. Adding a layer or a dependency means changing a rule file on purpose.
