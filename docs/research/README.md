# Bescom research baseline

**Requirement index — 2026-12-14.** Start with the [current catalog and traceability matrix](business-specification/requirement-traceability.md) to look up a requirement, its source, a decision or its evidence. The primary chapters continue to own the definitions.

**DB-01 design review.** B04 recorded the admission review. C01 is the next conceptual review for Team and Workspace. [B04 reconciliation](R02-data-resource/R02.16-B04-admission-reconciliation.md) · [Design handoff](../engineering/database/design-handoff.md) · [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).


**CURRENT — Chapter 12 consolidated at 12.17 (2026-12-11):** User requested vocabulary/behavior consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; acceptance NOT_RUN. Six core concepts: Module, Workspace, Resource, Library, Kit, Package. Four responsibility viewpoints: Platform, System, Composition, Working environment; shared semantics/capabilities, independent context/authority/content/config/records. Workspace owns purpose; Package optional reusable setup; specialized Module not prerequisite for Workspace. UC-43, UC-51 authoring scope, UC-54 and R02.16 remain open. Previous 12.11 hold superseded for documentation only. No implementation, schema or further research automatically authorized. Read [current BR baseline](business-specification/business-requirements-baseline.md).


**Historical checkpoint 12.11:** 12.11 REVIEW HOLD — reconcile and standardize; no continuation to 12.12, R02.16, Chapter 13/14 or implementation without explicit direction. [Review baseline](business-specification/business-requirements-baseline.md).


Start with [product context](product-context.md) and [claim/evidence map](claims.md). These are navigation and rationale, not substitute definitions or approval. R0 identifies five domains. R01.01–13 have a conceptual draft, not user acceptance. R02.01–14 drafts and R02.15 consistency review available; R02.16–R09 remain research work; R04/R05 have preliminary analysis only.

- D01 Language: knowledge and communication capabilities.
- D02 Data & Resource: sources, references, content, activity history, sharing and portability.
- D03 Learning capabilities and composition: shared core capabilities, prepared Modules, optional independent Kits and reusable Packages; methods and curriculum distinct.
- D04 Workspace: independent purpose, configuration, access and lifecycle; Personal exclusive to User; Team-owned collective context per BC-D31; cardinality open.
- D05 Human & Collaboration: learners, intent, competency, relationships and governance.

[R01 consolidation](R01-language.md) · [Research roadmap](roadmap.md) · [Human reality](human-reality.md)

Research process: actor/intent → observed or reported behavior → problem → bounded claim/evidence → alternatives → requirement and denial/failure cases → decision → validation. Keep definitions in primary chapters, IDs/links in domain indexes. Research-only continuation does not imply prototype changes. Distinguish external research, user-provided testimony, business hypotheses and tested product behavior. Do not treat the conceptual catalog as a database schema.

[R02 — Data & Resource](R02-data-resource/README.md). Current task is routed by root TODO.md and HANDOFF.md.

## Business specification session recovery — 2026-12-11
[Session ledger and review drafts](business-specification/README.md) map the newer product chapters to existing research. User-directed documentation resumes; no implied acceptance or implementation. BC-D31 supersedes the older direct shared workspace candidate. Existing R02 research and exact-ID validation remain open.
