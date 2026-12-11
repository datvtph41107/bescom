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
