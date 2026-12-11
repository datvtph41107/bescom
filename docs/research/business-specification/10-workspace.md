# Chapter 10 — Workspace
Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected documentation base 14c00d8a36eaf95251573bb8629bed78686e137b. Explicit user direction UC-51 is preserved independently from analyst proposals. No implementation authorization.

## 10.0. Workspace — Purpose & Working Context

### 10.0.1. User direction and precondition
UC-51, direct user wording: "phải có workspace bắt đầu làm việc." BUSINESS DIRECTION: Workspace is required to start working in BESCOM. This is a necessary condition for actual in-product learning, teaching and work, not a claim that workspace existence alone is sufficient for authority or capability. A valid User acts in an eligible Personal Workspace or Team-owned Workspace, with current authorization. Account authentication, Team formation/administration, invitation handling and discovery of Library may precede actual work; this distinction is an analyst interpretation for review, not a decision on every public/management screen. Offline learning may occur outside BESCOM; recording/importing it later must resolve the appropriate working context. Do not force a separate learning session/timer or extensive configuration before useful work. Source context: R01-language invariants (explicit workspace context per working request), R02 workspace-application-ecosystem §1/4/5, BC-D31/32, TW-01–05. BC-D31 supersedes old direct shared User-owned workspace examples.

### 10.0.2. Responsibilities and conceptual boundaries
Workspace is a durable purpose-specific environment that connects authorized people, selected language roles, resources, methods and capabilities to actual work and its records. User is the actor, Team governs collective membership, Workspace organizes working context. Not an account, Team, folder, browser tab, app, task, authentication session or mandatory learning-session entity. Personal Workspace exclusive to its owner; collective work via Team; no workspace membership or invitation relation. Scope of personal resources, reusable definitions and shared references distinct from workspace activity and results. A person may use more than one environment without copying all history. Learning language, content language, instruction and interface language remain distinct; language change must not relabel past evidence.

| Concern | Workspace responsibility | Boundary |
|---|---|---|
| Purpose | Establish actual intent and optional goal/method | Not fixed type per skill or mandatory target setup |
| Language | Relevant language context and preferences | Language knowledge exists independently |
| Resource | Discover, select, reference or use authorized content | No forced import, bulk splitting or ownership transfer |
| Capabilities | Select/reuse Library offerings, modules, kits or packages for work | Exact Kit/Package/Module boundaries deferred to Chapter 12; no plugin system implied |
| Activities | Context for actual learning, teaching or working | No compulsory timer, assignment or workflow |
| Learning data | Scope attributable records, evidence, progress and resume state | Independent personal vs collective results; duration not competence |
| Governance | Relevant permissions, management/control/review (UC-50) | Team membership canonical; no blanket private-data access |
The table is conceptual, not a schema or mandatory setup wizard.

### 10.0.3. Start work and return to work
Proposed behavior: identify current User, resolve intended workspace (existing, newly established, or explicit selected context), check eligibility and authority, enter relevant working experience, carry context into action and output. Context may already be known and should not require a new chooser on every action. If no eligible workspace exists, offer establishment or selection of a valid one before starting work; if a requested workspace is unavailable, archived or unauthorized, do not silently send writes elsewhere. Account/Team settings, invitation handling and Library discovery are distinct from executing a module in a working context (UC-49). A permitted resource preview/discovery is not automatically a learning attempt or personal record; exact preview and quick-start policy remains open. A default usable workspace could reduce first-use setup, but auto-provisioning and default selection are not decided. One workspace may support several skills or methods; separate environments only when purpose, governance or history warrant. Returning should recover eligible context and prior work rather than repeat setup. Per-request working context and stale-response protection reuse DR-04.2/04.4; no default cross-tab global context.

### 10.0.4. UC-43 clarification — existence at work vs creation lifecycle
The new direction establishes a required workspace WHEN starting work. It does not by itself determine whether Team creation must automatically create the first Workspace, whether a Team may temporarily have zero, whether every account must auto-provision one, or how many workspaces a Team can own. Prior source audit at 9.1: createTeam creates an initial Workspace in same request; separate additional Workspace creation exists. Alternatives A/B/C from 9.1 remain: one mandatory; default first plus optional others; independent formation with 0..N. All can meet the precondition by requiring valid workspace before work. UC-43 remains CONFLICT pending lifecycle/cardinality decision; no approval of C inferred. A Team without workspace (if C chosen) can only perform eligible preparation/management, not actual Team Workspace work. No automatic write routing to personal workspace when Team has none.

### 10.0.5. Working scenarios (synthetic, NOT_RUN)
| Scenario | Expected boundary |
|---|---|
| New individual logs in without usable workspace | Account/onboarding allowed; establish/select eligible personal workspace before starting in-product work |
| User returns to existing IELTS workspace | Resume authorized working context; avoid repeating mandatory setup |
| Team formed before teaching setup | Governance/invitation distinguishable from work; no Team work until usable workspace; creation cardinality open |
| Member enters Team Workspace | Current Team membership and working authority checked; no separate workspace membership |
| User opens book capability within workspace | Authorized resource and method used in current context; notes and outcomes attributable, no need to copy source |
| Same podcast used in personal and Team environments | Source reference may be reused, actual records and visibility remain scoped |
| Workspace access lost or archived while tab open | No unauthorized new work or silent fallback; pending effects handled truthfully per DR-07.9/10.7 |
| User browses library then elects to practice | Resolve intended eligible workspace before creating work; discovery alone not automatic learning record |
No cases executed; no claim of existing working UI or API acceptance.

