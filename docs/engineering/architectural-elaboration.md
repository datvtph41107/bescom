# BESCOM — Architectural Elaboration

**Current continuation (2026-12-14):** [T01 checkpoint](t01-parallel-router-development.md) supersedes the previous EP-01 next pointer with user-directed parallel Router development. AEL findings remain research inputs, not prerequisite framework build list. No new synthetic labs or blanket approval; current target T01.01.02 NewRouter, actual endpoint getWorkspaceSettings. See scoped status and verification boundary.

Date: 2026-12-14. Status: USER-DIRECTION for research and foundation rebuilding; specific technical alternatives, thresholds and architecture PROPOSED; experiments NOT_RUN. Input revision: `c23362106c1216f768b637af0ed46703dd21ad14`. This document owns the phase method, research index and exit gate. Existing requirement definitions, DECISIONS, TODO, HANDOFF and Master Plan retain their respective responsibilities.

## 1. Purpose and boundary

The user explicitly rejects the existing generated backend as the design baseline. It is a functional prototype for exploring frontend interaction, not trusted business logic, security, performance or core architecture. Preserve requirements and approved business invariants, not incidental implementation. No mass removal, schema reset, migration, rewrite or production use is authorized by this documentation update.

Architectural Elaboration is a BESCOM adaptation of RUP/SEI architecture-centric engineering, not adoption of the entire RUP process. Its target is a small executable architectural baseline that demonstrates selected business scenarios and quality properties, with traceable decisions and measured limits. Platform Core names technical mechanisms, not a mandatory core/ directory or framework. Core Domain names business value. Compatible common reading/lookup/highlight are product capabilities, not technical infrastructure. The four existing viewpoints L0 Platform, L1 System, L2 Composition, L3 Working Environment remain business viewpoints, not deployment tiers.

The previous PCE/C01–15 proposals are research inputs, not separate active queues. Use AEL-xx for architectural research units to avoid collision with existing Agent Evaluation AE-01–14. No new BR/DR IDs.

## 2. Canonical inputs

