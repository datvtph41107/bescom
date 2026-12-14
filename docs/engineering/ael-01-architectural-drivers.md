# AEL-01 — Architectural Drivers

Date 2026-12-14. Input dev revision `3ae4a4d35381ec537902f6e02413c2d233f9fca5`. Status DECISION_PENDING (research and candidate scenarios prepared); experiments NOT_RUN. Parent: [Architectural Elaboration](architectural-elaboration.md). This is not an accepted architecture, full stakeholder workshop, new business requirement register or implementation authorization.

## 1. Central question and source

Which requirements materially constrain BESCOM's executable architectural baseline?

Primary: Barbacci et al., [Quality Attribute Workshops (QAWs), Third Edition](https://www.sei.cmu.edu/library/quality-attribute-workshops-qaws-third-edition/), CMU/SEI-2003-TR-016, 2003, DOI 10.1184/R1/6582656.v1. [PDF](https://www.sei.cmu.edu/documents/716/2003_005_001_14249.pdf). Accessed 2026-12-14. SECTION_READ: §3, printed pp.7–11; §4 pp.13–14; Appendix A refinement form p.19 and Appendix B example p.21. Page images inspected for pp.8–11, 19, 21. The report's title page says August; official catalog dates publication October 1. [QAW/ADD integration](https://www.sei.cmu.edu/library/integrating-the-quality-attribute-workshop-qaw-and-the-attribute-driven-design-add-method/), CMU/SEI-2004-TN-017: ABSTRACT_READ; detailed integration pending.

Source interpretation: clarify architecturally consequential quality needs before design; gather, deduplicate and prioritize scenarios, then elaborate the most significant. Include expected use, anticipated growth and unexpected stress. Define observable response criteria. Outputs guide design and tests; the method does not select a stack. We use the scenario method without claiming a formal workshop or voting result.

## 2. Inputs, constraints and adaptation

Reopened [BR baseline](../research/business-specification/business-requirements-baseline.md), [catalog](../research/business-specification/requirement-traceability.md), [ENG](requirements.md), [TW](database/team-collaboration.md), [decisions](../../DECISIONS.md) and phase method at pinned revision. 65 UC / 23 BR / 77 proposed DR / 5 TW / 15 ENG retain original authority and statuses. Prior prototype logic excluded from design evidence; earlier runtime measurements do not certify a replacement. Current user direction: understand basic manual Go, select only sufficient mechanisms, pay attention to development and operating cost. Go is research language; database and framework details remain candidates. No production or destructive actions.

QAW adaptation: stakeholders' viewpoints are inferred candidates (learner, teacher, owner, developer, operator), not their actual participation. Business presentation uses canonical domain documents; architecture-plan step records known constraints, no final design. Scenario consolidation and priority below are analyst proposals for user review, no simulated votes. Preserve distinct failure causes. No business conflict resolved by this document.

## 3. Candidate architectural drivers

| ID | Driver and consequence | Trace | Candidate priority |
|---|---|---|---|
| AD-01 | Identity, current authority, tenant/workspace isolation; unauthorized disclosure or mutation is unacceptable | BR-03/18/22, TW-01–05, ENG-05/06/13 | P0 correctness gate |
| AD-02 | Durable state, canonical ownership and atomic changes; partial or duplicate effects must not corrupt data | BR-04/21/22, ENG-07/10, DR-04/07, S01-D01 bounded closure | P0 correctness gate |
| AD-03 | Source identity, version and provenance; reuse must preserve independent records and actual outcomes | BR-05/10/12/14/17/21, DR-01–03/05/08 | P0 when feature admitted |
| AD-04 | Modifiability, traceable operation and low accidental complexity; add compatible capabilities without needless duplication | BR-07/08/11/13, ENG-04/08, user direction | P1 |
| AD-05 | Resource efficiency and predictable response under concurrent work; measure CPU/RAM/network/DB and external costs | BR-01/15, ENG-09/14, user direction | P1, numerical targets open |
| AD-06 | Runtime safety, recovery and operational diagnosis; cancellation, failures, restart and shutdown | BR-21, ENG-09/12/14 | P0 for correctness; availability target open |
| AD-07 | Privacy, minimal capture, scoped retention/export and dependent data | BR-19/20/22, DR-10, ENG-13, S01-D01 | P0 when data admitted |

P0 means no admission of relevant behavior while the invariant fails, not a claimed urgency score. P1 means compare alternatives and measure before standardizing. No numerical production traffic, latency, budget, RTO/RPO or retention target is approved.

## 4. Candidate scenario backlog

Use = anticipated use; Growth = planned extension/change; Stress = unexpected failure or overlap. Priority order is proposed, not stakeholder consensus.

| Scenario | Type | Driver | Observable concern | Route |
|---|---|---|---|---|
| QS-01 | Use/Stress | AD-01 | User changes tab or forges target; revoked member makes a new request | AEL-09/10 |
| QS-02 | Stress | AD-02 | Multi-write failure or lost response/retry | AEL-07/08 |
| QS-03 | Use/Growth | AD-03 | Same eligible resource in two workspaces; source revision changes | AEL-07/13 |
| QS-04 | Growth | AD-04 | Add a compatible content type/capability without a duplicate engine | AEL-02/03/13 |
| QS-05 | Stress | AD-05 | Concurrent independent operations, pool or external dependency pressure | AEL-07/08/11/12 |
| QS-06 | Stress | AD-06 | Client cancels or process shuts down during request | AEL-04/06 |
| QS-07 | Use | AD-07/02 | Close account with cross-owner resource or note | AEL-08/10 |
| QS-08 | Stress | AD-06/02 | Restart after acknowledged write; recover committed state | AEL-04/07/12 |
| QS-09 | Growth | AD-07/01 | Guest participation and AI scope | BLOCKED by UC-54 and Chapters 13/14 policies; no implementation |
| QS-10 | Use | AD-05/04 | Open and resume compatible content without mandatory setup | AEL-12/14, BR-01/08 |

## 5. First five refined scenarios (candidate acceptance, all NOT_RUN)

| ID | Source of stimulus | Stimulus | Environment | Artifact (logical) | Response | Response measure |
|---|---|---|---|---|---|---|
| QS-01 | User or stale browser tab | Requests another User's Personal Workspace or submits new write after membership revocation committed | Authenticated request; explicit target; separate authorized control case | Identity, membership, Workspace and operation | Deny unauthorized request without exposing protected content; authorized control succeeds | Zero unauthorized effects/disclosures in executed cases; overlapping revoke/write semantics still to specify |
| QS-02 | User and fault injector | Failure between two required writes; retry after ambiguous response | Disposable store; concurrent requests; operation identity defined by lab | One business operation and its persisted state | All required changes commit or none; retry of same intent has no unintended additional effect | Zero partial effects; at most one intended effect per agreed operation identity; separate intentional creates remain allowed |
| QS-03 | Learner and resource author | Save note using resource revision A; publish revision B | Two authorized contexts reference A independently | Resource/version, record and context | Preserve original anchors, authorship and independent records; new version must not silently rewrite old outcomes | Zero changed historical records or leaked private records in fixture; unsupported anchor resolution explicit |
| QS-04 | Developer | Add a compatible content representation to common reading capability | Existing minimal baseline and unchanged authorization/record semantics | Go source and operation contract | Reuse relevant behavior and maintain old acceptance tests | Count touched packages/files, duplicated rule implementations, time to correct change and regression failures; threshold TBD; no forced package count |
| QS-05 | Concurrent users/load harness | Independent reads/writes compete for finite resources | Explicitly recorded machine, data volume, workload, duration and dependency delays | HTTP/runtime/database/external I/O | Correct response or bounded, truthful rejection; no unbounded work attributable to tested operation | Record p50/p95 latency, throughput, errors, CPU, RAM, query count, pool and lock wait where relevant; SLO/budget TBD |

QS-06–10 remain raw until their research units need refinement. For all scenarios, business meaning and limits remain the linked requirements; these cases do not promote proposed DRs into accepted decisions. Zero in a fixture is not a proof of universal safety.

## 6. Decision gates and risks

| Risk | Consequence | Action |
|---|---|---|
| R-AEL01-01 Missing UC-43 cardinality / provisioning | Cannot fix final Team/Workspace creation contract | Keep open; use simple explicit lab assumption and do not promote it |
| R-AEL01-02 Missing UC-51 authoring scope and UC-54 guest model | Cannot finalize universal actor/authoring model | No hidden permanent account, no speculative generalized authorization |
| R-AEL01-03 Unspecified workload, deployment budget and recovery targets | Cannot choose performance tactics or claim scale | Measure baseline first; ask for real targets when material |
| R-AEL01-04 Prototype treated as canonical | Reproduces accidental complexity and untrusted logic | Build isolated fundamentals from requirements |
| R-AEL01-05 Overlapping mutation/revocation, closure and retention policy unresolved | Wrong semantics even with correct transaction code | Distinguish post-commit access from in-flight cases; route to AEL-08/10 and owner review |

## 7. Next action and stopping rule

Research output is ready for review; no stakeholder prioritization performed. AEL-01 stays DECISION_PENDING, not ACCEPTED. Proposed next practical unit AEL-02: start with an ordinary Go function and explicit input/output/error using a synthetic User/Workspace identity example, no HTTP, DB, framework or inherited code. This lab teaches language semantics and change cost; does not prove durable/concurrent behavior. Introduce mechanisms in the unit that actually needs them. Do not reopen the QAW method unless a driver changes or new evidence creates a gap.

Source-only documentation; no tests, benchmarks, code, migrations, schema, Notion or schedule changes.

## 8. Engineering Problem Space — from drivers to design questions

2026-12-14, source revision `78539b4068749752bbd38e14c4eaed7c81ebc766`. USER_DIRECTION: previously accumulated engineering knowledge (Gitea, Laravel, DRX, Simple Bank, DI, global package and other research) is distinct from the problems of BESCOM. Do not assemble a target architecture out of reference projects, restart syntax tutorials, or run synthetic labs. This section is a derived navigation of existing AD/QS/BR/ENG, not a competing requirement register. The question is which concrete problem becomes present under which business/operating condition. Problem IDs are local AEL-01 design locators, not new product requirements or accepted decisions.

### Trigger classification

P0 Fundamental: a running program and first operation already exist. P1 Interaction/persistence: remote actors, durable state and independent contexts. P2 Development/evolution: multiple operations, dependencies and change. P3 Operational growth: resource pressure, larger datasets, external services and stronger recovery targets. These labels describe triggering conditions, not the AD-01–07 priority scheme, implementation tiers or a rigid timeline. Problems can occur in more than one condition, including concurrency at two requests; P3 optimization is not automatically necessary.

### Engineering problem map (proposed)

| Local ID | Condition and concrete problem | Required outcome / consequence if unresolved | Trace and next research route |
|---|---|---|---|
| EP-01 | P0: program starts; a request needs initialized resources; program stops or fails while work exists. Who owns creation, readiness, lifetime and release? | Only ready resources are used; execution and termination are coordinated; failure is visible; avoid leaks or indefinite shutdown. No process manager selected. | AD-06, QS-06/08, ENG-09/12; AEL-04 |
| EP-02 | P0/P1: input arrives from outside; execution may succeed, be invalid, denied or fail. Where is meaning validated and outcome represented? | A single understandable operation contract; invalid inputs cause no unintended state change; truthful errors and traceable failure. | AD-02/04/06, ENG-04/08/09; AEL-05/06 |
| EP-03 | P1: browser requests originate independently; identity, proof, session and expiry differ. How does the server know who is acting now? | No trust in caller-declared identity, stale proof or arbitrary browser state; revocation semantics explicit. Browser/account-switching details remain to decide. | AD-01, QS-01, BR-03/22, ENG-05; AEL-09 |
| EP-04 | P1: the same actor works in personal and collective contexts; Team authority changes or an ID is forged. How is action authority bound to the intended target? | No cross-owner disclosure/write; membership and resource permission stay distinct; current authority checked. In-flight revoke/write ordering needs policy. | AD-01/07, QS-01/07, BR-03/18/22, TW-01–05, ENG-06/13; AEL-10 |
| EP-05 | P1: an acknowledged change must survive process restart; distinct objects and relations must be identified and retrieved correctly. Where is durable truth? | Durable scoped identity and valid relationships; no contradictory source of truth. Final physical schema and cardinalities remain open. | AD-02/03, QS-03/08, BR-04/05/21, DR-01/04/07, ENG-07; AEL-07 |
| EP-06 | P1: one intent affects related records; partial failure, overlapping writes, retries and response loss occur. What effect is allowed, and when? | Atomicity where invariant requires it; no unintended duplicate or silent overwrite; distinguish repeat intent from independent action; preserve agreed concurrency semantics. | AD-02, QS-02/07, BR-21/22, ENG-07/10, S01-D01 scoped closure; AEL-08 |
| EP-07 | P1/P2: a book, quiz, note or configuration is reused in another context or changes version. What stays shared, independent or historically fixed? | Correct origin, version and scope; old outcomes remain bound to actual input; no implicit private history transfer. | AD-03, QS-03, BR-05/10/12–14/17/21; AEL-07/13 |
| EP-08 | P2: multiple operations need the same resources and rules; changing one responsibility may change unrelated callers. Who owns the rule, dependency and construction? | Traceable dependencies, single canonical rule owner, bounded change impact; do not require one package per noun or one interface per dependency. | AD-04, QS-04, BR-07/08/11/13, ENG-08; AEL-03/13 |
| EP-09 | P1/P3: client disconnects, downstream slows, simultaneous work competes for finite memory, connections or CPU. What work is still useful and what must be bounded? | No indefinite work or uncontrolled resource use; correct completion or explicit rejection; measure relevant cost when actual workload is known. | AD-05/06, QS-05/06, ENG-09/14; AEL-06/08/11/12 |
| EP-10 | P1/P3: an operation involves a separate system or longer-lived work, e.g. authorized identity provider or mail; local success and external outcome can differ. What does success mean and who handles failure? | Truthful operation status, appropriate timeout and duplicate-effect policy; no unnecessary mandatory asynchronous machinery. Feature and delivery policy must establish the need. | AD-02/05/06, QS-02/05, ENG-05/09, BR-21; AEL-11 |
| EP-11 | P1/P3: access, deletion, expiry, export or recovery affects data with different rights. Who can retain, remove or recover each category, and how is outcome established? | Preserve scoped rights and accepted closure conflict rule; no disclosure, unintended deletion or resurrection; explicit retention/recovery limits. | AD-07/02, QS-07/08/09, BR-22, DR-10, ENG-13, S01-D01; AEL-10/11/12 |
| EP-12 | P2/P3: source, configuration and dependencies change; service fails or becomes expensive. How is an issue identified, change reproduced, deployed and assessed? | Observable failure/cost, versioned evidence and reproducible release; no claim of production reliability or savings without measurements; no default tracing stack or CI expansion. | AD-04/05/06, QS-04/05/08/10, ENG-03/09/12/14/15; AEL-12/14 |

### One concrete operation, multiple distinct problems

Illustrative use case: an authenticated learner saves a source-bound note in their Personal Workspace (BR-03/05/10/21/22, TW-01/04/05). This is a requirement-derived scenario, not an existing implementation or the approved first delivery feature.

- At the process boundary: the program must be ready, execute and stop safely (EP-01).
- At the request boundary: identify input, actor, target, permission and outcome (EP-02/03/04).
- At the state boundary: persist the note under correct owner/workspace/source/version; handle failure or overlapping operation without corrupting intended effect (EP-05/06/07).
- At the evolution boundary: new compatible content types must not duplicate the authorization or note rules merely because the entry path changes (EP-08).
- At the operational boundary: canceled request, slow dependency, access revocation, deletion and diagnosis are distinct issues, not reasons to introduce a single universal abstraction (EP-09/10/11/12 when applicable). This scenario does not inherently require an external service, background task, cache or event bus.

### Research and decision boundary

Existing knowledge belongs to Solution Space: Gitea, Laravel, Simple Bank, DRX and other prior work may answer a specific question when source, scope and applicability are confirmed. A package layout, DI container, router library, SQLC, ORM, worker framework and cache are alternatives, not problems. No new external source reviewed or empirical evidence obtained in this mapping. All rows are requirement-derived engineering questions, not observed prototype defects. Do not repeat full source audits or previous QAW work. Consult previously accumulated source notes first, then original docs/maintainer rationale/revision-pinned source only for the identified evidence gap. No experiments unless explicitly requested. Preserve unresolved UC-43/51/54 and other policy gaps; technical mechanisms cannot settle business policy. Numeric workload, cost and availability constraints remain unknown.

Next focused problem: EP-01 (AEL-04, Runtime Foundation). Determine the minimal process and resource ownership responsibilities; research why ordinary execution becomes insufficient under concrete startup, interruption and shutdown conditions. Only then select applicable prior Go/Gitea/Laravel knowledge; do not assume a Graceful Manager or DI container. Output: exact responsibilities, candidate execution/lifetime decisions, call flow and code organization implications. No implementation authorization. AEL-03 package/dependency remains relevant to EP-08 when its problem is reached. Proposed research order can be changed by risk or user direction. Status DECISION_PENDING.
