# Chapter 9 — Team & Collaboration

**Current 12.17 baseline:** BR-03/04/17–19: same system or Team-authored curriculum/quiz/deck can serve distinct Team Workspaces and activities under authorized sharing; membership and authority not conferred by resource reuse. Personal exclusive; UC-43 creation/cardinality CONFLICT and UC-54 GAP remain. [BR baseline](business-requirements-baseline.md).


**Historical 12.11 alignment:** BR-03/04/17–19: Team governance, member authority and individual evidence remain independent from Module/Package configuration. No workspace_members or personal invites; UC-43 creation/cardinality conflict and UC-54 guest gap unresolved. No new permissions from adding material. See [Business Requirements Baseline](business-requirements-baseline.md). Historical section status/counts refer to their own checkpoint, not current global counts.

Status: DRAFT / UNDER REVIEW. Research session 9.1, 2026-12-11. Inspected dev base 285e44c55c8461aaf903c0d5babf931516c92f63. No new user input beyond continuation; no new UC ID, requirement promotion, code or schema changes.

## 9.1. Purpose & Collective Boundary — Bản chất và mục đích của Team

### Problem and existing direction
Team is not a label for shared workspace or a mechanism merely to give access to a file. Team establishes a collective relationship with independent purpose, membership, responsibility and lifecycle. Workspace provides the actual environment for resource/method/capability composition and activity; User is the individual actor. BC-D31 and TW-01–05 are the accepted user direction: personal workspace exclusive to its User; collaboration through Team, no independent workspace membership/invitations; resource sharing does not grant personal workspace access or membership; activity attributable to User and Workspace. UC-42 and UC-35 trace this. Resource grants still need appropriate rights, not all resource sharing requires creating a Team.

### Context and governance
Study partners (two peers, reciprocal), study group (shared target), classroom (teacher/learner duties), community (contribution/discovery), professional team (work/coordination) are illustrative purposes, not mandatory team types. Same Team may evolve purpose; do not automatically change membership or history on changing its purpose. Governance differs by actual action, authority and accountability; owner/admin/member role matrix remains open. Equal learning participation is not necessarily absence of management responsibility. Do not assume all members have access to every object, private draft or personal record.
Team: membership, invitation, governance, collective identity, continuity. Workspace: specific working purpose, learning/working method, resources, kit/package configuration, activity and records. Individual records remain attributable even inside Team. A shared goal can guide multiple activities; no need to create a Team for every task, exercise, resource or short-lived context.

