# Business Requirements Baseline — checkpoint 12.11
Date: 2026-12-11 | Status: REVIEW BASELINE / NOT APPROVED AS A WHOLE | Inspected base: 0a4d2f54c9a18136cda9212bcfad5121f3e3a3d0
Purpose: consolidate all registered user intents through 12.11, not begin 12.12. The BR IDs below are new **business-level review/acceptance locators**, not new canonical DR, ENG or TW requirements, feature counts, MVP commitments or implementation authorization. Existing DR/BC/TW/ENG definitions remain authoritative in their own files. UC register preserves user input; coverage crosswalk preserves existing semantic assessment. A direction explicitly stated by the user may constrain proposals without making all implementation details accepted.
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
| Module | Prepared specialized app-like experience, e.g. Books with catalog and core capabilities | Mandatory separate Application tier, owner or new workspace |
| Core capability | Compatible default action: view/read, contextual lookup with phonetics/pronunciation/audio when supported, highlight, save, note, search, resume | Installable tool for each action |
| Kit | Independent reusable practice/work experience when distinct selection/configuration is valuable | Every basic capability, skill, method or mandatory installation |
| Package | Optional reusable composition/configuration of compatible capabilities, methods and eligible material/defaults | Actual records, mandatory bundling, independent product |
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
### BR-01 — Product purpose & human agency
- Source intent: UC-27, UC-28, UC-29, UC-32, UC-45, UC-46, UC-52, UC-57.
- Existing anchors: BC-D01; BC-D04; DR-09; ENG-11.
- Requirement / boundary: Người học/giáo viên muốn hiểu, thực hành, sử dụng ngôn ngữ. Hệ thống phải cho phép bắt đầu tác vụ hữu ích với ít quản trị nhất; không bắt buộc focus/mode, AI hay tracking.
- Acceptance candidates (NOT_RUN): Cùng tác vụ đọc–ghi chú–quay lại trên công cụ thông thường và BESCOM; đo setup, switching, retrieval, recovery; đánh giá năng lực học riêng. Không suy luận hiệu quả từ số tính năng.
- Decision / coverage state: DIRECTION; evaluation NOT_RUN.

### BR-02 — Language knowledge & skill dimensions
- Source intent: UC-09, UC-14, UC-36, UC-41.
- Existing anchors: DR-01.3; DR-02.3; DR-08.3; BC-D01.
- Requirement / boundary: Biểu diễn ngôn ngữ, từ/cụm/nghĩa, cấu trúc, ngữ cảnh và phát âm tách khỏi tài liệu, công cụ và mức độ thành thạo; English first, multilingual-ready. Kỹ năng là chiều hoạt động không phải loại workspace hay account.
- Acceptance candidates (NOT_RUN): Cùng spelling khác nghĩa, cùng phrase nhiều nguồn; tra đúng ngữ cảnh, không clone theo skill; unknown level allowed.
- Decision / coverage state: PROPOSED; PARTIAL details.

### BR-03 — Actor, identity & working scope
- Source intent: UC-35, UC-42, UC-44, UC-49, UC-51.
- Existing anchors: BC-D31; BC-D32; TW-01; TW-04; DR-04.1; DR-04.4.
- Requirement / boundary: User là actor; Personal Workspace độc quyền User; Team là ranh giới cộng tác và membership. Actual work phải có Workspace hợp lệ; settings/preview không tự cấp quyền làm việc. Account session, tab, context và activity khác nhau.
- Acceptance candidates (NOT_RUN): Personal không mời thành viên; Team member quyền theo Team; tab đổi context không nhận kết quả từ context cũ; deny unauthorized target.
- Decision / coverage state: USER_DIRECTION; provisioning unresolved.

### BR-04 — Workspace creation, identity & lifecycle
- Source intent: UC-37, UC-43, UC-51, UC-53, UC-55.
- Existing anchors: BC-D30; BC-D31; BC-D32; TW-02; DR-07.5; DR-07.6; DR-04.4.
- Requirement / boundary: Workspace có mục đích, scope, cấu hình và lifecycle độc lập; tên hiển thị không phải identity; không tạo mới khi đổi tác vụ. Chưa quyết định default provisioning, Team-first Workspace cardinality, tên trùng, last workspace và archive.
- Acceptance candidates (NOT_RUN): Chọn đúng hai workspace trùng tên, resume đúng target; thử archive/restore không phục hồi quyền hết hạn. UC-43 chưa giải quyết: source tạo Team+first Workspace atomic nhưng intent lịch sử tách lifecycle.
- Decision / coverage state: CONFLICT UC-43; PARTIAL UC-53/55; BLOCKED for cardinality decision.

