# Engineering requirements and evidence register

This document owns ENG-01–15. Use the [requirement catalog](../research/business-specification/requirement-traceability.md) to trace product scope and recorded decisions. The engineering rows specify review criteria. A verified operation covers the cases executed, with evidence scoped to the revision and environment in [HANDOFF](../../HANDOFF.md).

| ID | Requirement | Action / acceptance evidence |
|---|---|---|
| <a name="eng-01"></a>ENG-01 | Independent repository | Pinned source and path inventory, separate dev history, no old business docs, live database records or secrets; inherited IAM/workspace schema and source allowed under BC-D23/24. |
| <a name="eng-02"></a>ENG-02 | Root Go + app | go.mod and main.go (package main) at root, app package; no backend/frontend root split. |
| <a name="eng-03"></a>ENG-03 | Reproducible build | Generate npm lock via registry, review dependencies/licenses, npm ci, typecheck/lint/test/build; Go version verify, gofmt, go test ./..., compile. |
| <a name="eng-04"></a>ENG-04 | Contract inventory | Map actual services/schemas to retained Bescom requirements; document request, response, authorization and stable error codes before implementing. |
| <a name="eng-05"></a>ENG-05 | Identity & sessions | Threat model: fixation, CSRF, expiry, rotation, revocation, account switching, proof replay, browser context. Server authoritative; no plaintext secrets; independent cookies/OAuth. |
| <a name="eng-06"></a>ENG-06 | Workspace scope | Personal exclusive to User; Team is membership/invitation boundary (BC-D31); account, workspace ID, current Team authority and applicable action permission checked for every protected action. URL per-tab, no global active workspace. Concurrent tests across two tabs and revoked membership. |
| <a name="eng-07"></a>ENG-07 | Data model | R02 identity, ownership, access, source provenance, lifecycle and portability before migrations. PostgreSQL constraints validated with real invariants; parameterized SQL; transactions. |
| <a name="eng-08"></a>ENG-08 | Code ownership | Router -> handler -> operation -> DB; app route -> view -> service -> transport; one canonical owner, local form state, typed contracts, no speculative wrapper. Inspect callers, remove dead code only with evidence. |
| <a name="eng-09"></a>ENG-09 | Runtime safety | Request size/time limits, cancellation, structured errors and request IDs; graceful shutdown; readiness reflects dependencies. Rate limits and quotas tied to actual workload. |
| <a name="eng-10"></a>ENG-10 | Resource isolation | Scoped cache keys, stale response guards, correct drafts, optimistic version checks where needed; concurrent edits must not silently overwrite. |
| <a name="eng-11"></a>ENG-11 | Human value | No default focus/mode management UI, no automatic cognitive replacement, no usage metrics treated as proficiency; compare actual user behavior with existing tools. |
| <a name="eng-12"></a>ENG-12 | Deployment | Build only artifacts, same origin ingress, TLS, static cache, API fallback exclusions, non-root container if used, secret injection, rollback/version compatibility. |
| <a name="eng-13"></a>ENG-13 | Data governance | Source rights, consent, personal/shared visibility, export/deletion, backup/restore and AI scope; audit sensitive access. |
| <a name="eng-14"></a>ENG-14 | Evidence | Record exact commit, commands, outcomes and known gaps. No invented benchmark, tests, CI, security or production acceptance. |
| <a name="eng-15"></a>ENG-15 | Agent continuity | New agent resolves current branch/revision, requirements/decisions/queue and scoped skills; handoff/evidence updates atomically; no account-memory dependency; verify applicable [AE cases and Context Integrity gate](agent-evaluation.md); reconstruct product context and distinguish claim/evidence/decision before continuing. |

### Áp dụng cho T01

[Quyết định D05–07](../../DECISIONS.md#t01-current) và [bản đồ caller](t01-parallel-router-development.md#contract) cụ thể hóa ENG-04/08/09/13/14/15. Review đường dẫn thư mục/file/line, nguồn gọi qua wrapper, điều kiện màu và đích ghi, dữ liệu bị lộ, lỗi khi output đã bắt đầu và trạng thái build. Đây là tiêu chí review, chưa chứng nhận implementation. Đánh giá phiên độc lập theo [ENG-15](agent-evaluation.md#context-integrity-gate--t01-profile-2026-12-14).

## Evidence pointers

| Scope | Recorded evidence | Remaining verification |
|---|---|---|
| ENG-01/02/03/04/07/08 | Root Go, SQLC Store, v23 migrations, query ownership and the existing UI contract have source and build evidence. The closure audit traces the active handler and query boundaries. [Foundation](database/foundation/implementation.md) | Complete contract inventory and verification outside the recorded slice. |
| ENG-05/06/09/10/13 | The disposable PostgreSQL run covers the specified closure, Session, Team, rollback and ownership cases. [S08](../../HANDOFF.md#s08-user-deletion-runtime-verification) | Browser scope, other protected operations, complete retention and recovery. |
| ENG-11/12/14/15 | Product evaluation, deployment, execution evidence and agent continuity each have a separate evidence owner. [Product context](../research/product-context.md) · [Agent evaluation](agent-evaluation.md) | Independent product effectiveness, deployment and fresh-agent acceptance require their own recorded execution. |

## Development order
1. Confirm R02–R05 domain boundaries and minimal product use cases.
2. Audit imported frontend end-to-end, remove irrelevant account fields and adapt routes only against accepted requirements.
3. Establish backend configuration, HTTP contract, DB migration and identity/access design.
4. Implement smallest complete vertical slices with verified UI and API behavior.
5. Establish build and deployment pipeline once build/runtime contract is proven.

Agent workflow: [lifecycle](agent-workflow.md) and [evaluation cases](agent-evaluation.md). No live agent eval run yet.

## Database refactor amendment — 2026-12-08

Historical ordering (for the current pointer see [TODO](../../TODO.md#current)) was database baseline -> identity/auth/session -> team/workspace -> integrity/performance -> migration/SQLC -> backend organization -> acceptance. Product research remains paused; see [database entry](database/README.md) and [queue](database/refactor.md). ENG-05/06/07/08/10/13/14 still apply. Naming and table/column admission standards in database/standards.md; candidate SQL in physical-design.md is not acceptance. No tests/build/benchmark executed by documentation checkpoint.
