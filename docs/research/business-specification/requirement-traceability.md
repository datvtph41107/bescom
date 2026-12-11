# R01.04 — Requirement traceability and domain consolidation

**Current checkpoint:** Current product baseline: Chapter 12 consolidated at 12.17; 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; all acceptance NOT_RUN. Six core concepts: Module (provided experience/capability), Workspace (owned working context and purpose), Resource (material/reference), Library (authorized discovery), Kit (independently useful practice), Package (optional reusable setup). Four responsibility viewpoints: Platform, System, Composition, Working environment. Common semantics and capabilities; independent scope, content, config, activities and records. No mandatory Package, specialized Module or new entity per noun. UC-43/51/54 and R02.16 remain open; no implementation authorized. [BR baseline](business-requirements-baseline.md). Prior 62 classifications preserved.


Date: 2026-12-11. Inspected dev base: 4464523899c9d695220e0a10ad7bc26c0c90e917.
Status: DRAFT / UNDER REVIEW. Static business crosswalk only; no new functional requirement IDs, no approved MVP, source implementation, empirical or runtime acceptance. UC identifiers record user intent; candidate labels in Chapter 7–8 remain local locators; DR definitions stay in primary R02 chapters, BC-D in DECISIONS.md, ENG in engineering requirements, TW in team-collaboration.md. A link to a decision is not a claim that the decision is accepted. Source recovery limitations of R01.03 remain.

## Method and source boundary
Read the 49 UC entries, Chapter 7–8 digests, R01-language, R02 index and all 77 DR definitions in R02.01–14 (and R02.15 overlap register), DECISIONS.md, ENG register and TW-01–05. DIRECT = existing rule/direction substantially covers the intent at its stated scope; PARTIAL = foundation exists but behavior/scope or experience remains unresolved; GAP = no dedicated rule for the core intent in inspected DR/BC/ENG/TW definitions; CONFLICT = incompatible or insufficiently reconciled historical lifecycle statements. These labels assess semantic coverage, not runtime status or PO approval. Candidate links are shorthand locators, not exhaustive mapping of every candidate ID. UC-to-canonical ID existence and 49-row coverage checked programmatically; semantic matching is analyst judgment, not formal proof. External references not re-inspected.

Sources: [UC register](user-context-register.md), [Chapter 7](07-language-learning.md), [Chapter 8](08-user-identity.md), [R01 Language](../R01-language.md), [R02 definitions index](../R02-data-resource/README.md), [R02.15 review](../R02-data-resource/R02.15-business-scenarios-invariants.md), [DECISIONS](../../../DECISIONS.md), [ENG](../../engineering/requirements.md), [TW](../../engineering/database/team-collaboration.md).