### BR-05 — Resource identity, representation & source
- Source intent: UC-05, UC-18, UC-22, UC-23, UC-30, UC-34, UC-38.
- Existing anchors: DR-01.1; DR-01.2; DR-01.4; DR-02.1; DR-03.1; DR-10.8.
- Requirement / boundary: Học liệu được phép dùng có identity/source/version/representation/context phân biệt; hỗ trợ link, sách giấy, file, nội dung tự tạo; metadata tối thiểu. Không yêu cầu số hóa toàn bộ, bulk processing hoặc tải nội dung không có quyền.
- Acceptance candidates (NOT_RUN): Sách giấy title/page hoạt động; PDF edition khác không tự gắn highlight; source unavailable flag; import lỗi không ghi đè; shared bytes không cấp quyền.
- Decision / coverage state: PROPOSED; preserve DIRECT directions.

### BR-06 — Library & contextual discovery
- Source intent: UC-03, UC-18, UC-21, UC-39, UC-55, UC-58.
- Existing anchors: DR-01.5; DR-04.3; DR-09.5; DR-10.5.
- Requirement / boundary: Library hiển thị học liệu, Module, Kit và Package tùy nhu cầu trong scope hợp lệ; discovery khác entitlement; collection là tổ chức, không copy. Gợi ý theo intent, ngôn ngữ, resource và compatibility; không cần qua Library mỗi buổi.
- Acceptance candidates (NOT_RUN): Tìm lại bằng title/phrase; cùng resource nhiều collection không nhân bản; revoked item không rò snippet/count; recommendation explain scope, no forced classification.
- Decision / coverage state: PROPOSED; recommendation policy PARTIAL.

### BR-07 — Prepared Module experience
- Source intent: UC-21, UC-35, UC-39, UC-40, UC-58.
- Existing anchors: BC-D03; DR-05.3; DR-09.3; DR-09.8.
- Requirement / boundary: Module là trải nghiệm đặc thù có sẵn, ví dụ Books: kho sách đủ quyền, khám phá, đọc/tiếp tục, book-local records. Module có thể phối hợp core và practice; Application chỉ mô tả quy mô; không thêm entity hoặc ownership layer bắt buộc.
- Acceptance candidates (NOT_RUN): Chọn sách có quyền và bắt đầu đọc trong Workspace hợp lệ; resume đúng sách, note gắn đúng nguồn; kho Module và Library tham chiếu cùng material.
- Decision / coverage state: PROPOSED; no catalog/licensing decision.

### BR-08 — Ready-to-use core capabilities
- Source intent: UC-23, UC-39, UC-40, UC-57, UC-59, UC-60.
- Existing anchors: DR-09; DR-09.1; DR-09.2; DR-09.4; DR-09.8.
- Requirement / boundary: Khi mở nội dung tương thích, cung cấp mặc định view/navigate, highlight, lookup contextual meaning, IPA/pronunciation, audio nếu có, save word/sentence, note, search, resume; không cài riêng Reader/Dictionary/Highlight. Tra cứu không nhất thiết lưu; không ép thiết lập.
- Acceptance candidates (NOT_RUN): Cùng hành vi trên book và PDF text; chọn từ thấy nghĩa/ngữ cảnh/phiên âm/audio khi hỗ trợ/lưu; PDF scan báo giới hạn, không fake text. Không bắt cài Kit/Extension.
- Decision / coverage state: USER_DIRECTION UC-60; detailed support PROPOSED.

### BR-09 — Reading audio & contextual controls
- Source intent: UC-23, UC-24, UC-59, UC-60.
- Existing anchors: DR-01.4; DR-03.3; DR-09.8; DR-10.4.
- Requirement / boundary: Cho phép đọc thành tiếng liên tục khi nội dung/voice/rights/alignment hỗ trợ; start/pause/stop, seek/skip, speed và highlight đúng vị trí nếu có alignment. Word pronunciation khác read-aloud khác learner speaking.
- Acceptance candidates (NOT_RUN): Start/stop/seek đúng vị trí, văn bản/voice thiếu báo rõ, không giả đồng bộ; nghe giọng máy không tính là thực hành nói của người học.
- Decision / coverage state: PROPOSED; availability and exact alignment open.

