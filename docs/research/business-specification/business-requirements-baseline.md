# Business Requirements Baseline — Chapter 12 / checkpoint 12.17
Date: 2026-12-11 | Status: REVIEW BASELINE / NOT APPROVED AS A WHOLE | Inspected base: 0a4d2f54c9a18136cda9212bcfad5121f3e3a3d0
Purpose: consolidate all registered user intents through 12.17; the user requested closing and aligning the Chapter 12 business direction. The BR IDs below are new **business-level review/acceptance locators**, not new canonical DR, ENG or TW requirements, feature counts, MVP commitments or implementation authorization. Existing DR/BC/TW/ENG definitions remain authoritative in their own files. UC register preserves user input; coverage crosswalk preserves existing semantic assessment. A direction explicitly stated by the user may constrain proposals without making all implementation details accepted.
**Current reading rule:** Current product baseline: Chapter 12 consolidated at 12.17; 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; all acceptance NOT_RUN. Six core concepts: Module (provided experience/capability), Workspace (owned working context and purpose), Resource (material/reference), Library (authorized discovery), Kit (independently useful practice), Package (optional reusable setup). Four responsibility viewpoints: Platform, System, Composition, Working environment. Common semantics and capabilities; independent scope, content, config, activities and records. No mandatory Package, specialized Module or new entity per noun. UC-43/51/54 and R02.16 remain open; no implementation authorized.
## 1. Problem and product boundary
BESCOM serves actual language learning, learning through language, work, teaching and collaboration. Operational organization must support comprehension, recall, expression, application, reflection and continuity rather than require the learner to administer capabilities. English first, multilingual-ready. Compare against ordinary documents, paper, bookmarks and specialist tools; efficiency and learning outcomes are separate. No implied marketplace, runtime plugins, generic workflow engine, fixed skill taxonomy, automatic AI ingestion, monitoring, or new database entities per noun.
## 2. Active glossary and responsibility map
| Concept | Current business responsibility | Not implied |
|---|---|---|
| User / Team | Individual actor / collective governance and membership boundary | Account class, workspace membership independent of Team |
| Workspace | Owned eligible context for actual work, purpose/configuration and records | App, folder, account session or arbitrary new context per task |
| Language | Referencable linguistic form, sense, usage and grammar; human competence distinct | Resource or stored mastery |
| Library | Authorized discovery and selection of eligible material and capabilities | Universal owner/store or access grant |
| Resource | Identified material or permitted reference; version/representation/segment as needed | Method, tool or automatic copy |
| Module | BESCOM-provided specialized product experience/capability, e.g. Books or Quiz/Slides/Exam authoring; can supply or create reusable resources and serve Workspace use | Mandatory separate Application tier, owner, new workspace, duplicated engine or deployment boundary |
| Core capability | Compatible default action: view/read, contextual lookup with phonetics/pronunciation/audio when supported, highlight, save, note, search, resume | Installable tool for each action |
| Kit | Independent reusable practice/work experience when distinct selection/configuration is valuable | Every basic capability, skill, method or mandatory installation |
| Package | Optional reusable composition/configuration of compatible capabilities, methods and eligible material/defaults | Actual records, mandatory bundling, independent product |
| Topic / Level / Skill | Content subject / curriculum classification or evidenced ability (distinct) / human competence | Fixed module or workspace type |
| Curriculum / Profile | Reusable organized goals/content / learner goals, preferences and authorized evidence view | Live plan or automatic global aggregation |
| Contract / Template / Configuration | Semantic invariants and compatibility / reusable initial structure / actual allowed values | Arbitrary user-defined runtime or mandatory entities |
| Method / Plan | How one learns / intended activity organization over time | Software plugin, actual learning history |
| Working context | Current resource, scope and relevant work settings | Required persisted entity |
| Tool / Extension / Application | Descriptive operation / optional expansion / app-like experience | Separate mandatory managed domain objects |
| Activity / record / evidence | Actual action / retained observation or artifact / claim-relative evidence | Proficiency by usage count |
Core VI: Không biến khả năng tùy biến thành nghĩa vụ cấu hình. Workspace là nơi làm việc; Library là nơi tìm; Resource là cái để học; Module là trải nghiệm đã chuẩn bị; Kit hỗ trợ thực hành độc lập; Package chỉ khi cần tái sử dụng thiết lập. 
```mermaid
flowchart TD
 U[User or Team authority] --> W[Eligible Workspace]
 L[Authorized Library] --> M[Prepared Module]
 L --> R[Resource or import]
 M --> C[Resource working context]
 R --> C
 W --> C
 C --> B[Compatible core capabilities]
 B --> D[Selected material and records with provenance]
 D --> P[Authorized chosen Workspace practice]
 L --> K[Optional independent Kit]
 K --> P
 Q[Optional Package and Plan] --> P
 P --> E[Actual attempts and feedback]
 E --> D
```
Relationship labels matter: ownership User/Team→Workspace; content composition book→chapter; discovery Library→offering; use Workspace→Resource; composition Package→eligible configuration; Module→prepared experience; activity→record. No rigid ownership chain Workspace→Package→Module→Kit→Resource.
## 3. Standardized requirements and acceptance
Each BR is a review unit with source intent, existing requirement anchors, expected behavior, observable positive/negative cases and status. All acceptance cases are NOT_RUN. No feature is admitted to implementation solely from this register.
<a name="br-01"></a>