## Crosswalk (49 UC entries)
| UC | Candidate locator | Existing rule / direction | Coverage | Boundary and next domain |
|---|---|---|---|---|
| UC-01 | DL-01; LL-05 | DR-09.2; DR-09.6; BC-D04 | GAP | Daily Signature, phạm vi ngày và tính ổn định chưa có quy tắc riêng; 7/10. |
| UC-02 | DL-02/03 | DR-08.3; DR-09.6; BC-D16 | GAP | Không lặp nội dung mới khác ôn tập; chưa có quy tắc chọn, cửa sổ chống lặp; 7/12. |
| UC-03 | DL-04; LL-05 | DR-01.3; DR-04.3; DR-10.5; BC-D14 | PARTIAL | Phân loại, truy xuất có scope; chưa có chính sách đề xuất theo skill/workspace; 7/10. |
| UC-04 | DL-05/06/07; LP-06 | DR-09.2; DR-09.6; ENG-11; BC-D04 | PARTIAL | Không bắt buộc quản trị; giới hạn ngân sách nội dung chưa đặc tả; 7. |
| UC-05 | RC-01/02/03/10 | DR-02.1; DR-03.1; DR-05.4; DR-05.5; DR-09.8; DR-10.8; BC-D20 | PARTIAL | Import/reference có nền tảng, chuyển đổi giáo trình và kiểm tra cấu trúc còn mở; 11/13. |
| UC-06 | KM-05; VK-07; LD-10; UA-05 | DR-03.5; DR-04.6; DR-09.9; DR-10.9; BC-D21 | PARTIAL | Bảo vệ thao tác AI đã có; kiểu artifact, chất lượng và lưu đích chưa đủ; 14. |
| UC-07 | 7.4; 8.5 | C0-D01; DR-10.9; BC-D21 | PARTIAL | Danh tính linh vật đã có định hướng thiết kế; mapping năng lực UI và thao tác AI chưa có; 14. |
| UC-08 | 7.4; UA-01/02/05 | DR-04.6; DR-09.9; DR-10.9; BC-D21 | PARTIAL | Scope và kiểm soát hành động; UX gợi ý prompt, xác định đích/chỗ thiếu chưa có; 14. |
| UC-09 | KM-01/02; VK-02/03/04/08; LL-02 | DR-02.3; DR-08.3; BC-D01; BC-D16 | PARTIAL | R01-language mô tả ngữ nghĩa; cần ví dụ đánh giá hiểu nghĩa câu/cụm từ; 7/12. |
| UC-10 | LT-01/02/09/11 | DR-08.1; DR-09.2; DR-10.2; ENG-11 | PARTIAL | Quan sát khác suy luận; trạng thái thời gian học/nghỉ/idle và stop/pause còn thiếu; 7/10. |
| UC-11 | LT-01/03/04/05 | DR-08.1; DR-07.7; DR-10.2; BC-D10 | GAP | Đối soát timer tự nhiên/chủ động/manual, trùng khoảng và nhiều thiết bị chưa có; 7/10. |
| UC-12 | LT-06/07/09; LL-08 | DR-08.1; DR-08.4; DR-04.3; BC-D16; BC-D29 | PARTIAL | Phân biệt bằng chứng/diễn giải; dashboard theo kỳ, dimension, baseline chưa có; 7/11. |
| UC-13 | LT-08; LL-09 | DR-09.6; ENG-11 | GAP | Tổng kết, ghi nhận tích cực theo kỳ chưa có quy tắc; 7. |
| UC-14 | VK-01–08; LL-02 | DR-02.2; DR-02.3; DR-08.3; BC-D01 | PARTIAL | R01-language mô tả lexical units/senses; cấu trúc theo ngôn ngữ và ôn theo nghĩa chưa đặc tả; 7/12. |
| UC-15 | LD-01/02/03/05/11 | DR-01.5; DR-07.4; DR-07.5; BC-D03 | PARTIAL | Lưu nội dung và version có nền tảng; goal/roadmap/curriculum/method và quan hệ chưa đủ; 12/13. |
| UC-16 | LD-04/05/06/07 | DR-04.2; DR-07.2; DR-07.8; DR-07.9; TW-03 | PARTIAL | Submission phiên bản và quyền; đối tượng nhận, deadline, lịch trình, giao việc riêng còn mở; 9/13. |
| UC-17 | 7.13; LD-11 | DR-09; DR-09.3; BC-D04 | PARTIAL | Đây là câu hỏi trải nghiệm, không phải yêu cầu editor; thử tác vụ thiết lập giáo trình lớn; 10/13. |
| UC-18 | RC-01/04/05 | DR-01.1; DR-01.5; DR-04.3; DR-09.8; DR-10.8 | DIRECT | Nền tảng reference/discovery đúng scope; composition UX còn cần thiết kế; 11/12. |
| UC-19 | RC-01/02/09; LD-08 | DR-07.1; DR-09.8; DR-05.5; BC-D20 | PARTIAL | Không bắt full import; duy trì phương pháp/lộ trình/giáo trình như cấu hình còn thiếu; 10/13. |
| UC-20 | RC-06/09; LD-04 | DR-09.3; DR-07.3; BC-D04 | GAP | Không có quy tắc self-paced/scheduled/guided/assignment; 13. |
| UC-21 | RC-04/05/06/07 | DR-01.1; DR-06.2; DR-06.3; DR-05.3; BC-D03; TW-04 | PARTIAL | Tái sử dụng và quyền; contract module-resource, cấu hình và khả năng truy cập còn mở; 12. |
| UC-22 | RC-02/10; 7.15 | DR-09.8; DR-09.9; DR-04.6; BC-D20; BC-D21 | DIRECT | Không bắt buộc bulk ingestion/AI; xử lý theo mục đích, chọn phạm vi; 11/14. |
| UC-23 | 7.15; RC-04/05/09 | DR-01.3; DR-09; DR-09.4; BC-D04 | DIRECT | Chọn tài nguyên theo đặc tính, giảm setup; cách composition ở 12. |
| UC-24 | UP-02/03/04/05/06/07 | DR-07.1; DR-09; DR-08.1; BC-D04 | PARTIAL | Bảo toàn thay đổi phương pháp; quan hệ phụ thuộc và kết hợp nhiệm vụ chưa có; 10/12. |
| UC-25 | R01 governance | ENG-15; ENG-14; BC-D07; BC-D12 | DIRECT | Quy trình có version/evidence; tài liệu từng phiên là bổ sung vận hành, chưa test độc lập. |
| UC-26 | R01.02 register | ENG-15; ENG-14; BC-D12 | DIRECT | Truy vết input/rationale và trạng thái; không coi continuation là acceptance. |
| UC-27 | Part I 1.1–1.2 | BC-D01; BC-D03 | DIRECT | Định hướng đã được ghi ACCEPTED direction, không xác nhận MVP. |
| UC-28 | Part I 1.1/5.1/6 | BC-D01; ENG-11 | PARTIAL | Kịch bản đầu tiên là mục tiêu kiểm chứng, không requirement chức năng; baseline chưa đo. |
| UC-29 | P01–P06 | DR-09; DR-09.1; DR-09.5; BC-D04; ENG-11 | DIRECT | Giảm thao tác/tìm lại; đo thực tế còn mở. |
| UC-30 | RC-01/02 | DR-09.8; DR-10.8; BC-D20 | DIRECT | Khai thác nguồn ngoài theo quyền; public không đồng nghĩa redistribution. |
| UC-31 | LL-04; LM-01/03/04; UP-02 | DR-07.1; DR-05.3; DR-09.6; BC-D04 | PARTIAL | Đổi phương pháp không mất dữ liệu; cấu hình workspace/activity còn mở; 10/12. |
| UC-32 | Part I 5.1–5.2; LL-01/04 | BC-D01; BC-D03; ENG-11 | PARTIAL | Phân khúc nhu cầu, không phải account types; xác thực nhu cầu và phạm vi; 7/13. |
| UC-33 | Part I 5.2; LD-04/07 | DR-04.2; DR-07.9; TW-03; ENG-09 | PARTIAL | Kịch bản lớp 43, 172 chỗ không phải benchmark; phân phối/đánh giá/tải cần kiểm tra; 13. |
| UC-34 | LT-04; RC-01/02/03; LD-09 | DR-01.4; DR-02.2; DR-03.2; DR-05.5; DR-09.4 | PARTIAL | Paper reference/import/evidence có nền tảng; print→handwriting→scan→review chưa đặc tả; 11/13. |
| UC-35 | Domain map | BC-D03; BC-D31; TW-01; TW-02 | DIRECT | Định hướng đối tượng và Team boundary; không suy schema. |
| UC-36 | LL-01/02; 7.1/7.3/7.5 | BC-D01; DR-02.3; DR-08.3 | PARTIAL | R01-language có đối tượng; cần schema nghiệp vụ ngôn ngữ/quan hệ; 7/12. |
| UC-37 | OW-02/06; LT-01–11 | DR-02; DR-04; DR-07.1; DR-08.1; TW-04; TW-05; BC-D29 | DIRECT | Tách context và kết quả; progress/time còn theo UC-10–13. |
| UC-38 | OW-03/04/05; RC-07/08 | DR-05.1; DR-05.3; DR-06.2; DR-06.3; DR-06.5; TW-04; BC-D31 | DIRECT | Chia sẻ object không mời workspace; scope/rights độc lập. |
| UC-39 | Chapter 12; UC-21 | BC-D03; DR-07.1; DR-05.3; DR-05.4; BC-D29 | PARTIAL | R02 ecosystem có khái niệm, contract kit/package/module/library chưa chốt; 12. |
| UC-40 | Chapter 10/12 | BC-D03; BC-D04; DR-09; BC-D29 | PARTIAL | App-like experience (GrowMe) là reference, không requirement đã xác minh; 10/12. |
| UC-41 | LL-02/04; 7.5/7.8/7.15 | DR-01.3; DR-01.4; BC-D09; BC-D01 | DIRECT | Phân loại nguồn đa chiều, không gắn cứng vào skill. |
| UC-42 | OW-05; Chapter 9/10 | BC-D31; TW-01; TW-02; TW-03; TW-04; TW-05 | DIRECT | Ưu tiên BC-D31; không có workspace membership riêng. |
| UC-43 | Chapter 9; UC-42 | BC-D30; BC-D31; BC-D32; TW-02 | CONFLICT | Tài liệu B.03-C ghi atomic Team+first Workspace; settings và lịch sử UC-43 có dấu hiệu tách thao tác. Cần xác nhận lifecycle/cardinality, audit source; không chọn thay PO. |
| UC-44 | LS-01/02; UI-06 | DR-04.1; DR-04.4; DR-10.7; ENG-05; ENG-06; ENG-10; BC-D19 | DIRECT | Scope/tab/session độc lập; test concurrency/auth chưa chạy. |
| UC-45 | Part I 2.2; 7.6 | DR-03.4; DR-08.2; DR-09.2; DR-09.6; BC-D04 | DIRECT | Case Google Docs là testimony; liên kết CL-02/03, không claim causal efficacy. |
| UC-46 | Part I 4; 7.15; UP-03 | BC-D04; DR-09; DR-09.9; ENG-11 | DIRECT | Human intent trước tool; không áp đặt focus/AI. |
| UC-47 | R01 governance | ENG-15; ENG-14; BC-D07; BC-D12 | DIRECT | Agent portability design, AE-01–14 chưa chạy. |
| UC-48 | UC-25/26; R01 governance | ENG-15; ENG-14; BC-D12 | PARTIAL | Docs/repo đã dùng; Sheet chưa đối chiếu hoặc đồng bộ, không mặc định update. |
| UC-49 | Chapter 10 | BC-D32; ENG-06; ENG-10; TW-04 | DIRECT | Settings tách work context; SOURCE_PRESENT, chưa runtime acceptance. |

