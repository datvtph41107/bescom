# Chapter 8 — User & Identity

**Current 12.17 baseline:** BR-03/04/14/19/22: User/Team authority distinct from Module provider, artifact origin, learner and account identity. Profile view can support optional recommendations but is not global aggregation or mandatory entity. UC-51 authoring and UC-54 guest boundary remain open. [BR baseline](business-requirements-baseline.md).


**Historical 12.11 alignment:** BR-03/04/19/22: actor, account holder, learner, context and authority are distinct. Module does not introduce new identity/membership. Guest/guardian case UC-54 remains GAP. See [Business Requirements Baseline](business-requirements-baseline.md). Historical section status/counts refer to their own checkpoint, not current global counts.


Status: DRAFT / UNDER REVIEW — reconstructed from discovery sessions through 2026-12-11. USER_DIRECTION records explicitly stated product intent; PROPOSED records analyst interpretation, not approval. All scenarios are synthetic unless stated. No MVP, schema, algorithm, or runtime acceptance. This is a session digest, not a transcript; private conversation and personal information are excluded.

## 8.1. User Identity — Danh tính
User (person represented), account (access), identity (identification), profile (representation), preference, membership (team relation), role (contextual responsibility). Learner/teacher/author/collaborator are contextual, not separate account types. Distinguish identity, context, membership, role, authority and ownership. UI-01 multiple contexts; UI-02 role not account type; UI-03 independent personal resource management; UI-04 membership does not transfer personal data; UI-05 profile vs contextual information; UI-06 context/action authority. No account schema decision.
## 8.2. User Ownership & Personal Domain — Quyền sở hữu và dữ liệu cá nhân
Creator, author, owner/custodian, contributor, consumer, data subject differ; system management not legal IP ownership. Personal vs Team scope; one teacher can share same curriculum with two classes with independent schedules, activities and submissions. Share/reference/copy/derive/transfer/revoke are distinct; sharing not transfer or redistribution permission. Teacher sees only authorized in-class evidence, not private history; drafts vs submissions. Leaving Team ends membership and changes access, not automatic deletion of personal domain. Submitted evidence retention/export and exit rights open. OW-01 distinguish author/custodian; OW-02 independent scopes; OW-03 share ≠ transfer; OW-04 provenance; OW-05 grant ≠ membership; OW-06 contextual access; OW-07 exit lifecycle; OW-08 no implicit conversion.
## 8.3. User Lifecycle & Participation — Vòng đời và tham gia
User, personal workspace, team membership and learning lifecycles separate. Entry via independent signup, invitation, resource/library discovery, community; onboarding should fit intent, no mandatory setup of already configured class. Registration → onboarding → personal establishment/participation → development → transition → discontinuation is illustrative not compulsory. Events: register, create workspace, accept invitation, role change, leave team, archive workspace, close account; not event sourcing. UL-01 independent identity; UL-02 multiple contexts; UL-03 change purpose without new account; UL-04 context onboarding; UL-05 preserve personal data on leave; UL-06 archive ≠ account closure; UL-07 recompute access; UL-08 account closure responsibilities. Auto-create personal workspace, closure/retention and owner succession open.
## 8.4. User Profile, Preferences & Working Behavior — Hồ sơ và hành vi
USER_DIRECTION: experience can reveal better task order, shorter transitions and shared work; users may combine compatible tasks. Sequential, optimized sequence and combined work are examples, not maturity ranking. Dependency, independence, shared context/resource, complementarity and constraints determine feasibility; concurrency not always better. A reading activity may support vocabulary and grammar while maintaining focus. Identity/language profile vs explicit preferences vs observed behavior vs inferred patterns vs confirmed method. User defaults (locale/theme/accessibility/notifications), workspace configuration (goal/method/curriculum), activity settings (resources/duration/tools/order). UP-01 separate scopes; UP-02 methods evolve; UP-03 no forced order without constraint; UP-04 shared context combination; UP-05 declared vs observed/inferred; UP-06 user control; UP-07 no double-count. No workflow engine or invasive profiling justified.
## 8.5. User Authority & Delegation — Quyền hạn và ủy quyền
Identity, ownership, membership, role, permission, delegation and accountability distinct. Personal domain vs Team scope vs object/action authority. Teacher, assistant, reviewer, learner, admin are illustrative responsibilities. Human delegation and AI execution require bounded valid authority. Read, generate draft, modify/save, distribute are separate operations; no assumed inheritance. Resolve principal, delegate, scope, operation, target, duration, revocation and traceability. Example: AI generating from Unit 03 does not grant right to send assignment to class. Risk-proportional confirmation, no blanket approval or blanket prompts. UA-01 distinct dimensions; UA-02 contextual authority; UA-03 bounded delegation; UA-04 no escalation; UA-05 AI enforcement; UA-06 revoke; UA-07 traceability; UA-08 risk-proportional control. No RBAC/ABAC/ACL engine choice.
## 8.6. Consolidation — Review checkpoint (proposed)
Core invariant: identity persists across work contexts; participation ≠ ownership; capability ≠ authority; resource access ≠ team membership; observed behavior ≠ declared preference. Preserve personal data and attributable actions; team collaboration boundary BC-D31 is accepted direction, not re-opened by this draft. Do not require workspace_members for collaboration. Team-to-workspace cardinality remains proposed. Next research: Chapter 9 Team & Collaboration, after cross-check of these candidates against current primary requirements. Authentication implementation, retention, role matrix, invitations, authority tests and account closure remain separate open work.

