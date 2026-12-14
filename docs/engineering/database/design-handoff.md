# BESCOM — Canonical design handoff / Bàn giao nghiệp vụ và kỹ thuật

**2026-12-14 update:** [Current runtime implementation](foundation/implementation.md) supersedes this handoff's earlier design-only status for the existing UI/API scope. The 50-table logical foundation is preserved as research; only the 23-table fresh history is executable. No database reset/application or runtime acceptance. The remainder of this handoff is historical design context.
2026-12-12 | Active task DB-01, R02.16-C01 (conceptual model review next). [B04 admission reconciliation](../../research/R02-data-resource/R02.16-B04-admission-reconciliation.md) recorded; no schema or policy approval. Business vocabulary checkpoint 12.17; source audit R03.2. Source snapshot for this consolidation: e7f483ee58e80167ebe16880ea8bb48fe4b30908 (dev). DB-01 is review/design, not approval to apply migrations or reset a database.

## 1. Start here: intent and authority
BESCOM is an independent language-learning, teaching and working environment, English first and multilingual-ready. People should be able to understand, retain, practice, communicate and continue work with less operational friction. Notion-like flexibility is useful for organization, but Bescom provides domain-native capabilities and semantics, not a generic database editor, forced learning sequence, universal LMS or AI replacement. Product efficacy and competitive advantage are hypotheses to validate, not proven claims.
Business vocabulary is sufficiently consolidated to begin data design; further abstract terminology expansion is closed. No blanket business/schema acceptance: 65 UC (18 DIRECT, 40 PARTIAL, 6 GAP, 1 CONFLICT), 23 BR, 77 proposed DR, all acceptance NOT_RUN. Chapters 13/14 (Teaching/Assessment, AI) need specific scenarios before detailed storage design. R03.1/2 are a proposed delivery slice and static implementation evidence, not the scope of the full database. Explicit current user directions and accepted decisions govern; primary requirement definitions remain in canonical files; this synthesis is navigation and coordination, not new competing requirements. Older active/hold labels are historical when they conflict with this checkpoint.

## 2. Business flow and object responsibilities
```mermaid
flowchart TD
 U[User] -->|owns| PW[Personal Workspace]
 U -->|membership| T[Team]
 T -->|owns| TW[Team Workspace]
 S[BESCOM System] --> M[Modules and supported capabilities]
 S --> RD[Reusable definitions and resources]
 U --> RD
 T --> RD
 RD --> L[Authorized Library discovery]
 L -->|select or reference| W[Eligible working context]
 PW --> W
 TW --> W
 M -->|compatible capability| W
 W --> A[Actual learning / teaching / work activity]
 A --> E[Records, artifacts, attempts, evidence]
 E -->|explicit permitted selection| RD
 W -->|optional save setup| P[Package]
 P -->|compatible apply| W
```
Relationships in the graph are responsibility, ownership, use and derivation, not a foreign-key tree. Personal Workspace exclusive to its User; two-person collective work requires Team membership and Team Workspace (BC-D31). Team is not a login. No direct workspace_members or workspace_invitations in target model. Team cardinality and creation lifecycle UC-43 remain open. Account/session, browser tab and working context are distinct. UC-51 actual learning/teaching requires eligible Workspace; reusable authoring outside a destination Workspace not yet settled. Settings access does not grant working access (BC-D32).

