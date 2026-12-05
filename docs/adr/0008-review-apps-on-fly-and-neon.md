# ADR 0008: Review apps on Fly.io and Neon

## Status
Accepted

## Context
Reviewers need to try each merge request in a browser before it merges. The stack is a Next.js server (server actions, so not a static site), the Go API and Postgres. Previews must be private to the team and cost close to nothing while idle. There is no staging or production environment yet.

## Decision
- **GitLab Review Apps:** every MR pipeline runs `review:deploy`, which creates the GitLab environment `review/mr-<IID>`. The MR widget links to it. `review:stop` runs when the MR is merged or closed, and environments stop on their own after a week (`auto_stop_in`).
- **One Fly.io app per MR** (`tripmate-mr-<IID>.fly.dev`), built from `deploy/review/Dockerfile` on Fly's remote builder. One machine runs the API, the Next.js server and Caddy. Only Caddy is exposed; the API and web listen on localhost. The machine stops when idle and starts on the next request.
- **One Neon branch per MR** (`mr-<IID>`), branched from the project's default branch. The API runs migrations on start, as it does locally. The branch is deleted with the app.
- **Access:** Caddy asks for one shared username and password (HTTP basic auth). Per-MR `fly.dev` hostnames rule out Google login, because Google only accepts exact callback URLs and `fly.dev` cookies can't be shared across apps.
- **Configuration** comes from GitLab CI/CD variables (`FLY_API_TOKEN` without its `FlyV1 ` prefix, or `FLY_API_TOKEN_B64`, because the prefix contains a space that GitLab can't mask; `NEON_API_KEY`, `NEON_PROJECT_ID`, `REVIEW_BASIC_AUTH_USER`, `REVIEW_BASIC_AUTH_PASSWORD`). The review jobs are skipped until the tokens exist.

## Consequences
- Anyone with the shared password can open any preview. Moving to Google login needs a custom domain and a single auth gateway.
- Preview databases start empty apart from migrations.
- Anyone who can run pipelines on project branches can use the Fly and Neon tokens, because the variables can't be protected (MR branches aren't protected). Fork MRs don't get them.
- Staging and production are not covered. They will reuse the image, with their own ADR.