### BR-10 — Capture & contextual knowledge
- Source intent: UC-09, UC-14, UC-21, UC-34, UC-37, UC-59.
- Existing anchors: DR-02.2; DR-02.3; DR-03.2; DR-03.3; DR-07.4.
- Requirement / boundary: Lưu highlight/từ/câu/ghi chú khi có chủ đích; giữ source, version, segment và origin context; đọc position khác annotation. Giữ artifact, attempt, feedback và evidence riêng; không ghi mọi lookup.
- Acceptance candidates (NOT_RUN): Save phrase từ sách rồi reopen đúng đoạn; source đổi không silent rebind; sửa note không sửa sách; failed save báo failure; unknown source/edition được thể hiện.
- Decision / coverage state: PROPOSED.

### BR-11 — Independent practice & method autonomy
- Source intent: UC-15, UC-24, UC-31, UC-39, UC-41, UC-56, UC-59, UC-60.
- Existing anchors: DR-05.3; DR-08.1; DR-08.3; DR-09.6.
- Requirement / boundary: Cho phép thực hành độc lập bằng flashcards, writing, speaking, quiz và phương pháp phù hợp; method/skill/question format/Kit/resource khác nhau. Không giới hạn vào bốn kỹ năng, trình tự cố định hay package bắt buộc.
- Acceptance candidates (NOT_RUN): Ôn từ đã lưu; viết lại rồi viết câu riêng; ghi âm và nghe lại; quiz grammar; skip/reorder optional; mỗi attempt độc lập. Không suy luận mastery từ saved words hoặc copied text.
- Decision / coverage state: PROPOSED; exact kit contracts not approved.

### BR-12 — Selective handoff & cross-context continuity
- Source intent: UC-21, UC-37, UC-38, UC-39, UC-56, UC-59.
- Existing anchors: DR-05.1; DR-05.2; DR-05.3; DR-05.4; DR-06.2.
- Requirement / boundary: Từ book context, chọn eligible words/sentences/passages cho practice trong cùng hoặc Workspace đích được chọn rõ; reference/copy/derive có ý nghĩa riêng; không tự chuyển lịch sử, private notes, quyền, credential; giữ provenance.
- Acceptance candidates (NOT_RUN): Chọn 40/500 từ → flashcard; không copy 460 còn lại; khác workspace kiểm tra quyền/rights và dependencies; deny hoặc report partial; source records giữ nguyên.
- Decision / coverage state: PROPOSED; transfer details open.

### BR-13 — Reusable composition & learning plans
- Source intent: UC-15, UC-19, UC-24, UC-31, UC-39, UC-55, UC-56, UC-57, UC-59, UC-60.
- Existing anchors: DR-05.3; DR-05.4; DR-07.1; DR-07.5; DR-09.
- Requirement / boundary: Package là thiết lập tái sử dụng có ích, không bắt buộc; cho phép direct use, compatible combinations, optional plan template; plan là intended activities theo thời gian, khác thực tế. Tool descriptive; Extension chưa là đối tượng quản lý độc lập.
- Acceptance candidates (NOT_RUN): Tạo plan grammar với quiz; dùng flashcard+writing mà không tạo package; tái sử dụng config cho sách/ngôn ngữ khác không copy lịch sử; gỡ/đổi thành phần giữ dữ liệu hợp lệ; conflict không tự ghi đè.
- Decision / coverage state: PROPOSED; compatibility/config lifecycle open; paused before 12.12.

### BR-14 — Learning evidence, reflection & progress
- Source intent: UC-10, UC-12, UC-14, UC-34, UC-36, UC-37, UC-45, UC-59.
- Existing anchors: DR-08.1; DR-08.2; DR-08.3; DR-08.4; DR-03.2.
- Requirement / boundary: Phân biệt observation/self-report/inference/assessment, independent/assisted work, actual conditions và source. Progress là diễn giải có căn cứ và sửa được, không tự suy từ usage, thời gian, highlight hay số từ.
- Acceptance candidates (NOT_RUN): AI sửa essay không chứng minh năng lực viết; cued recall khác unaided recall; phản hồi/attempt sau giữ version; unknown remains unknown.
- Decision / coverage state: PROPOSED; no metric or scoring model approved.

