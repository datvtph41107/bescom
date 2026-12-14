# Business specification — session ledger / R01 checkpoint

**Điểm vào requirement hiện hành.** [Danh mục và truy vết yêu cầu](requirement-traceability.md) tra toàn bộ UC, BR, DR, TW và ENG theo đúng nguồn. Các chương dưới đây là source nghiệp vụ và lịch sử review.

**DB-01 design review.** B04 recorded the admission review. C01 is the next conceptual review for Team and Workspace. [B04 reconciliation](../R02-data-resource/R02.16-B04-admission-reconciliation.md) · [Design handoff](../../engineering/database/design-handoff.md) · [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).


**Review entry completed — R02.16-A:** User-directed full database review and design preparation. Chapter 12.17 remains vocabulary baseline; all 77 DR proposed and 65 UC coverage unchanged; review exact requirements and blocking decisions before schema. R03.2 source audit is evidence, not scope. No migration/reset authorized. [R02.16 review gate](../R02-data-resource/R02.16-domain-consolidation.md).


**Historical source audit — R03.2 (2026-12-11):** Pinned source 2e806cd371df8cdb631653f13f98fe7d87f75afe. Existing personal Reader/text resource/quote notes/owner binding foundation; LTC static audit 1 PRESENT, 8 PARTIAL, 3 ABSENT; all 18 acceptance cases NOT_RUN. WSL tunnel offline; local checkout, generation/build/test and DB schema runtime unverified. Next S0 recover runnable environment and verify existing baseline; S1 proposed occurrence capture/position/review on existing text; S2 lookup/practice; S3 compatible PDF/system content after feasibility. No code/schema/manager implementation authorized; no new UC/BR/DR. See [R03.2 source audit](R03.2-source-readiness.md).


**Historical delivery specification — R03.1 (2026-12-11):** Chapter 12.17 remains business baseline (65 UC / 23 BR / 77 DR). User requested move from conceptual consistency to behavior and implementation-oriented review. R03.1 Learning Through Content is proposed first bounded delivery slice: existing Personal Workspace, system/imported compatible content, reading/lookup/capture/review, selected material recall and sentence practice, resume with authority/provenance. 12 LTC behavior locators, 18 A acceptance cases NOT_RUN. Next: scoped source/dependency/migration audit and feasibility, resolve slice-specific policies, then explicit implementation scope. Do not treat as approved MVP, new canonical requirement, R02.16 closure or blanket code/schema authorization. No generic managers by default. [Behavior specification](R03.1-learning-through-content.md).


**Current 12.17 baseline:** Chapter 12.12–12.17 consolidated. UC-63 system programs/Profile/independent Workspace; UC-64 system/user shared semantics; UC-65 Workspace purpose/Package boundary and compact vocabulary. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; F01–F16 NOT_RUN. Current baseline at 12.17; earlier next pointers and review holds historical. [BR baseline](business-requirements-baseline.md).


**Historical checkpoint 12.11.3:** UC-62 / 12.11.3: System Module capabilities, semantic contracts, reusable templates and optional packages support both system-provided resources and compatible user-imported resources. Source-bound reading reviews distinguish lookups, saves, highlights and suggested vocabulary/idioms/patterns/grammar; selected material may feed independent Workspace practice. Reusing setup with new content must preserve old records/anchors and start independent source context. Contract defines permitted semantics/configuration; theme/template/participant/access settings vary within contract, with scoped authority and no reusable secrets. UC-51 authoring and UC-54 guest scope remain open. 62 UC, 18 DIRECT/37 PARTIAL/6 GAP/1 CONFLICT; 23 BR, 77 DR; hold 12.11.


**12.11.2 — System Module / Workspace boundary:** UC-61 extends 12.11 only: System Module authoring, saved reusable artifacts and independent Workspace use; 61 UC total (18 DIRECT/36 PARTIAL/6 GAP/1 CONFLICT), 23 BR review units, 77 DR unchanged; 10 new cases NOT_RUN. Authoring scope under UC-51 open. See Chapter 12.11.2.


**Historical checkpoint 12.11:** 12.11 REVIEW HOLD — no continuation to 12.12, R02.16, Chapter 13/14, source or database without explicit direction. [Business Requirements Baseline](business-requirements-baseline.md); 62/62 registered UC mapped, 77 DR unchanged, 15 new synthetic cases NOT_RUN.


Date: 2026-12-11. Inspected dev base: de4ca116898e11576466d450264fc2d0900f66c3.
Status: DRAFT / UNDER REVIEW — reconstructed from discovery sessions through 2026-12-11. USER_DIRECTION records explicitly stated product intent; PROPOSED records analyst interpretation, not approval. All scenarios are synthetic unless stated. No MVP, schema, algorithm, or runtime acceptance. This is a session digest, not a transcript; private conversation and personal information are excluded.