## Coverage and unresolved behavior
18 DIRECT; 25 PARTIAL; 5 GAP; 1 CONFLICT. 49 total; all 49 are mapped, not all covered. Do not create one requirement per UC or per row.

- Daily experience (UC-01–04): daily identity/timezone, novelty versus review, contextual recommendation, optional time budget. DL remains proposed; Chapter 7/10.
- AI and authoring (UC-05–08, 15–17, 19–21): preserve existing material, actionable prompt UX, mascot role, destination/authority, goal/plan/curriculum/distribution. Do not choose block editor or ingestion pipeline. Chapters 12–14.
- Learning knowledge (UC-09/14/36): R01 language objects and DR evidence support, but need explicit sentence/sense semantics and skill-specific exercises. Chapter 7/12.
- Duration and reflection (UC-10–13/24): time states, reconciliation and reporting, positive recaps, combine compatible activities. No surveillance or competence inference; Chapter 7/10/11.
- Paper continuity (UC-34): design print/handwritten attempt/scan/review as distinct states with provenance; no automatic OCR/scoring decision. Chapter 11/13.
- Team lifecycle (UC-42/43/49): BC-D31 accepted Team boundary is not a Team/Workspace cardinality or auto-create decision. Historical RDB.03.05-B.03-C documents atomic initial Workspace; UC-43 recovered summary says separate actions, later settings documentation separates management/creation interfaces; source and PO decision need reconciliation. Do not treat summary as direct approval or claim actual behavior tested. Chapter 9 first.
- Governance (UC-25/26/47/48): repo versioned, Docs review; no Sheet updates until explicit scope; independent agent reconstruction remains open.