## 8.6.1. Consolidated domain boundaries — R01.04 (review draft)

User is the individual actor; account and identity support access; profile represents user; preferences provide defaults. A User may learn, teach, author or collaborate in different contexts; these are not account classes. Team is the collective governance/membership boundary (BC-D31, TW-01–05); Workspace is a purpose-specific working environment. Resource access is object/action-specific and does not confer Team membership or personal workspace access. Ownership/custody, authorship, contributor and data subject must not be collapsed into one notion of legal ownership. Keep person-attributable outcomes and scope even for collective work.

| Session family | Reuse existing rules | Unresolved specificity |
|---|---|---|
| UI-01–06 identity and roles | BC-D01, BC-D31, DR-04.2, ENG-05/06 | Account–Identity relationship, contextual profile, role matrix |
| OW-01–08 personal domain | DR-03, DR-05.1, DR-06.2–5, DR-10.3, TW-04/05 | Custody, transfer, submitted work exit/export, rights |
| UL-01–08 lifecycle | DR-07.5/12, DR-10.10–12, BC-D31 | Onboarding, owner succession, account closure, archive, cardinality |
| UP-01–07 preferences/behavior | DR-07.1, DR-08.1, DR-09, ENG-11 | Configuration precedence, combined task execution, duration reconciliation |
| UA-01–08 authority/delegation | DR-04.2/6, DR-06.4/5, DR-10.3/7/9, TW-03 | Concrete action/target/role authority, delegation duration/revocation, AI confirmation |

Review rules: (1) Personal workspace exclusive to owning user, including when a resource is shared; (2) collective work via Team, no independent workspace members; (3) membership does not automatically grant every resource operation or private record; (4) leaving Team revokes dependent access but does not silently erase eligible personal records; (5) explicit configuration, observation, inference and confirmed method remain distinct; (6) human/AI action needs current bounded authority, capability is not authorization. No assumption of legal retention or one Team Workspace. These reuse existing definitions and do not promote local candidates.

### Review scenarios (synthetic; NOT_RUN)
- A person is learner in personal context and teacher in Team: same identity, context-specific authority; deny unrelated private history.
- Teacher shares eligible curriculum with two classes: same source reference if authorized, distinct activities/submissions and feedback; no membership side effect.
- Member leaves after submission: revoke dependent access, keep eligible private data; retention/export of class submission requires policy.
- User revises method and combines three compatible tasks: preserve prior work, avoid forced sequence and duplicate duration; no automatic ability inference.
- AI drafts a lesson, saves it and attempts to distribute: enforce each action separately; deny unpermitted destination/distribution; preserve attributable provenance.
- Team created without first Workspace vs atomic creation: unresolved UC-43, review before implementation/cardinality claim.

Core VI: Danh tính cá nhân độc lập với môi trường hoạt động; quyền sở hữu, quyền truy cập, quan hệ tham gia, hành vi và sự ủy quyền được xác định theo ngữ cảnh và vòng đời tương ứng. BESCOM bảo toàn quyền chủ động, dữ liệu đủ điều kiện và trách nhiệm của người thực hiện.
Core EN: A user's identity is independent of working contexts. Custody, access, participation, behavior and delegation are determined by their relevant scope and lifecycle, preserving human agency, eligible data continuity and actor accountability.

Chapter 8 review draft consolidated, not Product Owner approval. [R01.04 crosswalk](requirement-traceability.md) is the traceability map; open business behavior routes to Chapters 9–14. No RBAC/ABAC/ACL design, source changes, tests or runtime acceptance.

## R01.02 — User context clarification
[UC-24](user-context-register.md) preserves the three-task example: experience reveals beneficial sequence and shared context, potentially combining compatible tasks. No claim that simultaneous execution is always superior. Keep user intent distinct from derived constraints.

## Subsequent actor review — UC-54 (10.4)
[Workspace participation research](10-workspace.md): learner/participant may not hold independent account; guardian/account holder differs from actual performer and data subject. Prior account-bound actor assumptions need explicit review, no approved identity schema or new account type. Bounded guest activity is not Team membership. Child data and guardian authority require review before deployment.