### BR-15 — Time, budget & recap
- Source intent: UC-04, UC-10, UC-11, UC-12, UC-13.
- Existing anchors: DR-09.2; DR-09.6; DR-08.1; DR-10.2.
- Requirement / boundary: Thời gian khai báo, quan sát và suy ra phải phân biệt; nội dung phụ trợ không lấn tác vụ chính; tổng kết có chủ đích. Chưa có chính sách timer/overlap/recap.
- Acceptance candidates (NOT_RUN): Hai timer chồng lấn không được cộng mù; idle không tự suy focus; correction rõ; recap không đánh đồng hoạt động với thành thạo.
- Decision / coverage state: GAP UC-11/13; PARTIAL budget/analytics.

### BR-16 — Daily signature, novelty & recommendation
- Source intent: UC-01, UC-02, UC-03, UC-04.
- Existing anchors: DR-09.2; DR-09.6; DR-08.3; DR-04.3.
- Requirement / boundary: Câu chữ theo ngày có giá trị ngôn ngữ; nội dung mới khác intentional review; gợi ý theo context, budget. Chính sách timezone, novelty/equivalence và recommendation chưa chốt.
- Acceptance candidates (NOT_RUN): Cùng ngày signature ổn định theo scope đã quyết định; nội dung mới không bị lẫn với deliberate repeat; từ chối gợi ý không cản việc học. Cửa sổ chống lặp còn mở.
- Decision / coverage state: GAP UC-01/02; PARTIAL UC-03/04.

### BR-17 — Teaching, curriculum & distribution
- Source intent: UC-05, UC-15, UC-16, UC-17, UC-19, UC-20, UC-33, UC-34, UC-50.
- Existing anchors: DR-07.2; DR-07.3; DR-07.8; DR-07.9; DR-09.3; TW-03.
- Requirement / boundary: Giáo viên tái sử dụng giáo trình có sẵn, cấu hình phần cần thiết, tự học/guided/scheduled/assignment là các intent khác nhau; không ép giao lại hằng ngày; nộp bài gắn revision/actor/context và quyền.
- Acceptance candidates (NOT_RUN): Hai lớp dùng cùng curriculum khác schedule/attempt; teacher xem submitted revision không private drafts; retry không duplicate; paper work có nguồn/scan riêng. Distribution/deadline/recipient chưa quyết định.
- Decision / coverage state: GAP UC-20; PARTIAL teaching/assessment; Chapters 13/14 not advanced.

### BR-18 — Team authority & resource sharing
- Source intent: UC-16, UC-37, UC-38, UC-42, UC-50.
- Existing anchors: BC-D31; TW-03; TW-04; TW-05; DR-06.2; DR-06.3; DR-06.4; DR-06.5.
- Requirement / boundary: Team giữ governance/control/review; membership khác object permission; explicit action/audience/allowed use; no independent personal workspace invitation or workspace_members. Auth alone not authority.
- Acceptance candidates (NOT_RUN): Share note without membership; role không đọc tất cả private drafts; revoke one path còn grant độc lập hợp lệ; Team exit chấm dứt dependent access, không tự xóa mọi records.
- Decision / coverage state: USER_DIRECTION boundary; matrix and retention PROPOSED.

### BR-19 — Bounded guest & guardian-managed learning
- Source intent: UC-16, UC-33, UC-50, UC-51, UC-54.
- Existing anchors: DR-04.2; DR-06.4; DR-07.8; DR-10.10; DR-10.11; BC-D31.
- Requirement / boundary: Xem xét học sinh không có account riêng, bounded link/code/name cho activity trong teacher workspace; learner khác account holder; không coi đây là public workspace membership. Chưa có approval identity/guardian/privacy/lifecycle.
- Acceptance candidates (NOT_RUN): Link hết hạn deny new use; committed submission có scope/retention hợp lệ; không lộ tài liệu khác; code/name không chứng minh danh tính longitudinal. Cần review legal/security trước dữ liệu trẻ.
- Decision / coverage state: GAP UC-54; BLOCKED for real child data.