### 10.0.6. Trace and review
Trace UC-35/37/39/40/42/43/44/46/49/50/51, UC-15/19/21/23/24; BC-D01/03/04/31/32; TW-01–05; DR-01/02/04/04.2/04.4/07.1/09/10.3/10.7; ENG-05/06/10/11/13. Explicit user precondition recorded as UC-51; proposed refinements not approved merely by continuation. Open: first workspace provisioning, eligibility/archived state, default selection, Team creation/cardinality, quick start and preview, minimal configuration, authority, actual UI/API scope. No new standalone permission engine, mandatory activity/session schema or capability implementation. Source evidence is existing research and prior static source inspection, not a new runtime audit. UC-20 remains open; R02.16 not closed.

Core VI: Workspace là môi trường làm việc có ngữ cảnh và mục đích, là điều kiện cần để bắt đầu hoạt động học tập, giảng dạy và làm việc trong BESCOM. Bảo toàn quyền hạn và dữ liệu theo ngữ cảnh; giảm công việc thiết lập không cần thiết.
Core EN: A Workspace is a purpose-specific working context and a necessary precondition for starting learning, teaching or work in BESCOM. Preserve contextual authority and records while minimizing unnecessary setup.

Next 10.1 — Personal Workspace: personal purpose, first establishment, multiple environments, configuration and continuity, personal ownership and eligible resource use; distinguish auto-provisioning from necessary workspace existence. Then 10.2 Team Workspace.

## 10.1. Personal Workspace — Purpose & Value

Status: DRAFT / UNDER REVIEW; 2026-12-11; base a7757e9664f032dd5c5b000113e40b2d06d99ed1. Direct user direction UC-52: "hướng đi này cũng phải có lý do và việc đánh giá về mục đích." This asks for justification and evaluation of the workspace-centered direction, not just a list of capabilities. Preserve the wording and apply this principle to subsequent domain decisions. No claim that Workspace is empirically superior.

### 10.1.1. Problem, counterfactual and rationale
UC-51 requires a Workspace before actual work in BESCOM. This is an explicit product constraint, not proof of user value. If the only need is to save personal vocabulary, documents and activity history, direct User-scoped data may suffice. A folder/collection can organize resources without an independent environment. Personal Workspace is justified when recurring work needs an identifiable context for purpose, materials, methods, capability configuration, access and continuity of outcomes, and when these benefits outweigh setup/switching overhead. Isolation, reusable composition, resumption and later distinction from Team context are plausible mechanisms, not empirical findings. Do not justify a mandatory Workspace solely because it simplifies a database foreign key or router. Challenge whether a lightweight implicit default context can meet the same product rule with less friction. Context identity is required; a mandatory user-visible setup step or formal goal statement is not established.

| Alternative | Value | Limitation / cost |
|---|---|---|
| User-centric | Direct single personal area, minimal setup | Different recurring contexts must be distinguished if needed; may still support flexible configuration, not inherently inferior |
| Folder-centric | Familiar organization and retrieval of content | Folder alone does not necessarily define working method, capabilities or activity continuity; can be extended if warranted |
| Workspace-centric | Purpose-specific environment unifies selected work context and scoped evidence | Provisioning, switching, repeated configuration, discoverability and fragmentation costs; do not multiply environments unnecessarily |
Evaluate these as conceptual alternatives for user-facing experience and responsibility, not mutually exclusive storage architectures. User ownership remains; folders can exist within workspace. A simple account-level default context that is an actual Workspace can satisfy UC-51.

### 10.1.2. When a Personal Workspace has value
Personal Workspace is exclusive to its owning User (BC-D31/TW-01/04); teacher authoring alone can be personal, not only learner activity. A person can learn foundation English, study IELTS, read technical documentation and books, or prepare teaching materials. Example scenarios: IELTS preparation uses exam resources, tasks, error history; English for Developers uses technical docs, contextual terms, interview practice; Book & Knowledge uses a reader, notes and review. Same resource or capability may be reused under current authority. Shared vocabulary knowledge need not be copied merely because context differs; activity evidence stays attributable and eligible cross-context accumulation must be explicit. One Workspace can support multiple skills, methods and goals; distinct Workspace only if recurring purpose, configuration, access boundary or history benefits meaningfully from separation. Change method inside an existing workspace where continuity matters. Create another when separation has real value. A folder, collection, saved filter, module, task or temporary activity may suffice for smaller distinctions. No workspace per skill, course chapter, book or task by default. A formal goal is optional; exploratory work remains valid. Do not introduce mandatory purpose category or separate database merely for naming.

