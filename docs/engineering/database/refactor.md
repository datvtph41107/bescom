# Database-first backend refactor queue

**ACTIVE — DB-01 / R02.16-B:** Full database design review is priority 01; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR. Next exact requirement admission; no physical DDL/reset or acceptance. Older task labels are historical. [Canonical design handoff](design-handoff.md). [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).

User authorized start of refactor, first action canonical documentation. No physical migration or code change in this checkpoint. One bounded task active. Earlier RDB numbering reconciled here, not additional parallel workstreams.

| ID | Scope | State / exit |
|---|---|---|
| RDB.00 | Inherited baseline | DOCUMENTED; 19 target tables after 25, runtime unknown |
| RDB.01/A–C | Responsibility, naming, DRX style | DOCUMENTED working standards |
| RDB.01D | User, Team, Workspace | DOCUMENTED candidates |
| RDB.02/02.01/02.02 | Connected data architecture, DRX mapping | DOCUMENTED candidates |
| RDB.03.00 | Runtime baseline and dependency inventory | OPEN runtime gate; verify actual v26 source baseline against a new disposable DB after approval, regenerate SQLC, inspect build/errors and caller map; no reset |
| RDB.03.01 | User identity/profile and OAuth identity | PARTIAL static preparation ([dossier](user-foundation.md)); runtime gate open; column-level keep/change/remove, canonical email/username, Google association invariant |
| RDB.03.01-N | Canonical naming across current schema | Historical transition; names retained, migration 26 superseded |
| RDB.03.01-B | Fresh migration baseline | SOURCE_PRESENT; [fresh baseline](fresh-baseline.md); verify generation and disposable up/down/up |
| RDB.03.02 | Authentication requests/proofs | OPEN; registration, reset, email change, Google, reauth |
| RDB.03.03 | User sessions/browser | OPEN; one account/browser, expiry, revoke, switch, context, no tab-as-session |
| RDB.03.04 | Security/events/preferences | OPEN; preserve event dependency or replace explicitly |
| RDB.03.05 | Team/Workspace ownership/membership/access | SOURCE_PRESENT first creation slice; [foundation](team-workspace-foundation.md); verify APIs, ownership, account deletion and grants; team membership mutation, transfer and FE integration open |
| RDB.03.06 | Integrity/types/indexes/concurrency | OPEN; FK/unique/check, data profiling, query plans |
| RDB.03.07 | Canonical platform ERD and migrations | OPEN; approved design, integrity and any retained-data transition decision |
| RDB.03.08 | SQLC and backend organization | OPEN; regenerate, explicit router-handler-operation-SQL trace, coherent refactor |
| RDB.03.09 | Platform acceptance | OPEN; actual local integration, regression and permission tests |
| RDB.04 | Resource/Language/Kit/Package/Activity | DOCUMENTED candidate [application ecosystem](../../research/R02-data-resource/workspace-application-ecosystem.md); physical DDL DEFERRED until first use case and rights/lifecycle validated |

## Each review deliverable
Table dossier: current DDL and column list, actual queries and callers (path/line/revision), actor and intent, responsibility/owner, key/cardinality, lifecycle and deletion, authority, null/default/types, invariants, current vs candidate, alternatives incl no change, query/index, transaction/race, security/privacy, migration/backfill/rollback, tests and results. Column dossier for every retained/removed/added column. Maintain naming mapping old -> new across SQLC/Go/API/frontend; preserve runtime behavior unless user approves change. No generic framework or empty directory. Do not drop old feature merely because inherited.

## Acceptance
Inspect actual branch, preserve unrelated local work, no force. Verify tool versions, schema version and actual columns/constraints, generated bindings, Go compile and relevant tests or explicit NOT RUN with blocker. For migration test use disposable DB (up/down/up, retention and guard behavior); no reset retained database without authorization. Validate password/email OTP/OAuth/session/revocation/account switch/profile/workspace/security behavior before declaring refactor safe. Production remains blocked; missing tests/build not self-certified. Benchmarks per physical-design.md only when query/workload available. Record source and execution evidence separately; update TODO/HANDOFF/DECISIONS in same commit. Product research resumes separately at R02.16; R03 conversation proposals not silently accepted.


## Active correction RDB.03.05-B
[Team collaboration boundary](team-collaboration.md) is historical evidence; current design task is DB-01.B. Existing RDB.03.05 source remains unverified; remove conflicting workspace membership only in coherent cross-layer slice.
