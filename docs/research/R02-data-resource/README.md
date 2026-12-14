# R02 — Data & Resource Domain

**ACTIVE — DB-01 / R02.16-C01:** Full database design review is priority 01; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR. [B04 admission reconciliation](R02.16-B04-admission-reconciliation.md) recorded; next conceptual review C01; no physical DDL/reset or acceptance. Older task labels are historical. [Canonical design handoff](../../engineering/database/design-handoff.md). [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).


**Review entry completed — R02.16-A (2026-12-11):** User redirected toward full database redesign via business/requirement review. Chapter 12.17 product vocabulary closed for further open-ended exploration; not blanket acceptance. All 77 DR definition rows read, 10 family routing and RV-01–12 disposition proposals; 65 UC / 23 BR unchanged, all acceptance NOT_RUN. R03.1/2 historical delivery slice and source evidence, not target database scope. Next R02.16-B admission review of exact requirements and platform/TW/ENG obligations, then conceptual/logical design, current-vs-target inventory and physical design. No DDL/reset or implementation authorization; local runtime unverified. [Review gate](R02.16-domain-consolidation.md).


**Business baseline — Chapter 12 consolidated at 12.17 (2026-12-11):** User requested vocabulary/behavior consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; acceptance NOT_RUN. Six core concepts: Module, Workspace, Resource, Library, Kit, Package. Four responsibility viewpoints: Platform, System, Composition, Working environment; shared semantics/capabilities, independent context/authority/content/config/records. Workspace owns purpose; Package optional reusable setup; specialized Module not prerequisite for Workspace. UC-43, UC-51 authoring scope, UC-54 and R02.16 remain open. Previous 12.11 hold superseded for documentation only. No implementation, schema or further research automatically authorized. Read [current BR baseline](../business-specification/business-requirements-baseline.md).


**Historical 12.11 alignment:** [BR baseline](../business-specification/business-requirements-baseline.md) indexes 60 UC and compatible defaults/handoff. The 77 DR definitions are unchanged; no closure of R02.16.


Status: R02.01–14 drafts and R02.15 review available; no accepted physical schema. Purpose: independence with continuity across personal/shared learning and working contexts. Read R01-language.md and human-reality.md (one directory above).

[R02.01 Resource vs Data](R02.01-resource-vs-data.md) · [R02.02 Resource Identity & Classification](R02.02-resource-identity-classification.md)

[R02.03 Personal Data & Learning Data](R02.03-personal-learning-data.md)

[R02.04 Ownership, Authority & Data Scope](R02.04-ownership-authority-scope.md)

[R02.05 Reference & Content Granularity](R02.05-reference-content-granularity.md)

[R02.06 Organization & Discovery](R02.06-organization-discovery.md)

[R02.07 Lifecycle & Version History](R02.07-lifecycle-version-history.md)

[R02.08 Personal Knowledge & Evidence](R02.08-personal-knowledge-evidence.md)

[R02.09 Sharing & Resource Access](R02.09-sharing-resource-access.md)

[R02.10 Cross-workspace Portability](R02.10-cross-workspace-portability.md)

[R02.11 Concurrent Operations](R02.11-concurrent-operations.md)

[R02.12 External Resources & Integrations](R02.12-external-resources-integrations.md)

[R02.13 AI Data & Context](R02.13-ai-data-context.md)

[R02.14 Privacy, Retention & Deletion](R02.14-privacy-retention-deletion.md)

[R02.15 Business Scenarios & Invariants](R02.15-business-scenarios-invariants.md) — scenario coverage and review, no new definitions.

R02.16 A entry and B01–B04 admission review recorded; current next task C01 conceptual model. Prior hold is superseded for review and design preparation only.

Sequence: R02.02 resource identity/classification → .03 personal/learning data → .04 ownership/authority → .05 references → .06 organization/discovery → .07 lifecycle/versioning → .08 knowledge/evidence → .09 sharing → .10 portability → .11 concurrency → .12 external resources → .13 AI boundaries → .14 privacy/retention/deletion → .15 cases/invariants → .16 consolidation. Merge research sessions if redundant; not software modules.