### 10.1.3. First establishment and experience
Alternatives: automatically establish a usable default personal workspace (less setup, possible unwanted unused context); explicit creation before work (clear intent, additional friction); guided quick-start that creates or selects the minimal context as part of starting an activity (balances intent and friction, needs clear destination/behavior). All satisfy UC-51 if an eligible workspace exists before execution; no method selected or approved. Recommendation for review: test minimal/default or guided establishment against explicit creation; use sensible defaults and optional personalization; do not require target language, study plan, kit or curriculum choices beyond what the intended activity actually requires. A user invited to a Team may work in its eligible workspace without first creating a personal one, unless later user direction states otherwise. Account locale/theme and identity independent; workspace purpose, language roles, methods, resources and selected capabilities configure actual work; activity overrides where permitted. Context may be remembered or explicit; switching should not silently route writes or overwrite independent tab context. Rename, change method, add/remove capability, archive and restore are distinct; preserve eligible work and rights per DR-07.1/07.5/07.6. No auto-provisioning, cardinality, default name or UI decision. UC-43 is a separate unresolved Team creation/cardinality issue.

### 10.1.4. Purpose/value evaluation protocol (PROPOSED, NOT_RUN)
Use actual user work, not amount of functionality. Reuse Part I P01–P06 and §3.2, human-reality.md and UC-29/31/40/45/46. Compare same task, same material and comparable goal with current real workflow (e.g. one document/bookmarks or notes) and minimal workspace alternatives. Include first-use and return-use, account for learning effects/order, and record what supporting work is required. No sample size, target improvement or KPI threshold agreed.
| Hypothesis | Observation / comparison | Decision consequence |
|---|---|---|
| Context reduces preparation overhead | Time/actions from intent to meaningful first study action; separate one-time setup from repeat use | If overhead dominates, reduce required setup or prefer default context |
| Context improves continuity | Time/accuracy to resume prior reading/draft and retrieve correct source, error log or feedback next session | If folder/simple personal area suffices, avoid additional environment |
| Context improves relevant configuration | Effort to change method or open useful tool/resource; compare reuse vs repeated setup | Retain independent configuration only where benefits observed |
| Context preserves independent evidence | Correct attribution and retrieval of personal/Team activity, no unintended exposure or misrouting on switch | Treat scope correctness as required, not a speed trade-off |
| Context supports actual learning | Assess task completion and comprehension/recall/application separately from time or activity counts | Do not claim improved competence from shorter navigation or longer usage |
Example experiment: learner reads the same kind of technical article, captures contextual terms, resumes next day, then switches to IELTS practice; compare existing one-document workflow, a minimal default Workspace, and separate contexts only where relevant. Observe initial setup, resume effort, duplicate content, wrong-context writes, perceived burden, useful learning output. No forced tracking; collect only agreed necessary observations. If separation fails to improve the actual work, keep fewer workspaces or simplify the experience rather than adding abstractions. UC-51 still requires a valid context for product work; user-visible complexity remains negotiable.

### 10.1.5. Review scenarios (synthetic, NOT_RUN)
- First-time learner wants to read immediately: establish/resolve minimal eligible context; no long mandatory configuration.
- Learner uses a single workspace for reading/listening/writing/speaking: no forced per-skill creation.
- Learner with independent exam and professional work: separate environments if real needs warrant; reuse eligible references, preserve records.
- Teacher creates material privately before sharing to class: personal authoring scope, no implicit Team membership or disclosure.
- User changes method or removes capability: preserve eligible previous work; do not recreate environment by default.
- Invited user starts in Team context: no unnecessary personal provisioning requirement inferred.
- User resumes or switches between contexts: maintain correct source, identity and target; no stale result or automatic fallback.
- A simple document or folder supports the task equally well: no evidence for extra UI complexity; reassess Workspace experience.
Core VI: Personal Workspace tồn tại để tổ chức và duy trì ngữ cảnh làm việc cá nhân có giá trị thực tế, không phải để bắt người dùng quản trị thêm một đối tượng. Lý do tạo mới, tách hoặc duy trì Workspace phải xuất phát từ nhu cầu và được đánh giá bằng công việc thực.
Core EN: A Personal Workspace exists to sustain a useful individual working context, not to impose another object to manage. Establishing, separating or retaining a workspace must be justified by actual needs and evaluated through real work.

Trace: UC-28/29/31/35/37/39/40/44/45/46/49/51/52; BC-D04/31/32; TW-01/04/05; DR-04.2/04.4, DR-07.1/07.5/07.6, DR-09, DR-09.2/09.6; ENG-06/10/11. Existing R02 ecosystem superseding BC-D31 correction retained. No external source audit, empirical evaluation, implementation, tests or schema change. UC-52 evaluation principle is explicit user direction; comparative assessment and proposed test not approved as measured result. Next 10.2 Team Workspace — collective purpose, governance, configured shared environment and individual outcomes; evaluate alternatives and revisit UC-43 without claiming acceptance.