| Concept | Meaning | Boundary |
|---|---|---|
| Module | BESCOM-provided specialized experience, e.g. Books, Quiz Studio, Slides, English curriculum | Can provide authoring, discovery, practice or complete program; not owner of user resources, mandatory workspace dependency or separate deployment |
| Workspace | Owned independent working environment, purpose, configuration and actual activity | Personal or Team; not subject-based types, package or login |
| Resource | Identified learning material or eligible reference | Source, edition, representation, segment, reference, actual use distinct; provenance and rights |
| Library | Authorized discovery and selection | Does not confer access or own content; direct use allowed |
| Kit | Independently useful practice/work capability | No compulsory install or manager; core lookup/highlight is default when compatible |
| Package | Optional reusable arrangement of eligible content references, capabilities, templates/config and method/plan template | Not learning purpose, Workspace, mandatory container or history/credentials |
Platform = common foundations; System = prepared experience/program; Composition = reusable definitions and authorized discovery; Working environment = actual context. These four are overlapping responsibility viewpoints, not deployment or SQL schemas. User and Team are actors; Language is shared semantic domain.
Common vocabulary: language/knowledge/topic (content), level (curriculum label vs assessed ability distinct), skill (human competence), method (approach), capability (supported action), contract (business input/output/invariants/compatibility/allowed config), template (reusable initial structure), configuration (actual scoped values), curriculum (organized reusable content/objectives), plan (intended work/time), activity (actual work), record (retained observation/artifact), evidence (claim-relative support), profile (goals/preferences/authorized interpretation). No required entity/table for each noun. System/User/Team origin separate from custody/authority and semantic kind. Different content and settings reuse compatible capability; actual records independent.

## 3. Concrete behavioral flows
- Identity and access: authenticate → select personal workspace or eligible Team working context → verify actor/action/object/current authority in backend → operate; switch context without creating a new auth session; reject cross-scope data/late responses. No Personal membership.
- Reading: system book or compatible imported content → read/select → lookup meaning/IPA/pronunciation if supported → explicit highlight/save/notes → review current page/segment/book → choose eligible material → flashcards/grammar/writing/speaking as desired → resume. Distinguish lookup, save, suggestion, source occurrence and mastery. Same compatible reader on new content, independent state; unsupported scan/format/audio explicit. No forced recap or cross-Workspace transfer.
- Authoring: create quiz/deck/exam/rubric with supported Module capability → save eligible reusable artifact → choose destination → local assignment/presentation/practice → actual attempts/submissions/evaluation, independent by learner/context/version. Authoring authority before destination is open, not automatic global access. Same definition can serve multiple contexts, preserve delivered criteria/version; authorized edit vs independent copy explicit.
- Program and composition: choose BESCOM curriculum or own materials → select applicable level/units/method/templates → configure actual workspace/plan → use supported capabilities → save reusable setup only if useful; no automatic history, grant or secret copying. Individual or class schedules/outcomes separate. Profile may inform optional recommendations from authorized information, not aggregate all Team data or certify ability.
- Sharing and continuity: explicit source/object/destination/audience/actions → validate local and source rights → reference/copy/derive deliberately → retain origin → independent activity → remove association/revoke access/archive/delete are separate; current rights rechecked; do not silently erase eligible independent work or promise recall of exported bytes.
- Learning evidence: intended goal → actual task and conditions → record response/artifact and known assistance → bounded assessment/feedback → reflection/new attempt; a saved word, time spent or assisted essay alone does not prove independent competence. No mandatory logging or AI. 
Lifecycle: Module develop/release/provide/improve; Resource create/import/save/use/version/retire; Workspace establish/organize/work/accumulate/adapt/archive/dispose; Package compose/save/apply/adapt; Kit provide/select/configure/practice; Library discover/select/re-find. Scope, rights and retention apply throughout. No prescribed linear learning workflow.

