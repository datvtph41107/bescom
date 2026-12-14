# Bescom decision register

## T01 — Scoped HTTP development decisions (2026-12-14)

- T01-D01 ACCEPTED: preserve old architecture; develop new side-by-side; verify before cutover and remove old code gradually only after caller review.
- T01-D02 ACCEPTED: top-level routers/ and modules/; Gitea primary code reference; user leads writing, agent guides/reviews one component at a time. Target existing getWorkspaceSettings handler and routing. No blanket refactor permission.
- T01-D03 ACCEPTED DIRECTION: numeric shared application error code, separate from HTTP status; exact allocation and response contract OPEN.
- HTTP-D01–07 PROPOSED: Chi wrapper, scoped routing, typed context, typed adapter, binding/validation, error mapping, direct DTO; see [T01 checkpoint](docs/engineering/t01-parallel-router-development.md). No implementation/runtime acceptance. Withdraw earlier Core-first proposal; architecture evolves through actual code and observed need. Existing business and DB decisions preserved.

**User direction — 2026-12-14: Architectural Elaboration.** The existing generated backend is a functional prototype, not a trusted design baseline. Preserve requirement semantics and accepted business decisions; evaluate manual fundamentals, mechanisms, risks and operating costs before adopting technical patterns. [Phase method](docs/engineering/architectural-elaboration.md) records proposed research units and exit gate; no technical architecture, rewrite or database action is approved by this entry.

**ACTIVE — DB-01 / R02.16-B:** Full BESCOM database design is the first Master Plan task. Requirement admission next; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR; all acceptance NOT_RUN. No approved DDL, migration/reset or runtime claim. Older task labels are historical. [Canonical design handoff](docs/engineering/database/design-handoff.md). [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).


**CURRENT — Chapter 12 consolidated at 12.17 (2026-12-11):** User requested vocabulary/behavior consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; acceptance NOT_RUN. Six core concepts: Module, Workspace, Resource, Library, Kit, Package. Four responsibility viewpoints: Platform, System, Composition, Working environment; shared semantics/capabilities, independent context/authority/content/config/records. Workspace owns purpose; Package optional reusable setup; specialized Module not prerequisite for Workspace. UC-43, UC-51 authoring scope, UC-54 and R02.16 remain open. Previous 12.11 hold superseded for documentation only. No implementation, schema or further research automatically authorized. Read [current BR baseline](docs/research/business-specification/business-requirements-baseline.md).


**Historical checkpoint 12.11.3:** UC-62 / 12.11.3: System Module capabilities, semantic contracts, reusable templates and optional packages support both system-provided resources and compatible user-imported resources. Source-bound reading reviews distinguish lookups, saves, highlights and suggested vocabulary/idioms/patterns/grammar; selected material may feed independent Workspace practice. Reusing setup with new content must preserve old records/anchors and start independent source context. Contract defines permitted semantics/configuration; theme/template/participant/access settings vary within contract, with scoped authority and no reusable secrets. UC-51 authoring and UC-54 guest scope remain open. 62 UC, 18 DIRECT/37 PARTIAL/6 GAP/1 CONFLICT; 23 BR, 77 DR; hold 12.11.


**12.11.2 — System Module / Workspace boundary:** UC-61 USER_DIRECTION: system Modules provide specialized authoring/capabilities, artifacts saved and reused in selected Workspaces. Provider not inherently artifact owner; Workspace not duplicate capability. Authoring scope under UC-51 explicitly open, implementation/architecture not approved. See Chapter 12.11.2; no new accepted BC-D ID.

2026-12-07. User-defined direction vs proposal distinguished. No runtime acceptance implied.