## Requirement navigation (definitions remain in chapters)
Use the [current requirement matrix](../business-specification/requirement-traceability.md) for UC/BR/ENG links and evidence. The exact DR IDs below link to their primary definitions.

All 77 definitions currently PROPOSED, acceptance scenarios NOT_RUN. 77 definitions inspected at 6b6cc25; R02.15 maps all 77 exact IDs to 10 synthetic cases; no new IDs. Parent DR-01–10 are defined in R02.01; refinements are not separate feature counts. Use exact ID to find its canonical definition. Chapter historical Next sections are not the current task pointer.

| Canonical chapter | IDs |
|---|---|
| [R02.01](R02.01-resource-vs-data.md) §7 | [DR-01](R02.01-resource-vs-data.md#dr-01), [DR-02](R02.01-resource-vs-data.md#dr-02), [DR-03](R02.01-resource-vs-data.md#dr-03), [DR-04](R02.01-resource-vs-data.md#dr-04), [DR-05](R02.01-resource-vs-data.md#dr-05), [DR-06](R02.01-resource-vs-data.md#dr-06), [DR-07](R02.01-resource-vs-data.md#dr-07), [DR-08](R02.01-resource-vs-data.md#dr-08), [DR-09](R02.01-resource-vs-data.md#dr-09), [DR-10](R02.01-resource-vs-data.md#dr-10) |
| [R02.02](R02.02-resource-identity-classification.md) §8 | [DR-01.1](R02.02-resource-identity-classification.md#dr-01-1), [DR-01.2](R02.02-resource-identity-classification.md#dr-01-2), [DR-01.3](R02.02-resource-identity-classification.md#dr-01-3), [DR-02.1](R02.02-resource-identity-classification.md#dr-02-1), [DR-03.1](R02.02-resource-identity-classification.md#dr-03-1), [DR-09.1](R02.02-resource-identity-classification.md#dr-09-1), [DR-10.1](R02.02-resource-identity-classification.md#dr-10-1) |
| [R02.03](R02.03-personal-learning-data.md) §8 | [DR-02.2](R02.03-personal-learning-data.md#dr-02-2), [DR-03.2](R02.03-personal-learning-data.md#dr-03-2), [DR-04.1](R02.03-personal-learning-data.md#dr-04-1), [DR-05.1](R02.03-personal-learning-data.md#dr-05-1), [DR-07.1](R02.03-personal-learning-data.md#dr-07-1), [DR-08.1](R02.03-personal-learning-data.md#dr-08-1), [DR-08.2](R02.03-personal-learning-data.md#dr-08-2), [DR-09.2](R02.03-personal-learning-data.md#dr-09-2), [DR-10.2](R02.03-personal-learning-data.md#dr-10-2) |
| [R02.04](R02.04-ownership-authority-scope.md) Requirements | [DR-04.2](R02.04-ownership-authority-scope.md#dr-04-2), [DR-06.1](R02.04-ownership-authority-scope.md#dr-06-1), [DR-07.2](R02.04-ownership-authority-scope.md#dr-07-2), [DR-10.3](R02.04-ownership-authority-scope.md#dr-10-3), [DR-09.3](R02.04-ownership-authority-scope.md#dr-09-3) |
| [R02.05](R02.05-reference-content-granularity.md) §7 | [DR-01.4](R02.05-reference-content-granularity.md#dr-01-4), [DR-02.3](R02.05-reference-content-granularity.md#dr-02-3), [DR-03.3](R02.05-reference-content-granularity.md#dr-03-3), [DR-09.4](R02.05-reference-content-granularity.md#dr-09-4), [DR-10.4](R02.05-reference-content-granularity.md#dr-10-4) |
| [R02.06](R02.06-organization-discovery.md) §7 | [DR-01.5](R02.06-organization-discovery.md#dr-01-5), [DR-04.3](R02.06-organization-discovery.md#dr-04-3), [DR-07.3](R02.06-organization-discovery.md#dr-07-3), [DR-09.5](R02.06-organization-discovery.md#dr-09-5), [DR-10.5](R02.06-organization-discovery.md#dr-10-5) |
| [R02.07](R02.07-lifecycle-version-history.md) §7 | [DR-03.4](R02.07-lifecycle-version-history.md#dr-03-4), [DR-07.4](R02.07-lifecycle-version-history.md#dr-07-4), [DR-07.5](R02.07-lifecycle-version-history.md#dr-07-5), [DR-07.6](R02.07-lifecycle-version-history.md#dr-07-6), [DR-10.6](R02.07-lifecycle-version-history.md#dr-10-6) |
| [R02.08](R02.08-personal-knowledge-evidence.md) §7 | [DR-08.3](R02.08-personal-knowledge-evidence.md#dr-08-3), [DR-08.4](R02.08-personal-knowledge-evidence.md#dr-08-4), [DR-05.2](R02.08-personal-knowledge-evidence.md#dr-05-2), [DR-09.6](R02.08-personal-knowledge-evidence.md#dr-09-6) |
| [R02.09](R02.09-sharing-resource-access.md) §7 | [DR-06.2](R02.09-sharing-resource-access.md#dr-06-2), [DR-06.3](R02.09-sharing-resource-access.md#dr-06-3), [DR-06.4](R02.09-sharing-resource-access.md#dr-06-4), [DR-06.5](R02.09-sharing-resource-access.md#dr-06-5), [DR-09.7](R02.09-sharing-resource-access.md#dr-09-7) |
| [R02.10](R02.10-cross-workspace-portability.md) §7 | [DR-05.3](R02.10-cross-workspace-portability.md#dr-05-3), [DR-05.4](R02.10-cross-workspace-portability.md#dr-05-4), [DR-05.5](R02.10-cross-workspace-portability.md#dr-05-5), [DR-05.6](R02.10-cross-workspace-portability.md#dr-05-6) |
| [R02.11](R02.11-concurrent-operations.md) §8 | [DR-04.4](R02.11-concurrent-operations.md#dr-04-4), [DR-07.7](R02.11-concurrent-operations.md#dr-07-7), [DR-07.8](R02.11-concurrent-operations.md#dr-07-8), [DR-07.9](R02.11-concurrent-operations.md#dr-07-9), [DR-10.7](R02.11-concurrent-operations.md#dr-10-7) |
| [R02.12](R02.12-external-resources-integrations.md) §7 | [DR-04.5](R02.12-external-resources-integrations.md#dr-04-5), [DR-07.10](R02.12-external-resources-integrations.md#dr-07-10), [DR-09.8](R02.12-external-resources-integrations.md#dr-09-8), [DR-10.8](R02.12-external-resources-integrations.md#dr-10-8) |
| [R02.13](R02.13-ai-data-context.md) §8 | [DR-04.6](R02.13-ai-data-context.md#dr-04-6), [DR-03.5](R02.13-ai-data-context.md#dr-03-5), [DR-07.11](R02.13-ai-data-context.md#dr-07-11), [DR-09.9](R02.13-ai-data-context.md#dr-09-9), [DR-10.9](R02.13-ai-data-context.md#dr-10-9) |
| [R02.14](R02.14-privacy-retention-deletion.md) §7 | [DR-10.10](R02.14-privacy-retention-deletion.md#dr-10-10), [DR-10.11](R02.14-privacy-retention-deletion.md#dr-10-11), [DR-07.12](R02.14-privacy-retention-deletion.md#dr-07-12), [DR-10.12](R02.14-privacy-retention-deletion.md#dr-10-12) |

Related [claims](../claims.md), [product context](../product-context.md), root DECISIONS and engineering requirements. Maintain ID uniqueness and parent existence as definitions evolve. R02.16 remains pending; consolidate only on explicit resumption, not a new UI/database task.

[Workspace & Application Ecosystem](workspace-application-ecosystem.md) — current product direction, nine scenarios, ten reference apps, app/kit/package boundaries and connected evidence. Complement to R02.16, not closure of all R02.15 review items. Source slice tracked in engineering database queue.