## 4. Business requirement overview (canonical BR definitions linked below)
| BR | Required behavior / design implication |
|---|---|
| BR-01 | Human purpose and agency; direct useful work, avoid administration; compare actual alternatives |
| BR-02 | Language knowledge, skill, topic, level, method distinct; no fixed module per skill |
| BR-03 | Actor/identity/working scope; personal exclusive, Team boundary, actual eligible context |
| BR-04 | Workspace creation, independent purpose, identity, lifecycle; cardinality/provisioning open |
| BR-05 | Resource identity, source, representation, version and anchor; eligible custody |
| BR-06 | Rights-aware Library/search/discovery; no implicit grants or mandatory catalog |
| BR-07 | Prepared specialized Modules, optional programs and compatible reused capabilities |
| BR-08 | Ready-to-use core reading/lookup/highlight/notes/save/resume where supported |
| BR-09 | Contextual reading/audio controls, alignment only when supported |
| BR-10 | Explicit capture and context-linked language material; suggestions/lookup distinct from saved |
| BR-11 | Independent practice and method choice; actual supported input/output |
| BR-12 | Selective cross-context handoff; reference/copy/derive semantics, provenance |
| BR-13 | Optional reusable arrangement; curriculum/plan/template/config/contract distinct |
| BR-14 | Learning evidence, reflection and progress; profile bounded, assessment honest |
| BR-15 | Time/budget/recap; actual time and overlap semantics open |
| BR-16 | Daily signature, novelty/recommendation, learner choice; criteria open |
| BR-17 | Teaching curriculum and distribution; assignment/attempt/feedback independent; Chapter 13 open |
| BR-18 | Team authority and resource sharing distinct; action-specific rights |
| BR-19 | Bounded guest and guardian-managed learning; identity/consent/persistence policy open |
| BR-20 | Optional AI/mascot assistance; scoped context, human control and provider rights; Chapter 14 open |
| BR-21 | Durability, change, recovery, concurrency and one intended effect |
| BR-22 | Privacy, source rights, retention, deletion/export and effective access |
| BR-23 | Traceability, evidence and review gate; no invented acceptance |

DR families (77 exact definitions in 14 primary chapters; not 77 tables): DR-01 Resource identity (6), DR-02 generated data (4), DR-03 provenance (6), DR-04 context/authority (7), DR-05 portability (7), DR-06 sharing/access (6), DR-07 lifecycle/consistency (13), DR-08 learning evidence (5), DR-09 minimal management (10), DR-10 privacy/rights (13). Preserve all IDs and overlaps/negative cases. Review each exact DR and all BR/UC plus BC/TW/ENG obligations, not only these summaries. UC-01/02/11/13/20/54 gaps; UC-43 conflict; UC-51 authoring, UC-53 provisioning and UC-55 identity/config open; RV-01–12 review dispositions proposed. No automatic status promotion. See [BR baseline](../../research/business-specification/business-requirements-baseline.md), [UC register](../../research/business-specification/user-context-register.md), [traceability](../../research/business-specification/requirement-traceability.md), [DR index](../../research/R02-data-resource/README.md), [R02.15](../../research/R02-data-resource/R02.15-business-scenarios-invariants.md), [R02.16](../../research/R02-data-resource/R02.16-domain-consolidation.md), [claim map](../../research/claims.md).

## 5. Business first, technical means second
```mermaid
flowchart LR
 P[Problem and actor] --> R[Requirement / acceptance]
 R --> B[Behavior and invariants]
 B --> D[Data responsibility and lifecycle]
 D --> M[Minimal mechanism and stack]
 M --> I[Implementation]
 I --> V[Executed verification]
 V -->|evidence / correction| R
```
Minimal working architecture: one Go HTTP executable (root package main as current source), one PostgreSQL database, browser app in app/. Keep transaction boundaries and responsibility trace explicit; no premature microservices, distributed event bus, generic workflow engine, service mesh or framework rewrite. Source organization and runtime performance are separate questions. Reuse existing infrastructure if sufficient; decisions may change when requirement or measured evidence warrants it.