### BR-20 — AI, mascot & action-oriented assistance
- Source intent: UC-06, UC-07, UC-08, UC-22, UC-46.
- Existing anchors: DR-04.6; DR-03.5; DR-09.9; DR-10.9; BC-D21.
- Requirement / boundary: AI optional và scoped theo task; mascot/UI chỉ dẫn có ý nghĩa, không tạo quyền; generated khác applied; preserve original, source and assistance. Không bắt AI classify/transform toàn bộ.
- Acceptance candidates (NOT_RUN): Ask explanation selected sentence only; unavailable AI không chặn manual learning; suggestion không tự apply; unauthorized context/mutation denied; mascot-to-capability UX unresolved.
- Decision / coverage state: PROPOSED; Chapter 14 deferred.

### BR-21 — Durability, change & concurrent operations
- Source intent: UC-24, UC-37, UC-44, UC-48, UC-49, UC-55, UC-56, UC-59.
- Existing anchors: DR-04.4; DR-07.4; DR-07.5; DR-07.7; DR-07.8; DR-07.9; DR-10.7.
- Requirement / boundary: Context switch, repeated delivery, meaningful concurrent edits, revoke/save recovery phải giữ đúng origin và effect; removal/archive/revoke/delete phân biệt, settings không cấp working grant; không mặc định đồng bộ mọi thứ.
- Acceptance candidates (NOT_RUN): Late response A không vào B; stale revision conflict; retry lost response one intended effect; no phantom success; removal leaves eligible outputs; restore không phục hồi grant revoked.
- Decision / coverage state: PROPOSED; runtime NOT_RUN.

### BR-22 — Privacy, rights, export & retention
- Source intent: UC-30, UC-34, UC-37, UC-38, UC-44, UC-54, UC-59.
- Existing anchors: DR-10; DR-10.4; DR-10.8; DR-10.10; DR-10.11; DR-10.12; DR-05.6; DR-07.12.
- Requirement / boundary: Capture tối thiểu đúng mục đích; nguồn ngoài có local+provider authority; access/revoke/closure/disposal theo quyền, retention và đối tượng dữ liệu; không export lịch sử người khác, không tái dùng recording cho profiling.
- Acceptance candidates (NOT_RUN): Export selected eligible note with lineage; revoked source no snippet leakage; account close ends sessions/connection and scoped disposition; pending backup/provider disposal không claim erased.
- Decision / coverage state: PROPOSED; legal/retention policy open.

### BR-23 — Documentation, traceability & review gate
- Source intent: UC-25, UC-26, UC-47, UC-48, UC-52, UC-57.
- Existing anchors: ENG-14; ENG-15; BC-D07; BC-D12.
- Requirement / boundary: User direction, proposal, accepted decision, evidence và implementation status tách riêng; repository versioned, Docs review; record source-intent and acceptance case; preserve IDs, explicit supersession and pause checkpoint.
- Acceptance candidates (NOT_RUN): New agent reads HEAD, decisions, requirement, UC and evidence; all 60 UC mapped; verify readback of repo/docs; no promotion from continuation or static crosswalk; Sheets/agent transfer unverified.
- Decision / coverage state: USER_DIRECTION; cross-account evaluation NOT_RUN.