## Reading map
- [Part I: sessions 1.1–6](01-product-foundation.md)
- [Chapter 7: sessions 7.1–7.15](07-language-learning.md)
- [Chapter 8](08-user-identity.md)
- [Chapter 9](09-team-collaboration.md)
- [Chapter 10](10-workspace.md)
- [Chapter 11](11-data-resource.md)
- [Chapter 12: consolidated through 12.17](12-library-module-kit-package.md)
- [Business Requirements Baseline](business-requirements-baseline.md) — 23 BR review units and UC mapping
- [User Context Register](user-context-register.md) and [Requirement Traceability](requirement-traceability.md)

Google Docs review surface: https://docs.google.com/document/d/1BPOwIvzkDvEFSo8vSa3WtEOTNcf4zM5LRBMWDUBLjic/edit
These documents are business research digests, not duplicate authoritative requirement registers. Existing [product context](../product-context.md), [R01](../R01-language.md), [R02 index](../R02-data-resource/README.md), [claims](../claims.md), [decisions](../../../DECISIONS.md) and [engineering requirements](../../engineering/requirements.md) retain their roles. New session IDs are chapter locators, not replacements for R01/R02 or DR/BC IDs. Preserve source intent and candidate IDs; reconcile before promotion.

## Governance — user-directed workflow
User requests documentation of each research session to repository and Docs to prevent accumulating chat-only context. Record session ID/title, scope, user direction, proposals, rationale, examples, candidate rules, open issues and next action. Save research even when not approved. Repository is versioned record; Docs is review surface derived from same content. Use explicit acceptance and evidence separately; do not assume approval from “continue”. Do not expose private transcripts or personal data in public repo. Future session: read actual dev HEAD and relevant ledger/primary docs; append or supersede scoped content, verify repo and Docs readback, update HANDOFF/TODO. No automatic sync or unattended monitoring established.
## Audit findings and open discrepancies
- BC-D31 explicitly supersedes old direct shared-workspace assumption in product-context.md and R02 workspace-application-ecosystem.md; personal workspace exclusive to its user, collaboration via Team (including two participants). Cardinality of team workspaces not settled. Do not silently edit historical research.
- 12.11 refines Module/Kit/Package and default core capability; exact compatibility/configuration and acceptance remain open. No generic workflow engine or global repository required.
- Optional auto/active/manual tracking and positive recaps are user directions, not permission for surveillance, inferred attention or mandatory session management. Duration reconciliation and evidence separate from proficiency.
- Earlier R02.16 and engineering/runtime/UX queues stay open; this user-directed research documentation checkpoint does not certify them. R02.16 exact DR mapping, prior review tensions, security and validation remain open.
- Daily fresh content diversity differs from deliberate review; define timezone/scope/budget and fallback later. External references mentioned in past discussion not reopened here; no new research evidence claimed.
- No complete transcript reconstruction or independent agent evaluation; earlier Part I source is summarized from available chat context. No actual product or runtime check. No source code/schema changes.
## Next bounded action
Review Chapter 8 consolidation, crosswalk 7/8 candidate IDs to existing DR/BC-D, then Chapter 9 Team & Collaboration (respect BC-D31). Do not promote unapproved proposals or close prior engineering tasks. Verify Docs and Git checkpoint separately.

## R01.02 — User input audit
[User context register](user-context-register.md) records UC-01–26 (not functional requirements), including specific nuances and prior coverage. New substantive user context must be captured separately from analyst proposals, even when bundled with continuation requests. Next: complete candidate-to-DR/BC/ENG crosswalk and 8.6 review. Historical input coverage outside the visible scope remains unverified.