| Business problem | Mechanism to understand first | Minimal candidate / current baseline |
|---|---|---|
| Identity, session and permissions | Authentication vs authorization; active session, token/hash/cookie handling, CSRF, rate limits, action-specific checks and revoke ordering | Existing Go auth/session code, standard net/http, existing pgx/crypto; verify exact transport and security contracts, do not redesign auth by default |
| Shared data and isolation | Ownership, canonical foreign keys, context identity, transactional authorization, explicit query scope | PostgreSQL relational model, SQL predicates, FK/UNIQUE/CHECK, typed actor/workspace IDs; avoid duplicating personal/team schemas |
| Resource continuity | Resource identity, representation/range, source version, reference vs copy, separate actual records | SQL keys/relations, immutable version when necessary; store only meaningful state; file/object storage conditional on actual file requirement |
| Concurrent edits, retry and revoke | Atomic operation, locking or optimistic revision, operation identity, unknown acknowledgement, stale response | pgx transactions and bounded contexts; database constraints; minimal idempotency where justified; no retry of stale mutation |
| Finding data | Actual filters, scoped retrieval, pagination, indexes and query plans | PostgreSQL indexes/search first; no search engine/cache by default |
| Media, PDF, dictionary, pronunciation | Format compatibility, rights, size, failure, source anchors, latency, external disclosure | Not selected; choose actual parser/provider after behavior/licensing/feasibility; no pretend support or blanket upload |
| Curriculum/practice/assessment | Separate definition/config/execution, actual attempts, criteria/version | Domain-specific operations and SQL only when persistent need confirmed; no generic engine |
| Background work | Request lifetime, explicit durable delivery, retry and idempotence | Direct synchronous transaction for short operations; worker/job only for actual long-running or delivery need, no default broker |
| Privacy/export/recovery | Purpose-bound retention, effective grants, deletion vs detach, restore reconciliation | Explicit lifecycle/constraints and verified procedures; no blanket cascade, raw private logs or global AI context |
| Observability and operation | Health/readiness, structured errors/request IDs, timeouts, graceful shutdown, measured performance | stdlib + existing runtime; test isolated database, query plans for demonstrated workloads, backup/restore before production |

Current source facts from manifests and R03.2, not newest-version recommendations: Go go.mod 1.27.1, pgx/v5 v5.13.0 and x/crypto v0.59.0, net/http ServeMux; PostgreSQL 17 target per engineering baseline; sqlc generation from db/query + db/migrations; golang-migrate CLI and Makefile; app React 19/Vite 7, TypeScript/JS, Redux Toolkit, native fetch + scoped request and Zod boundary. Docker Compose for development infrastructure. Existing migrations 26 up/down pairs (v23 removes two legacy collaboration tables, v24–26 add personal resources, bindings, notes; 23 application tables by static accounting, excluding schema_migrations). Source does not prove live version, startup or build. R03.2 WSL tunnel offline; all acceptance NOT_RUN. No PDF/dictionary dependency selected. Existing Reader + owned immutable text, attachment and quote notes are actual source foundation, not final learning schema. Source trace: app route → view → service/decoder → native fetch → router.go → handler/application operation → scoped session/transaction → db/query → sqlc generated Go → pgx/PostgreSQL. Do not hand-edit generated files. No need for new dependency to demonstrate documentation.

## 6. DB-01 — review workflow, artifacts and decision gate
The [current requirement catalog](../../research/business-specification/requirement-traceability.md) is the lookup for exact IDs, open decisions and evidence. The [R02.16 review](../../research/R02-data-resource/R02.16-domain-consolidation.md) owns the requirement admission questions for database design. Use only the confirmed behavior and invariants for the slice being designed.

First master task in [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit); BE row 7, a single Database Design task with dates/status and DB Diagram link. The former OVERVIEW duplicate and DATABASE DESIGN tab were removed on 2026-12-12; detailed design reports belong in repository documentation. [User-designated dbdiagram workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f) is the visual ERD review surface; no remote diagram edit or access verified. Canonical reviewed model and DBML source must be versioned in repo before synchronization to diagram; no DBML fabricated before model decisions.
| Step | Task / output | Current state |
|---|---|---|
| DB-01.A | R02.16-A review gate and routing | DONE documentation only |
| DB-01.B | Full requirement admission matrix; exact ID, intent, case, keep/refine/merge/defer/reject, persistence reason, scope/lifecycle, evidence and open question | REVIEW RECORDED (B01–B04); unresolved conditions preserved |
| DB-01.C | Conceptual ERD, actors, relationship/cardinality, ownership, lifecycle, scenario invariants and explicit decisions | NEXT — C01 identity/Team/Workspace |
| DB-01.D | Logical model + versioned DBML, table/field responsibility report and diagram review | PENDING |
| DB-01.E | Current-vs-target all tables/columns/queries/callers, keep/change/remove/add; existing data/compatibility decision | PENDING |
| DB-01.F | PostgreSQL physical design, indexes/constraints/transactions, migration and sqlc/API impact; test/rollback plan | PENDING |
| DB-01.G | Conclusion and approval: approved subset, residual risk/open scope, actual evidence and implementation plan | PENDING |
DB-01 overall DOING (review). No deadline/assignee invented. Each table report: requirement IDs; actual scenario and owner; canonical entity/relationship vs derived/ephemeral/code; keys, columns/types/null/default, lifecycle/read/write/delete behavior, constraint and concurrency/retry/authority, query and index rationale, source paths, migration impact, acceptance case, decision/evidence status. Use DRX-inspired lowercase snake_case plural names as working preference; no fixed table count, no generic data/manager tables or polymorphic owner without enforceable integrity. One table per migration where sensible under existing convention; no migration history rewrite/reset without explicit data-transition approval. Entity admission before column admission; logical vs physical decisions separate. See [standards](standards.md), [refactor queue](refactor.md), [R02.16](../../research/R02-data-resource/R02.16-domain-consolidation.md).
Runtime gate before applying migration: recover access, inspect actual checkout/dirty state, target DB and migration version/dirty flag, preserve existing data, generate sqlc, compile/run focused tests against disposable database, record exact environment and results. No force/drop/seed production data. Avoid asserting performance or security from a diagram.