## Reuse and discrepancies
Preserve all existing IDs; no alias/supersession of DR definitions in this checkpoint. UI/OW/UL/UP/UA overlap DR-04/05/06/07/10 and TW; same business rules should not create duplicate permission, retention or workflow systems. LD and RC reuse DR source/rights/version rules, but teaching distribution and module composition are additional business behavior. KM/VK reuse R01 and DR provenance/knowledge/evidence, not interchangeable with a stored record. LT/LP reuse evidence/privacy constraints, not identical to proficiency. Existing R02.15 RV-01–12 and two wording ambiguities (DR-06.1 simulated access; evidence vs interpretation) remain open for R02.16, no closure by crosswalk. BC-D31 supersedes direct shared personal Workspace assumption; object sharing still distinct from collaboration membership. BC-D26 older paused-research status is historical; current user-directed research documentation resumed, no engineering queue closure.

## Review and verification
Candidate-level full exhaustive crosswalk beyond the 49 UC rows, exact historical transcript recovery, legal/source-rights review, role matrix, acceptance cases and runtime checks remain open. Use 8.6 consolidation as Chapter 8 review draft, then Chapter 9. No tests/build/DB or Sheets changes. No new requirement promoted.

## R01.04 extension — UC-50 (9.6, 2026-12-11)
Original 49-row crosswalk and counts are historical and preserved. Additional row is PARTIAL: existing rules cover current action authority and revocation; concrete management/control/review behavior and scoped oversight remain unspecified. Current cumulative assessment: 50 entries, 18 DIRECT / 26 PARTIAL / 5 GAP / 1 CONFLICT; analyst classification, not acceptance.

| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-50 | 9.6.1; UA-01/02/03/07/08 | TW-03; DR-04.2; DR-06.4; DR-06.5; DR-10.3; DR-10.7; ENG-06; ENG-13 | PARTIAL | Retain basic management/control/review authority; scope and concrete operations remain open; Chapters 10/13. |

## R01.04 extension — UC-51 (10.0, 2026-12-11)
Existing 50-row assessments preserved. Additional row PARTIAL: working-context isolation and ownership are covered; explicit precondition, first establishment and entry behavior need specification. Cumulative 51 entries: 18 DIRECT / 27 PARTIAL / 5 GAP / 1 CONFLICT. Analyst coverage, not product approval or runtime evidence.

| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-51 | 10.0.1/10.0.3/10.0.4 | BC-D31; BC-D32; TW-02; TW-04; DR-04.2; DR-04.4; ENG-06; ENG-10 | PARTIAL | Workspace required before actual work; selection, eligibility and provisioning open; UC-43 not resolved. |

## R01.04 extension — UC-52 (10.1, 2026-12-11)
Prior assessments retained. Additional row PARTIAL: existing philosophy and success measures provide evaluation foundation; workspace-specific alternatives and empirical evaluation remain open. Cumulative 52 entries: 18 DIRECT / 28 PARTIAL / 5 GAP / 1 CONFLICT. Analyst assessment, not approval.

| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-52 | 10.1.1/10.1.4; Part I 3.2 | BC-D04; DR-09; ENG-11; ENG-14; ENG-15 | PARTIAL | Justification, alternative evaluation and real task comparison required; protocol proposed, NOT_RUN. |

## R01.04 extension — UC-53 (10.2, 2026-12-11)
Prior assessments retained. Cumulative 53 entries: 18 DIRECT / 29 PARTIAL / 5 GAP / 1 CONFLICT. Postman reference inspected; BESCOM entry and lifecycle candidate not approved or tested.

| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-53 | 10.2; UC-43/51/52 | BC-D31; BC-D32; TW-01; TW-02; TW-04; DR-07.5; DR-07.6; DR-09; ENG-06; ENG-10; ENG-11 | PARTIAL | First/default/current context, ownership vs visibility, lifecycle and evaluation; provisioning/cardinality pending. |

## R01.04 extension — UC-54 (10.4, 2026-12-11)
Prior assessments retained. Cumulative 54 entries: 18 DIRECT / 29 PARTIAL / 6 GAP / 1 CONFLICT. New accountless/guardian access requirement lacks dedicated prior rule, and earlier account-bound actor assumptions require explicit refinement; BC-D31 membership boundary remains. GAP is analyst assessment, not approval or runtime evidence.

| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-54 | 10.4; 8.1/8.5; 9.2/9.3 | BC-D31; TW-02; TW-03; TW-05; DR-04.2; DR-06.4; DR-06.5; DR-07.8; DR-07.9; DR-10.3; DR-10.7; DR-10.10; DR-10.11; DR-10.12; ENG-05; ENG-06; ENG-11; ENG-13 | GAP | Accountless bounded participation, learner identity vs account, temporary access and retained reports; guardian-managed continuity; child data review. |

## R01.04 extension — UC-55 (10.5, 2026-12-11)
Prior assessments preserved. Cumulative 55 entries: 18 DIRECT / 30 PARTIAL / 6 GAP / 1 CONFLICT. Existing identity/context source and rules provide foundation; exact naming policy and capability composition/depth need review. Analyst assessment, not approved policy.

| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-55 | 10.5; UC-52/54 | TW-01; TW-03; TW-04; TW-05; DR-04.2; DR-04.4; DR-07.1; DR-07.5; DR-07.7; DR-07.9; DR-09; ENG-06; ENG-10; ENG-11; ENG-13 | PARTIAL | Name vs identity, duplicate operation, configuration depth and maturity, composition/reuse; exact policy not approved. |

## Coverage checkpoint — 11.3 (2026-12-11)
Inspected 630b4f4595d0f14fb317fe400dfa39551b65a089. User asked whether business requirements are covered; this is a review question, not new product intent. Static check: 55 unique UC definitions, 55 crosswalk rows, no unmapped registered UC; 18 DIRECT, 30 PARTIAL, 6 GAP, 1 CONFLICT. Reopened 14 R02 canonical files: 77 DR definitions, 77 unique IDs; all explicit DR IDs found in crosswalk rows resolve. Range shorthand and other families not exhaustively revalidated here. This checks identity and recorded classification, not semantic completeness of each requirement, exhaustive discovery, implementation or passing tests. All DR definitions remain proposed; ENG-01–15 are engineering requirements, not substitutes for functional behavior.
Gaps: UC-01/02 daily content and deliberate review; UC-11 time reconciliation (11.2 supplies a candidate overlap example but no complete policy); UC-13 recap; UC-20 distribution; UC-54 bounded external participation and guardian-managed learning. UC-43 conflict remains. UC-34 is PARTIAL (not an additional GAP in current crosswalk); UC-50/51/52/53/55 PARTIAL. No coverage status promoted based on chapter prose. Chapter 11.3 clarifies scope/authority candidates but does not close those gaps.
Proposed review gate for each admitted vertical slice: user intent and explicit rationale -> existing exact requirement IDs or justified missing behavior -> explicit actor/context/preconditions, allowed/denied actions, failure/retry/revocation and lifecycle outcomes -> PO decision -> implementation evidence -> executed acceptance. Use actual scenario, revision, environment and observed result; mark NOT_RUN where appropriate. Maintain crosswalk and canonical definitions together; resolve overlaps at R02.16, avoid duplicate IDs. Before implementation of a scope, close or explicitly defer its relevant gaps/conflicts, not all future product scope. Next Chapter 11.4 lifecycle, retention and portability; chapter consolidation should include coverage delta and open review items. No new UC or accepted decision, no source/schema/Sheets change.

## Coverage checkpoint — 11.4 (2026-12-11)
Base 977064251cf275fa89e4766c0de425be2a31c371. Chapter 11.4 maps eleven synthetic lifecycle/portability/rights cases to existing DR-03.4, DR-05.1–05.6, DR-06.5, DR-07.1–07.6/07.8/07.9/07.12 and DR-10.6/10.10–12. Conceptual coverage exists; concrete retention schedules, archive/restore authority, versioning admission, export/import compatibility, multi-subject custody and disposal completion remain review conditions. UC-54 accountless/guardian retention and identity remains GAP, UC-43 cardinality CONFLICT. No new UC, no reclassification, no tests. Existing 55-row totals unchanged: 18 DIRECT / 30 PARTIAL / 6 GAP / 1 CONFLICT. Next 11.5 consolidate and review overlaps/gaps against R02, not automatically close R02.16.

## Coverage checkpoint — 11.5 (2026-12-11)
Base ee96e9813c5a74375c1f2632f36d9036f3f6d242. Re-read 77 canonical definition lines in 14 R02 files, checked exact set against ten R02.15 scenario rows: 77 unique, no missing/unknown. Chapter 11.5 maps ten families to responsibilities and reviews RV-01–12 including two wording ambiguities; all dispositions are candidates, no alias/removal or canonical edit. Reviewed remaining UC-01/02/11/13/20/54 GAP, UC-43 CONFLICT, UC-34 and UC-50/51/53/55 PARTIAL. Existing 55-row crosswalk unchanged (18 DIRECT / 30 PARTIAL / 6 GAP / 1 CONFLICT). Static mapping and bounded semantic review only, not full functional completeness or acceptance. Composite guest/class scenario NOT_RUN. R02.16 remains open; next 12.0 Library, Module, Kit & Package.