## R01.03 — Historical input recovery
[UC-27–49](user-context-register.md#r0103--historical-user-context-recovery-2026-12-11) extends the register to 49 locators, not requirements. Recovered user-message summaries (not full transcript); prior coverage 15 captured, 7 partial, 1 gap (see individual records; count verified programmatically). Paper-to-digital continuity is an explicit gap; Chapter 11/13 follow-up. Next R01.04 crosswalk and 8.6 review.

## R01.04 — Traceability and Chapter 8 review
[Crosswalk](requirement-traceability.md): 49 UC rows; 18 direct, 25 partial, 5 gap, 1 conflict. All IDs checked against inspected definitions, not approval. Chapter 8.6.1 review draft consolidated. UC-43 Team creation lifecycle needs Chapter 9 review. No new canonical IDs or source change. R02.16 older overlap review and independent acceptance remain open. Next Chapter 9.1 Team purpose and collective boundary.

## Chapter 9.1 — Team purpose and collective boundary
[Team & Collaboration](09-team-collaboration.md): independent responsibilities, synthetic scenarios, source audit for UC-43. Current source creates initial Workspace; additional creation exists. Separate lifecycle (0..N) proposed, not accepted; UC-43 still CONFLICT. BC-D31/TW-01–05 unchanged. Next 9.2 membership and participation.

## Chapter 9.2 — Membership and participation
[Chapter 9](09-team-collaboration.md): admission/exit, governance versus learning roles, data continuity, source evidence and eight synthetic acceptance candidates. Invite update/stale consent, admin privilege distinction, transfer/closure and retention remain open. No new UC or canonical ID, UC-43 unchanged. Next 9.3 collective work and coordination.

## Chapter 9.3 — Collective work and coordination
[Chapter 9](09-team-collaboration.md): collaboration patterns, proportional coordination, UC-24 method evolution, individual vs shared outcomes, eight synthetic review cases. Reuse existing DR/TW; no new UC/decision, UC-20 and UC-43 open. Next 9.4 collective responsibility and governance.

## Chapter 9.4 — Collective responsibility and governance
[Chapter 9](09-team-collaboration.md): contextual responsibility, action-specific candidate matrix, decisions and eight synthetic cases. No new UC/accepted decision, no permission engine chosen. UC-20/43 open. Next 9.5 Team lifecycle and continuity.

## Chapter 9.5 — Team lifecycle and continuity
[Chapter 9](09-team-collaboration.md): independent lifecycle, event consequences, data disposition, nine synthetic cases. UC-43 remains unresolved; C remains proposal. Next 9.6 domain consolidation/review before Workspace.

## Chapter 9.6 — Consolidation and UC-50
[Chapter 9](09-team-collaboration.md) consolidated review draft. [UC-50](user-context-register.md) direct user clarification: retain basic control, review and management authority. [Crosswalk](requirement-traceability.md) extended to 50; UC-50 PARTIAL. UC-43 remains CONFLICT; no role matrix/cardinality approved. Next Chapter 10 Workspace purpose and working context (10.0), then 10.1/10.2.

## Chapter 10.0 — Workspace purpose and working context
[Workspace](10-workspace.md): direct UC-51 requires workspace before work; separate account/Team management/discovery from actual work as review interpretation. 51 UC / 51 crosswalk rows, 18 direct/27 partial/5 gap/1 conflict. UC-43 remains open; no provisioning or cardinality approved. Next 10.1 Personal Workspace.

## Chapter 10.1 — Personal Workspace purpose and value
[Chapter 10](10-workspace.md): UC-52 explicit rationale and evaluation, compare user/folder/workspace context and first entry alternatives, real task test protocol NOT_RUN. UC register and crosswalk 52 (18 direct/28 partial/5 gap/1 conflict). UC-51 retained; UC-43 open. Next 10.2 Team Workspace.

## Chapter 10.2 — Postman reference, Team Workspace and default
[Chapter 10](10-workspace.md) records UC-53, screenshot observations and official docs, comparison, candidate automatic first personal workspace and combined Team setup when appropriate, lifecycle and evaluation. No copied access model, UC-43 unresolved, 53 UC/crosswalk. Next 10.3 establishment/entry/lifecycle review.

## Chapter 10.3 — Establishment, entry and lifecycle review
[Chapter 10](10-workspace.md): candidate activation/entry precedence, lifecycle, last-workspace no-workspace-state alternative, eleven synthetic cases. UC-43 still CONFLICT, UC-53 PARTIAL. No new UC, no implementation approval. Next 10.4 configuration and composition.

## Chapter 10.4 — Participation and access models
[Chapter 10](10-workspace.md): UC-54 direct accountless/guardian/link-code scenario; Kahoot/Forms official reference, access tradeoffs, bounded publication and independent session/submission lifecycle, proposed narrow slice. 54 UC/crosswalk (18 DIRECT/29 PARTIAL/6 GAP/1 CONFLICT). Identity/membership assumptions flagged for review. Next 10.5 configuration/composition (previous planned 10.4); no implementation or legal acceptance.

## Chapter 10.5 — Configuration, composition and naming
[Chapter 10](10-workspace.md): UC-55 duplicate name/identity, scoped warnings candidate, duplicate operation distinction, configuration depth versus maturity, reuse and bounded publication. 55 UC/crosswalk (18 DIRECT/30 PARTIAL/6 GAP/1 CONFLICT). Source DDL/query inspection only. Next 10.6 management/context continuity. No canonical rule or implementation approved.

## Chapter 10.6 — Management and context continuity
[Chapter 10](10-workspace.md): directory/settings/work distinction, disambiguation, resume, switching, management and ten review cases. Static source inspected; 55 UC unchanged. Next 10.7 consolidation.

## Chapter 10.7 — Workspace consolidation
[Chapter 10](10-workspace.md) consolidated review draft; explicit directions distinguished from proposed provisioning, cardinality, entry, lifecycle, naming, guest participation and composition. 55 UC unchanged; UC-43 CONFLICT, UC-54 GAP, UC-55 PARTIAL. Next 11.0 Data & Resource.

## Chapter 11.0 — Data and Resource foundation
[Chapter 11](11-data-resource.md) synthesizes R02.01/02/03/08 and R01; resource vs record/evidence, scope and lifecycle, paper/guest/time cases, eight synthetic checks. R02.16 remains open; 55 UC unchanged. Next 11.1 Resources & Provenance.

## Chapter 11.1 — Resources and provenance
[Chapter 11](11-data-resource.md): resource identity, optional facets, reference/segment, selective acquisition/reuse, rights and lifecycle; ten synthetic checks. Reuses R02.02/05/06/07/09/10/12. 55 UC unchanged; next 11.2 Learning Data.

## Chapter 11.2 — Learning data, accumulation and evidence
[Chapter 11](11-data-resource.md): task-native capture, multidimensional knowledge, original/assisted output, time reconciliation, paper and guest cases, purpose-bound retention. Eleven synthetic checks NOT_RUN; 55 UC unchanged. Next 11.3 data scope/ownership/authority. Docs 11.1 previously rate-limited; verify mirror separately.

## Chapter 11.3 — Data scope and coverage checkpoint
[Chapter 11](11-data-resource.md) and [coverage review](requirement-traceability.md): 55 UC, 77 unique DR, explicit DR refs resolve, no status promotion. Candidate data authority and ten synthetic checks. Next 11.4 lifecycle/retention/portability.

## Chapter 11.4 — Lifecycle, retention and portability
[Chapter 11](11-data-resource.md) and [coverage checkpoint](requirement-traceability.md): meaningful versions, independent lifecycle, purpose-limited retention, selective reuse, multi-subject disposition; eleven cases NOT_RUN. 55 UC unchanged. Next 11.5 consolidation and requirement review.

## Chapter 11.5 — Data and resource consolidation
[Chapter 11](11-data-resource.md) and [coverage checkpoint](requirement-traceability.md): 77 unique DR, 77/77 R02.15 scenario ID mapping; RV-01–12 candidate dispositions, no canonical change; 55 UC unchanged. R02.16 remains open. Next 12.0 Library, Module, Kit & Package.

## Chapter 12.0 — Library, Module, Kit & Package foundation
[Chapter 12](12-library-module-kit-package.md) distinguishes reusable capability/composition and app experience from resources, workspace and outcomes; nine cases NOT_RUN; coverage checkpoint preserves 55 UC. Next 12.1 Library and capability discovery.

## Chapter 12.1 — Library and capability discovery
[Chapter 12](12-library-module-kit-package.md) and [coverage checkpoint](requirement-traceability.md): logical authorized views, browse/preview/use/configure/resume, contextual skills, daily discovery vs review; 12 synthetic cases NOT_RUN. 55 UC unchanged. Next 12.2 Kit & Module contracts.

## Chapter 12.2 — Capability composition and contracts
[Chapter 12](12-library-module-kit-package.md): UC-56 open-ended multi-skill composition; candidate contracts, composition patterns, 11 cases NOT_RUN. [Crosswalk](requirement-traceability.md) 56 UC, 18 DIRECT/31 PARTIAL/6 GAP/1 CONFLICT, 77 DR unchanged. Next 12.3 Package composition/configuration lifecycle.

## Chapter 12.3–12.11 — learning ecosystem and review hold
Compatible core reading/lookup (meaning, IPA, pronunciation/audio and save when supported)/highlight/notes/resume is default. Module = prepared specialized app-like experience; Kit = independently useful reusable practice/work; Package = optional reusable setup; Library = authorized discovery; Resource = identified material/reference. Method and plan differ from actual work. Tool/Extension/Application need no separate managed entity. Actual work requires eligible Workspace (UC-51); BC-D31 controls ownership; UC-43 cardinality remains open.
UC-57–60, 60 UC total. [Business Requirements Baseline](business-requirements-baseline.md) consolidates all registered intents, open gates and acceptance candidates. 12.11 REVIEW HOLD — no continuation to 12.12, R02.16, Chapter 13/14, source or database without explicit direction.

## Chapter 12.12–12.17 — Final vocabulary and behavior consolidation
Chapter 12.12–12.17 consolidated. UC-63 system programs/Profile/independent Workspace; UC-64 system/user shared semantics; UC-65 Workspace purpose/Package boundary and compact vocabulary. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; F01–F16 NOT_RUN. Current baseline at 12.17; earlier next pointers and review holds historical.