### BR-01 — Product purpose & human agency
- Source intent: [UC-27](user-context-register.md#uc-27), [UC-28](user-context-register.md#uc-28), [UC-29](user-context-register.md#uc-29), [UC-32](user-context-register.md#uc-32), [UC-45](user-context-register.md#uc-45), [UC-46](user-context-register.md#uc-46), [UC-52](user-context-register.md#uc-52), [UC-57](user-context-register.md#uc-57), [UC-63](user-context-register.md#uc-63), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [BC-D01](../../../DECISIONS.md#bc-d01); [BC-D04](../../../DECISIONS.md#bc-d04); [DR-09](../R02-data-resource/R02.01-resource-vs-data.md#dr-09); [ENG-11](../../engineering/requirements.md#eng-11).
- Requirement / boundary: Người học/giáo viên muốn hiểu, thực hành, sử dụng ngôn ngữ. Hệ thống phải cho phép bắt đầu tác vụ hữu ích với ít quản trị nhất; không bắt buộc focus/mode, AI hay tracking. Evaluate real tasks; no forced setup or taxonomy.
- Acceptance candidates (NOT_RUN): Cùng tác vụ đọc–ghi chú–quay lại trên công cụ thông thường và BESCOM; đo setup, switching, retrieval, recovery; đánh giá năng lực học riêng. Không suy luận hiệu quả từ số tính năng.
- Decision / coverage state: DIRECTION; evaluation NOT_RUN.

<a name="br-02"></a>

### BR-02 — Language knowledge & skill dimensions
- Source intent: [UC-09](user-context-register.md#uc-09), [UC-14](user-context-register.md#uc-14), [UC-36](user-context-register.md#uc-36), [UC-41](user-context-register.md#uc-41), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-64](user-context-register.md#uc-64).
- Existing anchors: [DR-01.3](../R02-data-resource/R02.02-resource-identity-classification.md#dr-01-3); [DR-02.3](../R02-data-resource/R02.05-reference-content-granularity.md#dr-02-3); [DR-08.3](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-08-3); [BC-D01](../../../DECISIONS.md#bc-d01).
- Requirement / boundary: Biểu diễn ngôn ngữ, từ/cụm/nghĩa, cấu trúc, ngữ cảnh và phát âm tách khỏi tài liệu, công cụ và mức độ thành thạo; English first, multilingual-ready. Kỹ năng là chiều hoạt động không phải loại workspace hay account. Separate vocabulary, idiom, pattern and grammar candidates from verified knowledge and actual mastery. Topic, level label, curriculum placement and assessed competence differ; skill/method not Module.
- Acceptance candidates (NOT_RUN): Cùng spelling khác nghĩa, cùng phrase nhiều nguồn; tra đúng ngữ cảnh, không clone theo skill; unknown level allowed.
- Decision / coverage state: PROPOSED; PARTIAL details.

<a name="br-03"></a>

### BR-03 — Actor, identity & working scope
- Source intent: [UC-35](user-context-register.md#uc-35), [UC-42](user-context-register.md#uc-42), [UC-44](user-context-register.md#uc-44), [UC-49](user-context-register.md#uc-49), [UC-51](user-context-register.md#uc-51), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [BC-D31](../../../DECISIONS.md#bc-d31); [BC-D32](../../../DECISIONS.md#bc-d32); [TW-01](../../engineering/database/team-collaboration.md#tw-01); [TW-04](../../engineering/database/team-collaboration.md#tw-04); [DR-04.1](../R02-data-resource/R02.03-personal-learning-data.md#dr-04-1); [DR-04.4](../R02-data-resource/R02.11-concurrent-operations.md#dr-04-4).
- Requirement / boundary: User là actor; Personal Workspace độc quyền User; Team là ranh giới cộng tác và membership. Actual work phải có Workspace hợp lệ; settings/preview không tự cấp quyền làm việc. Account session, tab, context và activity khác nhau. UC-61 adds authoring context vs destination Workspace distinction: UC-51 authoring scope remains an explicit unresolved decision; actual learning/teaching remains scoped. Module and Workspace entry paths share scope/authority; authoring context remains open under UC-51. Personal exclusive; Team governance; actual work eligible Workspace, authoring scope open.
- Acceptance candidates (NOT_RUN): Personal không mời thành viên; Team member quyền theo Team; tab đổi context không nhận kết quả từ context cũ; deny unauthorized target.
- Decision / coverage state: USER_DIRECTION; provisioning unresolved.

<a name="br-04"></a>

### BR-04 — Workspace creation, identity & lifecycle
- Source intent: [UC-37](user-context-register.md#uc-37), [UC-43](user-context-register.md#uc-43), [UC-51](user-context-register.md#uc-51), [UC-53](user-context-register.md#uc-53), [UC-55](user-context-register.md#uc-55), [UC-63](user-context-register.md#uc-63), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [BC-D30](../../../DECISIONS.md#bc-d30); [BC-D31](../../../DECISIONS.md#bc-d31); [BC-D32](../../../DECISIONS.md#bc-d32); [TW-02](../../engineering/database/team-collaboration.md#tw-02); [DR-07.5](../R02-data-resource/R02.07-lifecycle-version-history.md#dr-07-5); [DR-07.6](../R02-data-resource/R02.07-lifecycle-version-history.md#dr-07-6); [DR-04.4](../R02-data-resource/R02.11-concurrent-operations.md#dr-04-4).
- Requirement / boundary: Workspace có mục đích, scope, cấu hình và lifecycle độc lập; tên hiển thị không phải identity; không tạo mới khi đổi tác vụ. Chưa quyết định default provisioning, Team-first Workspace cardinality, tên trùng, last workspace và archive. Workspace purpose defines organization, not type or Package; direct, Module-based, template-based and hybrid formation paths; provisioning/cardinality open.
- Acceptance candidates (NOT_RUN): Chọn đúng hai workspace trùng tên, resume đúng target; thử archive/restore không phục hồi quyền hết hạn. UC-43 chưa giải quyết: source tạo Team+first Workspace atomic nhưng intent lịch sử tách lifecycle.
- Decision / coverage state: CONFLICT UC-43; PARTIAL UC-53/55; BLOCKED for cardinality decision.

<a name="br-05"></a>

### BR-05 — Resource identity, representation & source
- Source intent: [UC-05](user-context-register.md#uc-05), [UC-18](user-context-register.md#uc-18), [UC-22](user-context-register.md#uc-22), [UC-23](user-context-register.md#uc-23), [UC-30](user-context-register.md#uc-30), [UC-34](user-context-register.md#uc-34), [UC-38](user-context-register.md#uc-38), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-64](user-context-register.md#uc-64).
- Existing anchors: [DR-01.1](../R02-data-resource/R02.02-resource-identity-classification.md#dr-01-1); [DR-01.2](../R02-data-resource/R02.02-resource-identity-classification.md#dr-01-2); [DR-01.4](../R02-data-resource/R02.05-reference-content-granularity.md#dr-01-4); [DR-02.1](../R02-data-resource/R02.02-resource-identity-classification.md#dr-02-1); [DR-03.1](../R02-data-resource/R02.02-resource-identity-classification.md#dr-03-1); [DR-10.8](../R02-data-resource/R02.12-external-resources-integrations.md#dr-10-8).
- Requirement / boundary: Học liệu được phép dùng có identity/source/version/representation/context phân biệt; hỗ trợ link, sách giấy, file, nội dung tự tạo; metadata tối thiểu. Không yêu cầu số hóa toàn bộ, bulk processing hoặc tải nội dung không có quyền. Distinguish Quiz Set, Slide Deck, Exam Paper and Rubric definitions/versions from activity, attempt and outcome; platform module provider is not artifact owner by default. Imported document and system book use compatible capability with independent source identity, version and anchors. Reusable system/user resources share semantics, retain distinct custody and versions.
- Acceptance candidates (NOT_RUN): Sách giấy title/page hoạt động; PDF edition khác không tự gắn highlight; source unavailable flag; import lỗi không ghi đè; shared bytes không cấp quyền.
- Decision / coverage state: PROPOSED; preserve DIRECT directions.

<a name="br-06"></a>

### BR-06 — Library & contextual discovery
- Source intent: [UC-03](user-context-register.md#uc-03), [UC-18](user-context-register.md#uc-18), [UC-21](user-context-register.md#uc-21), [UC-39](user-context-register.md#uc-39), [UC-55](user-context-register.md#uc-55), [UC-58](user-context-register.md#uc-58), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-64](user-context-register.md#uc-64), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [DR-01.5](../R02-data-resource/R02.06-organization-discovery.md#dr-01-5); [DR-04.3](../R02-data-resource/R02.06-organization-discovery.md#dr-04-3); [DR-09.5](../R02-data-resource/R02.06-organization-discovery.md#dr-09-5); [DR-10.5](../R02-data-resource/R02.06-organization-discovery.md#dr-10-5).
- Requirement / boundary: Library hiển thị học liệu, Module, Kit và Package tùy nhu cầu trong scope hợp lệ; discovery khác entitlement; collection là tổ chức, không copy. Gợi ý theo intent, ngôn ngữ, resource và compatibility; không cần qua Library mỗi buổi. Discover eligible saved Module-authored resources or choose them directly; listing does not grant access or imply public publication. Discover eligible module templates/packages and open compatible imported resource directly without mandatory catalog navigation. Library discovery not ownership; direct access permissible; origin/rights independent.
- Acceptance candidates (NOT_RUN): Tìm lại bằng title/phrase; cùng resource nhiều collection không nhân bản; revoked item không rò snippet/count; recommendation explain scope, no forced classification.
- Decision / coverage state: PROPOSED; recommendation policy PARTIAL.

<a name="br-07"></a>

### BR-07 — Prepared Module experience
- Source intent: [UC-21](user-context-register.md#uc-21), [UC-35](user-context-register.md#uc-35), [UC-39](user-context-register.md#uc-39), [UC-40](user-context-register.md#uc-40), [UC-58](user-context-register.md#uc-58), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-64](user-context-register.md#uc-64), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [BC-D03](../../../DECISIONS.md#bc-d03); [DR-05.3](../R02-data-resource/R02.10-cross-workspace-portability.md#dr-05-3); [DR-09.3](../R02-data-resource/R02.04-ownership-authority-scope.md#dr-09-3); [DR-09.8](../R02-data-resource/R02.12-external-resources-integrations.md#dr-09-8).
- Requirement / boundary: Module là trải nghiệm đặc thù có sẵn, ví dụ Books: kho sách đủ quyền, khám phá, đọc/tiếp tục, book-local records. Module có thể phối hợp core và practice; Application chỉ mô tả quy mô; không thêm entity hoặc ownership layer bắt buộc. Module can provide independent authoring, save/manage and reuse capabilities (Quiz/Slides/Exam/Assessment) with or without a curated catalog. Workspace invokes shared capabilities, not rebuilds Module. Authoring scope vs destination is open under UC-51. Support bidirectional reuse: system resources into Workspace, and same Module experience applied to compatible user resources in Workspace; shared contracts/templates/capabilities, not copied Module. Modules can provide programs, curricula, levels, authoring or specialized experiences; Workspace can operate without corresponding specialized Module where supported capabilities exist.
- Acceptance candidates (NOT_RUN): Chọn sách có quyền và bắt đầu đọc trong Workspace hợp lệ; resume đúng sách, note gắn đúng nguồn; kho Module và Library tham chiếu cùng material.
- Decision / coverage state: PROPOSED; no catalog/licensing decision.

<a name="br-08"></a>

### BR-08 — Ready-to-use core capabilities
- Source intent: [UC-23](user-context-register.md#uc-23), [UC-39](user-context-register.md#uc-39), [UC-40](user-context-register.md#uc-40), [UC-57](user-context-register.md#uc-57), [UC-59](user-context-register.md#uc-59), [UC-60](user-context-register.md#uc-60), [UC-62](user-context-register.md#uc-62), [UC-64](user-context-register.md#uc-64), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [DR-09](../R02-data-resource/R02.01-resource-vs-data.md#dr-09); [DR-09.1](../R02-data-resource/R02.02-resource-identity-classification.md#dr-09-1); [DR-09.2](../R02-data-resource/R02.03-personal-learning-data.md#dr-09-2); [DR-09.4](../R02-data-resource/R02.05-reference-content-granularity.md#dr-09-4); [DR-09.8](../R02-data-resource/R02.12-external-resources-integrations.md#dr-09-8).
- Requirement / boundary: Khi mở nội dung tương thích, cung cấp mặc định view/navigate, highlight, lookup contextual meaning, IPA/pronunciation, audio nếu có, save word/sentence, note, search, resume; không cài riêng Reader/Dictionary/Highlight. Tra cứu không nhất thiết lưu; không ép thiết lập. Common reading, lookup, highlight and save available on both paths where compatible. Compatible core defaults across Module and Workspace; no setup burden.
- Acceptance candidates (NOT_RUN): Cùng hành vi trên book và PDF text; chọn từ thấy nghĩa/ngữ cảnh/phiên âm/audio khi hỗ trợ/lưu; PDF scan báo giới hạn, không fake text. Không bắt cài Kit/Extension.
- Decision / coverage state: USER_DIRECTION UC-60; detailed support PROPOSED.

<a name="br-09"></a>

### BR-09 — Reading audio & contextual controls
- Source intent: [UC-23](user-context-register.md#uc-23), [UC-24](user-context-register.md#uc-24), [UC-59](user-context-register.md#uc-59), [UC-60](user-context-register.md#uc-60), [UC-62](user-context-register.md#uc-62).
- Existing anchors: [DR-01.4](../R02-data-resource/R02.05-reference-content-granularity.md#dr-01-4); [DR-03.3](../R02-data-resource/R02.05-reference-content-granularity.md#dr-03-3); [DR-09.8](../R02-data-resource/R02.12-external-resources-integrations.md#dr-09-8); [DR-10.4](../R02-data-resource/R02.05-reference-content-granularity.md#dr-10-4).
- Requirement / boundary: Cho phép đọc thành tiếng liên tục khi nội dung/voice/rights/alignment hỗ trợ; start/pause/stop, seek/skip, speed và highlight đúng vị trí nếu có alignment. Word pronunciation khác read-aloud khác learner speaking. Reuse read-aloud settings/controls on compatible new source, not prior position or fabricated alignment.
- Acceptance candidates (NOT_RUN): Start/stop/seek đúng vị trí, văn bản/voice thiếu báo rõ, không giả đồng bộ; nghe giọng máy không tính là thực hành nói của người học.
- Decision / coverage state: PROPOSED; availability and exact alignment open.

<a name="br-10"></a>

### BR-10 — Capture & contextual knowledge
- Source intent: [UC-09](user-context-register.md#uc-09), [UC-14](user-context-register.md#uc-14), [UC-21](user-context-register.md#uc-21), [UC-34](user-context-register.md#uc-34), [UC-37](user-context-register.md#uc-37), [UC-59](user-context-register.md#uc-59), [UC-62](user-context-register.md#uc-62).
- Existing anchors: [DR-02.2](../R02-data-resource/R02.03-personal-learning-data.md#dr-02-2); [DR-02.3](../R02-data-resource/R02.05-reference-content-granularity.md#dr-02-3); [DR-03.2](../R02-data-resource/R02.03-personal-learning-data.md#dr-03-2); [DR-03.3](../R02-data-resource/R02.05-reference-content-granularity.md#dr-03-3); [DR-07.4](../R02-data-resource/R02.07-lifecycle-version-history.md#dr-07-4).
- Requirement / boundary: Lưu highlight/từ/câu/ghi chú khi có chủ đích; giữ source, version, segment và origin context; đọc position khác annotation. Giữ artifact, attempt, feedback và evidence riêng; không ghi mọi lookup. Page/section/book review distinguishes lookup history if retained, explicit saves, highlights and optional source-linked suggested vocabulary/idioms/patterns/grammar; no forced recap or bulk persistence.
- Acceptance candidates (NOT_RUN): Save phrase từ sách rồi reopen đúng đoạn; source đổi không silent rebind; sửa note không sửa sách; failed save báo failure; unknown source/edition được thể hiện.
- Decision / coverage state: PROPOSED.

<a name="br-11"></a>

### BR-11 — Independent practice & method autonomy
- Source intent: [UC-15](user-context-register.md#uc-15), [UC-24](user-context-register.md#uc-24), [UC-31](user-context-register.md#uc-31), [UC-39](user-context-register.md#uc-39), [UC-41](user-context-register.md#uc-41), [UC-56](user-context-register.md#uc-56), [UC-59](user-context-register.md#uc-59), [UC-60](user-context-register.md#uc-60), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-64](user-context-register.md#uc-64), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [DR-05.3](../R02-data-resource/R02.10-cross-workspace-portability.md#dr-05-3); [DR-08.1](../R02-data-resource/R02.03-personal-learning-data.md#dr-08-1); [DR-08.3](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-08-3); [DR-09.6](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-09-6).
- Requirement / boundary: Cho phép thực hành độc lập bằng flashcards, writing, speaking, quiz và phương pháp phù hợp; method/skill/question format/Kit/resource khác nhau. Không giới hạn vào bốn kỹ năng, trình tự cố định hay package bắt buộc. A Quiz/Slides/Exam system Module may supply an independent practice or presentation capability; no second editor/engine merely because accessed in Workspace. Selected reading material supports independent flashcards/grammar/writing/speaking; not bound to book workflow. Topic/skill changes do not imply new Module or Kit; validate actual input and output.
- Acceptance candidates (NOT_RUN): Ôn từ đã lưu; viết lại rồi viết câu riêng; ghi âm và nghe lại; quiz grammar; skip/reorder optional; mỗi attempt độc lập. Không suy luận mastery từ saved words hoặc copied text.
- Decision / coverage state: PROPOSED; exact kit contracts not approved.

<a name="br-12"></a>

### BR-12 — Selective handoff & cross-context continuity
- Source intent: [UC-21](user-context-register.md#uc-21), [UC-37](user-context-register.md#uc-37), [UC-38](user-context-register.md#uc-38), [UC-39](user-context-register.md#uc-39), [UC-56](user-context-register.md#uc-56), [UC-59](user-context-register.md#uc-59), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-64](user-context-register.md#uc-64), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [DR-05.1](../R02-data-resource/R02.03-personal-learning-data.md#dr-05-1); [DR-05.2](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-05-2); [DR-05.3](../R02-data-resource/R02.10-cross-workspace-portability.md#dr-05-3); [DR-05.4](../R02-data-resource/R02.10-cross-workspace-portability.md#dr-05-4); [DR-06.2](../R02-data-resource/R02.09-sharing-resource-access.md#dr-06-2).
- Requirement / boundary: Từ book context, chọn eligible words/sentences/passages cho practice trong cùng hoặc Workspace đích được chọn rõ; reference/copy/derive có ý nghĩa riêng; không tự chuyển lịch sử, private notes, quyền, credential; giữ provenance. Reuse authorized Module-authored artifact via versioned reference or explicit independent copy in multiple Workspaces; do not transfer answers or history. Transfer selected eligible source-bound items, not all history; separately reuse capability/config with replacement content. Reuse material or capability/config independently; explicit destination/lineage and no automatic history transfer.
- Acceptance candidates (NOT_RUN): Chọn 40/500 từ → flashcard; không copy 460 còn lại; khác workspace kiểm tra quyền/rights và dependencies; deny hoặc report partial; source records giữ nguyên.
- Decision / coverage state: PROPOSED; transfer details open.

<a name="br-13"></a>

### BR-13 — Reusable composition & learning plans
- Source intent: [UC-15](user-context-register.md#uc-15), [UC-19](user-context-register.md#uc-19), [UC-24](user-context-register.md#uc-24), [UC-31](user-context-register.md#uc-31), [UC-39](user-context-register.md#uc-39), [UC-55](user-context-register.md#uc-55), [UC-56](user-context-register.md#uc-56), [UC-57](user-context-register.md#uc-57), [UC-59](user-context-register.md#uc-59), [UC-60](user-context-register.md#uc-60), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-64](user-context-register.md#uc-64), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [DR-05.3](../R02-data-resource/R02.10-cross-workspace-portability.md#dr-05-3); [DR-05.4](../R02-data-resource/R02.10-cross-workspace-portability.md#dr-05-4); [DR-07.1](../R02-data-resource/R02.03-personal-learning-data.md#dr-07-1); [DR-07.5](../R02-data-resource/R02.07-lifecycle-version-history.md#dr-07-5); [DR-09](../R02-data-resource/R02.01-resource-vs-data.md#dr-09).
- Requirement / boundary: Package là thiết lập tái sử dụng có ích, không bắt buộc; cho phép direct use, compatible combinations, optional plan template; plan là intended activities theo thời gian, khác thực tế. Tool descriptive; Extension chưa là đối tượng quản lý độc lập. Topic collection differs from supplementary reusable Package; Module may offer packages without equating Module with Package. Template is reusable initial structure/layout; Contract defines semantics and permitted config; config values (theme/template/speed/limits) can vary without altering contract. Package optional and config-only reuse by default; no secrets. Workspace specifies purpose; Package optional reusable composition, not purpose or mandatory container. Curriculum vs live plan; template vs validated config vs contract; system/user origin independent of kind.
- Acceptance candidates (NOT_RUN): Tạo plan grammar với quiz; dùng flashcard+writing mà không tạo package; tái sử dụng config cho sách/ngôn ngữ khác không copy lịch sử; gỡ/đổi thành phần giữ dữ liệu hợp lệ; conflict không tự ghi đè.
- Decision / coverage state: PROPOSED; compatibility/config lifecycle open after Chapter 12.17 consolidation.

<a name="br-14"></a>

### BR-14 — Learning evidence, reflection & progress
- Source intent: [UC-10](user-context-register.md#uc-10), [UC-12](user-context-register.md#uc-12), [UC-14](user-context-register.md#uc-14), [UC-34](user-context-register.md#uc-34), [UC-36](user-context-register.md#uc-36), [UC-37](user-context-register.md#uc-37), [UC-45](user-context-register.md#uc-45), [UC-59](user-context-register.md#uc-59), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [DR-08.1](../R02-data-resource/R02.03-personal-learning-data.md#dr-08-1); [DR-08.2](../R02-data-resource/R02.03-personal-learning-data.md#dr-08-2); [DR-08.3](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-08-3); [DR-08.4](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-08-4); [DR-03.2](../R02-data-resource/R02.03-personal-learning-data.md#dr-03-2).
- Requirement / boundary: Phân biệt observation/self-report/inference/assessment, independent/assisted work, actual conditions và source. Progress là diễn giải có căn cứ và sửa được, không tự suy từ usage, thời gian, highlight hay số từ. Assessment criteria/rubric, attempt, submission, score and feedback distinct; later resource revision must not rewrite prior evidence. Reading completion/suggestion/saved item not mastery; old results tied to actual versions/criteria. Profile distinguishes goal/self-report/assessment/authorized evidence; no automatic level promotion or global Team aggregation.
- Acceptance candidates (NOT_RUN): AI sửa essay không chứng minh năng lực viết; cued recall khác unaided recall; phản hồi/attempt sau giữ version; unknown remains unknown.
- Decision / coverage state: PROPOSED; no metric or scoring model approved.

<a name="br-15"></a>

### BR-15 — Time, budget & recap
- Source intent: [UC-04](user-context-register.md#uc-04), [UC-10](user-context-register.md#uc-10), [UC-11](user-context-register.md#uc-11), [UC-12](user-context-register.md#uc-12), [UC-13](user-context-register.md#uc-13).
- Existing anchors: [DR-09.2](../R02-data-resource/R02.03-personal-learning-data.md#dr-09-2); [DR-09.6](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-09-6); [DR-08.1](../R02-data-resource/R02.03-personal-learning-data.md#dr-08-1); [DR-10.2](../R02-data-resource/R02.03-personal-learning-data.md#dr-10-2).
- Requirement / boundary: Thời gian khai báo, quan sát và suy ra phải phân biệt; nội dung phụ trợ không lấn tác vụ chính; tổng kết có chủ đích. Chưa có chính sách timer/overlap/recap.
- Acceptance candidates (NOT_RUN): Hai timer chồng lấn không được cộng mù; idle không tự suy focus; correction rõ; recap không đánh đồng hoạt động với thành thạo.
- Decision / coverage state: GAP UC-11/13; PARTIAL budget/analytics.

<a name="br-16"></a>

### BR-16 — Daily signature, novelty & recommendation
- Source intent: [UC-01](user-context-register.md#uc-01), [UC-02](user-context-register.md#uc-02), [UC-03](user-context-register.md#uc-03), [UC-04](user-context-register.md#uc-04), [UC-63](user-context-register.md#uc-63).
- Existing anchors: [DR-09.2](../R02-data-resource/R02.03-personal-learning-data.md#dr-09-2); [DR-09.6](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-09-6); [DR-08.3](../R02-data-resource/R02.08-personal-knowledge-evidence.md#dr-08-3); [DR-04.3](../R02-data-resource/R02.06-organization-discovery.md#dr-04-3).
- Requirement / boundary: Câu chữ theo ngày có giá trị ngôn ngữ; nội dung mới khác intentional review; gợi ý theo context, budget. Chính sách timezone, novelty/equivalence và recommendation chưa chốt. Recommendations may use selected eligible profile needs/curriculum; decline allowed; prior novelty gaps remain.
- Acceptance candidates (NOT_RUN): Cùng ngày signature ổn định theo scope đã quyết định; nội dung mới không bị lẫn với deliberate repeat; từ chối gợi ý không cản việc học. Cửa sổ chống lặp còn mở.
- Decision / coverage state: GAP UC-01/02; PARTIAL UC-03/04.

<a name="br-17"></a>

### BR-17 — Teaching, curriculum & distribution
- Source intent: [UC-05](user-context-register.md#uc-05), [UC-15](user-context-register.md#uc-15), [UC-16](user-context-register.md#uc-16), [UC-17](user-context-register.md#uc-17), [UC-19](user-context-register.md#uc-19), [UC-20](user-context-register.md#uc-20), [UC-33](user-context-register.md#uc-33), [UC-34](user-context-register.md#uc-34), [UC-50](user-context-register.md#uc-50), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63), [UC-64](user-context-register.md#uc-64).
- Existing anchors: [DR-07.2](../R02-data-resource/R02.04-ownership-authority-scope.md#dr-07-2); [DR-07.3](../R02-data-resource/R02.06-organization-discovery.md#dr-07-3); [DR-07.8](../R02-data-resource/R02.11-concurrent-operations.md#dr-07-8); [DR-07.9](../R02-data-resource/R02.11-concurrent-operations.md#dr-07-9); [DR-09.3](../R02-data-resource/R02.04-ownership-authority-scope.md#dr-09-3); [TW-03](../../engineering/database/team-collaboration.md#tw-03).
- Requirement / boundary: Giáo viên tái sử dụng giáo trình có sẵn, cấu hình phần cần thiết, tự học/guided/scheduled/assignment là các intent khác nhau; không ép giao lại hằng ngày; nộp bài gắn revision/actor/context và quyền. Reuse quiz/exam/slide material with local assignments and audience settings; protected answer key, actual submissions and rubric-based scoring require separate authority. Same authoring/runtime templates accept different content; activity settings may vary by audience/time/participation. Full or partial curriculum reuse with independent schedules/activities/attempts and scope.
- Acceptance candidates (NOT_RUN): Hai lớp dùng cùng curriculum khác schedule/attempt; teacher xem submitted revision không private drafts; retry không duplicate; paper work có nguồn/scan riêng. Distribution/deadline/recipient chưa quyết định.
- Decision / coverage state: GAP UC-20; PARTIAL teaching/assessment; Chapters 13/14 not advanced.

<a name="br-18"></a>

### BR-18 — Team authority & resource sharing
- Source intent: [UC-16](user-context-register.md#uc-16), [UC-37](user-context-register.md#uc-37), [UC-38](user-context-register.md#uc-38), [UC-42](user-context-register.md#uc-42), [UC-50](user-context-register.md#uc-50), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-64](user-context-register.md#uc-64), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [BC-D31](../../../DECISIONS.md#bc-d31); [TW-03](../../engineering/database/team-collaboration.md#tw-03); [TW-04](../../engineering/database/team-collaboration.md#tw-04); [TW-05](../../engineering/database/team-collaboration.md#tw-05); [DR-06.2](../R02-data-resource/R02.09-sharing-resource-access.md#dr-06-2); [DR-06.3](../R02-data-resource/R02.09-sharing-resource-access.md#dr-06-3); [DR-06.4](../R02-data-resource/R02.09-sharing-resource-access.md#dr-06-4); [DR-06.5](../R02-data-resource/R02.09-sharing-resource-access.md#dr-06-5).
- Requirement / boundary: Team giữ governance/control/review; membership khác object permission; explicit action/audience/allowed use; no independent personal workspace invitation or workspace_members. Auth alone not authority. Authoring rights/custody, discoverability, use, edit, publish and grading authority separate; Module does not own all artifacts or grant Team membership. Participant limit and access codes are scoped policy-sensitive settings; no implicit membership or reusable credential. Field-specific authority; Team mandate cannot be overridden by user preference; source grants not membership.
- Acceptance candidates (NOT_RUN): Share note without membership; role không đọc tất cả private drafts; revoke one path còn grant độc lập hợp lệ; Team exit chấm dứt dependent access, không tự xóa mọi records.
- Decision / coverage state: USER_DIRECTION boundary; matrix and retention PROPOSED.

<a name="br-19"></a>

### BR-19 — Bounded guest & guardian-managed learning
- Source intent: [UC-16](user-context-register.md#uc-16), [UC-33](user-context-register.md#uc-33), [UC-50](user-context-register.md#uc-50), [UC-51](user-context-register.md#uc-51), [UC-54](user-context-register.md#uc-54), [UC-62](user-context-register.md#uc-62).
- Existing anchors: [DR-04.2](../R02-data-resource/R02.04-ownership-authority-scope.md#dr-04-2); [DR-06.4](../R02-data-resource/R02.09-sharing-resource-access.md#dr-06-4); [DR-07.8](../R02-data-resource/R02.11-concurrent-operations.md#dr-07-8); [DR-10.10](../R02-data-resource/R02.14-privacy-retention-deletion.md#dr-10-10); [DR-10.11](../R02-data-resource/R02.14-privacy-retention-deletion.md#dr-10-11); [BC-D31](../../../DECISIONS.md#bc-d31).
- Requirement / boundary: Xem xét học sinh không có account riêng, bounded link/code/name cho activity trong teacher workspace; learner khác account holder; không coi đây là public workspace membership. Chưa có approval identity/guardian/privacy/lifecycle. Participation code does not resolve guest identity/guardian policy UC-54.
- Acceptance candidates (NOT_RUN): Link hết hạn deny new use; committed submission có scope/retention hợp lệ; không lộ tài liệu khác; code/name không chứng minh danh tính longitudinal. Cần review legal/security trước dữ liệu trẻ.
- Decision / coverage state: GAP UC-54; BLOCKED for real child data.

<a name="br-20"></a>

### BR-20 — AI, mascot & action-oriented assistance
- Source intent: [UC-06](user-context-register.md#uc-06), [UC-07](user-context-register.md#uc-07), [UC-08](user-context-register.md#uc-08), [UC-22](user-context-register.md#uc-22), [UC-46](user-context-register.md#uc-46), [UC-62](user-context-register.md#uc-62).
- Existing anchors: [DR-04.6](../R02-data-resource/R02.13-ai-data-context.md#dr-04-6); [DR-03.5](../R02-data-resource/R02.13-ai-data-context.md#dr-03-5); [DR-09.9](../R02-data-resource/R02.13-ai-data-context.md#dr-09-9); [DR-10.9](../R02-data-resource/R02.13-ai-data-context.md#dr-10-9); [BC-D21](../../../DECISIONS.md#bc-d21).
- Requirement / boundary: AI optional và scoped theo task; mascot/UI chỉ dẫn có ý nghĩa, không tạo quyền; generated khác applied; preserve original, source and assistance. Không bắt AI classify/transform toàn bộ. Optional source-linked language suggestions; identify generated vs verified, no forced AI.
- Acceptance candidates (NOT_RUN): Ask explanation selected sentence only; unavailable AI không chặn manual learning; suggestion không tự apply; unauthorized context/mutation denied; mascot-to-capability UX unresolved.
- Decision / coverage state: PROPOSED; Chapter 14 deferred.

<a name="br-21"></a>

### BR-21 — Durability, change & concurrent operations
- Source intent: [UC-24](user-context-register.md#uc-24), [UC-37](user-context-register.md#uc-37), [UC-44](user-context-register.md#uc-44), [UC-48](user-context-register.md#uc-48), [UC-49](user-context-register.md#uc-49), [UC-55](user-context-register.md#uc-55), [UC-56](user-context-register.md#uc-56), [UC-59](user-context-register.md#uc-59), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-64](user-context-register.md#uc-64), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [DR-04.4](../R02-data-resource/R02.11-concurrent-operations.md#dr-04-4); [DR-07.4](../R02-data-resource/R02.07-lifecycle-version-history.md#dr-07-4); [DR-07.5](../R02-data-resource/R02.07-lifecycle-version-history.md#dr-07-5); [DR-07.7](../R02-data-resource/R02.11-concurrent-operations.md#dr-07-7); [DR-07.8](../R02-data-resource/R02.11-concurrent-operations.md#dr-07-8); [DR-07.9](../R02-data-resource/R02.11-concurrent-operations.md#dr-07-9); [DR-10.7](../R02-data-resource/R02.11-concurrent-operations.md#dr-10-7).
- Requirement / boundary: Context switch, repeated delivery, meaningful concurrent edits, revoke/save recovery phải giữ đúng origin và effect; removal/archive/revoke/delete phân biệt, settings không cấp working grant; không mặc định đồng bộ mọi thứ. Shared resource editing and delivered version/attempt consistency: explicit edit vs copy, no silent rewrite of history or duplicated effect. Contract/template version changes must not silently rewrite existing outputs; new source has independent progress/anchors. Separate definition/config/execution lifecycles; compatible upgrade preserves old results; explicit conflict and truthful failure.
- Acceptance candidates (NOT_RUN): Late response A không vào B; stale revision conflict; retry lost response one intended effect; no phantom success; removal leaves eligible outputs; restore không phục hồi grant revoked.
- Decision / coverage state: PROPOSED; runtime NOT_RUN.

<a name="br-22"></a>

### BR-22 — Privacy, rights, export & retention
- Source intent: [UC-30](user-context-register.md#uc-30), [UC-34](user-context-register.md#uc-34), [UC-37](user-context-register.md#uc-37), [UC-38](user-context-register.md#uc-38), [UC-44](user-context-register.md#uc-44), [UC-54](user-context-register.md#uc-54), [UC-59](user-context-register.md#uc-59), [UC-61](user-context-register.md#uc-61), [UC-62](user-context-register.md#uc-62), [UC-63](user-context-register.md#uc-63).
- Existing anchors: [DR-10](../R02-data-resource/R02.01-resource-vs-data.md#dr-10); [DR-10.4](../R02-data-resource/R02.05-reference-content-granularity.md#dr-10-4); [DR-10.8](../R02-data-resource/R02.12-external-resources-integrations.md#dr-10-8); [DR-10.10](../R02-data-resource/R02.14-privacy-retention-deletion.md#dr-10-10); [DR-10.11](../R02-data-resource/R02.14-privacy-retention-deletion.md#dr-10-11); [DR-10.12](../R02-data-resource/R02.14-privacy-retention-deletion.md#dr-10-12); [DR-05.6](../R02-data-resource/R02.10-cross-workspace-portability.md#dr-05-6); [DR-07.12](../R02-data-resource/R02.14-privacy-retention-deletion.md#dr-07-12).
- Requirement / boundary: Capture tối thiểu đúng mục đích; nguồn ngoài có local+provider authority; access/revoke/closure/disposal theo quyền, retention và đối tượng dữ liệu; không export lịch sử người khác, không tái dùng recording cho profiling. Module-authored material and workspace activity data have different rights/retention; no blanket publication, cross-context disclosure or unauthorized IELTS content distribution. Lookup history retention purpose/consent and rights; no private data or access secrets in reusable setup. No automatic profile/history disclosure, credential reuse, or blanket deletion.
- Acceptance candidates (NOT_RUN): Export selected eligible note with lineage; revoked source no snippet leakage; account close ends sessions/connection and scoped disposition; pending backup/provider disposal không claim erased.
- Decision / coverage state: PROPOSED; legal/retention policy open.

<a name="br-23"></a>

### BR-23 — Documentation, traceability & review gate
- Source intent: [UC-25](user-context-register.md#uc-25), [UC-26](user-context-register.md#uc-26), [UC-47](user-context-register.md#uc-47), [UC-48](user-context-register.md#uc-48), [UC-52](user-context-register.md#uc-52), [UC-57](user-context-register.md#uc-57), [UC-65](user-context-register.md#uc-65).
- Existing anchors: [ENG-14](../../engineering/requirements.md#eng-14); [ENG-15](../../engineering/requirements.md#eng-15); [BC-D07](../../../DECISIONS.md#bc-d07); [BC-D12](../../../DECISIONS.md#bc-d12).
- Requirement / boundary: User direction, proposal, accepted decision, evidence và implementation status tách riêng; repository versioned, Docs review; record source-intent and acceptance case; preserve IDs, explicit supersession and pause checkpoint. Current Chapter 12 baseline and review gate; no implementation approval or test claims.
- Acceptance candidates (NOT_RUN): New agent reads HEAD, decisions, requirement, UC and evidence; all 65 UC mapped; verify readback of relevant sources; no promotion from continuation or static crosswalk; independent-agent transfer unverified.
- Decision / coverage state: USER_DIRECTION; cross-account evaluation NOT_RUN.

## 4. Review gates and unresolved decisions
Previous 62 classifications preserved; UC-63–65 PARTIAL added: 65 UC total, 18 DIRECT, 40 PARTIAL, 6 GAP, 1 CONFLICT. No coverage promotion from documentation alone.
| UC | Open issue | BR |
|---|---|---|
| UC-01 | Daily signature scope/timezone/stability | BR-16 |
| UC-02 | Novelty window/equivalence vs deliberate review | BR-16 |
| UC-11 | Timer overlap and reconciliation | BR-15 |
| UC-13 | Recap and recognition policy | BR-15 |
| UC-20 | Reusable curriculum distribution without repeated assignments | BR-17 |
| UC-54 | Bounded guest identity, guardian, privacy, retained submission | BR-19 |
| UC-43 | Team establishment vs initial Workspace atomic creation / cardinality | BR-04 |
Further review: UC-53 provisioning, UC-55 identity/naming/config depth, UC-56–65 capability/authoring/reuse/profile/composition boundary, compatible formats/voices/alignment, scope/rights and composition. R02.16/RV-01–12 remain open. No minimum fixed feature catalog, scope/priority/MVP, data schema, permission matrix, numerical KPI, or implementation order decided. All existing DR definitions remain PROPOSED. Chapter 13/14 not completed; Chapter 12 consolidated through 12.17; no implementation authorized.
## 5. End-to-end scenarios
S01: system Books → eligible Workspace → choose authorized book → read/lookup/highlight/save → resume. S02: import text PDF → same compatible core actions; unsupported/scan fallback explicit. S03: select book-local records → same or chosen authorized Workspace → independent flashcards/writing/speaking/reread → separate attempts. S04: intentional grammar plan + quiz; combine, skip, reorder methods; save reusable Package only if useful. S05: reuse config for another language/book, not history; remove safely. S06: team curriculum reuse with distinct learner attempts, rights and scope. S07: stale tab, revoked rights, failed import, duplicate retry cannot silently overwrite/disclose. S08: paper work and optional AI-assisted feedback maintain provenance. S09: guest and guardian scenario remains blocked for deployment. S10: compare with simple tool baseline; measure friction and actual learning separately.
## 6. Traceability index
Each BR owns its Source intent list in §3. The [UC-to-BR matrix](requirement-traceability.md#uc-to-br-traceability) is the reverse lookup. The 65 UC and 23 BR have 210 links checked in both directions.

## 7. Checkpoint and authority
Read root DECISIONS (BC-D31/32; D01–04), product-context, R01, R02 index/canonical DR, business Chapters 1–12, UC register and crosswalk together. Historical statements superseded at 12.11 are retained only as research history; current glossary and review baseline take precedence over old terminology, not accepted canonical policy. Implementation requires explicit scope/owner review, concrete compatibility/authority and failure semantics, followed by source and executed acceptance evidence. User requested Chapter 12 consolidation at 12.17; do not continue R02.16, Chapter 13/14, database or code automatically.

## 8. System Module authoring and Workspace reuse (UC-61)
Status: USER_DIRECTION on separation and reuse; detailed operating contract PROPOSED. 2026-12-11. No 12.12 continuation or architecture implementation.

**User intent:** BESCOM develops substantial system Modules independently of individual Workspaces: Books, Quiz/Quizlet-like authoring, Slides/Presentation, exam authoring, assessment/scoring, IELTS materials and curated supplementary thematic offerings. A User can create a reusable quiz inside a system Module, save it, then use it in selected Workspaces. Shared concepts and capability infrastructure should be consistent between Module and Workspace, not rebuilt separately. Examples are desired product directions, not feature claims about named external products or committed catalog.

**Responsibility boundaries**
- System Module: BESCOM-provided specialized product experience and domain capabilities; can provide discovery, authoring, preview, validation, resource management, execution or assessment depending on its purpose. A Module need not have a curated catalog (e.g. authoring studio), and is not inherently a Package, Workspace, owner, or separate deployed service.
- Resource: authored or provided reusable artifact (Quiz Set, Question Bank, Slide Deck, Exam Paper, Rubric, Book, permitted excerpt). Separate definition from version, representation, source rights and actual use. BESCOM owns/provides the capability; authorship, custody, rights holder, and authorized scope of each artifact may differ. User/Team/platform resources not automatically public.
- Library: logical authorized discovery and selection, including artifacts produced through Modules. Personal/Team collections and platform catalog can reference same eligible artifact; no grant from listing.
- Workspace: actual purpose-specific work scope, role/authority, local arrangement, references or permitted independent copies, assigned activity, schedule, attempts, presentation session, submissions, grading outcomes and progress. It can invoke Module capabilities in context (embedded or linked UX not decided), without recreating editor, player, quiz runtime, scoring mechanism or cloning entire Module. User may open same Module from different Workspace contexts; actual records and authorization remain separate.
- Shared capabilities/infrastructure: common content identity, versioning/provenance, authorization, catalog/search, supported format/rendering, save/resume, evaluation contracts and actual activity attribution. Specialized authoring/running/assessment belongs to corresponding domain capability; shared semantic contracts do not require one universal resource schema, one engine, plugin framework, microservices or separate UI app. Language lookup/highlight remain compatible defaults. Tool/Extension descriptive; Kit independently useful practice capability; Package optional reusable composition, may reference Module capabilities, artifacts, settings and plan templates. Topic Collection = set of material; not automatically Package; a supplied thematic package adds purposeful reusable organization. A Module may supply several Packages or use none. No mandatory Module→Package→Kit→Resource ownership tree.

**Authoring scope and UC-51:** user explicitly wants Module separated from destination Workspace and save-before-use. Need not create/choose target learning Workspace before creating a reusable resource. Distinguish authorized authoring context (creator and User/Team/platform custody) from later destination Workspace; do not make Module an owner or allow unscoped mutations. Existing UC-51 says actual work needs an eligible Workspace. Whether authoring in Module resolves an existing authoring Workspace or is permitted as explicit User/Team resource-management context outside Workspace is an open boundary decision, not silently overridden. Until decided, actual learning/teaching work must resolve eligible Workspace; current research does not impose a new authoring Workspace or blanket permission to work outside one. Navigation access and persistence authority are separate.

**Example lifecycle:** teacher opens Quiz Studio → creates ten questions/quiz definition → validates and saves authorized reusable Resource (draft/usable release distinction when meaningful) → Library or direct selection → selects eligible class Workspace, chooses reference to a specified version or permitted independent copy → configures activity (audience, time, mode, settings) → learners execute Quiz → independent attempts/answers → assessment tied to actual attempt, resource version and criteria → feedback and follow-up. Another Workspace may use same quiz with different settings and learners. Source updates must not silently rewrite delivered attempts or scoring. Reuse does not imply transferring answers or private history. A teacher can edit an eligible quiz after opening it from Workspace if authorized, using same capability; edit shared definition vs local copy must be explicit. Do not require going to Library or leaving Workspace for every edit.
 
| Module (illustrative) | Reusable Resource | Workspace use | Actual output |
|---|---|---|---|
| Books | Book, authorized excerpt | Reading, review and selected practice | Reading state, saved words, notes |
| Quiz Studio | Quiz Set, Question Bank | Self-study/assignment/practice | Attempt, answers, feedback |
| Slides Studio | Slide Deck, permitted media | Present, explain or speaking practice | Presentation/session, recording if selected |
| Exam Studio / IELTS | Exam Paper, passage, audio, question set, answer key | Mock exam or targeted practice | Submission/attempt under actual conditions |
| Assessment | Rubric, criteria, evaluation template | Evaluate eligible submission/revision | Score/feedback with criteria/version/evaluator |
| Thematic offering | Topic Collection or optional Package (e.g. Travel English) | Combine selected material and learning approach | Independent practice results |

Quiz definition ≠ assignment/activity ≠ attempt ≠ score. Slide deck ≠ presentation event. Exam paper ≠ exam attempt ≠ assessment result. Rubric is reusable criteria; grading capability is not the score. Protected answer keys and assessment data are not ordinary learner-visible resource content. Teacher authority to score does not confer blanket access to private drafts. Personal and Team records and shared content grants remain distinct under BC-D31. Teaching/assessment detail deferred, no Chapter 13 continuation.

**Business acceptance candidates (NOT_RUN):**
- M01: Create and save quiz before choosing a destination; confirm origin/custody; authoring context policy must be resolved before approving write behavior.
- M02: Select one quiz for two eligible Workspaces; independent activity settings/attempts, no duplicate definition unless explicit copy, no private answers crossing scopes.
- M03: Author revises quiz after assignment or completed attempt; preserve delivered version and score criteria; distinguish new use from existing use; no silent update.
- M04: From Workspace, edit eligible shared definition or copy explicitly with appropriate authority; deny unauthorized write, do not expose unrelated resources.
- M05: Create slide deck once; use in two presentations or speaking exercises; presentation records independent from deck.
- M06: Choose exam material/IELTS practice; retain source and version, restricted answer key stays inaccessible to learner where required; no automatic license to reproduce third-party material.
- M07: Score a submitted revision with appropriate rubric; retain evaluator, criteria version, actual submission and assistance distinctions; regrading does not rewrite original evidence.
- M08: Topic collection can be used directly or optional purposeful Package applied; no required installation, fixed skill combination, or recreation of Module infrastructure.
- M09: Remove association, revoke access or archive source; preserve permitted independent records; apply source rights and retention rather than blanket deletion or continued access.
- M10: Direct use of Module-provided capability or resource from Workspace and Module UI uses consistent business semantics; no mandatory duplicate authoring flow or automatic ownership transfer.

Trace: UC-61 (new PARTIAL), UC-15/16/19/20/21/35/38/39/40/51/56/58/59/60; BR-05/06/07/11/12/13/14/17/18/21/22; DR-01.1, DR-01.2, DR-02.2, DR-03.4, DR-04.2, DR-05.3, DR-05.4, DR-06.2, DR-06.3, DR-07.2, DR-07.5, DR-08.1, DR-09, DR-10.3, DR-10.8. No new canonical DR, no approval of specific architecture, storage, UI or release policy. Hold at 12.11.

## 9. Bidirectional Module reuse and common contracts (UC-62)
### 12.11.3. Bidirectional Module reuse, common contracts and configuration — UC-62

Status: USER_DIRECTION for reuse of reading experience and independent follow-up learning; detailed contracts PROPOSED. 2026-12-11. Review hold at 12.11.

User intent: open a system book, read, highlight, look up and save vocabulary. At page/section completion or on demand see useful vocabulary, idioms, sentence patterns and grammar, review personal lookups/saves, resume until book completion. Select material for a destination Workspace to practice independently (flashcards, grammar, writing, speaking etc.). Later import own document into Workspace and apply the same compatible Books Module reading experience, replacing source content rather than rebuilding tools. System Modules offer reusable capabilities, templates, contracts and optional packages; actual content, presentation and permitted configuration can vary. User examples include colors, templates, participation count and access codes. The previous discussion of module-provided authoring templates/contracts/packages is consolidated here, not a new technical architecture.

**Two directions of reuse:** (1) Resource/data continuity: select eligible book-context material for independent learning in chosen Workspace; (2) capability continuity: open imported compatible Resource using the same Module capabilities and reusable configuration/template, without requiring a system catalog book or duplicating implementation. A Module can be opened directly or invoked in Workspace. Books catalog and reading experience are distinguishable responsibilities within the Module, not mandatory separate entities.

**Stable versus variable:**
| Layer | Responsibility | Examples |
|---|---|---|
| Platform | Shared infrastructure/semantics | identity, rights, persistence, retrieval, provenance, activity attribution |
| Module | Specialized product capabilities, potentially authored templates/resources/packages | Books reading, Quiz authoring/runtime, Slides, Exam, Assessment |
| Contract | Semantic input/output, validation, permitted behavior and invariants, compatibility/version rules | readable text/anchor, quiz answer semantics, participant authorization, result attribution |
| Template | Reusable initial content structure or presentation/layout | reading layout, quiz format, slide layout, exam structure |
| Configuration | Permitted values for a particular context or reusable setup | color/theme, font, template choice, playback speed, review options, allowed participant limit, access mechanism |
| Resource | Actual content and source identity/version | book A, imported PDF B, quiz question set, slides |
| Package | Optional reusable composition of compatible capabilities, template/config and eligible resource references or input selection | book-review setup, grammar practice setup, thematic learning arrangement |
| Activity/record | Actual work and attributable output | page position, saved occurrence, quiz attempt, score, presentation |
Contract defines which configuration is legal and what it means; configuration does not itself change the contract. A contract may evolve with explicit compatibility/version handling, never silently reinterpret historic work. Theme changes do not change content identity; participant cap and access codes are policy-sensitive activity/access configuration, not generic cosmetic preferences. A code is a bounded credential/grant mechanism, not permission merely by possession without applicable validation; no raw secret in reusable template/package. Guest/guardian UC-54 unresolved. No requirement for universal configuration schema, template engine, plugin runtime or specific deployment.

**Reading lifecycle:** select/open book in eligible context (UC-51); read page/segment; task-native lookup/highlight/explicit save; on demand or page/section/book completion view source-bound summary of saved/lookup history (if retained under disclosed purpose/settings) and optional system-suggested useful language items. Distinguish looked-up, explicitly saved, highlighted, suggested and verified items; no automatic mastery or automatic bulk persistence. Suggested idioms, patterns and grammar are source/context-linked candidates, not necessarily user-selected facts; AI if used is optional and provenance-labelled, not required. Page/section boundaries may vary by format; source anchors remain meaningful. Resume position and local book records retained independently. Completion of reading is not mastery. No forced review page before continuing. Select eligible material for further practice (can occur before completion); explicit same/different destination, reference/copy/derive as permitted, preserve origin. Flashcard deck/questions are reusable material; recall/quiz/writing/speaking attempts separate from reading. No automatic transfer of all lookups/private history.

**Imported content:** import PDF/doc/reference into eligible Workspace; validate actual compatibility/rights; directly open with Books reading experience or choose it if alternatives meaningful; reuse default common capabilities and optional saved setup, change source binding only. New source has separate identity, anchors, highlights, progress and history; do not relabel or copy prior book records as if they belong to new content. Existing user vocabulary knowledge may be selectively linked where authorized, not assumed mastered or copied. Scanned PDF, inaccessible text or unsupported audio/alignment report limitations and offer eligible fallback. No compulsory installation or package creation.

**Illustrative operational contract (not API/schema):** compatible content + actor/authority + resource identity/version/segment + work context + validated configuration → reading/lookup/annotation/review actions → source-bound records and honest outcomes. Same semantic contract may be implemented with different UI, content formats and versions. Quiz template permits different questions/answers; runtime/score semantics stable for chosen contract; slide template accepts changed knowledge; presentation activity separate from deck. Template, module and resource versions are independent where relevant. Reuse compatible capability, not clone entire Module or force a new workspace. System-provided and user-defined Package follow same semantic responsibility; no mandatory separate entity.

**Acceptance candidates (NOT_RUN):**
- R01: Read system book; save word, idiom, sentence and highlight; page/section/book review distinguishes selected material and suggestions with source.
- R02: Resume reading without required recap or setup; review earlier lookup history only when legitimately retained; transient lookups may remain unsaved.
- R03: Select words and grammar examples for explicit eligible Workspace; flashcards/quiz produce separate records with provenance, no whole-history transfer.
- R04: Import compatible PDF and open same reading capabilities as system book; change source, retain compatible setup, no duplicate implementation/mandatory Kit installation.
- R05: New file starts independent source-specific position/annotations; old book records unchanged; no silent reanchor on source revision.
- R06: Same template with distinct content; validate input/output and correct execution; reject incompatible input or explain fallback.
- R07: Change reading colors/layout/speed without rewriting source, previous activity or shared contract.
- R08: Configure participant limit and access code only where relevant/authorized; enforce actual scope/expiry/revocation; no credential copying in template, no guest policy approval.
- R09: Reuse optional package with new resource; compatible config only by default, not earlier answers/highlights/history; preserve actual versions.
- R10: Suggested language analysis distinguishes system suggestion, learner selection and verified meaning; unavailable analysis does not prevent ordinary reading.
- R11: Quiz/Slides/Exam use same pattern of stable compatible capabilities and varying material/validated settings; historical attempts remain tied to actual versions/criteria.
- R12: Module/Workspace entry paths maintain same semantic authority and provenance; authoring scope under UC-51 still open, no implicit unscoped work.

Trace: UC-62 PARTIAL; UC-51/58/59/60/61; BR-02/03/05/06/07/08/09/10/11/12/13/14/17/18/19/20/21/22. Existing DR-01.1/01.2/01.4, DR-02.2, DR-03.1/03.2/03.4, DR-04.2, DR-05.3/05.4, DR-07.1/07.5, DR-08.1, DR-09/09.2/09.8/09.9, DR-10.3. No new canonical DR, technical contract, schema, implementation or executed acceptance. Hold at 12.11.

## 10. Chapter 12 final consolidation — current behavior and acceptance
User requests compact terminology, common levels and lifecycle. The six core product concepts below are the agreed direction for business vocabulary, not six database tables, services or mandatory screens. Platform, User/Team and Language are indispensable foundations/actors, not additional catalog items. Four levels are overlapping responsibility viewpoints, not hierarchy of ownership or deployment.
| Level | Responsibility | Examples |
|---|---|---|
| L0 Platform | Common semantic/runtime foundations and authority | Language, identity, rights, persistence, provenance, supported capabilities/contracts |
| L1 System | BESCOM-provided specialized experience/program | Books, Quiz, Slides, IELTS, English Levels, Conversation (illustrative) |
| L2 Composition | Reusable material/definitions and authorized discovery; may originate from System, User or Team | Resource, Kit, Package, template, curriculum, Library; contract governs supported use, not a catalog item |
| L3 Working environment | Owned context, purpose, selected resources/config and actual activities/records | Personal or Team Workspace |
| Core object | Purpose | Lifecycle / responsibility boundary |
|---|---|---|
| Module | Prepared specialized product capability/experience, optionally catalog/authoring/program | Develop→release→provide→improve/retire; no artifact custody, workspace dependency or duplicate engine implied |
| Workspace | Actual owned working environment | Establish→organize→work→accumulate→adapt→archive/disposition; independently scoped; no purpose-based types |
| Resource | Identified material/authorized reference | Create/import→save/version→use/reuse→archive/dispose under rights; source/version/representation/anchor distinguished |
| Library | Authorized discovery and selection | Discover→select→find again; interaction not mandatory persisted entity or owner/grant |
| Kit | Independently useful reusable practice/work capability | Define/provide→select/configure when useful→practice; execution records separate, no required installation |
| Package | Optional reusable arrangement | Compose/save→apply compatible setup→adapt/version/retire; not Workspace or actual plan/history |
Common terms: Topic (subject), Level (classification or justified assessment—separate), Knowledge (linguistic content), Skill (human ability), Method (approach), Capability (supported action), Contract (semantic invariants and permitted config), Template (initial structure/layout), Configuration (actual values), Curriculum (organized goals/content), Plan (intended activity/time), Activity (actual action), Record (retained observation/artifact), Evidence (claim-relative support), Profile (learner goal/preferences/authorized evidence view). Tool/Extension/Application descriptive. No obligatory independent entity for each.
```mermaid
flowchart TD
 B[Platform foundations] --> M[System Modules]
 B --> C[Shared capabilities and contracts]
 M --> R[Eligible reusable resources and definitions]
 U[User or Team] --> R
 U -->|ownership / Team boundary| W[Eligible Workspace]
 R --> L[Authorized discovery]
 L -->|select or direct use| W
 C --> W
 M -->|invoke compatible experience| W
 W --> A[Actual activity with scoped config]
 A --> E[Records and evidence]
 E -->|explicit eligible selection| R
 W -->|optional reusable setup| P[Package]
 P -->|compatible apply| W
```
Relationships: ownership User/Team→Workspace; provision BESCOM→Module/capability; composition Package→eligible setup; discovery Library→eligible offering; resource reference Workspace→Resource; execution Activity→record; selected derivation record→new reusable material. Not one containment chain.
**Final behavioral review matrix (F01–F16, NOT_RUN):**
| Case | Preconditions / action | Expected and negative boundary | BR |
|---|---|---|---|
| <a name="f01"></a>F01 | Create own Workspace with no specialized Module | Begin supported direct work; no compulsory Package, skill type or catalog | [BR-03](#br-03), [BR-04](#br-04), [BR-07](#br-07), [BR-13](#br-13) |
| <a name="f02"></a>F02 | System book vs compatible imported PDF | Same default read/lookup/highlight/save; new source state, old records intact; scan limitation explicit | [BR-05](#br-05), [BR-07](#br-07), [BR-08](#br-08), [BR-09](#br-09), [BR-10](#br-10) |
| <a name="f03"></a>F03 | Review page/book | Distinguish looked-up/saved/highlight/suggested items, source anchors; no forced recap or mastery | [BR-02](#br-02), [BR-10](#br-10), [BR-14](#br-14) |
| <a name="f04"></a>F04 | Select vocabulary/sentence/pattern to eligible destination | Independent recall/quiz/writing/speaking, selected lineage; no bulk history transfer | [BR-11](#br-11), [BR-12](#br-12), [BR-22](#br-22) |
| <a name="f05"></a>F05 | Author quiz/deck and select two Workspaces | Shared definition/capability, different attempts/settings; authoring scope must be resolved before actual writes outside Workspace | [BR-03](#br-03), [BR-05](#br-05), [BR-07](#br-07), [BR-12](#br-12), [BR-17](#br-17) |
| <a name="f06"></a>F06 | Adopt part of system curriculum or own curriculum | Use chosen units/method; no forced sequence, no source mutation | [BR-07](#br-07), [BR-11](#br-11), [BR-13](#br-13), [BR-17](#br-17) |
| <a name="f07"></a>F07 | Same topic template, new content | Valid compatible inputs/outputs; invalid/unsupported reported; no fake capability | [BR-02](#br-02), [BR-07](#br-07), [BR-11](#br-11), [BR-13](#br-13) |
| <a name="f08"></a>F08 | Save optional setup then apply in another language | Compatible settings/reference selection only, no automatic private data, secrets or results | [BR-12](#br-12), [BR-13](#br-13), [BR-22](#br-22) |
| <a name="f09"></a>F09 | Change local font/appearance | Source, contract and other contexts unchanged; mandated Team rule cannot be overwritten | [BR-13](#br-13), [BR-18](#br-18), [BR-21](#br-21) |
| <a name="f10"></a>F10 | Quiz release or content revision | Preserve delivered version/criteria; explicit migration or truthful limitation; no score rewrite | [BR-05](#br-05), [BR-14](#br-14), [BR-21](#br-21) |
| <a name="f11"></a>F11 | Same curriculum for self-study and class | Distinct actor, audience, schedule, submission, feedback; no access grant from shared content | [BR-17](#br-17), [BR-18](#br-18), [BR-19](#br-19) |
| <a name="f12"></a>F12 | Profile recommends level | Disclosed relevant inputs; learner can decline; self-report vs evidence separate; no private Team aggregation | [BR-02](#br-02), [BR-14](#br-14), [BR-16](#br-16), [BR-22](#br-22) |
| <a name="f13"></a>F13 | Remove package/resource association or revoke | Preserve eligible records; current rights govern retrieval, no blanket deletion or restored grant | [BR-12](#br-12), [BR-18](#br-18), [BR-21](#br-21), [BR-22](#br-22) |
| <a name="f14"></a>F14 | Switch Workspace during save/assessment, retry | Origin-bound result; no duplicate effect, overwrite or disclosure | [BR-03](#br-03), [BR-21](#br-21), [BR-22](#br-22) |
| <a name="f15"></a>F15 | Attempt unsupported participant/code/config | Deny/explain scope; no credential copying, no approved guest policy | [BR-18](#br-18), [BR-19](#br-19), [BR-22](#br-22) |
| <a name="f16"></a>F16 | Compare same task with paper/Docs/basic tool | Observe setup, resume, retrieval, errors and independent learning evidence; no empirical benefit assumed | [BR-01](#br-01), [BR-23](#br-23) |
**Decision status:** user requested close/consolidate Chapter 12 vocabulary and behavioral direction. Treat this as the current product baseline; retain detailed BR/DR status and unresolved policies, no blanket acceptance of proposed implementations. Previous 12.11 HOLD superseded for documentation only by this requested consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT); 23 BR, 77 DR unchanged. UC-43 Team creation/cardinality conflict; UC-51 authoring scope, UC-54 guest/privacy, UC-53/55 provisioning/identity, UC-01/02/11/13/20/54 gaps and R02.16/RV-01–12 remain open. Profile/level, concrete compatibility, configuration authority, release/retention and curriculum/assessment details pending. No code/schema/deployment change, empirical study or executed tests. Chapter 12 consolidated at 12.17; next work requires explicit scope; recommended review R02.16 and unresolved decisions before physical design, Chapter 13/14 separately.

See [Chapter 12.12–12.17](12-library-module-kit-package.md) for detailed session rationale; CC/LC candidates are review locators, not new BR or DR.