## 7. Portable agent reconstruction and reporting contract
Source of truth: repo dev HEAD (resolve exact SHA at start), latest user direction/accepted decisions, canonical requirements and evidence. Google Docs retains detailed research/AI reference; Google Sheets tracks task schedule/status only; dbdiagram visualizes reviewed design. [BESCOM Notion](https://app.notion.com/p/4346c758a52681dcbc5fd843f6202b03) is the optional human-readable documentation hub, access independently authorized. No personal agent preferences or memories belong in the repository. Do not turn these into competing authority sources. Record divergence and reconcile before implementation. All external tools require the new account to be authorized independently; links are not permissions. Never copy secrets or private conversation text into repo or diagrams.
Read in order:
1. Root AGENTS.md, README.md, HANDOFF.md, TODO.md, DECISIONS.md at pinned revision; current design-handoff.md and R02.16.
2. Product context, research index, Chapter 7–12.17, BR baseline, UC register/traceability, DR canonical chapters and R02.15/RV, claim map. Follow links for each affected requirement; do not rely on memory or just this summary.
3. Engineering requirements (ENG-01–15), architecture/backend, DB canonical entry/standards/refactor, source migrations/queries/callers; R03.2 only for observed current Reader foundation.
4. [Google Docs — Bescom](https://docs.google.com/document/d/1BPOwIvzkDvEFSo8vSa3WtEOTNcf4zM5LRBMWDUBLjic), Master Plan, DB diagram; check accessible scopes and current status. Read [agent bootstrap](../agent-bootstrap.md), [agent workflow](../agent-workflow.md), relevant repo skills and [agent evaluation](../agent-evaluation.md).
Reconstruct read-only first; report current SHA, intent, six concepts/four viewpoints, authority/ownership, requirement counts/status, what actual source can do, open contradictions and next bounded task. Distinguish USER_DIRECTION, SOURCE_INSPECTED, STANDARD, SYNTHETIC_CASE, EXECUTED_CHECK, UNKNOWN/NOT_RUN. Do not claim new-agent acceptance until actually tested. If a tool or source unavailable, report limitation and do not invent its contents. No task outside BESCOM. Then review exactly the selected requirement set; do not alter runtime/source unless explicitly authorized.
At each close: record observed evidence, decision and why, affected IDs, changed paths, tests/NOT_RUN, unresolved risk/blocker, next task, verify actual dev HEAD. Update the authoritative source once; update handoff/TODO and only affected links, human-readable Notion sections, Google Docs references or Master Plan status when needed. Do not copy the same content into every surface. Retrieve only relevant sections and pin source revision; do not require full context preload for small tasks. Verify changes and distinguish actual evidence from proposals. Proposed handoff prompt: “Read AGENTS.md on datvtph41107/bescom dev, resolve HEAD and follow docs/engineering/database/design-handoff.md. Reconstruct current context read-only; present requirements and discrepancies with evidence; continue the current DB-01.C01 conceptual review only. No physical DDL or reset until design/transition approved.” User may separately authorize implementation.