## 4. Review gates and unresolved decisions
Preserve the existing 60 UC classification: 18 DIRECT, 35 PARTIAL, 6 GAP, 1 CONFLICT. No semantic coverage promotion solely from this document.
| UC | Open issue | BR |
|---|---|---|
| UC-01 | Daily signature scope/timezone/stability | BR-16 |
| UC-02 | Novelty window/equivalence vs deliberate review | BR-16 |
| UC-11 | Timer overlap and reconciliation | BR-15 |
| UC-13 | Recap and recognition policy | BR-15 |
| UC-20 | Reusable curriculum distribution without repeated assignments | BR-17 |
| UC-54 | Bounded guest identity, guardian, privacy, retained submission | BR-19 |
| UC-43 | Team establishment vs initial Workspace atomic creation / cardinality | BR-04 |
Further review: UC-53 provisioning, UC-55 identity/naming/config depth, UC-56–60 capability boundary, compatible formats/voices/alignment, scope/rights and composition. R02.16/RV-01–12 remain open. No minimum fixed feature catalog, scope/priority/MVP, data schema, permission matrix, numerical KPI, or implementation order decided. All existing DR definitions remain PROPOSED. Chapter 13/14 not completed, no 12.12 work authorized.
## 5. End-to-end scenarios
S01: system Books → eligible Workspace → choose authorized book → read/lookup/highlight/save → resume. S02: import text PDF → same compatible core actions; unsupported/scan fallback explicit. S03: select book-local records → same or chosen authorized Workspace → independent flashcards/writing/speaking/reread → separate attempts. S04: intentional grammar plan + quiz; combine, skip, reorder methods; save reusable Package only if useful. S05: reuse config for another language/book, not history; remove safely. S06: team curriculum reuse with distinct learner attempts, rights and scope. S07: stale tab, revoked rights, failed import, duplicate retry cannot silently overwrite/disclose. S08: paper work and optional AI-assisted feedback maintain provenance. S09: guest and guardian scenario remains blocked for deployment. S10: compare with simple tool baseline; measure friction and actual learning separately.
## 6. Traceability index
- UC-01: BR-16
- UC-02: BR-16
- UC-03: BR-06, BR-16
- UC-04: BR-15, BR-16
- UC-05: BR-05, BR-17
- UC-06: BR-20
- UC-07: BR-20
- UC-08: BR-20
- UC-09: BR-02, BR-10
- UC-10: BR-14, BR-15
- UC-11: BR-15
- UC-12: BR-14, BR-15
- UC-13: BR-15
- UC-14: BR-02, BR-10, BR-14
- UC-15: BR-11, BR-13, BR-17
- UC-16: BR-17, BR-18, BR-19
- UC-17: BR-17
- UC-18: BR-05, BR-06
- UC-19: BR-13, BR-17
- UC-20: BR-17
- UC-21: BR-06, BR-07, BR-10, BR-12
- UC-22: BR-05, BR-20
- UC-23: BR-05, BR-08, BR-09
- UC-24: BR-09, BR-11, BR-13, BR-21
- UC-25: BR-23
- UC-26: BR-23
- UC-27: BR-01
- UC-28: BR-01
- UC-29: BR-01
- UC-30: BR-05, BR-22
- UC-31: BR-11, BR-13
- UC-32: BR-01
- UC-33: BR-17, BR-19
- UC-34: BR-05, BR-10, BR-14, BR-17, BR-22
- UC-35: BR-03, BR-07
- UC-36: BR-02, BR-14
- UC-37: BR-04, BR-10, BR-12, BR-14, BR-18, BR-21, BR-22
- UC-38: BR-05, BR-12, BR-18, BR-22
- UC-39: BR-06, BR-07, BR-08, BR-11, BR-12, BR-13
- UC-40: BR-07, BR-08
- UC-41: BR-02, BR-11
- UC-42: BR-03, BR-18
- UC-43: BR-04
- UC-44: BR-03, BR-21, BR-22
- UC-45: BR-01, BR-14
- UC-46: BR-01, BR-20
- UC-47: BR-23
- UC-48: BR-21, BR-23
- UC-49: BR-03, BR-21
- UC-50: BR-17, BR-18, BR-19
- UC-51: BR-03, BR-04, BR-19
- UC-52: BR-01, BR-23
- UC-53: BR-04
- UC-54: BR-19, BR-22
- UC-55: BR-04, BR-06, BR-13, BR-21
- UC-56: BR-11, BR-12, BR-13, BR-21
- UC-57: BR-01, BR-08, BR-13, BR-23
- UC-58: BR-06, BR-07
- UC-59: BR-08, BR-09, BR-10, BR-11, BR-12, BR-13, BR-14, BR-21, BR-22
- UC-60: BR-08, BR-09, BR-11, BR-13
## 7. Checkpoint and authority
Read root DECISIONS (BC-D31/32; D01–04), product-context, R01, R02 index/canonical DR, business Chapters 1–12, UC register and crosswalk together. Historical statements superseded at 12.11 are retained only as research history; current glossary and review baseline take precedence over old terminology, not accepted canonical policy. Implementation requires explicit scope/owner review, concrete compatibility/authority and failure semantics, followed by source and executed acceptance evidence. User directed pause at 12.11. Do not continue 12.12, R02.16, database or code automatically.