## Coverage checkpoint — 12.0 (2026-12-11)
Base 728bfed5d6b7c993e3dfb3ad520960cadca450d7. Reopened R02 ecosystem, Chapter 7.14/7.15 and 10/11 handoff; BC-D31 superseding correction retained. Chapter 12.0 distinguishes resource, Library, Kit, Package, App/Module, template, Workspace and actual records; nine synthetic cases NOT_RUN. UC-21/39/40 PARTIAL: capability/configuration and composition contracts plus app-like experience still need behavior/acceptance; no separate persisted Module or marketplace requirement inferred. UC-19/24/52/55 PARTIAL, UC-20/54 GAP, UC-43 CONFLICT unchanged. Existing 55 UC classifications remain 18 DIRECT / 30 PARTIAL / 6 GAP / 1 CONFLICT; 77 DR unchanged. No canonical new ID or acceptance. Next 12.1 Library and capability discovery.

## Coverage checkpoint — 12.1 (2026-12-11)
Base ad24f317bbf242b6c53fb2f07207f0b423920431. Chapter 12.1 reuses R02.06 and ecosystem to distinguish resource/capability discovery, authorized logical views, direct opening/configuration/preferences/resume, contextual skill discovery and 12 synthetic cases NOT_RUN. UC-18 DIRECT; UC-03/21/39/40/52/55 PARTIAL; UC-01/02 daily signature/novelty, UC-20 distribution and UC-54 participation remain GAP. Daily discovery vs intentional review clarified but no date/identity/deduplication/recommendation contract approved. 55 UC classifications unchanged (18 DIRECT / 30 PARTIAL / 6 GAP / 1 CONFLICT); 77 DR unchanged. No canonical IDs or implementation. Next 12.2 Kit & Module capability contracts.

## R01.04 extension — UC-56 (12.2, 2026-12-11)
Prior 55 rows preserved. Additional row PARTIAL: existing multi-skill classification and reuse rules provide foundation but actual composition and capability contracts remain proposed. Cumulative 56 UC: 18 DIRECT / 31 PARTIAL / 6 GAP / 1 CONFLICT; 77 DR unchanged.

| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-56 | 12.2; UC-21/24/39/41 | BC-D03; BC-D04; DR-01.3; DR-05.3; DR-05.4; DR-07.1; DR-08.1; DR-09 | PARTIAL | All or multiple skills and methods, flexible combination, capability contracts and compatibility; no fixed Package enumeration or mandatory sequence. |

## Coverage checkpoint — 12.2 (2026-12-11)
Base ce50b11d7e465e879a021ad98ce39d8b39231c31. 11 synthetic cases NOT_RUN; UC-56 PARTIAL, previous classifications unchanged. Candidate Reader/Player/Lookup/Recorder/Editor/Review/Assessment business contracts and composition patterns; not technical interface or runtime proof. UC-20/54 GAP, UC-43 CONFLICT. Next 12.3 Package composition and configuration lifecycle.

## R01.04 extension — UC-57–60 (12.3–12.11, 2026-12-11)
Prior 56 rows preserved. Four additional PARTIAL entries; cumulative 60 UC: 18 DIRECT / 35 PARTIAL / 6 GAP / 1 CONFLICT. Previously recorded 77 proposed DR definitions unchanged; no new canonical IDs.

| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-57 | 12.3–12.6 | UC-21/24/39/40/52/56; BC-D03/04; DR-09; DR-04.2/04.4; DR-05.3/05.4 | PARTIAL | Value and intent examples recorded; actual evaluation, default provisioning and lifecycle policy unresolved. |
| UC-58 | 12.6–12.9 | UC-21/23/35/39/40/51/55/56; DR-01.1; DR-05.3/05.4; DR-09.3/09.4/09.8 | PARTIAL | Module as prepared domain experience; Library discovery, not ownership. No committed catalog, licensing, separate Application entity or fixed hierarchy. |
| UC-59 | 12.9–12.10 | UC-21/23/24/39/41/51/56; DR-01.1/01.3; DR-03.2/03.5; DR-04.2/04.4; DR-05.3/05.4; DR-07.1/07.5; DR-08.1; DR-09.8 | PARTIAL | Explicit eligible handoff, source provenance, compatibility, advanced playback alignment and actual output boundaries; no forced copying or required setup. |
| UC-60 | 12.11 | UC-23/24/39/40/52/56/59; DR-05.3/05.4; DR-09.3/09.4/09.8 | PARTIAL | Core default where compatible vs optional independently valuable practice; Tool descriptive, Extension not separate managed object yet, Package optional. Exact compatibility/availability and acceptance pending. |