- [Requirement catalog](../research/business-specification/requirement-traceability.md): 65 UC, 23 BR, 77 proposed DR, 5 TW, 15 ENG; preserve statuses and open decisions.
- [Product context](../research/product-context.md), [BR baseline](../research/business-specification/business-requirements-baseline.md), [Chapter 12.17](../research/business-specification/12-library-module-kit-package.md#1217-domain-levels-core-objects--final-consolidation).
- [Decisions](../../DECISIONS.md), including BC-D31/TW and bounded S01-D01 closure rule. Historical technical choices are candidates for re-evaluation, not automatically deleted.
- [Database design handoff](database/design-handoff.md): logical foundation and runtime history are separate; DB-01 remains a recorded dependency, not accepted final schema.
- Existing frontend and API prototype may supply observable interaction scenarios only. Reconstruct expected behavior from requirements before reading or comparing prototype code.

## 3. Evidence-based research method

Documented problem → source evidence → BESCOM requirement/driver → mechanism → actual implementation/reference → alternatives and trade-offs → applicability → candidate decision → reusable standard.

Start with documented problems in real systems and original sources: specifications, maintainer rationale, incident reports, historical design changes and revision-pinned implementations. Read code excerpts only to understand the mechanism and call path. Do not create or run synthetic labs, benchmarks, or exercises in this research phase. Existing published measurements retain their original conditions and are not BESCOM results. Product implementation and verification are separate explicitly authorized work; if evidence is insufficient, mark the decision pending rather than inventing a lab or conclusion.

Each research unit has exactly one central question and a documented real-world problem or concrete maintainer guidance; no mandatory experiment. Distinguish source statement, interpretation, hypothesis, measured observation, decision and remaining uncertainty. Read original specification, maintainer documentation or paper before secondary tutorials. Pin source version/commit and section; record access date, reading depth and applicability. For external repositories inspect actual callers and runtime lifecycle; do not infer architecture from directory names. Community opinion motivates experiments but cannot certify a choice.

### Reading and stopping rules

Reuse existing source notes and decision references instead of rewriting the same explanation. Before opening a source, name the unresolved question. Stop reading when the necessary claim is supported, or record BLOCKED and the missing evidence. A new iteration is justified only by a changed requirement, conflicting evidence, a failed scenario, or an untested material risk. No generic repeated full audits or expanding lists of patterns. Prefer primary evidence or a real implementation trace to repeated abstract discussion. Do not optimize without workload; no numerical target without basis. Record actual experiment setup, version, commands, output, latency distribution, errors, resource cost and applicable lock/query observations. NOT_RUN is not failure or success.

## 4. Primary research index (read 2026-12-14)

Depth: SECTION_READ = identified sections inspected; ABSTRACT_READ = official abstract inspected, detailed method not yet read; OVERVIEW_READ = author/project overview inspected; QUEUED = not reviewed in this phase. Source conclusions are narrow and not BESCOM decisions.

| Source ID / primary reference | Depth / section | Research problem and supported finding | BESCOM question / limit |
|---|---|---|---|
| SRC-01 [Kazman, Kruchten, Nord, Tomayko, SEI 2004, CMU/SEI-2004-TR-011](https://www.sei.cmu.edu/library/integrating-software-architecture-centric-methods-into-the-rational-unified-process/) ([report](https://www.sei.cmu.edu/documents/734/2004_005_001_14396.pdf)) | SECTION_READ: printed pp.2–4,7,19–20; extracted text; page screenshots unavailable | Elaboration addresses major risks; executable architecture demonstrates key behavior and quality properties. Architecture is iterated; LCA includes documented views, mechanisms and executable prototype. | Define an exit gate and distinct architecture experiment, not a full product rewrite. No RUP schedule or 80% threshold adopted. |
| SRC-02 [SEI QAW+ADD integration, 2004, TN-017](https://www.sei.cmu.edu/library/integrating-the-quality-attribute-workshop-qaw-and-the-attribute-driven-design-add-method/) | ABSTRACT_READ | Elicit quality requirements and use them to guide design. | Turn business constraints into scenarios before choosing packages. Full procedure pending. |
| SRC-03 [SEI ADD v2.0, 2006, TR-023](https://www.sei.cmu.edu/library/attribute-driven-design-add-version-20/) | ABSTRACT_READ | Decompose using tactics/patterns that address driving quality requirements. | Compare dependency and decomposition alternatives; no prescribed layer count. Detailed steps pending. |
| SRC-04 [SEI ATAM, 2000, TR-004](https://www.sei.cmu.edu/library/atam-method-for-architecture-evaluation/) | ABSTRACT_READ | Evaluate architectural tradeoffs and quality-related risks. | Evaluate integrity, security, performance, modifiability together; not just code length. Full ATAM procedure pending. |
| SRC-05 [SEI economic architecture alternatives](https://www.sei.cmu.edu/library/using-economic-considerations-to-choose-among-architecture-design-alternatives/) | QUEUED (official catalog located) | Research CBAM and cost/benefit estimation. | Compare build, runtime, maintenance and replacement cost without fictitious ROI. |
| SRC-06 [George Fairbanks, Just Enough Software Architecture](https://www.georgefairbanks.com/book/) | OVERVIEW_READ: Part I–II | Prioritize risks, select techniques and evaluate reduced risk; separate domain/design/code models. | Invest proportional to risk. Book chapters not fully read. |
| SRC-07 [Fred Brooks, No Silver Bullet, 1987](https://doi.org/10.1109/MC.1987.1663532) ([university-hosted transcription](https://bowringj.people.charleston.edu/classes/csci%20362/docs/No%20Silver%20Bullet%20Essence%20and%20Accidents%20of%20Software%20Engineering.htm)) | SECTION_READ: Essential difficulties and Change; transcription has OCR errors | Distinguish inherent conceptual difficulties from incidental production difficulties. | Simplify implementation without discarding real ownership/concurrency rules. Original publisher PDF not inspected. |
| SRC-08 [Rob Pike, Go at Google, SPLASH 2012](https://go.dev/talks/2012/splash.article) | SECTION_READ: abstract and introduction/Google context | Go's design responds to large-system engineering, dependency and component-boundary challenges. | Study actual Go semantics and dependency graph. Google's workload is not BESCOM's workload. |
| SRC-09 [Go module layout](https://go.dev/doc/modules/layout) | SECTION_READ: introduction/basic package | Multiple files can share a package; layout guidance depends on project kind. | Compare one package and split packages with actual boundaries; not mandatory architecture. |
| SRC-10 [Effective Go](https://go.dev/doc/effective_go) | SECTION_READ: introduction and currency note | Idiomatic Go matters; document explicitly predates modules and generics. | Pair with current spec and version-specific docs; not sole coding authority. |
| SRC-11 [Martin Fowler, Design Stamina Hypothesis, 2007](https://martinfowler.com/bliki/DesignStaminaHypothesis.html) | SECTION_READ: article | Design investment may sustain change velocity; author explicitly identifies hypothesis and evidence limits. | Measure comparable changes instead of claiming rewrite or design automatically pays off. |

No Silver Bullet is a historical argument, not proof of a particular BESCOM stack. No independent verification of My Viettel/Tammi internal implementation; social comments not technical evidence. Walking Skeleton, Architectural Runway and evolutionary architecture are useful comparison terms, not equivalent procedures or mandated deliverables.

## 5. AEL research roadmap (proposed order; risk can reorder)

| Unit | Problem / requirement link | Next primary reading | Source-based research output (legacy lab suggestions are not execution instructions) |
|---|---|---|---|
| AEL-01 Architectural drivers | Which business invariants and quality scenarios actually constrain the baseline? BR-03/04/21/22, TW, ENG-05–09/13/14 | SRC-01 §§2–3, SRC-02 detailed QAW | Prioritized scenario/risk register; no implementation. |
| AEL-02 Go programming model | Function, type, method, pointer, value, interface; avoid accidental complexity ENG-08 | [Go spec](https://go.dev/ref/spec), SRC-08/10 | Plain User operation with explicit inputs/errors; compare receiver/function only if needed. |
| AEL-03 Packages & dependencies | Who owns dependency and state? ENG-08 | SRC-09, Go spec packages/imports; [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) | Compare parameter, immutable package state, concrete constructor, consumer interface. Observe imports, call trace and testing. |
| AEL-04 Runtime & configuration | Lifecycle/resource ownership, shutdown and configuration ENG-09/12 | [os/signal](https://pkg.go.dev/os/signal), [net/http](https://pkg.go.dev/net/http), [os](https://pkg.go.dev/os) | Runnable process, env validation, shutdown during an in-flight request. |
| AEL-05 HTTP & error contracts | Request/response, limits, routing, errors ENG-04/08/09 | net/http, [encoding/json](https://pkg.go.dev/encoding/json), [errors](https://pkg.go.dev/errors) | Plain handler, invalid body, status/error mapping, route registration; add middleware only for repeated cross-cutting need. |
| AEL-06 Context & cancellation | Deadline ownership, canceled requests, request-scoped actor ENG-05/09 | [context](https://pkg.go.dev/context), net/http | Cancel request during work, observe resource release and error; no global request state. |
| AEL-07 Persistence & database foundation | Durable identity/ownership, canonical constraints ENG-07; DR-01/04/07 | [database/sql](https://pkg.go.dev/database/sql), [PostgreSQL 17 constraints](https://www.postgresql.org/docs/17/ddl-constraints.html), [pgx](https://pkg.go.dev/github.com/jackc/pgx/v5) | Disposable DB only with permission; manual parameterized SQL, pool saturation, integrity; compare sqlc/ORM after observing maintenance cost. |
| AEL-08 Transaction & concurrency | Multi-row atomicity and concurrent authority changes BR-21, DR-04.4, TW | [PostgreSQL isolation](https://www.postgresql.org/docs/17/transaction-iso.html), [locking](https://www.postgresql.org/docs/17/explicit-locking.html), [Go memory model](https://go.dev/ref/mem), [sync](https://pkg.go.dev/sync) | Duplicate creation, rollback, overlapping updates, revocation; differentiate process mutex, DB lock and constraints. |
| AEL-09 Identity & authentication | User, proof, session, revocation ENG-05/13 | [OWASP ASVS](https://owasp.org/www-project-application-security-verification-standard/), [Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html), [OAuth security BCP RFC 9700](https://www.rfc-editor.org/rfc/rfc9700) | Threat model and bounded scenarios using vetted primitives; no homemade crypto. |
| AEL-10 Authorization & collaboration | Personal exclusivity, Team authority, cross-owner dependency BR-03/18/22, TW-01–05 | OWASP ASVS and [Authorization cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html), PostgreSQL docs | Deny cross-context access and stale grants; enforce accepted closure invariant; leave cardinality open. |
| AEL-11 Background work & external I/O | Retention, mail, bounded work, failure ENG-09/13 | context, net/http, Go time/sync docs | Synchronous vs bounded worker only where required; stop/drain, timeout, repeated delivery and failure. |
| AEL-12 Observability & economics | Find bottlenecks and change cost ENG-09/14 | [Go diagnostics](https://go.dev/doc/diagnostics), [testing](https://pkg.go.dev/testing), [PostgreSQL EXPLAIN](https://www.postgresql.org/docs/17/using-explain.html), SRC-05 | Comparable workloads, p50/p95, throughput, errors, CPU/RAM, SQL count/lock wait, build/change/debug effort. |
| AEL-13 Architecture alternatives | Compose minimum sufficient boundaries ENG-08 | SRC-03/04; version-pinned Gitea, Simple Bank, Laravel, DRX and Anthony GG references only when exact problem and source established | Compare actual call paths, module/deployment diagrams, dependency and migration impacts. No whole-repo copying. |
| AEL-14 Executable baseline & evolution | Can core satisfy chosen drivers and evolve? ENG-14 | SRC-01 §§4–6, SRC-04/05, [Fowler foreword to Building Evolutionary Architectures](https://martinfowler.com/articles/evo-arch-forward.html) | Small vertical slices, repeatable verification, decision register, limitations and controlled handover. |

All detailed readings in the roadmap are queued unless marked read in §4. No framework, DB reset, package layout or security implementation selected. AEL is not a parallel project schedule; TODO points to the current unit only. DRX/Anthony GG exact source identity/revision to establish before study.

## 6. Required output of each research unit

Use this compact schema; omit irrelevant sections with reason, not duplicate prior notes.

- Unit ID / central question / status: OPEN, RESEARCHED, EXPERIMENTED, DECISION_PENDING, ACCEPTED, BLOCKED.
- Requirement IDs and acceptance boundary; existing decision and affected actor/state.
- Source notes: URL, author, version/commit, exact section/page, reading depth, what it says, limitations; interpretation separately.
- Actual mechanism: link to the original implementation, revision and relevant symbol; explain the simplest underlying code and why the real system uses a different mechanism, when documented.
- Documented problem: original incident, design rationale, measured burden or maintainer guidance; distinguish these evidence classes. No synthetic reproduction required.
- Alternatives: simplest correct baseline, optional mechanisms/library, benefits, cost, risks; equal workload/behavior.
- Verification: scenario, expected/actual, environment/revision, command/result, PASS/FAIL/NOT_RUN/N/A.
- Decision: PROPOSED/ACCEPTED/REJECTED/DEFERRED, rationale, scope, conditions to revisit; accepted decisions go to DECISIONS once.
- Core standard: smallest useful rule, positive/negative examples, owner and checks; no standard without decision.
- Next action: one unresolved question or stop. Link existing TODO/HANDOFF rather than repeat.

## 7. Exit gate — Executable Architectural Baseline

Proposed gate, not passed. All material drivers have a scenario, expected outcome and explicit disposition. Representative vertical slices run with reproducible setup and clean dependency boundaries. Evidence covers applicable success/denial, integrity, rollback, concurrency, cancellation, shutdown and bounded cost; unknown targets remain explicit. Document only necessary runtime, request/data, package/dependency and deployment views. Decisions and standards trace to evidence. Rejected mechanisms and remaining risks recorded. User reviews baseline and authorizes product replacement separately. No production certification or requirement-completeness claim.

## 8. Current checkpoint

AEL-01 DECISION_PENDING: [Architectural Drivers](ael-01-architectural-drivers.md) records detailed QAW source review, seven candidate drivers, ten scenarios and five refined cases. Priorities are analyst proposals, not stakeholder votes. Review before AEL-02; detailed ADD/ATAM/CBAM and QAW/ADD integration remain pending; all experiments NOT_RUN. No backend or schema mutation.

AEL-02.01 EXPERIMENTED: [Go Programming Model](ael-02-go-programming-model.md) records primary Go specification reading and five passing isolated tests on Go 1.23.2. Standards PROPOSED; AEL-01 priorities remain pending. Historical lab; superseded as research method by the user direction below. No production mutation.

**Current research-method correction — 2026-12-14 (USER_DIRECTION):** No new experiments or introductory syntax exercises. Use documented real-world engineering problems and primary sources first; compare actual mechanisms and conditions, not hypothetical architectures. The previous AEL-02.01 lab remains historical evidence only. Any roadmap lab or experiment suggestion above is superseded for this research phase. Keep the executable baseline as a later deliverable, not a prerequisite to every research decision. Next: [AEL-02.02 — documented Go engineering problems](ael-02-go-programming-model.md#ael-0202--documented-engineering-problems). Follow with AEL-03 package/dependency case studies when evidence is sufficient. No new implementation or acceptance.

**Current problem-space checkpoint — 2026-12-14:** [Engineering Problem Space](ael-01-architectural-drivers.md#8-engineering-problem-space--from-drivers-to-design-questions) extends AEL-01 with twelve requirement-derived design questions and four triggering conditions. Prior knowledge is a solution resource, not architecture input by default. No new experiments, technology selection or re-audit. Next EP-01/AEL-04: execution and resource lifetime; AEL-03 remains routed to EP-08. All decisions pending. This supersedes the earlier sequence pointer, not previous evidence.
