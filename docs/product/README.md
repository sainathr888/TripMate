# Product management

Problems, PRDs and delivery all live in this GitLab project.

| Artifact | Where | Source of truth for |
|---|---|---|
| Problem statement | Issue labelled `type::problem` (template: `Problem`) | Evidence and discussion for one problem |
| Problem portfolio and ratings | [`problems.md`](problems.md) | Scores, ranking, clusters |
| PRD | `docs/product/prd/NNNN-*.md`, changed only through MRs, plus a `type::prd` tracking issue (template: `PRD`) | Scope, requirements, metrics |
| Feature / bug / tech work | Issues labelled `type::feature`, `type::bug`, `type::tech` | Delivery |

## Flow
1. **Capture.** Open a `Problem` issue. It starts as `status::hypothesis`.
2. **Rate.** Score it with the rubric in [`problems.md`](problems.md) and add a row in an MR.
3. **Validate.** Move it to `status::validating` while interviews or experiments run, and record the evidence on the issue. It ends as `status::validated` or `status::rejected`.
4. **Specify.** Write a PRD for validated problems. A PRD's status (`Draft` → `Approved`) changes only through a reviewed MR.
5. **Deliver.** Break the PRD into `type::feature` issues that link back to the PRD issue. Feature MRs reference those issues with `Closes #N`.

## Labels (scoped, so each scope allows only one value)
- `type::` problem, prd, feature, bug, tech
- `status::` hypothesis, validating, validated, rejected
- `priority::` 1 (now), 2 (next), 3 (later)
- `theme::` cost, safety, companionship, discovery, planning

Recommended board: **Plan → Issue boards**, with lists for `status::hypothesis`, `status::validating` and `status::validated`, filtered by `type::problem`.
