# Engineering requirements and evidence register

Status: Research / migration checkpoint. Requirements below are proposed; no completed runtime acceptance.

| ID | Requirement | Action / acceptance evidence |
|---|---|---|
| ENG-01 | Independent repository | Pinned source and path inventory, separate dev history, no old business docs, live database records or secrets; inherited IAM/workspace schema and source allowed under BC-D23/24. |
| ENG-02 | Root Go + app | go.mod and main.go (package main) at root, app package; no backend/frontend root split. |
| ENG-03 | Reproducible build | Generate npm lock via registry, review dependencies/licenses, npm ci, typecheck/lint/test/build; Go version verify, gofmt, go test ./..., compile. |
| ENG-04 | Contract inventory | Map actual services/schemas to retained Bescom requirements; document request, response, authorization and stable error codes before implementing. |
| ENG-05 | Identity & sessions | Threat model: fixation, CSRF, expiry, rotation, revocation, account switching, proof replay, browser context. Server authoritative; no plaintext secrets; independent cookies/OAuth. |
| ENG-06 | Workspace scope | Personal exclusive to User; Team is membership/invitation boundary (BC-D31); account, workspace ID, current Team authority and applicable action permission checked for every protected action. URL per-tab, no global active workspace. Concurrent tests across two tabs and revoked membership. |
| ENG-07 | Data model | R02 identity, ownership, access, source provenance, lifecycle and portability before migrations. PostgreSQL constraints validated with real invariants; parameterized SQL; transactions. |
| ENG-08 | Code ownership | Router -> handler -> operation -> DB; app route -> view -> service -> transport; one canonical owner, local form state, typed contracts, no speculative wrapper. Inspect callers, remove dead code only with evidence. |
| ENG-09 | Runtime safety | Request size/time limits, cancellation, structured errors and request IDs; graceful shutdown; readiness reflects dependencies. Rate limits and quotas tied to actual workload. |
| ENG-10 | Resource isolation | Scoped cache keys, stale response guards, correct drafts, optimistic version checks where needed; concurrent edits must not silently overwrite. |
| ENG-11 | Human value | No default focus/mode management UI, no automatic cognitive replacement, no usage metrics treated as proficiency; compare actual user behavior with existing tools. |
| ENG-12 | Deployment | Build only artifacts, same origin ingress, TLS, static cache, API fallback exclusions, non-root container if used, secret injection, rollback/version compatibility. |
| ENG-13 | Data governance | Source rights, consent, personal/shared visibility, export/deletion, backup/restore and AI scope; audit sensitive access. |
| ENG-14 | Evidence | Record exact commit, commands, outcomes and known gaps. No invented benchmark, tests, CI, security or production acceptance. |
| ENG-15 | Agent continuity | New agent resolves current branch/revision, requirements/decisions/queue and scoped skills; handoff/evidence updates atomically; no account-memory dependency; verify AE-01–14; reconstruct product context and distinguish claim/evidence/decision before continuing. |

## Development order
1. Confirm R02–R05 domain boundaries and minimal product use cases.
2. Audit imported frontend end-to-end, remove irrelevant account fields and adapt routes only against accepted requirements.
3. Establish backend configuration, HTTP contract, DB migration and identity/access design.
4. Implement smallest complete vertical slices with verified UI and API behavior.
5. Establish build and deployment pipeline once build/runtime contract is proven.

Agent workflow: [lifecycle](agent-workflow.md) and [evaluation cases](agent-evaluation.md). No live agent eval run yet.

## Database refactor amendment — 2026-12-08

User-directed active order is database baseline -> identity/auth/session -> team/workspace -> integrity/performance -> migration/SQLC -> backend organization -> acceptance. Product research remains paused; see [database entry](database/README.md) and [queue](database/refactor.md). ENG-05/06/07/08/10/13/14 still apply. Naming and table/column admission standards in database/standards.md; candidate SQL in physical-design.md is not acceptance. No tests/build/benchmark executed by documentation checkpoint.