| ID | Status | Decision / rationale / revisit |
|---|---|---|
| <a name="bc-d01"></a>BC-D01 | ACCEPTED direction | Independent Bescom, language learning and work, English first, multilingual long term. BDSPro unchanged. |
| <a name="bc-d02"></a>BC-D02 | ACCEPTED direction | Root Go-oriented repo, browser app under app/, not frontend/backend split; exact internal packages provisional. |
| <a name="bc-d03"></a>BC-D03 | ACCEPTED direction | Three core concerns Language, Data/Resource, Kit/Package; workspace and human/collaboration compose context. Scope correction BC-D31; terminology refined at 12.11 (review, not accepted architecture). |
| <a name="bc-d04"></a>BC-D04 | ACCEPTED direction | Human learning over tool administration; no default proliferation of focus/learning modes. |
| <a name="bc-d05"></a>BC-D05 | PROPOSED | Same-origin reverse proxy production baseline; embed/other hosting deferred until deployment evidence. |
| <a name="bc-d06"></a>BC-D06 | PROPOSED | R02 resource role vs learning records; explicit context and selective portability, no automatic history sharing. Revisit with rights/lifecycle cases. |
| <a name="bc-d07"></a>BC-D07 | PROPOSED workflow, source present | Repo-local skills and canonical TODO/HANDOFF on dev; different agents read same revision. No cross-account automatic sync. Evaluate AE-01–10 before claiming compatibility. |
| <a name="bc-d08"></a>BC-D08 | DEFERRED | Physical schema, full backend IAM and inherited API contracts until domain/requirements and security reviewed. |
| <a name="bc-d09"></a>BC-D09 | PROPOSED | Resource identity, representation/edition, source and use distinguished; optional independent classification facets, no mandatory cataloging or global deduplication. R02.02 compares bookmark/document baseline, rich catalog and minimal capture; revisit on real retrieval, version and rights cases. |
| <a name="bc-d10"></a>BC-D10 | PROPOSED | Distinguish personal/learning data from legal privacy classification, origin from audience, observed records from inferred ability; minimal task-native capture and selective continuity over blanket telemetry/dashboard. R02.03 compares existing document/error log with rich metrics and task-native records; revisit with user observation, authority/retention and evidence cases. |
| <a name="bc-d11"></a>BC-D11 | PROPOSED | Action-specific authority, explicit context and least access; share reference distinct from membership; private draft vs submission. Compose common capabilities into workspace; dev-only prototype and Figma as review evidence, no production auth. Revisit after real task observation and authority/concurrency review. |
| <a name="bc-d12"></a>BC-D12 | PROPOSED workflow refinement | Business-context orientation, claim/evidence map, canonical requirement index and fresh-agent reconstruction gate; prefer substantive continuity over repeated UI/mockups or chat dumps. Source audit at e3c89b3 found 31 distinct R02 IDs; no independent agent eval. Revisit after AE-01–14 observations. |
| <a name="bc-d13"></a>BC-D13 | PROPOSED | Reference-first, progressively precise anchors when needed; distinguish segment from resume state, original from reattachment, inaccessible from ambiguous/removed, rights on locator/excerpt. Compare simple link/page/time notes and optional structured anchors; defer rich ingestion. R02.05; revisit with recovery, authority and user value evidence. |
| <a name="bc-d14"></a>BC-D14 | PROPOSED | Organization is an association/view, not identity, custody or grant; minimal capture plus complementary browse/search/resume, optional grouping, explicit authorized wider retrieval only when warranted. No mandatory taxonomy, recommendation or search infrastructure. R02.06 compares existing documents/bookmarks/folders; revisit with retrieval, curation and revocation evidence. |
| <a name="bc-d15"></a>BC-D15 | PROPOSED | Proportionate current durable save and meaningful version checkpoints; separate content, organization, authority, availability and retention; bind evidence to actual revision and recover without implicit restoration of grants. R02.07; compare ordinary document/manual copy baseline; defer full history/event sourcing, deletion and retention policy. Revisit with recovery, assessment and rights evidence. |
| <a name="bc-d16"></a>BC-D16 | PROPOSED | Evidence is claim-relative, task/condition-specific and revisable; distinguish ability from personal records and assisted artifact quality. Optional selective reflection/portfolio references only where useful and permitted; compare simple notebook/error log. No universal mastery state, mandatory assessment, AI scoring or certification. R02.08; revisit with independent task, retrieval, authority and user value evidence. |
| <a name="bc-d17"></a>BC-D17 | PROPOSED | Selective object sharing independent of membership; explicit audience/action, reference vs independent copy vs common object, bounded delegation and path-specific revocation with current authority. Compare public-link/document baseline; no default public links, inheritance, onward grants or synchronized copies. R02.09; revisit with collaboration, rights, revocation and portability evidence. |
| <a name="bc-d18"></a>BC-D18 | PROPOSED | Selective portability by intent and eligible object; independent reference/copy/export/import/custody transfer, minimum authorized dependencies, explicit compatibility/conflict and partial results. Compare manual link/document export; no default sync, clone, source deletion or universal interchange. R02.10; revisit with destination usability, rights, exit and concurrent operation evidence. |
| <a name="bc-d19"></a>BC-D19 | PROPOSED | Explicit identity/context-bound operation and response, meaningful expected-revision checks, one intended effect across retries, defined atomicity and authority/commit/delivery ordering. Compare simple sequential editing and optimistic conflict recovery; no universal locking, realtime CRDT, exactly-once transport or hidden mutation retry. R02.11; revisit with deterministic race checks and workload evidence. |
| <a name="bc-d20"></a>BC-D20 | PROPOSED | Reference-first external capability; separate sign-in, provider connection, credential, local authority and source rights. Use bounded official operations only when valuable; truthful provider failure/disconnect and eligible independent work continuity. Compare manual links/notes; no mandatory connection, bulk ingestion, media copying or automatic sync. R02.12; revisit with provider contract, usability, security and failure evidence. |
| <a name="bc-d21"></a>BC-D21 | PROPOSED | Optional intent-proportionate AI assistance, minimum authorized task context and explicit external disclosure boundary, attributable output/selected application, provider-independent eligible records and application-enforced bounded actions. Compare manual/existing tools; no global memory/ingestion, mandatory AI, automated mastery, autonomous mutation or provider choice. R02.13; revisit with independent task, source fidelity, privacy, adversarial and cost evidence. |
| <a name="bc-d22"></a>BC-D22 | PROPOSED | Purpose-bound category retention, accessible rights handling, multi-subject resolution, independent account closure and accountable disposal across live/derived/provider/backup boundaries. Compare minimal capture and selected useful history; no indefinite retention, blanket cascade or unsupported erasure claim. R02.14; revisit with applicable legal review, actual inventory, disposal and restore evidence. |

