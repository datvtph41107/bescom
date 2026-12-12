# BESCOM — Backend rebuild: start and decision discipline

Date: 2026-12-12. User-directed reset of the implementation premise, not of product requirements or stored data. Legacy source snapshot: a70cd25a36d6d966db8b0a504c75938c619136f7 on dev. Rebuild branch: backend-rebuild. Prior backend/schema/dependencies are historical evidence only; no inherited implementation or automatic API compatibility commitment. Keep app/, business docs, UC/BR/DR and explicit business decisions. Preserve dev/main and Git history. No database, volume, credentials, runtime or migration touched. Existing app expects legacy APIs and is not an integrated working product on this branch. Frontend publication scripts retained but not executed. Existing historical technical plans, agent skills, Makefile commands, migration references and source counts do not define new backend.

## Method: problem before implementation
Derived from user-supplied Bắt đầu của chuỗi cung ứng (First Principles + Contextual Systems; claim/evidence/warrant/rebuttal), mindset.md (evidence and impact), logical.md (Surface, Root, Mechanism, Impact, Solution, Operation), Bắt tay vào hành động (small reversible action). Examples/numerical claims from norm are illustrative, not BESCOM empirical evidence. Do not copy unverified performance claims or mandatory technology choices.

For each material design decision:
1. Purpose/problem: actor, task, observed issue or new product need, consequences, context. Separate observed symptom/root hypothesis; don't invent metrics.
2. Requirement: positive behavior, invariants, denied behavior, workload/constraints (unknown if not measured), trace source UC/BR/DR where applicable.
3. Mechanism: explain why candidate works; alternatives including doing nothing where meaningful. Surface → Root → Mechanism → Impact → Solution → Operation, use only necessary steps.
4. Claim, grounds, evidence, warrant, rebuttal, response: distinguish user direction, official specification, source inspection, hypothesis, executed experiment. Source URL/revision, actual command/input/output and limits. A source capability is not product-level verification.
5. Impact: correctness, security/privacy, development/cognitive load, runtime, infrastructure/cost, change and failure recovery. Compare same conditions, no invented scoring or percentages.
6. Verification: define pass/fail before running, happy/denied/concurrent/failure cases as relevant. Performance compare identical workload, version, hardware, data, concurrency; p50/p95/p99 as appropriate, throughput, error rate, CPU/RAM/DB load, cost/time to change. Record NOT_RUN if unavailable. Correctness gate before speed. Small reversible experiment before large commitment.
7. Decision: adopt for bounded scope / trial / defer / reject, rationale, accepted cost, residual unknown, review trigger, affected files. Reopen if evidence contradicts. Implement smallest complete behavior; tests and operation evidence determine completion. No new framework or table merely for a term.

## Database design and naming

Apply [R02.03 — Data semantics](docs/engineering/rebuild/R02.03-data-semantics.md): purpose → scope/lifecycle → storage responsibility → mechanism and cost displacement → name → verification. Do not mechanically prefix dependent tables with user_ or suffix with _requests; no _identities. Prefer concise unambiguous names, scope qualifiers when meaningful, column admission and explicit trade-offs. This supersedes the mandatory parent-prefix interpretation of historical database standards on rebuild; prior candidate names are not fixed schema.

Maintain cumulative [bescom.dbml](docs/engineering/rebuild/bescom.dbml) using [R02.04 admission rules](docs/engineering/rebuild/R02.04-erd-admission.md): CANDIDATE outside ERD; ADMITTED for design; VERIFIED only with actual bounded execution. Record change impacts and assumptions; user pastes DBML into dbdiagram. No direct diagram editing or migration implied.

Session design baseline: [R02.05 decisions D01–D10](docs/engineering/rebuild/R02.05-session-architecture.md). PostgreSQL-backed current session slots with opaque credential and generation-specific cookies; no JWT/Redis/browser table by default. Design-level decisions, runtime verification pending. Cumulative DBML v0.2 adds auth_sessions.

## Stack decision and remaining hypotheses

**PostgreSQL — CHOSEN (USER_DIRECTION, 2026-12-12).** Engine selection closed; version, driver, schema and runtime verification remain open. **Go, chi, SQL-first + sqlc — CHOSEN (USER_DIRECTION, 2026-12-12); GORM not selected.** Do not re-run engine comparisons. [R01.02](docs/engineering/rebuild/R01.02-team-authority.md) records the next mechanism review.
- Business needs: stable actor identity, independent Personal/Team Workspace custody, current Team authority, data scoped to actual work, valid references, safe concurrency and explicit lifecycle. Use 12.17 vocabulary and B04 review as input, not old table count. Team creation/cardinality, resource authoring, lifecycle and guest boundaries still open. Prior 65 UC/23 BR/77 DR trace is retained, not implementation acceptance.
- Single deployable backend candidate vs distributed services: shared consistency boundaries and simpler operations initially; independent scaling/failure isolation might later justify splitting. Actual team/load/availability objectives need explicit confirmation; no measured benefit.
- Go + chi (net/http-compatible router) selected. Do not re-open language/router comparison. Versions and runtime organization follow concrete implementation needs.
- PostgreSQL is the selected relational database. Use official PostgreSQL semantics for constraints, transactions, locking and query plans; actual behavior and performance still require isolated executable tests. Earlier SQLite experiments are historical mechanism evidence only.
- Authored SQL + sqlc generated typed Go bindings selected; no GORM. Direct driver SQL only for justified exceptions; pgx/v5 candidate, driver version/migration tool open. sqlc is not a driver or migration runner. No dependencies installed. No Redis, broker or extra framework admitted. [Decision and business analysis](docs/engineering/rebuild/R02.01-user-data-model.md).
- First design case: stable User and exclusive Personal Workspace, then explicit Team creation/invite/working authority, concurrency/retry and deletion. Distinguish requirements already directed from open cardinality/provisioning. Proceed with business data analysis before physical schema, then verify representative operations in isolated PostgreSQL; do not touch existing DB. No estimated load presented as fact.

## Scope inventory
Excluded 139 tracked legacy backend/build/deploy files from rebuild tree: root Go implementation/tests, go.mod/sum, db/ SQL/migration/generated, backend mail resources, sqlc.yaml, backend Makefile/Compose/env example, backend deployment files. Retained frontend app and its publication scripts, documents, generic repository configs and history. Historical notes remain accessible via dev. New branch has intentionally no runnable backend; no claims about local checkout. No branch merge or forced push.
