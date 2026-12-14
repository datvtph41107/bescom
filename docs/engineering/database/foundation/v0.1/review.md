# BESCOM — Initial Database Foundation v0.1

**Mục đích:** bản khung ERD/SQL đầy đủ ở cấp trách nhiệm gốc để phát triển dần. Đây là baseline ứng viên, không phải migration của database hiện tại, không phải chứng minh hoàn thành tính năng. Ngày 2026-12-14.

## 1. Nguồn và trạng thái

Repository `datvtph41107/bescom` revision `a70cd25a36d6d966db8b0a504c75938c619136f7`. Nguồn chính:

- [DECISIONS.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/DECISIONS.md)
- [docs/research/claims.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/research/claims.md)
- [docs/research/business-specification/business-requirements-baseline.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/research/business-specification/business-requirements-baseline.md)
- [docs/research/business-specification/user-context-register.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/research/business-specification/user-context-register.md)
- [docs/research/R02-data-resource/README.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/research/R02-data-resource/README.md)
- [docs/research/R02-data-resource/R02.16-B04-admission-reconciliation.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/research/R02-data-resource/R02.16-B04-admission-reconciliation.md)
- [docs/research/R02-data-resource/R02.16-B01-identity-team-workspace.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/research/R02-data-resource/R02.16-B01-identity-team-workspace.md)
- [docs/research/R02-data-resource/R02.16-B02-resource-language-knowledge.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/research/R02-data-resource/R02.16-B02-resource-language-knowledge.md)
- [docs/research/R02-data-resource/R02.16-B03-composition-execution.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/research/R02-data-resource/R02.16-B03-composition-execution.md)
- [docs/engineering/database/standards.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/engineering/database/standards.md)
- [docs/engineering/database/design-handoff.md](https://github.com/datvtph41107/bescom/blob/a70cd25a36d6d966db8b0a504c75938c619136f7/docs/engineering/database/design-handoff.md)

65 UC (18 DIRECT, 40 PARTIAL, 6 GAP, 1 CONFLICT theo snapshot tài liệu); 23 BR, 77 DR proposed, 26 CL. B04 đã ghi nhận đối chiếu TW-01–05, ENG-01–15, BC-D01–32. Thiết kế này dùng các nguồn đó và chỉ đạo mới trong phiên; không tự nâng trạng thái accepted, không giả định mọi nguồn nghiên cứu đã được kiểm nghiệm lại. Không tuyên bố semantic completeness hay coverage runtime.

## 2. Phạm vi và nguyên tắc

- User là chủ thể, Team là ranh giới cộng tác, Workspace là ngữ cảnh bắt buộc khi làm việc. Personal exclusive; không workspace_members, workspace_invitations hoặc workspace_sessions.
- Language học tập độc lập locale giao diện và thị trường. Code BCP 47 được chuẩn hóa lowercase để định danh case-insensitive; validation full BCP 47 trong Application. English-first là default UI, không hardcode target.
- Resource có custody System/User/Team, source/revision/representation/segment độc lập use; binding không cấp quyền. Library là query/view theo quyền. Không một bảng cho mỗi loại nội dung, skill, method hay công cụ.
- Module/Kit catalog là lựa chọn khung mới để định danh các offering/config có thể tham chiếu; hành vi và compatibility nằm trong Go/code. Nếu sau review không cần quản lý catalog runtime có thể giản lược thành registry code. Package optional, versioned config; apply copy cấu hình, không history/credential. Curriculum/template/quiz/deck/lesson là reusable material theo kind; chưa xây chuyên biệt editor/engine.
- Vocabulary item là nội dung được User chọn lưu; không dictionary corpus, không gộp theo spelling. Origin Workspace + author + visibility không tự cấp quyền; tham chiếu nguồn phải kiểm tra quyền. Grammar/câu có thể lưu note trước.
- Actual work/attempt/submission/assessment khác definition/config; lưu đúng version và known conditions. Không bắt tạo Activity cho mọi thao tác đọc/tra cứu; chỉ ghi khi có mục đích thực tế. Không lưu master score, không suy competence từ thời gian.
- Bảng phụ thuộc, quan hệ thuần và temporary state không phải đối tượng gốc độc lập. Level là độ sâu FK, kể cả FK nullable: L(t)=0 nếu không FK, ngược lại 1+max L(parent). Không đồng nhất với cấp độ nghiệp vụ/độ ưu tiên.
- BIGINT GENERATED ALWAYS AS IDENTITY; composite PK cho quan hệ tự nhiên, FK đúng kiểu, NOT NULL/CHECK/UNIQUE cho invariant nội bảng. NULL có ý nghĩa. Không thêm soft-delete/history/count mặc định. SQL là nguồn physical; DBML là biểu diễn ERD.

## 3. Inventory & Level

| Level FK | Bảng | Trách nhiệm (mỗi dòng ứng viên) |
|---:|---|---|
| L0 | `users` | Canonical verified account. Email ownership proof is enforced during formation, not by a stored verified flag. |
| L0 | `languages` | Learning/content language catalog. UI locale remains independent. |
| L0 | `registrations` | Pending password-first registration; consume atomically when creating a verified User. Not an account. |
| L0 | `auth_rate_limits` | Atomic rate-limit bucket. No dependency on User existence. |
| L0 | `google_oauth_requests` | PROVISIONAL: bounded state/PKCE transaction. One-time consume; current OAuth lifecycle must be rechecked. |
| L0 | `account_deletion_guards` | PROVISIONAL: MAC of identity type and value; short-lived deletion race guard, not a permanent ban. |
| L0 | `modules` | System catalog identity of a prepared experience. Catalog metadata is not runtime support or entitlement. |
| L0 | `kits` | System catalog of independently useful practice capabilities. Actual implementation and compatibility live in code. |
| L1 | `user_security_settings` | Current reset proof and explicit Google auto-link eligibility. No reset history. |
| L1 | `user_sessions` | One current session row per browser context; expiry checked on request. Revocation deletes row. |
| L1 | `user_settings` | Optional account-level localization and theme; NULL inherits product default. |
| L1 | `notifications` | User-addressed inbox, independent of invitation and login session. Payload is display context only, never authority. |
| L1 | `teams` | Collective identity with one governing owner. Names are labels, not identities. |
| L1 | `learning_profiles` | Optional learner-language goal and self-reported level. No inferred mastery fields or cross-team aggregation. |
| L2 | `team_members` | Current non-owner membership only. Owner is in teams; cross-table exclusion enforced by coordinated mutations. |
| L2 | `team_invitations` | Reusable invitation capability, not recipient list. Signed link plus optional keyed code; revoke by deletion. |
| L2 | `workspaces` | Exactly one owner: User OR Team. Actual work requires this context. No workspace_members. |
| L2 | `resources` | Reusable material identity; system, personal or team custody, independent of any workspace binding. |
| L2 | `packages` | Optional reusable configuration identity, with explicit System/User/Team custody. |
| L3 | `resource_versions` | Meaningful immutable edition of a Resource, not a revision for each keystroke. Source metadata is optional. |
| L3 | `resource_grants` | Explicit current resource grant to one User or Team. Membership and workspace binding do not create this grant. |
| L3 | `workspace_collections` | Optional workspace grouping; no permission or content ownership inferred. |
| L3 | `module_resources` | Curated material discoverable from a prepared Module. Direct resource use remains valid. |
| L3 | `package_versions` | Immutable meaningful package configuration release, without credentials or learning history. |
| L3 | `learning_plans` | Intended work or learning roadmap, scoped to Workspace; not actual time or competence. |
| L4 | `resource_representations` | A version-specific payload or locator; PDF/audio/text/transcript may be separate representations. No forced extraction. |
| L4 | `resource_derivations` | Lineage between versions for explicit copy, extraction, translation or other derivation. Not automatic sync. |
| L4 | `workspace_resources` | Selected material in working scope; optional pinned version. Binding is not ownership or authorization. |
| L4 | `package_resources` | Pinned eligible material references in a reusable Package version; no ownership or grant transfer. |
| L4 | `package_kits` | Kit instance/configuration in a Package version; JSON validated against code contract version. |
| L4 | `curriculum_units` | Ordered units of a curriculum Resource version. Optional reusable material, not assignment or attempt. |
| L4 | `learning_plan_items` | Planned task, optionally referencing a fixed reusable material. Execution is separate. |
| L4 | `assignments` | A scoped task distributed in Workspace; fixed material revision, distinct from reusable definition and actual work. |
| L5 | `resource_segments` | Saved source anchor scoped to one representation; progressive precision, not pre-split content. |
| L5 | `workspace_collection_resources` | Grouping of existing bindings; removal only removes association. |
| L5 | `workspace_resource_positions` | Per-person resume cursor for a specific representation; independent from notes and evidence. |
| L5 | `workspace_kits` | Actual optional practice configuration. Applying a package copies eligible configuration, not history or live linkage. |
| L5 | `assignment_members` | Selected intended recipients. Does not create Team membership or workspace authority. |
| L6 | `workspace_annotations` | Saved highlight/bookmark of a source segment. Private by default, not knowledge or proficiency. |
| L6 | `workspace_notes` | User-authored note, grammar explanation or error log. Optional anchor. Not cascade-deleted when resource is detached. |
| L6 | `vocabulary_items` | Selected expression and its contextual meaning; personal by default. No global dictionary or automatic spelling deduplication. |
| L6 | `activities` | Actual user work in an eligible Workspace, not a mandatory timer, authentication session or learning outcome. |
| L7 | `workspace_vocabulary_items` | Explicit cross-workspace reference to eligible vocabulary. No permission, copy or learning history implied. |
| L7 | `activity_intervals` | Recorded observed or manual intervals. No automatic summation or focus/competence inference. |
| L7 | `attempts` | Actual response to a practice or task, bound to activity and original conditions. Not mastery. |
| L8 | `activity_artifacts` | Actual generated output recorded by fixed material version (essay/audio/etc). Reuse does not change original attempt. |
| L8 | `submissions` | Explicit submission of a completed attempt from an eligible assignment activity; content frozen by application. |
| L8 | `assessments` | Bounded judgment on an attempt, with explicit assessor/criterion and optional score. Not automatic certification. |
| L8 | `attempt_feedback` | Feedback on actual attempt, attributable to human or system/AI. Can be revisable, not proof by itself. |
| L8 | `profile_attempts` | Explicit selection of eligible own attempts for a personal reflection/portfolio. Current rights rechecked. |

### Nhóm theo nghiệp vụ

| Domain | Số bảng | Tables |
|---|---:|---|
| Identity | 5 | `users`, `registrations`, `user_security_settings`, `user_sessions`, `user_settings` |
| Language | 1 | `languages` |
| Technical | 3 | `auth_rate_limits`, `google_oauth_requests`, `account_deletion_guards` |
| Notification | 1 | `notifications` |
| Team | 3 | `teams`, `team_members`, `team_invitations` |
| Workspace | 5 | `workspaces`, `workspace_resources`, `workspace_collections`, `workspace_collection_resources`, `workspace_resource_positions` |
| Resource | 6 | `resources`, `resource_versions`, `resource_representations`, `resource_segments`, `resource_derivations`, `resource_grants` |
| Knowledge | 4 | `workspace_annotations`, `workspace_notes`, `vocabulary_items`, `workspace_vocabulary_items` |
| Composition | 9 | `modules`, `kits`, `module_resources`, `packages`, `package_versions`, `package_resources`, `package_kits`, `workspace_kits`, `curriculum_units` |
| Learning | 9 | `learning_plans`, `learning_plan_items`, `assignments`, `assignment_members`, `activities`, `activity_intervals`, `attempts`, `activity_artifacts`, `submissions` |
| Evidence | 4 | `assessments`, `attempt_feedback`, `learning_profiles`, `profile_attempts` |

## 4. Mapping 23 BR và 65 UC (nguồn: BR Source intent)

Routing thiết kế, **không phải acceptance**. Cột UC lấy từ danh sách Source intent trong 23 BR của revision nêu trên; hợp 65/65 distinct. Một UC có thể có nhiều BR.

| BR | UC | Trách nhiệm | Bảng hoặc cơ chế | Giới hạn |
|---|---|---|---|---|
| BR-01 | UC-27, UC-28, UC-29, UC-32, UC-45, UC-46, UC-52, UC-57, UC-63, UC-65 | Human agency | Application; không bảng bắt buộc cho focus/AI/timer | Behavior; đo giá trị người dùng |
| BR-02 | UC-09, UC-14, UC-36, UC-41, UC-62, UC-63, UC-64 | Language & knowledge | languages, vocabulary_items, workspace_notes, activities, attempts | Foundation; từ điển/corpus, grammar chuyên biệt hoãn |
| BR-03 | UC-35, UC-42, UC-44, UC-49, UC-51, UC-61, UC-62, UC-63, UC-65 | Identity & working scope | users, user_sessions, teams, team_members, workspaces | Foundation; auth + authorization phía Go |
| BR-04 | UC-37, UC-43, UC-51, UC-53, UC-55, UC-63, UC-65 | Workspace lifecycle | workspaces, workspace_resources, workspace_kits | Foundation; tạo độc lập 0..N; archive/provisioning chưa chốt |
| BR-05 | UC-05, UC-18, UC-22, UC-23, UC-30, UC-34, UC-38, UC-61, UC-62, UC-63, UC-64 | Resource identity | resources, resource_versions, resource_representations, resource_segments, resource_derivations | Foundation; quyền nguồn và parser phải kiểm tra |
| BR-06 | UC-03, UC-18, UC-21, UC-39, UC-55, UC-58, UC-61, UC-62, UC-63, UC-64, UC-65 | Library & discovery | module_resources, workspace_collections, workspace_collection_resources, resources, resource_grants | View/query theo quyền; không tạo Library owner |
| BR-07 | UC-21, UC-35, UC-39, UC-40, UC-58, UC-61, UC-62, UC-63, UC-64, UC-65 | Module experience | modules, kits, module_resources, resource_representations | Catalog ứng viên; registry code và implementation riêng |
| BR-08 | UC-23, UC-39, UC-40, UC-57, UC-59, UC-60, UC-62, UC-64, UC-65 | Core capabilities | workspace_annotations, workspace_notes, vocabulary_items, workspace_resource_positions | Foundation + runtime; lookup mặc định tạm thời |
| BR-09 | UC-23, UC-24, UC-59, UC-60, UC-62 | Audio & contextual controls | resource_representations, resource_segments, workspace_resource_positions | Foundation locator; TTS/alignment/control hoãn |
| BR-10 | UC-09, UC-14, UC-21, UC-34, UC-37, UC-59, UC-62 | Contextual capture | resource_segments, workspace_annotations, workspace_notes, vocabulary_items | Foundation; không tự lưu mọi lookup |
| BR-11 | UC-15, UC-24, UC-31, UC-39, UC-41, UC-56, UC-59, UC-60, UC-61, UC-62, UC-63, UC-64, UC-65 | Independent practice | kits, workspace_kits, activities, attempts, activity_artifacts | Foundation; bộ máy flashcard/quiz chưa triển khai |
| BR-12 | UC-21, UC-37, UC-38, UC-39, UC-56, UC-59, UC-61, UC-62, UC-63, UC-64, UC-65 | Selective continuity | resource_derivations, workspace_resources, workspace_vocabulary_items, resource_grants | Foundation; reference/copy/derive riêng; export/import application |
| BR-13 | UC-15, UC-19, UC-24, UC-31, UC-39, UC-55, UC-56, UC-57, UC-59, UC-60, UC-61, UC-62, UC-63, UC-64, UC-65 | Reusable composition | packages, package_versions, package_resources, package_kits, workspace_kits, curriculum_units, learning_plans, learning_plan_items | Foundation ứng viên; template là Resource/code, contract code |
| BR-14 | UC-10, UC-12, UC-14, UC-34, UC-36, UC-37, UC-45, UC-59, UC-61, UC-62, UC-63, UC-65 | Evidence & progress | activities, attempts, activity_artifacts, submissions, assessments, attempt_feedback, learning_profiles, profile_attempts | Foundation; không chứng nhận hay mastery score |
| BR-15 | UC-04, UC-10, UC-11, UC-12, UC-13 | Time & recap | activity_intervals, learning_plan_items | Dữ liệu thô; chưa cộng chồng lấn, correction/recap/timezone cần thiết kế |
| BR-16 | UC-01, UC-02, UC-03, UC-04, UC-63 | Daily signature & novelty | Application / feature design later | DEFER schema; UC-01/02/03/04 còn policy |
| BR-17 | UC-05, UC-15, UC-16, UC-17, UC-19, UC-20, UC-33, UC-34, UC-50, UC-61, UC-62, UC-63, UC-64 | Teaching & distribution | curriculum_units, assignments, assignment_members, activities, attempts, submissions, assessments | Foundation ứng viên; protected keys, rubric, group/guest detail chưa chốt |
| BR-18 | UC-16, UC-37, UC-38, UC-42, UC-50, UC-61, UC-62, UC-64, UC-65 | Team & sharing | teams, team_members, team_invitations, notifications, resource_grants | Foundation; Team quyền quản trị khác quyền học liệu |
| BR-19 | UC-16, UC-33, UC-50, UC-51, UC-54, UC-62 | Guest/guardian | Không bảng guest trong baseline | DEFER UC-54; không account giả, không bypass membership |
| BR-20 | UC-06, UC-07, UC-08, UC-22, UC-46, UC-62 | AI assistance | resource_versions.origin, resource_derivations, attempts.assistance, assessments.origin, attempt_feedback.origin | Boundary; provider/context/action/provenance chi tiết hoãn |
| BR-21 | UC-24, UC-37, UC-44, UC-48, UC-49, UC-55, UC-56, UC-59, UC-61, UC-62, UC-64, UC-65 | Concurrent operations | PK/FK/CHECK, revision tại notes/vocabulary/kit, version_number, composite FK | Constraint + transaction, idempotency tùy thao tác; NOT_RUN |
| BR-22 | UC-30, UC-34, UC-37, UC-38, UC-44, UC-54, UC-59, UC-61, UC-62, UC-63 | Privacy, rights & retention | ownership, grants, visibility, delete actions, notifications expiry policy | Boundary; không khẳng định pháp lý/disposal hoàn tất |
| BR-23 | UC-25, UC-26, UC-47, UC-48, UC-52, UC-57, UC-65 | Traceability | Tài liệu Git versioned và file này | Không bảng product; evidence/approval tách biệt |

## 5. Mapping đủ 77 DR theo family và ID

Danh sách ID theo R02 index, 10 parent và 67 refinements. Một nhóm routing có thể chỉ xác lập ranh giới hoặc hoãn feature; không khẳng định 77 yêu cầu được đáp ứng bằng DDL. Xem định nghĩa gốc, B01–B04 để xét từng negative case.

| DR IDs | Count | Responsibility | Bảng/cơ chế | Trạng thái thiết kế |
|---|---:|---|---|---|
| DR-01, DR-01.1, DR-01.2, DR-01.3, DR-01.4, DR-01.5 | 6 | Resource identity | resources, resource_versions, resource_representations, resource_segments, workspace_collections | Foundation; phân loại tùy mục đích, không ép phân loại hay global dedup. |
| DR-02, DR-02.1, DR-02.2, DR-02.3 | 4 | Generated data | workspace_annotations, workspace_notes, vocabulary_items, activity_artifacts, attempts, resource_derivations | Foundation; dữ liệu chọn lưu, không coi tra cứu là kết quả. |
| DR-03, DR-03.1, DR-03.2, DR-03.3, DR-03.4, DR-03.5 | 6 | Provenance | resource_versions, resource_representations, resource_segments, resource_derivations, attempts, assessments | Foundation; nguồn/anchor/phiên bản; AI lineage và reattachment chi tiết hoãn. |
| DR-04, DR-04.1, DR-04.2, DR-04.3, DR-04.4, DR-04.5, DR-04.6 | 7 | Scope & authority | users, user_sessions, teams, team_members, workspaces, resource_grants, visibility | Foundation + behavior; provider/AI boundary chưa có schema. |
| DR-05, DR-05.1, DR-05.2, DR-05.3, DR-05.4, DR-05.5, DR-05.6 | 7 | Portability | workspace_resources, workspace_vocabulary_items, resource_derivations, profile_attempts | Foundation reference/copy/select; import/export rights, retry, partial failure do Application. |
| DR-06, DR-06.1, DR-06.2, DR-06.3, DR-06.4, DR-06.5 | 6 | Sharing | resource_grants, workspace_resources, team_members | Foundation; không membership giả; public link/grant chi tiết hoãn. |
| DR-07, DR-07.1, DR-07.2, DR-07.3, DR-07.4, DR-07.5, DR-07.6, DR-07.7, DR-07.8, DR-07.9, DR-07.10, DR-07.11, DR-07.12 | 13 | Lifecycle & consistency | versions, revision, constraints, explicit delete, session/notification/invitation expiry | Foundation + behavior; restore, provider/AI lifecycle, closure, idempotency cần review. |
| DR-08, DR-08.1, DR-08.2, DR-08.3, DR-08.4 | 5 | Evidence | activities, attempts, activity_artifacts, assessments, attempt_feedback, learning_profiles, profile_attempts | Foundation; observation vs self-report vs assessment; không mastery. |
| DR-09, DR-09.1, DR-09.2, DR-09.3, DR-09.4, DR-09.5, DR-09.6, DR-09.7, DR-09.8, DR-09.9 | 10 | Minimal management | Application defaults, collections, optional configuration/capture | Behavior; không tạo bảng theo từng thao tác; fallback cần runtime. |
| DR-10, DR-10.1, DR-10.2, DR-10.3, DR-10.4, DR-10.5, DR-10.6, DR-10.7, DR-10.8, DR-10.9, DR-10.10, DR-10.11, DR-10.12 | 13 | Privacy & rights | ownership, visibility, grants, RESTRICT, selected CASCADE/SET NULL | Boundary; actual authority, disclosure, retention, erasure, backup and legal review chưa kiểm nghiệm. |

## 6. Mapping 26 claims (CL)

Claims là assertions có mức evidence khác nhau; không đồng nhất với yêu cầu hay bằng chứng chạy.

| Claim | Ảnh hưởng tới foundation |
|---|---|
| CL-01 | English-first/multilingual: languages; target nullable; locale tách biệt. |
| CL-02 | Minimal setup: core capabilities in code, optional workspace_kits/packages; efficacy NOT_RUN. |
| CL-03 | Named versions/error log: resource_versions, notes, attempts; assisted output tách biệt. |
| CL-04 | Retrieval practice: kits + attempts; chưa chốt SRS. |
| CL-05 | Không suy năng lực từ usage: attempts, assessment, profile self-report; không mastery. |
| CL-06 | Resource/edition/representation: resources, resource_versions, resource_representations. |
| CL-07 | Anchor theo representation: resource_segments, positions; reattachment chưa chốt. |
| CL-08 | Share khác membership: resource_grants và team_members độc lập. |
| CL-09 | Private draft, submission, grant: visibility, attempts, submissions + application authority. |
| CL-10 | Purpose limitation: capture có chủ đích; retention riêng; chưa xác nhận compliance. |
| CL-11 | UX source claim: không chuyển thành bảng, cần test UI. |
| CL-12 | Agent continuity: tài liệu/versioned repo, không bảng product. |
| CL-13 | Finding/re-finding: collections, catalog, scoped query; hiệu quả NOT_RUN. |
| CL-14 | Checkpoint, lineage, detach: versions, derivations, bindings; restore policy hoãn. |
| CL-15 | Portfolio/evidence: profile_attempts, assessments, feedback; không chứng nhận. |
| CL-16 | Sharing and revoke: resource_grants, explicit audience; independent copy không auto-recall. |
| CL-17 | Portability: binding/derivation; import/export process chưa triển khai. |
| CL-18 | Concurrency: PK/UNIQUE/FK/CHECK, revision; auth checks + transaction and race test cần thiết. |
| CL-19 | Provider/local authority: locator/source metadata; không lưu provider secrets trong resource/package. |
| CL-20 | AI: provenance origin, assistance; không đồng nhất kết quả AI với verified knowledge. |
| CL-21 | Privacy: explicit scopes/delete behavior; disposal/backup/legal gate chưa hoàn thành. |
| CL-22 | Prepared experience: modules, module_resources, kits; code thực hiện. |
| CL-23 | Import/read/capture: representations, segments, notes, vocabulary. |
| CL-24 | Composition/editing/feedback: versioned resource, package, kit, attempts; feature detail sau. |
| CL-25 | Team/Workspace/composition: explicit owner, membership và binding; không workspace_members. |
| CL-26 | Exclusive ownership: CHECK XOR on workspaces; owner_kind CHECK on resources/packages; runtime NOT_RUN. |

## 7. Quyết định bổ sung / vấn đề chưa chốt

| Vấn đề | Lựa chọn baseline v0.1 | Đánh đổi hoặc điều kiện review |
|---|---|---|
| UC-43, UC-53 | Team và Workspace tạo độc lập; Team có 0..N Workspace; Personal 0..N; không unique theo tên | Chưa phải policy đã phê duyệt; source cũ tự tạo Workspace cùng Team; không ép Team có 2 thành viên ngay khi setup |
| UC-51 | Resource/Package custody độc lập Workspace; actual practice bắt buộc eligible Workspace | Authoring trước destination vẫn open; không cấp mặc định quyền sử dụng nội dung Team khác |
| Registration | Lưu pending proof, retention riêng, xóa khi tạo User | Thêm retained_until so với schema trước; bỏ receipt 24h cũ cần điều chỉnh cross-tab completion UX |
| Google auto-link/reset | Thêm google_auto_link_allowed (mặc định false), reset expires_at để pin TTL | Chính sách đủ điều kiện link/unlink và Google-only reauth chưa được duyệt; không suy ra từ log; chưa chốt OAuth callback/delete race |
| Invitations | Không lưu email/recipient/role; một link dùng nhiều người; default Member; code_mac tùy chọn; user-addressed inbox notification riêng | Không tự phát hiện người nhận chưa đăng ký; email chỉ tham số gửi; share link không tạo notification mặc định; tái tham gia sau remove còn mở |
| Ownership | teams.owner_user_id riêng; team_members admin/member; transfer atomic | Owner joined_at ban đầu không lưu độc lập; cross-table exclusion application cần tất cả mutation phối hợp lock |
| Resource origin/rights | owner_kind + XOR, resource_grants trực tiếp User/Team, public chỉ là visibility | Một current grant mỗi resource/audience; quyền của grantor, onward sharing và source rights phải kiểm tra; không universal ACL; không tự share private record |
| Resource content | immutable meaningful versions + representation + anchor; JSONB có mục đích; storage_key chỉ là locator | Parser/provider/file/object store/format rights chưa chọn; không tự tải media; schema JSON phải được validate ở module |
| Knowledge | vocabulary_items + optional source + workspace binding, note grammar trước | Không auto-merge, không blanket share. Reference trong scope hợp lệ; copy cần explicit authorized derivation design; no global lexicon |
| Catalog & composition | modules/kits persisted metadata, Package versions, explicit workspace kit configuration | Đây là quyết định mới của bản khung; chưa có dynamic catalog requirement đã chốt; code still owns capability. Lưu actual config khi dùng kit trong Activity, không auto-sync Package |
| Learning & teaching | curriculum_units, plans, assignments, activities, attempts, submissions, artifacts, assessments, feedback | Foundation shape only, không chốt grading engine, answer-key schema, group/guest/retake, version publication, edit/close policy |
| Time & profile | activity_intervals, learning_profiles, profile_attempts | Chỉ raw intervals & optional goal/evidence; chưa giải quyết overlap/correction, daily signature, recap, aggregation, CEFR assessment |
| Notification | read_at, sender SET NULL, snapshot data | Chỉ in-app có User cụ thể; chưa chốt 90d hoặc retention; không delivery guarantee |
| Data deletion | RESTRICT meaningful data; CASCADE auth/temp/association có vòng đời phụ thuộc; SET NULL attribution khi được xét | Không hard-delete Team/User/resource với protected evidence chưa disposition; category-specific rights/retention cần quyết định; không blanket cascade |
| Technical state | google_oauth_requests và account_deletion_guards tạm giữ | Chưa chứng minh cookie thay thế, guard TTL/callback concurrency, retry và key rotation; không xóa khỏi source chỉ vì ERD mới |

## 8. Application invariants / acceptance cần chạy

| ID | Kiểm chứng | Expected |
|---|---|---|
| F01 | Register chưa verify, register đồng thời cùng email | Không tạo User trước proof; một identity; consume proof + create atomic |
| F02 | Session hết hạn/revoke, same-browser replacement, đổi credentials | Reject stale token; tối đa một current row per context; toàn bộ revoke theo transaction |
| F03 | Google callback vs account deletion, explicit unlink | Không resurrection hoặc auto relink sau unlink; guard chưa chứng minh đủ |
| F04 | Accept vs revoke invitation, attempt mã sai, Admin mất quyền | Lock Team + invitation theo thứ tự nhất quán; recheck thời hạn thực sau wait; code MAC + rate limit; membership không trùng |
| F05 | Owner trùng membership, transfer, remove, owner delete | Không ownerless/trùng; transfer atomic; Team locks; revoke invitations mất quyền; account closure guard |
| F06 | Personal/Team workspace owner XOR, quyền actor | Reject ownerless/double-owned row; check current identity & membership, action/object on each request; no stale tabs/cache |
| F07 | Resource visibility & grants, revoke concurrent with write | No disclosure via Library, list, snippets, export or AI; share rights recheck; binding not grant; no unsafe source fetch |
| F08 | Version and anchor, detach binding | Pin actual version + representation; do not mutate published version/selector; keep eligible note when detached; validate representation belongs to authorized resource/workspace |
| F09 | Vocabulary save retry, same spelling different sense | One intended effect, not global semantic dedupe. Add per-operation key where necessary; no universal operation table yet |
| F10 | Package apply, change kit, stale config update | Copy allowed config only, no grants/credentials/history; compare revision; source package kit same kit; retain actual activity config snapshot |
| F11 | Plan/assignment execution, selected audience, same workspace | Check plan item belongs to workspace; audience and active authority; assignment fixed material; no assumption one assigned task equals one attempt |
| F12 | Submit fixed attempt + artifact version | Verify completed attempt tied to eligible published assignment; freeze response/artifact links and actual version; later edit new independent draft; protect answer keys |
| F13 | Feedback/assessment and profile selection | Verify assessor/subject authority, actual criteria, own eligible attempt; no false mastery or global level promotion |
| F14 | Observed vs manual overlapping time | Validate intervals and origin; reconcile overlaps by user before aggregation; unknown not break/focus; no fabricated recap |
| F15 | Delete/detach/revoke/restore/export | Rights-aware disposition by category; no implicit membership/permission restoration; retained independent data not silently erased |
| F16 | AI/provider failure and disclosure | User can proceed manually; only scoped context; generated output ≠ applied or verified; no provider secret in reusable config |
| F17 | User-addressed notifications and old invite | Display snapshot after link revoked/expired; Accept still rechecks live invitation and current actor; delivery failure independent of committed action |

Các invariant xuyên bảng hoặc phụ thuộc thời gian/current actor không thể được đảm bảo chỉ bằng DDL. Application chịu trách nhiệm kiểm chứng cùng transaction; SQL CHECK/FK/PK không tự đảm bảo security. `now()` là timestamp transaction, khi kiểm tra hết hạn sau khi đợi khóa dùng thời điểm hiện hành thích hợp (ví dụ `clock_timestamp()`). Định danh bằng chứng và link phải được tạo/kiểm chứng bằng cryptography đúng mục đích; không log raw tokens, verifier, join code. Revision columns cần conditional UPDATE và increment ở code. Version immutability cần hạn chế write paths; không được suy từ tên bảng.

## 9. Verification đã thực hiện

- Generated SQL và DBML từ một cấu trúc chung: 50 tables, 324 columns, 98 FK, 102 CHECK, 82 explicit indexes (không tính indexes tự sinh bởi PK/UNIQUE).
- Static validation PASSED: unique table names; all PK/index/FK columns exist; referenced keys unique and compatible types; SET NULL only nullable; dependency graph acyclic; every referenced table created earlier; emitted SQL/DBML table names and FK/CHECK counts match; SQL no DROP/ALTER/TRUNCATE, one BEGIN/COMMIT; BR reverse source intent union = 65 UC.
- PostgreSQL runtime NOT_RUN: container không có psql/postgres/initdb. npm registry DNS EAI_AGAIN, không cài được validator/PGlite. DBML actual parser/import/render NOT_RUN; DBML dùng cú pháp chính thức, SQL-only partial unread index chú thích trong DBML. DBML increment không thể hiện chính xác GENERATED ALWAYS; SQL là chuẩn vật lý.
- Không cập nhật GitHub, dbdiagram, migration history, WSL hay database của người dùng. Không chạy sqlc, API, frontend, load test hoặc concurrency test. Các indexes là candidate query-path, chưa benchmark. No production approval.

## 10. Tiếp tục

Dùng DBML để quan sát toàn bộ ERD; SQL dành cho import PostgreSQL hoặc kiểm nghiệm clean database sau khi review. Thứ tự: review scope/authority & origin → ownership/workspaces → Resource version/representation → Knowledge → Module/Kit/Package → Learning execution/evidence → migration diff & runtime test. Từng nhóm có thể sửa/bổ sung, nhưng mọi thay đổi phải truy vết yêu cầu và ảnh hưởng dependency; không áp dụng reset database hiện hành chỉ bằng file này.