R02.15 review at base 6b6cc25: no new material decision or status promotion. See [RV-01–12](docs/research/R02-data-resource/R02.15-business-scenarios-invariants.md#4-overlap-and-tension-register) for consolidation candidates, conditional continuity/rights and two wording ambiguities. BC-D01–22 remain as individually marked.

See docs/research and docs/engineering for evidence, alternatives and open questions. New material decision must include scope, source, status, alternatives, failure/ops and revisit trigger; supersede rather than silently overwrite.

## Full-stack migration scope amendment

| ID | Status | Decision / rationale / revisit |
|---|---|---|
| <a name="bc-d23"></a>BC-D23 | USER-AUTHORIZED scope; implementation candidate | Supersede BC-D08 only for inherited IAM/workspace source migration: preserve existing runtime mechanisms from BDSPro V2 dev 9f5362b and adapt Bescom identity, local database and app contract. Do not inherit live records, secrets, production approval or old product intent. Keep the cohesive package at root with cmd/bescom entry rather than speculative internal package splits; revisit after build, dependency audit and domain acceptance. Backend/DB code presence is not schema, security or product acceptance. |

| <a name="bc-d24"></a>BC-D24 | USER-AUTHORIZED migration correction; runtime acceptance pending | Restore BDSPro V2 root executable package main and original main() lifecycle, go run . and go build .; supersedes the entry-point part of BC-D02/BC-D23 and ADR-001. Keep Bescom namespace, independent development DB/config, app/ and research docs. Align profile occupation acceptance with existing Bescom UI while retaining legacy values. No speculative backend reorganization before runtime baseline. |

| <a name="bc-d25"></a>BC-D25 | User-authorized development cleanup; runtime verification pending | Retire MFA/TOTP and associated recovery codes; retain email OTP, Google OAuth, password checks, session controls and all non-MFA data. Keep migration history and use guarded transition 25; no reset, no production approval. |

## Database-first refactor scope — 2026-12-08

| ID | Status | Decision / rationale / revisit |
|---|---|---|
| <a name="bc-d26"></a>BC-D26 | USER-AUTHORIZED direction | Pause product research checkpoint R02.16; begin database-first backend refactor, canonical documentation first. DRX primary naming/organization reference; PostgreSQL/SQLC/Go mechanisms and domain research complement it. See docs/engineering/database/README.md. Supersedes active task priority, not BC-D01–04 or production gate. |
| <a name="bc-d27"></a>BC-D27 | WORKING-STANDARD | Semantic table families, independent entities vs dependents, role-qualified columns, explicit table/column admission, validated integrity and query-driven indexes. Adopt for review, document exceptions; no automatic renaming or speculative tables. |
| <a name="bc-d28"></a>BC-D28 | PROPOSED | Independent Team and User ownership of Workspace, separate membership/access; compare against simpler shared workspace, decide governance and owner transfer before DDL. |
| <a name="bc-d29"></a>BC-D29 | PROPOSED | Language periods, versioned resource/kit/package, observed activity and rebuildable progress; validate context integrity, authority, retention and workload before implementing. No mandatory tracking, duplicate personal/team models or ability inference. |

## RDB.03.01 static review
No decision promoted. Candidate: retain users/user_profiles/user_oauth_accounts, add canonical uniqueness and selected referential constraints only after runtime/catalog/caller review; preserve locks, OAuth transitions and deletion semantics. Alternatives: no change leaves DB integrity gap; credential split adds scope without demonstrated need. See [dossier](docs/engineering/database/user-foundation.md). Revisit after collision/orphan checks and concurrent acceptance; no migration approval implied.

## RDB.03.01-N naming transition
User-authorized source naming cleanup; runtime verification pending. Choose a forward-only history-preserving rename migration over squashing migration history (local schema/data state unknown, no explicit reset) or maintaining compatibility views/two active schema paths. Eight semantic table names normalized; keep 11 other names, columns, values, lifecycles and API names unchanged. No additional constraints or indexes admitted merely by naming. Revisit fresh baseline only with explicit data/reset decision; verify actual runtime before declaring accepted. See [naming transition](docs/engineering/database/naming-transition.md).

## RDB.03.01-B fresh baseline scope
User clarified direct migration folder cleanup. Supersede the prior forward-only source decision for the new development baseline: replace active migration history with 19 create/drop pairs, preserve previous source in Git. This does not authorize resetting or relabeling a retained database. Fresh DB only; old version numbers are not interchangeable. Keep canonical table names and existing column semantics; no unreviewed integrity or product changes. Runtime acceptance pending. See [fresh baseline](docs/engineering/database/fresh-baseline.md).

<a name="bc-d30"></a>

## BC-D30 — First Team and Workspace creation slice (user-authorized implementation; runtime unverified)
Implement independent Team and Workspace ownership now, not the entire conceptual schema. Single owner_user_id on teams (non-null FK) rather than an owner membership row prevents ownerless Team by construction, avoids duplicating owner authority. team_members is for admin/member only; no membership mutation yet. Workspace exactly one owner_user_id or owner_team_id by CHECK and FK; Team owner can govern its workspace, other team members need explicit workspace role. Allow multiple personal workspaces. Existing kind=team remains compatibility access mode for shared workspaces; independent Team only via /me/teams. Block legacy transfer and leave-and-delete for Team-owned workspace; empty Team delete with password and name; account closure rejects surviving Team references. Direct fresh migration rewrite authorized direction, no existing DB reset; v21 source only. App Library, Resource/Kit/Package/version/activity/progress remain candidates until admission. See foundation and ecosystem; supersedes BC-D28 only for this bounded source slice. Tests/build/runtime not accepted.


<a name="bc-d31"></a>

## BC-D31 — Team is the collaboration boundary (USER-DIRECTION)
Personal Workspace is exclusive to its User. Collaboration, including two people, requires Team creation/invitation and Team Workspace. No independent workspace membership or invitations in target model. Supersedes conflicting BC-D30 and research assumptions, not existing runtime source. Single Team Workspace per Team is proposed, not yet accepted. See [RDB.03.05-B](docs/engineering/database/team-collaboration.md).

<a name="bc-d32"></a>

## BC-D32 — Settings boundary (user-authorized implementation; verification pending)
Current interface is settings only. One SettingsLayout, route-owned context, native fetch/RTK Query session-scoped catalog. No automatic working grant on Settings navigation; metadata read and owner-only rename separate from working grant. Team workspace selection carries both IDs. No working layout or learning capability implied.


## C0-D01 — Product design continuity (USER_DIRECTION + proposed specifications)
Preserve exact PIKO/MOMO/ZIPPY/NORI Figma identity, orange circular parrot/book reference logo, existing Authentication; minimal character motion; combine Figma, Notion, Postman and usrnk1 with BESCOM linguistic and human-centric experience. [Design baseline](docs/design/README.md). Geometry, interaction details and new capabilities remain proposals subject to source/UX verification. No prototype-local model overrides domain or security contracts. No production acceptance implied.

## 12.11 — Clarified user direction and review boundary (2026-12-11)
UC-57–60 preserve user directions on value, prepared Modules, resource-to-practice handoff and common defaults. UC-60 rejects mandatory setup of common reading interactions. Compatible core reading/lookup/highlight/save/notes/resume is default. Module = prepared specialized app-like experience; Kit = independently useful reusable practice/work; Package = optional reusable setup; Library = authorized discovery; Resource = identified material/reference. Method and plan differ from actual work. Tool/Extension/Application need no separate managed entity. Actual work requires eligible Workspace (UC-51); BC-D31 controls ownership, UC-43 cardinality remains open.
[Business Requirements Baseline](docs/research/business-specification/business-requirements-baseline.md). Analyst interpretations remain proposed; no new accepted BC-D ID. 12.11 REVIEW HOLD — reconcile and standardize; no continuation to 12.12, R02.16, Chapter 13/14 or implementation without explicit direction.

## Chapter 12.17 — Product vocabulary and behavior consolidation
User-directed closure of the six core product concepts and common responsibilities; detailed contracts, provisioning, profile/assessment semantics, authoring and authority remain review candidates. No new accepted BC-D technical or lifecycle ID. See Chapter 12.17 and BR baseline; earlier conflicting shorthand is superseded. No implementation authorized.

## 2026-12-11 — DB-01 coordination and portable handoff
USER_DIRECTION: prioritize full database design and synchronize canonical repository, Google Docs, Master Plan and dbdiagram workspace reference. Chapter 12.17 vocabulary sufficient for review; no blanket acceptance of 77 DR. Requirement → observable behavior → persistence need/invariant → minimal mechanism → logical/physical design → verification. [Design handoff](docs/engineering/database/design-handoff.md). Existing stack retained as a starting baseline, not newly validated or final architecture. No code, schema or migration/reset authorization inferred. Agent reconstruction remains NOT_RUN independently.

## 2026-12-14 — One executable foundation (supersedes staged v0.2 and runtime bridge)
User directs one source of truth, clean initial migrations and only APIs already existing or required by the current frontend. Consolidate the existing runtime schema into 23 create/drop pairs under db/migrations; remove the staged db/foundation migration tree and the unconsumed language/vocabulary endpoints and their runtime tables. The 50-table logical design remains a historical research input, not a competing runtime schema. Preserve columns and API contracts needed by existing UI, including profile, OAuth/reauth, browser binding, team invitations and reader notes; reconcile these semantic choices during future review. Keep PK, NOT NULL, defaults, ordinary indexes; omit business CHECK, FOREIGN KEY, named CONSTRAINT and non-primary UNIQUE. Replace invitation upsert and implicit delete cascades with explicit operation logic. New history is fresh DB only; no live migration or reset. Original history remains in Git. All execution and security acceptance NOT_RUN. [Implementation](docs/engineering/database/foundation/implementation.md).

### 2026-12-14 — Derived output and direct repository delivery
Keep `db/migrations` and `db/query` as the only executable schema/SQL inputs. SQLC Go bindings are generated-only, not tracked; server/build regenerate them. User requests direct repository implementation without WSL tunnel. Keep existing frontend/API scope; source verification is distinct from runtime acceptance. [Current implementation](docs/engineering/database/foundation/implementation.md).

### 2026-12-14 — SQLC Store
Use Simple Bank's pgx/SQLC Store pattern in `db/sqlc` for the existing backend. Store embeds generated Querier, owns transaction execution and shares one pool-backed instance injected at startup. Application owns business operations, lock order and deadline; callbacks receive transaction-bound Queries. Keep generated output untracked and handwritten store source tracked. Do not add layers, change migrations or expand frontend/API scope. [Implementation and rationale](docs/engineering/database/foundation/implementation.md#sqlc-store-ownership). Runtime NOT_RUN.

### S01-D01 — Preserve data across ownership boundaries during account closure

ACCEPTED by the user for the current closure operation. A binding crossing the User's personal Workspace or Resource boundary, or a note whose author and base data do not all belong to that User, blocks closure. Preserve the account and linked rows. Existing Team owner and membership checks apply first. The decision refines this operation under DR-07.12 and DR-10.11. Policy for resolving shared custody, disposing of retained data and supporting other closure proofs remains open. [Approved closure rule](docs/research/R02-data-resource/R02.14-privacy-retention-deletion.md#runtime-closure-case-s01-d01).

### S01-D02 — Query ownership and transaction coordination

ACCEPTED by the user. Group queries by the objects whose state they operate on. Resource owns content. Workspace owns bindings and notes in context. Team owns membership and invitations. Place each retention query alongside its data and keep batch scheduling in `retention.go`. Remove standalone `locks.sql`. Preserve existing advisory-lock keys, lock order and reads after acquisition within the existing transaction-bound operations. [Query map](db/query/README.md).