### UC-43 — source audit and alternatives
User context register UC-43 is a recovered historical summary (not original explicit approval): separate Team formation and workspace establishment. BC-D30 earlier independent ownership source slice; BC-D31 supersedes legacy collaboration but leaves cardinality open. At inspected SHA:
- [team.go lines 21–49](https://github.com/datvtph41107/bescom/blob/285e44c55c8461aaf903c0d5babf931516c92f63/team.go#L21-L49): createTeam calls CreateTeam then CreateTeamWorkspace in workspaceRequest and returns both IDs. [workspace.go lines 85–102](https://github.com/datvtph41107/bescom/blob/285e44c55c8461aaf903c0d5babf931516c92f63/workspace.go#L85-L102): workspaceRequest delegates to workspaceTransaction/sessionTx. Thus current creation operation attempts both records together, as documented in RDB.03.05-B.03-C; no executed rollback proof.
- [team.go lines 100–136](https://github.com/datvtph41107/bescom/blob/285e44c55c8461aaf903c0d5babf931516c92f63/team.go#L100-L136) and [db/query/teams.sql lines 28–38](https://github.com/datvtph41107/bescom/blob/285e44c55c8461aaf903c0d5babf931516c92f63/db/query/teams.sql#L28-L38): independent owner-authorized additional workspace creation exists. No cardinality proof from these excerpts alone.
- [TeamPage.jsx lines 61–66](https://github.com/datvtph41107/bescom/blob/285e44c55c8461aaf903c0d5babf931516c92f63/app/src/views/teams/TeamPage/TeamPage.jsx#L61-L66): create navigates to TeamProfile, separate createWorkspace navigates to workspace detail. Separate UI actions do not prove no default child created by backend.
- [team.go lines 138–185](https://github.com/datvtph41107/bescom/blob/285e44c55c8461aaf903c0d5babf931516c92f63/team.go#L138-L185): existing deletion removes foundation workspace metadata; comments explicitly require future learning-data deletion/retention guard.
Alternatives: A mandatory one workspace created atomically (simple entry; forces workspace before purpose known, limits separate environments); B default initial workspace plus optional others (current source shape; lowers immediate setup, may create unused workspace); C independent Team creation, 0..N team-owned workspaces (proposed; invite/setup before work, distinct purposes; needs empty-state UX and explicit lifecycle). Recommend C for review because distinct business responsibilities and use cases support independent formation; do not infer PO approval or make source change. A single existing Team can operate with one workspace; no obligation to create many. An optional guided combined create could be convenience later, not a mandatory invariant. Cardinality, default creation and eventual deletion policies remain open. UC-43 stays CONFLICT until explicit review; source verification reduces uncertainty, not resolution by fiat.

### Synthetic review scenarios (NOT_RUN)
1. Two learners create Team, invite/accept, establish shared speaking environment. Personal workspaces remain exclusive; no workspace invite.
2. Teacher forms class and invites learners before preparing curriculum. Under proposal C, Team is valid without workspace; no learning activity until a workspace exists. Compare B extra default workspace and setup cost.
3. Same Team runs reading club and speaking sessions. Could use one workspace with two configurations or distinct workspaces if independent goals/history warrant. No new Team merely because different method. Do not require two workspaces without need.
4. Teacher shares an eligible document with another person without inviting to Team or exposing their personal workspace; access only to authorized object. Collaborative working environment requires Team.
5. Final activity completed, workspace archived (proposal); Team membership can remain for later work. Deleting Team with retained submissions/resources cannot blindly cascade; establish disposition, retention and owner succession before destructive action.
6. Member leaves or is removed: dependent working access ends; private history remains subject to policy; no automatic deletion of already valid collective contributions. Test races and authority later.

### Review criteria and links
Reuse TW-01–05, BC-D31; DR-04.2/04.4/06.2/06.4/06.5, DR-07.5, DR-10.3/10.7, ENG-06/13 for scope, lifecycle and governance. UC-16/20/21/33/35/37/38/39/40/42/43/49 remain linked to later domains. No new canonical requirement IDs. Distinguish creating Team from membership invitation, entering workspace, joining activity, sharing resource and assignment. No automatic governance type, generalized workflow engine, RBAC schema, DDL, or source implementation by implication.
Core VI: Team là chủ thể tập thể thiết lập và duy trì quan hệ cộng tác; Workspace là môi trường làm việc có mục đích, cấu hình và dữ liệu độc lập. Sự tham gia Team và quyền khai thác học liệu là các quan hệ khác nhau.
Core EN: A Team establishes and governs collective participation; a Workspace provides a purpose-specific working environment with its own configuration and data. Team participation and resource access are distinct relationships.

Next 9.2 — Team Membership & Participation: invitation, acceptance, roles/responsibility, leaving/removal, owner succession, with current authority and lifecycle. Carry UC-43 decision review; do not silently implement recommendation C. No runtime/build/test/DB or independent agent evaluation performed.

## 9.2. Team Membership & Participation — Quan hệ thành viên và sự tham gia

Status: DRAFT / UNDER REVIEW; 2026-12-11; source inspection at 2782d227057e31bb93267dd4b93270f30db3d3d8. Continuation only; no new user intent ID, decision promotion, runtime or implementation change.

### 9.2.1. Business distinctions
Invitation is a request to establish a relationship, not active membership. Membership is the relationship between an identified User and Team. Governance role is a responsibility within the Team; authority is permission for a specific action and target under current conditions. Participation is actual work/learning in a workspace; contribution is attributable work or output. A learner absent from class remains a member until the relationship changes. Attendance/activity count does not determine membership or competence. A person may belong to several Teams, with different responsibilities. Teacher, teaching assistant, learner, author and reviewer are contextual business roles, not automatically account types or governance roles. Team owner is a governing responsibility and need not be the teacher. Do not create a second membership system for workspace or class by implication.

### 9.2.2. Admission and lifecycle
Initial scope: invitation-based admission consistent with BC-D31/TW-02/03. The inviting actor needs current authority. The recipient should know the Team, intended responsibility and applicable consequences; authenticated intended recipient accepts or declines. Pending invitation is not admission; expiry/revocation preclude acceptance. Existing active membership must not be duplicated. Role changes do not create a new User or automatically delete work. Voluntary leave and authorized removal end the membership by different actors; rejoining requires a new valid admission, not revival of revoked grants. An owner is also a participant conceptually but has distinct governance representation; ownership succession or eligible closure is needed before leaving, not automatic assignment to a random member. Admission into an open community, requests to join, email invitations to not-yet-registered users, invitation expiry and reminder policy remain business questions; no commitment to these features. State labels pending/accepted/declined/expired/revoked and active/ended describe business outcomes, not mandatory persisted state machine or indefinite history.

### 9.2.3. Source-inspected baseline versus proposed behavior
Links are pinned to the inspected revision, not runtime proof.
- [Invitation handler](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/team_members.go#L36-L59): owner-only; existing email-verified account resolved by email or username; proposed admin/member only. No email delivery operation in that handler. Do not infer all invitations notify recipients externally.
- [Invitation queries](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/db/query/team_invitations.sql#L1-L45): pending record unique per Team/User, expires in seven days; reissue updates role/time and keeps existing ID on conflict. Acceptance verifies recipient, validity, current verified user and non-owner; inserts membership with conflict prevention, consumes invitation. Decline/revoke consume/delete record; conceptual outcomes are not persisted as a full status history here. [Response handler](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/team_members.go#L68-L83) locks Team before accept/consume; no test of races or commit outcome executed.
- [Membership representation](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/db/query/team_members.sql#L1-L31) and [migration 17](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/db/migrations/000017_create_team_members.up.sql): owner derived from teams.owner_user_id and listed together with non-owner admin/member rows; primary key Team/User. This is current physical representation, not reason to mandate a specific business schema.
- [Member list and role commands](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/team_members.go#L25-L34) and [role mutation](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/team_members.go#L94-L105): members can list roster, owner sees pending invites and changes roles; admin/member have no differentiated management authority in these handlers. [Workspace access](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/workspace.go#L43-L83): current Team membership checked, Team working access additionally requires valid workspace session grant; admin/member both eligible for read/edit here. Session grant is not membership. These are foundation permissions, not a full learning-resource authority matrix.
- [Exit commands](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/team_members.go#L107-L137): leave or owner-authorized removal deletes membership and revokes target's workspace grants across owned workspaces; owner cannot leave before transfer. Separate revokeTeamSessions revokes actor's grants but leaves membership intact. Do not conflate sign-out, grant revocation and membership removal.
- [Transfer](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/team.go#L206-L230): existing owner confirms password, target must already be member/admin, old owner becomes member, target becomes owner, pending invites revoked. [Account deletion guard](https://github.com/datvtph41107/bescom/blob/2782d227057e31bb93267dd4b93270f30db3d3d8/db/query/account_lifecycle.sql#L35-L49) requires no remaining ownership or member references. These are current source choices, not accepted policy for all future cases.

### 9.2.4. Membership authority — bounded candidate
Retain one accountable governing owner as current starting point; no decision on multiple owners or ownership schema. In peer Team, learners can have equal learning responsibility while one manages membership. In class, teacher may assess submissions and author material, assistant may review only assigned tasks; owner role alone does not grant private records. Define actual actions before introducing configurable roles. Admin/member names exist but distinct privileges need concrete business need, not just labels. Open decisions: who may invite/remove/change roles; whether admin may manage selected functions; object/assessment authority for teaching; transfer acceptance by successor and pending invitations treatment; ownership succession on account closure; whether user without password can transfer with another valid proof. No RBAC/ABAC/ACL choice. Keep TW-01–05 and DR-04.2/06.2/06.4/06.5/10.3/10.7, DR-07.5/07.12/10.10/10.11; ENG-05/06/13. Reuse existing IDs rather than invent parallel governance requirements.

### 9.2.5. Data continuity on exit
Revoke dependent Team/Workspace authority when membership ends; check on protected reads/writes, including old grants and pending requests, rather than trusting cached UI. Eligible independently owned personal work remains. Shared references depend on the authorization path; distinct legitimate grants/copies do not automatically disappear. Collective contribution, submitted version, assessment, private drafts and personal learning records are different objects and may require different retention, attribution, correction/export and visibility policies. Do not promise perpetual access or blanket erasure; leaving Team must not automatically expose or delete unrelated personal work. Do not require the user to remain a member just to retain their own eligible learning history. Preserve historical attribution only where permitted and necessary. Team dissolution is separate from individual exit. Chapter 11/13 and R02.14 must resolve actual rules for learning data.

### 9.2.6. Review scenarios / acceptance candidates (NOT_RUN)
| Scenario | Expected boundary |
|---|---|
| Owner invites learner A, A declines or invite expires | No membership or dependent workspace access; wrong recipient cannot accept. |
| Two accept requests for same invitation, or revoke races with accept | At most one intended admission; valid authority and invitation checked at commit; no claim of exact retry semantics yet. |
| Owner reissues invitation for same recipient with changed role while old screen is open | Recipient must not silently accept materially different terms; source upsert keeps ID and accept selects current role, so stale confirmation is a candidate gap to investigate. Define meaningful version/confirmation only if needed; no implementation claim. |
| Member and admin study together; owner assigns teaching duties | No privilege escalation by title or membership; validate action, target and context. No unrestricted access to private drafts. |
| Removed member has open workspace tab | Subsequent protected operations requiring membership denied; legitimate earlier committed contributions handled by policy. Revoked grant or stale UI cannot restore access. |
| Member leaves, then returns by fresh invitation | New admission, no silent restoration of previously revoked session grant; eligible historical records remain separate from current rights. |
| Owner wants to leave; transfers responsibility to current member | Team retains accountable governance; former owner loses owner authority; explicit transfer/closure and conflict handling. Successor consent and pending invites need decision. |
| Learner has personal notes and class submission when exiting | Preserve eligible personal notes; submission and feedback handled under class retention/export policy, not automatic deletion. |

Core VI: Quan hệ thành viên xác lập sự tham gia hợp lệ của một User trong Team, không đồng nhất với hoạt động thực tế, quyền sở hữu hay quyền thực thi mọi nghiệp vụ. Gia nhập, thay đổi trách nhiệm, rời Team và kế nhiệm quyền quản trị phải có hệ quả rõ ràng đối với quyền truy cập và dữ liệu đủ điều kiện.
Core EN: Team membership establishes an individual's legitimate participation in a Team, distinct from actual activity, custody and action-specific authority. Admission, role changes, exit and ownership succession must have explicit consequences for access and eligible records.

Open: UC-43 separate Team/Workspace creation remains unresolved; no new decision here. Source inspection is static, no Go build, SQLC, tests, database mutation, runtime security proof or legal review. Next 9.3 — Collective Work & Coordination: distinguish membership from participation in actual activities, coordination, common goals, independent contributions, collaboration patterns and teaching responsibilities; no assignment engine or generic workflow assumption.

## 9.3. Collective Work & Coordination — Hoạt động và điều phối tập thể

Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected documentation base 516df44465d3e1986d5baa415400790762c0494d. Continuation only, no new UC ID or accepted decision. Scope: actual collective activities, coordination and independent contributions, not technical implementation.

### 9.3.1. Human purpose and collaboration patterns
Membership establishes a relationship, not the actual work. Collaboration combines individual activities toward a common purpose, with or without simultaneous interaction. Independent (same curriculum, own pace), parallel (different parts of a topic), cooperative (contributions to common output), interactive (conversation/feedback), guided (teacher instruction), and coordinated (distribution and dependencies) are illustrative overlapping patterns, not mandatory modes, Team types or tables. A speaking club member may prepare vocabulary while another practices listening, then join a common conversation. Shared outcome does not prove equal personal competence. The Team governs membership; the Workspace provides the purpose, materials, methods and actual work context. A participant in a specific activity is a subset of eligible Team participants, not independent Workspace membership. One-off resource sharing is not membership (BC-D31/TW-01–05).

### 9.3.2. Coordination proportional to need
Separate shared goal (why), curriculum/method/resource configuration (what/how), activity (actual work), optional assignment (explicit expectation to selected recipients), individual attempt and shared artifact (outputs), and review/feedback (evaluation). UC-15/16/19/20/21: a teacher with an established curriculum can configure reusable resources and methods once; students can work independently without daily manual assignments. Distinguish authorized resource availability, scheduled availability, guided live activity, and assigned obligation. A due date, required submission, explicit recipient or evaluation are meaningful only where needed; do not make every resource an assignment. Group recipient within a Team is an activity audience, not a second Team/Workspace membership relation; whether a reusable group definition is needed remains open. Assignment to one member does not grant access to another's private draft. Individual self-task remains possible; shared task completion does not imply every participant completed it. A common curriculum can be referenced in independent classes while actual timelines, attempts and outcomes remain separate.

### 9.3.3. Evolving collaboration method — UC-24
Retain original rationale from User Context Register: three tasks can initially be done sequentially, experience can reveal better order, and understanding of dependencies/shared work may permit combination or parallel execution. Extend as analyst proposal to collective activity: three students preparing a presentation can first research then draft then rehearse, or independently gather examples while one outlines; combine common source lookup and vocabulary discussion, then integrate contributions. Preserve required dependencies: a reviewer must see a valid submitted version, and shared final output may need agreement. Parallel execution is not inherently better, nor is a particular sequence a maturity ranking. Support human-directed organization, do not require workflow engine, automatic task optimization, project management suite or compulsory synchronization. Count individual and common work without summing duplicate overlapping intervals (UC-11/24); do not infer attention from concurrent actions. Example is synthetic, not observed efficiency.

### 9.3.4. Collaboration objects and boundaries
| Object / concern | Business responsibility | Not equivalent to |
|---|---|---|
| Shared intent | Common purpose for activity or environment | Individual competence target |
| Resource / method | Reusable material and approach, authorized source | Assignment or participant result |
| Activity / participation | Actual work, actor, context and applicable conditions | Team membership or authentication session |
| Assignment | Explicit expectation toward selected recipients, where justified | Mere publication or access to content |
| Contribution / artifact | Attributable individual work or common output | Proof all participants contributed equally |
| Attempt / feedback | Individual evidence, authorized reviewer and actual revision | General group score or access to private records |
| Coordination | Arrange responsibilities, sequence and dependencies as needed | Mandatory task tracker, workflow engine or chat module |

These are conceptual distinctions; no independent persisted entity/table for each. Where a group produces one artifact, contribution attribution may be coarse or detailed according to real need and source rights; no mandatory per-keystroke history or scoring. Class-wide progress view may be useful for authorized teacher, but individual attempt, absent/no evidence, late work and common completion must not be merged into a false proficiency score. UC-33's 43 learners, 4 × 43 = 172 seats is a planning case, not measured throughput or adoption.

### 9.3.5. Shared work consistency and authority
Reuse DR-04.2/04.4, DR-06.2/06.3/06.4/06.5, DR-07.2/07.7/07.8/07.9, DR-08.1/08.3/08.4, DR-09.3/09.6, DR-10.3/10.7, TW-03/04/05, BC-D04/16/17/19/31 and ENG-06/10/13. R02.11 distinguishes concurrent independent objects, conflicting edits, retries and authority ordering. Two members editing separate drafts should not block each other unnecessarily; same shared artifact must avoid silent loss of meaningful changes. A submitted revision is not silently replaced by later edits. A repeated delivery should not generate duplicate intended effects. Revalidate current actor/target authority, especially after removal; distinguish committed prior action, rejected operation and unknown outcome. Do not promise realtime synchronized editing, CRDT/OT, universal locks or exact network delivery. Choose technical mechanism later when actual behavior, workload and conflict cases warrant it. Conversation, messaging, comments, reminders and notifications are possible coordination capabilities, not independently approved chat/call/push products. Respect privacy and bounded audience.

### 9.3.6. Review scenarios / candidate acceptance (NOT_RUN)
| Case | Expected boundary |
|---|---|
| Two partners practice conversation | Independent preparation; shared activity; separate contributions and eligible personal notes; no workspace membership. |
| Teacher with existing 43-person class curriculum | Publish eligible materials once; learners access according to configuration; only selected work carries explicit submission obligation; distinguish availability and assignment. |
| Teacher gives extra task to a subset of class | Explicit intended audience and current Team authority; no new Team needed merely for an activity subset; unrelated records not exposed. |
| Three people prepare a common presentation | Combine compatible activities; honor dependencies; common final artifact distinct from individual work; no automatic equal competence. |
| Members edit distinct drafts, or concurrently change common artifact | Independent records preserved; meaningful conflicting changes handled without silent overwrite, using DR-07.7. |
| Teacher modifies resource after submissions | Preserve actual submitted revision and feedback provenance; future distribution version behavior needs decision. |
| Member removed while collaborating | Current dependent access ends; prior valid contribution retained or disposed according to policy, independent lawful grants not implicitly revoked; pending writes governed by authority order. |
| Class uses same material as another Team | Eligible reference reuse, separate activity/attempt/progress; class result never automatically imported to another context. |

Core VI: BESCOM hỗ trợ nhiều cá nhân phối hợp theo mục đích chung, duy trì quyền chủ động, trách nhiệm, đóng góp và kết quả riêng; điều phối và giao việc chỉ được bổ sung khi tình huống thực tế cần đến.
Core EN: BESCOM enables individuals to coordinate toward a shared purpose while preserving agency, responsibility, distinct contributions and outcomes; coordination and assignment are introduced only where the actual work warrants them.

Trace: UC-15/16/19/20/21/23/24/33/37/38/40/42/43; LD-04–09/11, RC-04–09, UP-02–07 remain candidates. UC-20 gap not closed; Chapter 13 must define distribution/assignment rules, recipient changes, version and feedback. Chapter 10/12 must define how configured work experiences support activity selection, Chapter 11/13 data visibility and evidence. UC-43 independent Team/Workspace formation remains unresolved. Source basis is prior business and R02 concurrency documentation, not a fresh application implementation audit; no empirical validation, tests, build, database or legal review. Next 9.4 — Collective Responsibility & Governance: determine who can organize collective activities, decisions, resource stewardship and delegated responsibilities under peer/class/community contexts without assuming a new permission engine.

## 9.4. Collective Responsibility & Governance — Trách nhiệm và quản trị tập thể

Status: DRAFT / UNDER REVIEW; 2026-12-11; documentation base 07bf785438dd108bd34a0a6f73b575d0e674fc00. Pure continuation; no new UC ID or accepted decision. Builds on 8.5, 9.1–9.3, BC-D31/TW-01–05 and R02.04/09. No runtime or implementation change.

### 9.4.1. Problem and responsibility dimensions
Governance exists to establish who can decide, organize and take responsibility for collective affairs, not to impose hierarchy on every activity. Distinguish governance (membership, identity, succession, Team lifecycle), organization (workspace purpose, method and configuration), resource stewardship (maintain, revise, share eligible material), coordination (activities, audience and assignments), evaluation (feedback/assessment), participation (actual work), and accountability (attribution and consequences). One actor may hold multiple responsibilities. These are business distinctions, not a role catalog or tables. Equal peer learning can coexist with an accountable Team owner; a teacher is not necessarily owner. Owner's management authority does not entail unrestricted access to private learning records, authorship or legal IP ownership.

### 9.4.2. Contextual governance
| Context | Illustrative arrangement | Boundary |
|---|---|---|
| Study partners | Two peers agree on schedule, methods and reciprocal feedback; one manages Team membership | No teacher hierarchy required; no unilateral access to private records |
| Study group | Organizer coordinates common goal, members contribute or suggest changes | Organizer need not own Team or every resource |
| Classroom | Teacher maintains curriculum and assessment; assistant handles authorized tasks; students learn and submit | Teaching authority distinct from Team administration, private draft vs submission |
| Community | Contributors share eligible materials; designated steward/moderator handles shared space | Public discovery, joining and publishing rights distinct; moderation policy not yet specified |
| Professional team | Coordinator arranges work and reviews deliverables; participants carry out assigned work | Work output and individual language competence differ |
These are synthetic scenarios, not Team types or proposed default roles. Team can change purpose without silently altering membership, rights, or records. Governance may be lightweight or formal depending on actual decision impact. Do not require voting, approval chains, governance templates or separate role engine merely because contexts differ.

### 9.4.3. Action-specific authority and delegated responsibility
Reuse 8.5 and DR-04.2/06.4/10.3: identify actor, Team/Workspace context, action, target object, intended audience, current authority, relevant conditions and consequences. Separate deciding, performing, reviewing and being accountable; one person may do several. A role name is not evidence of permission. A delegated action must stay within current grantor and delegate authority; revoke without silently transferring rights, and preserve necessary attributable evidence. An AI drafting or organizing material must obey the same action and destination checks; no independent owner authority. Proposal: grant concrete responsibility where needed, not broad admin access as substitute. No chosen RBAC/ABAC/ACL, role hierarchy, permission storage or delegation engine.
| Action | Candidate authorized responsibility | Explicit limit |
|---|---|---|
| Invite/remove member; transfer ownership; dissolve Team | Current governing owner or explicitly authorized governing actor where policy permits | No membership escalation; owner succession/closure conditions; no blanket deletion |
| Configure workspace and learning method | Authorized organizer/teacher | Cannot grant membership, unrelated data access or ownership by configuring a module |
| Publish/revise curriculum or share resource | Authorized resource steward/author with source rights | Reference/copy/share/edit distinctions; preserve actual used versions |
| Assign or schedule work | Authorized organizer/teacher for selected audience | Publication alone is not assignment; no effect on outsiders |
| Review/assess submitted work | Assigned authorized reviewer | No access to unrelated private drafts; criteria and revision explicit |
| Contribute/edit common work | Authorized participant | No automatic ability to delete, redistribute or overwrite others' contributions |
| Export/share externally | Authorized actor plus applicable source/recipient rights | Team title alone cannot waive others' rights |
This matrix is a review candidate, not a definitive grant matrix or an authorization specification. Current source evidence from 9.2 remains: owner-only invitation/role/removal/transfer, admin/member working access similar; not proof of accepted business policy or teaching role support. No fresh source code audit in this session.

### 9.4.4. Decision scope, agreement and consequences
Distinguish personal choices (individual learning method, private notes), shared working decisions (curriculum revision, activity scheduling), governance decisions (admission, succession, deletion) and external disclosure (publishing/export). Low-impact reversible actions should remain direct when authorized. Consequential changes need explicit intent, target, impact and appropriate authorization or confirmation; do not demand unanimity or approval for routine activity. Peer disagreement about common schedule may be resolved by discussion; no mandatory in-app vote. Teachers may revise future curriculum but must not silently change submitted evidence or retrospective evaluation. Steward leaving requires reassignment only where necessary; existing attribution and rights remain subject to policy. Decide how to communicate material changes to affected members; notification delivery is distinct from committed decision (DR-07.9). Keep individual freedom where collective constraints do not require restriction. UC-24's evolving task method applies: coordination should not fix unnecessary order or make every action depend on approval. No organization-wide authority over a user's personal domain.

### 9.4.5. Review scenarios (synthetic, NOT_RUN)
| Scenario | Expected boundary |
|---|---|
| Two peers disagree about study order | Personal preparation remains flexible; shared schedule can be agreed; no governance hierarchy forced on learning |
| Teacher is not Team owner | Teacher may perform specifically authorized teaching actions; cannot infer membership administration from teaching title |
| Assistant reviews selected submissions | Scope to assigned work/recipient and actual revision; no access to whole private history |
| Authorized author revises shared lesson | Preserve original provenance and submitted versions; future availability/version behavior explicit |
| Admin tries to export all personal learner records | Deny unrelated personal scope; export and onward sharing need separate authority and rights |
| Coordinator leaves Team with scheduled activities | Dependent access ends, determine necessary responsibility reassignment; do not delete all activities or recreate Team automatically |
| AI prepares and attempts to send a lesson | Draft, save and distribute are separate authorized operations; capability is not authority |
| Owner seeks to dissolve a Team with active class submissions | Resolve accountable custody, retention, access and participant impact; no automatic cascade decision |

### 9.4.6. Trace and review gate
Trace UC-15/16/19/20/21/24/33/35/37/38/42/43/49; UA-01–08, OW-01–08, LD/RC and UP remain candidates. Reuse BC-D04/11/17/19/21/22/31, TW-01–05, DR-04.2, DR-06.2–5, DR-07.2/07.5/07.9/07.12, DR-10.3/10.7/10.9/10.10/10.11 and ENG-06/13. Do not duplicate permissions or governance domains. Open: exact owner/admin/member operation matrix, delegation rules/expiry, successor consent, community admission/moderation, teacher/assistant authority, retention/export and notification policy; Chapters 10/11/13/14 will specialize. UC-20 and UC-43 unresolved. No formal product approval, no independent validation or runtime testing.

Core VI: BESCOM tổ chức trách nhiệm tập thể theo mục đích và hành động thực tế, bảo toàn quyền chủ động cá nhân, quyền hạn theo ngữ cảnh, quyền đối với học liệu và trách nhiệm giải trình. Không đồng nhất quyền quản trị Team với quyền kiểm soát mọi hoạt động hoặc dữ liệu cá nhân.
Core EN: BESCOM organizes collective responsibilities around actual purpose and actions, preserving individual agency, contextual authority, resource rights and accountability. Team governance does not imply control over every activity or personal record.

Next 9.5 — Team Lifecycle & Continuity: formation, purpose change, inactivity, owner succession, membership changes, workspace archival and dissolution; resolve or explicitly retain lifecycle choices, especially UC-43, without unauthorized implementation.

## 9.5. Team Lifecycle & Continuity — Vòng đời và tính liên tục của tập thể

Status: DRAFT / UNDER REVIEW; 2026-12-11; documentation base fb68b18b8d190cdc1488e5a8321cef424c3be759. Pure continuation; no new UC ID or accepted decision. Builds on 9.1–9.4, 8.2–8.3, UC-37/38/42/43 and R02.07/14. No code, schema or runtime change.

### 9.5.1. Independent lifecycles
Team is the durable collective relationship and governance context. Membership is an individual relationship within it. Workspace is the purpose-specific working environment. Resource, activity and learning record have their own lifecycles; an account has an independent lifecycle. Independence means changes have explicit effects, not that dependencies do not exist: a Team Workspace must have a valid owning Team; dependent authorization ends when its basis ends. A class finishing, a member becoming inactive, a method changing, a resource being withdrawn, and a Team dissolving are different business events. No automatic cascading deletion or automatic retention without purpose and rights.

### 9.5.2. Formation and UC-43
BC-D31/TW-01–05 remain governing user direction. Personal Workspace belongs exclusively to its user; collaborative working environment requires Team; sharing a permitted resource alone does not confer membership. Team identity, admission and Workspace creation are distinct business responsibilities. Current source inspection at 9.1 verified createTeam calls CreateTeamWorkspace in the same request, while additional Workspace creation exists. UC-43 is a recovered historical user-message summary favoring independent formation, not newly confirmed acceptance. Compare A exactly one mandatory Workspace, B default first Workspace plus additional optional environments (current source shape), C independent Team with zero or more owned Workspaces (9.1 recommendation, still PROPOSED). Under C a Team may have its owner and invitations before any working environment is configured; actual learning/work within a Team Workspace requires an established workspace. A guided combined creation action could remain optional convenience; zero-or-more does not require multiple workspaces. Do not change source or promote C merely because the user says continue. UC-43 remains CONFLICT pending explicit decision; bring the bounded decision to Chapter 9.6 review. Cardinality, minimum existence and deletion of last Workspace must be considered together.

### 9.5.3. Evolution and continuity
A Team can start as a foundation English group, progress into communication, IELTS preparation and professional English. This is a synthetic example, not a fixed learning sequence. Change in purpose may be accommodated in the same workspace when continuity is meaningful, or a distinct workspace when independent configuration, context and history warrant it. Do not duplicate Team or history simply because method, resource, teacher or module changes. A new class/cohort may need a new Team when membership, governance or accountability are independent; do not infer a new Team for every unit or activity. Distinguish rename/profile update, purpose change, configuration change, resource revision and governance change. Changing a purpose must not retrospectively rewrite prior activity or evidence. Existing accepted/submitted work remains tied to the actual context/version, subject to applicable retention and correction. Time spent inactive is not evidence that a Team has ceased to exist; absence of activity does not authorize automatic deletion.

### 9.5.4. Lifecycle events and affected boundaries
| Event | Team / membership consequence | Workspace / record consequence |
|---|---|---|
| Create Team | Establish collective identity and accountable owner | UC-43 determines default creation, not assumed resolved |
| Invite / accept | Pending invitation distinct from admission; current authority | No independent Workspace membership |
| Change purpose or name | Team may retain identity and existing membership | Context/configuration may evolve; preserve provenance of earlier work |
| Change teacher or coordinator | Reassign relevant responsibilities when necessary | No mandatory recreation of class or loss of work |
| Member leaves / removed | End relationship and dependent grants | Prior legitimate contributions and eligible personal work handled separately |
| Complete activity or curriculum | Team need not end | Mark actual completion if relevant; no automatic archive/delete |
| Workspace archive (candidate) | Membership need not end | Stop new work as defined by future policy, preserve only eligible records; read/export rights remain scoped |
| Dormancy / return | Inactivity alone does not change membership | Resume only currently authorized and retained work |
| Transfer governance | Accountable successor; no ownerless transition by implication | Existing Workspace identity and eligible data should not be recreated or transferred to private ownership |
| Dissolve Team | End or transition collective relationships and responsibilities | Explicit disposition of all affected workspaces, resources, references and records, before destructive removal |
These are business events and intended consequences, not a required status column, state machine, background job or event sourcing design. An archive is not an authorization grant, a backup, or permanent retention; actual restore and export must recheck current eligibility. Suspension/security restriction is different from voluntary inactivity, archive or dissolution; not admitted as a feature without concrete cases.

### 9.5.5. Exit, closure and data disposition
Distinguish leaving a Team, revoking a working grant, archiving an environment, deleting a Team, deleting a resource, and closing a user account. Before dissolution, establish authority, outstanding duties, eligible retention, participant impact, record custody, linked references, pending invitations, and eligible export/transition. Data categories: personal resources and notes (independent scope); Team-owned resource and common artifact (custody/rights); referenced external or personal source (no implied ownership transfer); submitted attempt and feedback (actual revision, appropriate audience and purpose); individual learning evidence (actor attribution and scope); session grants and pending invitations (dependent access). Define deletion, retention, anonymization/restriction or transfer only where justified and permitted; not one blanket policy. Do not promise that a former member keeps access to all collective work or that lawful independent copies can be recalled. Historical attribution may need to persist or be corrected/removed according to applicable policy. No automatic conversion of Team-owned Workspace into personal workspace or Team-to-Team transfer. No final legal retention periods, export format, archival permissions or disposal implementation selected. R02.14 and Chapters 11/13 address record-specific requirements; owner succession and successor consent remain open from 9.2.

### 9.5.6. Review cases (synthetic; NOT_RUN)
| Case | Expected boundary |
|---|---|
| Team owner creates group before arranging class | C allows formation without Workspace; B creates one; UC-43 decision required; no activity without valid working environment |
| Study group changes from foundational study to communication | Same Team may continue; choose configuration change vs new workspace by actual context; no automatic loss of history |
| Class ends and teacher begins next cohort | Distinguish same collective continuing from genuinely independent new membership/governance; no compulsory duplication |
| One of two peers leaves | Remaining owner need not be forced into immediate dissolution; continuation/invitation or closure according to explicit policy |
| Team with multiple workspaces archives one | Other workspaces and membership remain independent; archive access and restore rules need specification |
| Owner closes account or transfers responsibility | No ownerless collective; resolve successor or eligible closure before deleting identity; no silent authority transfer |
| Team inactive for several months then returns | No inference of dissolution or permission restoration; resume eligible records under current authority |
| Team dissolves with personal references and submitted class evidence | Preserve independent personal domain; determine source rights, custody, retention and export/disposal per record; avoid blanket cascade |
| Workspace is removed while an authorized operation is in flight | Define ordering and truthful outcome; no stale grant reopening deleted or archived scope; reuse DR-07.9/10.7 |
No cases executed. Existing historical deleteTeam source inspected in 9.1 removes foundation metadata/grants and explicitly requires future learning-data guards; do not infer support for safe dissolution of a real teaching environment. No new source audit this session.

### 9.5.7. Trace and review gate
Reuse BC-D06/15/17/18/19/22/29/31, TW-01–05, DR-03.4, DR-04.2, DR-05.3/05.6, DR-06.5, DR-07.1/07.5/07.6/07.9/07.12, DR-10.3/10.6/10.7/10.10/10.11/10.12, ENG-06/13/14. Trace UC-37/38/42/43/49 and 8.2/8.3/9.1–9.4. Reuse lifecycle rules; do not invent a second requirement family. UC-43 remains CONFLICT, UC-20 distribution remains open for Chapter 13. No claim of exhaustive requirement trace, legal compliance, runtime safety or PO approval.

Core VI: BESCOM duy trì tính liên tục của tập thể thông qua vòng đời Team độc lập với thành viên và môi trường làm việc, với hệ quả rõ ràng khi mục đích, quyền hạn và dữ liệu thay đổi. Việc kết thúc một hoạt động hoặc quan hệ không mặc nhiên kết thúc toàn bộ các đối tượng liên quan.
Core EN: BESCOM preserves collective continuity through distinct Team, membership and workspace lifecycles, with explicit consequences for changes to purpose, authority and eligible data. Ending one activity or relationship does not automatically end all related objects.

Next 9.6 — Team & Collaboration Domain Consolidation: consolidate 9.1–9.5, review bounded UC-43 decision and unresolved governance/data questions; present candidate baseline for Product Owner review before Chapter 10 Workspace. Do not promote decisions or modify implementation without authorization.

## 9.6. Team & Collaboration — Domain Consolidation

Status: DRAFT / UNDER REVIEW; 2026-12-11; base 78969e8c4afff83f0702ab62aa0049a39c92abc2. New user direction UC-50: "vẫn có các quyền hạn cơ bản của người kiểm soát và rà soát, cũng như quản lý." Preserve this intent explicitly; continuation is not approval of a complete role matrix or UC-43.

### 9.6.1. Baseline governance clarification (UC-50)
Flexibility and peer equality in learning do not eliminate essential control, review and management authority. A Team needs accountable authorized actors who can administer collective affairs, enforce access boundaries and review relevant operations and outcomes. Distinguish management (membership, configuration and lifecycle), control (authorize/restrict actions and access), review (inspect relevant changes, shared work and eligible evidence), oversight (recognize issues within responsibility), accountability (attribute decisions and actions). These are proposed interpretations of the explicit user direction, not five new roles, a mandatory audit dashboard or five new requirements. Review may be read-only, correction may require a separate right, and approval may be relevant only to particular operations. Management does not entail access to all private records; no unrestricted surveillance. A review authority must have a useful scope, evidence and a way to respond or refer a problem under applicable authority. Separate actor performing work from actor reviewing it where justified; no universal dual approval.

| Responsibility | Basic candidate capability | Boundary |
|---|---|---|
| Team management | Manage member roster, invitations, responsibilities and collective settings | Current Team authority; no independent Workspace membership |
| Access control | Inspect effective relevant access, grant/revoke where authorized | No escalation or overriding independent private scope |
| Resource management | Organize, revise, remove or share eligible collective material | Custody/source rights and actual revision |
| Work review | Inspect submitted/shared outputs and applicable feedback | No blanket access to private drafts or unrelated history |
| Operational oversight | Review relevant pending work, changes and exceptions, respond under permitted scope | No inference of attention or competence from mere activity |
| Accountability | Identify actor, action, target and relevant outcome for consequential changes | Proportionate evidence, rights and retention; not indefinite telemetry |
The matrix is PROPOSED. Owner/admin/member source baseline from 9.2 has owner-only governance and similar admin/member working privileges; UC-50 does not approve that mapping, require an independent reviewer role, or authorize implementation. A reviewer may be teacher, peer or steward depending on actual situation. A manager need not be reviewer. A Team owner must have accountable governance authority, but scope of delegated admin operations, inspection, review and correction remains open.

### 9.6.2. Consolidated domain baseline
| Session | Consolidated responsibility | Existing trace |
|---|---|---|
| 9.1 Purpose | Team establishes collective relationship; Workspace provides working environment | BC-D31, TW-01–05, UC-35/42/43 |
| 9.2 Membership | Admission, roles, exit and succession distinct from actual participation | TW-02/03, DR-06.5, DR-10.7 |
| 9.3 Coordination | Shared intent, independent outcomes, optional distribution and assignment | UC-15/16/19/20/24/33, DR-07.2/07.7/07.9, DR-08.3 |
| 9.4 Governance | Contextual responsibility and action-specific authority | DR-04.2, DR-06.4, DR-10.3, UA-01–08 |
| 9.5 Lifecycle | Explicit consequences across Team/member/workspace/record | DR-07.5/07.12, DR-10.10–12, UC-37/38/43 |
| 9.6 Clarification | Essential control, review and management authority retained | UC-50, DR-04.2, DR-06.4/06.5, DR-10.3/10.7, ENG-06/13 |
Accepted direction retained: BC-D31 and TW-01–05: personal workspace exclusive to its owner; collective working environment via Team; no independent workspace membership; shared resource access distinct from membership; actor and context attribution. Proposed consolidation: preserve collective continuity, proportional coordination, accountable basic governance, and independent eligible records. Membership, participation, authority, custody and review remain distinct.

### 9.6.3. Decision review and handoff
UC-43 remains CONFLICT: A mandatory exactly one workspace, B default first plus optional others (current inspected source shape), C independent creation and 0..N workspaces (recommended, not accepted). User's current UC-50 is not a decision about cardinality. Carry C as a conditional candidate into Chapter 10; no DDL/API changes. UC-20 remains GAP pending distribution specification in Chapter 13. Open: exact owner/admin/member action matrix, review scope and remediation, admission/expiry/stale consent, succession, teacher/assistant privileges, archive/restore, retention/export, moderation and notice policy. Do not duplicate DR requirements or close R02.16. Chapter 9 research consolidation complete as review draft, not approved specification.

### 9.6.4. Acceptance candidates (synthetic, NOT_RUN)
- Peer Team can cooperate without hierarchy in learning while authorized manager can invite/remove and manage settings.
- Reviewer can inspect relevant submitted work but cannot browse unrelated private records or silently replace a submission.
- Authorized manager revokes membership or dependent access; subsequent protected action cannot rely on stale grants.
- Authorized reviewer detects an issue and responds within their granted scope or refers to an authorized manager; review does not imply edit/delete.
- Team administrator cannot redistribute a restricted resource merely by holding a title.
- Team purpose evolves or workspace closes without automatic destruction of independent eligible records.
No tests executed; no full role matrix, audit retention policy, security proof or legal review. Core VI: Team là ranh giới cộng tác và quản trị tập thể; bảo toàn quyền quản lý, kiểm soát và rà soát cần thiết theo ngữ cảnh, không đồng nhất với quyền kiểm soát toàn bộ dữ liệu và hoạt động cá nhân. Core EN: A Team establishes collective participation and accountable governance, preserving essential management, control and review within authorized scope without overriding individual agency or private records.

Next Chapter 10 — Workspace; 10.0 Workspace purpose and working context (review draft): establish what a Workspace actually organizes and enables, independence from Team/account, purpose and configuration; then existing 10.1 Personal Workspace and 10.2 Team Workspace. Carry UC-43, UC-50 and existing context traces; no implementation authorization.

## 9.6.5. Subsequent clarification — UC-51 (10.0)
User explicitly requires a Workspace to start work. This establishes a necessary working precondition, not automatic provisioning or cardinality at Team creation. UC-43 remains CONFLICT; refer to [Chapter 10.0](10-workspace.md). No source change.

## Subsequent participation review — UC-54 (10.4)
[Workspace participation research](10-workspace.md): bounded external activity access proposed for accountless learners, distinct from admission or general workspace collaboration. BC-D31 remains; TW-02/03/05 actor/access wording to review explicitly, no workspace membership relation. Teacher collection and retained submissions distinct from temporary session.