## Coverage checkpoint — 12.11 consolidation (2026-12-11)
Current conversation 12.3–12.11 reviewed, with 15 synthetic acceptance candidates NOT_RUN. Latest working interpretation supersedes mandatory basic Reader/Dictionary/Highlight setup, separate Application tier and overly granular managed Tool/Extension candidates; optional composition remains. UC-43 CONFLICT, UC-20/54 GAP and prior statuses unchanged. No approval, source/schema/Sheets change, runtime or empirical tests. Next 12.12: core capability vs independent kit contracts, compatibility and authorized handoff; R02.16 remains open.

## 12.11 — Cross-document requirement standardization
See [Business Requirements Baseline](business-requirements-baseline.md) for exact source-intent index and acceptance candidates; 23 BR review locators, not competing canonical DR or promoted decisions. No previous coverage changed. All acceptance NOT_RUN. Hold at 12.11.

## R01.04 extension — UC-61 (12.11 review hold)
| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-61 | 12.11.2; BR-03/05/06/07/11/12/13/14/17/18/21/22 | UC-51; DR-01.1; DR-05.3; DR-05.4; DR-06.3; DR-07.2; DR-08.1; BC-D31 | PARTIAL | System Module authoring vs Workspace use; authoring scope unresolved under UC-51, reusable artifacts, versioned use, attempts, rubric and outcome independent; no duplication of capability or new infrastructure architecture. |
61 UC: 18 DIRECT / 36 PARTIAL / 6 GAP / 1 CONFLICT. 23 BR and 77 DR unchanged in count; 10 additional synthetic scenarios NOT_RUN. Hold at 12.11.

## R01.04 extension — UC-62 (12.11 review hold)
| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-62 | 12.11.3; BR-02/03/05–14/17–22 | UC-51/58–61; DR-01.1; DR-02.2; DR-05.3; DR-05.4; DR-09; DR-10.3 | PARTIAL | Bidirectional reuse, reading review, source-specific records, compatible contracts and validated configuration; retention/compatibility/participation policy open. |
62 UC: 18 DIRECT / 37 PARTIAL / 6 GAP / 1 CONFLICT. 23 BR / 77 DR unchanged in count; 12 additional synthetic cases NOT_RUN. Hold at 12.11.

## R01.04 extension — UC-63–65 (Chapter 12 final consolidation)
| UC | Candidate locator | Existing rule / direction | Coverage | Boundary |
|---|---|---|---|---|
| UC-63 | 12.13 | BR-01; BR-02; BR-03; BR-04; BR-05; BR-06; BR-07; BR-11; BR-12; BR-13; BR-14; BR-16; BR-17; BR-22; UC-51; BC-D31; DR-09; DR-05.3; DR-05.4; DR-07.1; DR-08.1 | PARTIAL | Profile scope, level criteria, curriculum compatibility and assessment remain open. |
| UC-64 | 12.14–12.15 | BR-02; BR-05; BR-06; BR-07; BR-08; BR-11; BR-12; BR-13; BR-17; BR-18; BR-21; UC-51; BC-D31; DR-09; DR-05.3; DR-05.4; DR-07.1; DR-08.1 | PARTIAL | Specific supported input, behavior, versions, customization and authority unresolved. |
| UC-65 | 12.16–12.17 | BR-01; BR-03; BR-04; BR-06; BR-07; BR-08; BR-11; BR-12; BR-13; BR-14; BR-18; BR-21; BR-23; UC-51; BC-D31; DR-09; DR-05.3; DR-05.4; DR-07.1; DR-08.1 | PARTIAL | User confirms direction for consolidation; specific provisioning/cardinality, authoring authority, configuration semantics and executed acceptance remain open. |

Current product baseline: Chapter 12 consolidated at 12.17; 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; all acceptance NOT_RUN. Six core concepts: Module (provided experience/capability), Workspace (owned working context and purpose), Resource (material/reference), Library (authorized discovery), Kit (independently useful practice), Package (optional reusable setup). Four responsibility viewpoints: Platform, System, Composition, Working environment. Common semantics and capabilities; independent scope, content, config, activities and records. No mandatory Package, specialized Module or new entity per noun. UC-43/51/54 and R02.16 remain open; no implementation authorized. F01–F16 synthetic acceptance candidates NOT_RUN. No new canonical DR or BR count. Earlier checkpoint pointers are historical.
