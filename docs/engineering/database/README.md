# Bescom database refactor — canonical entry

**Implementation slice — 2026-12-14:** [Runtime bridge](foundation/runtime-bridge.md): v27/v28 additive plain SQL and private vocabulary/language APIs; full 50-table fresh history staged separately. NOT_RUN; full port and activation pending. No reset or live migration performed.

**ACTIVE — 2026-12-14 / DB-01 Foundation implementation:** User explicitly authorized source implementation, a plain SQL foundation and basic Go API port, not applying/resetting the existing database. [Foundation v0.2 migrations](../../../db/foundation/README.md) · [v0.1 design and requirement trace](foundation/v0.1/review.md). Full 50-table fresh history staged; existing runtime migration history remains active until compatible API port. No runtime acceptance. Older active/hold headers below are historical where conflicting.


**ACTIVE — DB-01 / R02.16-B:** Full BESCOM database design is the first Master Plan task. Requirement admission next; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR; all acceptance NOT_RUN. No approved DDL, migration/reset or runtime claim. Older task labels are historical. [Canonical design handoff](design-handoff.md). [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).


**CURRENT REVIEW — R02.16-A (2026-12-11):** User redirected toward full database redesign via business/requirement review. Chapter 12.17 product vocabulary closed for further open-ended exploration; not blanket acceptance. All 77 DR definition rows read, 10 family routing and RV-01–12 disposition proposals; 65 UC / 23 BR unchanged, all acceptance NOT_RUN. R03.1/2 historical delivery slice and source evidence, not target database scope. Next R02.16-B admission review of exact requirements and platform/TW/ENG obligations, then conceptual/logical design, current-vs-target inventory and physical design. No DDL/reset or implementation authorization; local runtime unverified. [Review gate](../../research/R02-data-resource/R02.16-domain-consolidation.md).

Date: 2026-12-08. Baseline inspected: a46e6d81b49ed7a764e00450eb583d9c3dc9b127 (dev). User explicitly redirects work from product research to database-first backend refactoring and requests DRX naming/design as the main style reference. Product purpose BC-D01–04 unchanged. R02.16 is reopened by current user direction; historical proposals not automatically accepted. This directory consolidates DB01–DB02, RDB.00, RDB.01/A–D, RDB.02/02.01/02.02 discussion. It supersedes earlier candidate names only as a review preference, not as a migration or accepted business contract.

## Read in order
1. [Baseline and inventory](baseline.md)
2. [Naming and design standards](standards.md)
3. [Connected domain architecture](domain.md)
4. [Physical design candidates and performance](physical-design.md)
5. [Reference register](references.md)
6. [Refactor queue and acceptance](refactor.md)

Status vocabulary: USER-DIRECTION (explicit user intent), WORKING-STANDARD (engineering convention adopted for this review, exceptions documented), PROPOSED (model or SQL candidate), SOURCE_PRESENT, VERIFIED (actual executed evidence), ACCEPTED (user approval of stated scope). Documentation is not runtime evidence. Earlier proposals remain subject to their primary research requirements and rights/lifecycle cases. No new learning features, schema reset, production approval, or package split implied.

Historical runtime task: RDB.03.00; remains unresolved, no application of migration until verified. Current review is R02.16-A/B.

Static preparation: [RDB.03.01 User foundation dossier](user-foundation.md), partial, at 3323ba6; runtime baseline remains open.

Historical source: [RDB.03.01-B fresh baseline](fresh-baseline.md), 19 migration pairs. [RDB.03.01-N naming transition](naming-transition.md) is historical reference. Runtime remains unverified; use new empty DB only.

Historical source: [RDB.03.05 Team and Workspace foundation](team-workspace-foundation.md), 21 fresh create/drop pairs, canonical Team APIs. Supersedes v19 active source. [Application ecosystem](../../research/R02-data-resource/workspace-application-ecosystem.md) connects future resource/kit/package responsibilities. Runtime gate open.


**Latest target direction (BC-D31):** [Team collaboration and workspace scope](team-collaboration.md) supersedes conflicting earlier model assumptions; v21 remains current source, not target behavior. RDB.03.05-B active design.

Historical source checkpoint: [RDB.03.05-B.04](team-collaboration.md) targets 20 tables at migration version 23; historical 19/20 retained, removed at 23 only after empty-legacy guard. Current source/FE uses Team-only membership. Runtime unverified.
