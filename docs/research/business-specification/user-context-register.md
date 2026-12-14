# User context register — R01.02

**Current register checkpoint:** 65 UC through 12.17. [Business Requirements Baseline](business-requirements-baseline.md) maps all 65 to business review locators. The documentation review/hold request is workflow direction, not a new functional UC.

Date: 2026-12-11. Audit base: 56f05db5559ce18ececd95e13d98e3de39d9aa46.
Scope: directly visible substantive user additions to Chapter 7–8 and R01 documentation discussion. 26 trace entries from eight product input turns (7.4, 7.9, 7.11–15, 8.4) and governance turns; not a count of functional requirements or all historical messages. Vietnamese paraphrases preserve business meaning, not private transcripts. Earlier Part I and older research context not exhaustively re-audited; no claim of complete chat history. Pure continuation commands have no independent requirement and do not authorize approval or implementation. Custom Instructions changes govern response formatting, not product scope; excluded from public project register.

Coverage labels refer to the prior session digest, not acceptance: Captured = substantive intent present; Partial = nuance was condensed or missing; New = current direction. All rows are USER_DIRECTION/input, not approved implementation or verified effectiveness; referenced DL/KM/etc IDs remain analyst candidates. Preserve explicit user constraints separately from assistant-derived design safeguards.

<a name="uc-01"></a>

## UC-01 — Daily Signature
Session: 7.4. Prior coverage: Captured.
User intent / situation: Một câu gắn với ngày hoạt động, vừa truyền cảm hứng vừa có giá trị ngôn ngữ.
Candidate trace: DL-01; LL-05.
Open / analyst interpretation: Phạm vi theo ngày/user/workspace, múi giờ.

<a name="uc-02"></a>

## UC-02 — Daily novelty
Session: 7.4. Prior coverage: Captured.
User intent / situation: Nội dung học mới từng ngày phải khác nhau; phân biệt ôn luyện có chủ đích.
Candidate trace: DL-02/03.
Open / analyst interpretation: Khoảng chống lặp, tiêu chí tương đương.

<a name="uc-03"></a>

## UC-03 — Contextual recommendation
Session: 7.4. Prior coverage: Captured.
User intent / situation: Bộ lọc kỹ năng, đề xuất tài liệu theo yêu cầu và đối tượng từng workspace.
Candidate trace: DL-04; LL-05.
Open / analyst interpretation: Nguồn, chất lượng, bộ lọc.

<a name="uc-04"></a>

## UC-04 — Time budget
Session: 7.4. Prior coverage: Captured.
User intent / situation: Nội dung bổ trợ không được chiếm cả ngày hoặc làm gián đoạn hoạt động chính.
Candidate trace: DL-05/06/07; LP-06.
Open / analyst interpretation: Ngân sách thời gian và cách ước lượng.

<a name="uc-05"></a>

## UC-05 — External curriculum
Session: 7.4. Prior coverage: Captured.
User intent / situation: Tiếp nhận giáo trình/file ngoài và khai thác tính năng nội bộ; khó khăn chuẩn hóa phải được xử lý có mục đích.
Candidate trace: RC-01/02/03/10; 7.14–15.
Open / analyst interpretation: Import/export, độ chính xác, quyền nguồn.

<a name="uc-06"></a>

## UC-06 — AI-assisted content
Session: 7.4. Prior coverage: Captured.
User intent / situation: AI nội bộ hỗ trợ tạo card, vocab, phrasal verb, collocation, lesson thay cho thao tác thủ công tốn công.
Candidate trace: KM-05; VK-07; LD-10; UA-05.
Open / analyst interpretation: Chất lượng, lưu nháp, quyền tạo.

<a name="uc-07"></a>

## UC-07 — Mascot-mediated operations
Session: 7.4. Prior coverage: Partial: mascot role not explicit in prior digest.
User intent / situation: Linh vật đại diện cho trợ lý AI có thể hỗ trợ thao tác tạo và tổ chức nội dung trong hệ thống, không chỉ trang trí.
Candidate trace: 7.4; 8.5; C0-D01.
Open / analyst interpretation: Phân biệt nhân vật UI, công cụ và authority; không mặc định mỗi linh vật là agent riêng.

<a name="uc-08"></a>

## UC-08 — Action-oriented prompts
Session: 7.4. Prior coverage: Partial: prompt guidance condensed.
User intent / situation: Gợi ý lệnh chat có ngữ cảnh chính xác: tạo lesson và lưu vào vị trí đã chỉ định, giảm gánh nặng diễn đạt lệnh.
Candidate trace: 7.4; UA-01/02/05.
Open / analyst interpretation: Intent/action/object/context/constraints/destination/permission; làm rõ khi thiếu.

<a name="uc-09"></a>

## UC-09 — Compositional semantics
Session: 7.4, 7.11. Prior coverage: Partial: sentence-level concern condensed.
User intent / situation: Nghĩa của câu và tổ hợp từ phụ thuộc ngữ cảnh; dịch rời từng đơn vị có thể sai nghĩa toàn câu; luyện phản xạ hiểu câu.
Candidate trace: KM-01/02; VK-02/03/04/08; LL-02.
Open / analyst interpretation: Đánh giá ví dụ câu, ngữ cảnh và nghĩa tổng thể, không chỉ từ điển.

<a name="uc-10"></a>

## UC-10 — Time states
Session: 7.9. Prior coverage: Captured.
User intent / situation: Phân biệt thời gian học/làm, nghỉ, stop/pause; người dùng chủ động điều khiển, đồng hồ có thể gây sao nhãng.
Candidate trace: LT-01/02/09/11.
Open / analyst interpretation: Ẩn timer, trạng thái không xác định.

<a name="uc-11"></a>

## UC-11 — Parallel recording
Session: 7.9. Prior coverage: Captured.
User intent / situation: Ghi nhận chủ động song song với ghi nhận tự nhiên của hệ thống; cho phép hiệu chỉnh, không cộng trùng.
Candidate trace: LT-01/03/04/05.
Open / analyst interpretation: Nguồn dữ liệu và đối soát khoảng chồng lấn.

<a name="uc-12"></a>

## UC-12 — Comparative analytics
Session: 7.9. Prior coverage: Captured.
User intent / situation: Dashboard liệt kê rõ lịch sử, thời gian học/nghỉ/ôn luyện, phương án học kết hợp, so sánh trước/sau để nhìn nhận quá trình phát triển khách quan hơn.
Candidate trace: LT-06/07/09; LL-08.
Open / analyst interpretation: Không suy ra năng lực hoặc attention từ duration; đối chiếu bằng chứng.

<a name="uc-13"></a>

## UC-13 — Positive recognition
Session: 7.9. Prior coverage: Captured.
User intent / situation: Tổng kết và ghi nhận điểm tích cực hàng tuần/tháng, truyền cảm hứng và động lực.
Candidate trace: LT-08; LL-09.
Open / analyst interpretation: Không mặc định leaderboard, streak bắt buộc.

<a name="uc-14"></a>

## UC-14 — Lexical categories
Session: 7.11. Prior coverage: Captured.
User intent / situation: Từ vựng, cụm động từ, collocation, idioms là các đối tượng cần hỗ trợ.
Candidate trace: VK-01–08; LL-02.
Open / analyst interpretation: Phân loại có thể giao nhau; không ép bảng độc lập.

<a name="uc-15"></a>

## UC-15 — Authoring and targets
Session: 7.12. Prior coverage: Captured.
User intent / situation: Giáo viên/cá nhân soạn lộ trình, mục tiêu, giáo trình, phương pháp học hoặc giảng dạy; workspace đáp ứng cách tổ chức đó.
Candidate trace: LD-01/02/03/05/11.
Open / analyst interpretation: Phân biệt nội dung với hành vi thực thi.

<a name="uc-16"></a>

## UC-16 — Assignment recipients
Session: 7.12. Prior coverage: Captured.
User intent / situation: Giao bài hoặc công việc theo lớp, nhóm/cá thể; cá nhân tự đặt target và công việc.
Candidate trace: LD-04/05/06/07.
Open / analyst interpretation: Phạm vi quyền, deadline, nộp và đánh giá.

<a name="uc-17"></a>

## UC-17 — Experience uncertainty
Session: 7.13. Prior coverage: Partial: prior digest mainly describes AI proposals.
User intent / situation: Chưa hình dung được trải nghiệm thiết lập một giáo trình lớn hay tài liệu; cần minh họa và kiểm chứng cách dùng thực tế.
Candidate trace: 7.13; LD-11.
Open / analyst interpretation: Câu hỏi mở về trải nghiệm, không phải phê duyệt block editor hoặc mockup.

<a name="uc-18"></a>

## UC-18 — Connected repository
Session: 7.14. Prior coverage: Captured.
User intent / situation: Kết nối nguồn nội bộ/ngoài hệ thống thành kho học liệu có thể khai thác theo tình huống.
Candidate trace: RC-01/04/05; 7.15.
Open / analyst interpretation: Reference/copy/derive, provenance và quyền.

<a name="uc-19"></a>

## UC-19 — Existing teaching practice
Session: 7.14. Prior coverage: Captured.
User intent / situation: Giáo viên đã có giáo trình, lộ trình, chuyên đề và phương pháp duy trì lâu dài; không bắt nhập lại hoặc soạn lại mọi thứ.
Candidate trace: RC-01/02/09; LD-08.
Open / analyst interpretation: Kiểm chứng chi phí setup thực tế.

<a name="uc-20"></a>

## UC-20 — Avoid repeated assignment
Session: 7.14. Prior coverage: Captured.
User intent / situation: Giao bài mỗi ngày không mặc nhiên là hành vi cần thiết; hỗ trợ môi trường đã thiết lập và học viên khai thác chủ động.
Candidate trace: RC-06/09; LD-04.
Open / analyst interpretation: Self-paced, scheduled, guided, targeted assignment.

<a name="uc-21"></a>

## UC-21 — Module-resource connections
Session: 7.14. Prior coverage: Captured.
User intent / situation: Mỗi module được thiết lập có thể kết nối nguồn học liệu rõ ràng, người khác truy cập theo cấu hình và tính chất từng phần.
Candidate trace: RC-04/05/06/07; Chapter 12.
Open / analyst interpretation: Phân biệt access grant và Team membership; kit/package reconciliation.

<a name="uc-22"></a>

## UC-22 — Reject indiscriminate bulk processing
Session: 7.15. Prior coverage: Captured.
User intent / situation: Không import một đống tài liệu rồi yêu cầu AI chia nhỏ và đưa vào từng resource khi không có mục đích cụ thể.
Candidate trace: RC-02/10; 7.15.
Open / analyst interpretation: Selective extraction; bounded batch use not prohibited when purpose clear.

<a name="uc-23"></a>

## UC-23 — Property-based utilization
Session: 7.15. Prior coverage: Captured.
User intent / situation: Xuất phát từ công việc thực tế, tình huống và đặc tính học liệu để chọn năng lực phù hợp.
Candidate trace: 7.15; RC-04/05/09.
Open / analyst interpretation: Use before transform, minimum setup.

<a name="uc-24"></a>

## UC-24 — Evolution of work methods
Session: 8.4. Prior coverage: Captured.
User intent / situation: Ví dụ ba nhiệm vụ: ban đầu chọn làm tuần tự khi không có thứ tự bắt buộc; kinh nghiệm giúp nhận ra nhiệm vụ nào làm trước rút ngắn đường tới nhiệm vụ sau; khi hiểu bản chất và phần dùng chung có thể khởi động/kết hợp ba nhiệm vụ. Không áp đặt trình tự, không giả định đồng thời luôn tốt hơn.
Candidate trace: UP-02/03/04/05/06/07.
Open / analyst interpretation: Case rationale explicitly retained; distinguish parallelism and shared activity; dependencies/constraints.

<a name="uc-25"></a>

## UC-25 — Durable session documentation
Session: R01. Prior coverage: Captured.
User intent / situation: Lưu chi tiết từng phiên lên repo và Docs khi context tăng dần; không đợi tất cả được phê duyệt.
Candidate trace: R01 governance; ENG-15.
Open / analyst interpretation: Versioned record, review copy, verify each surface.

<a name="uc-26"></a>

## UC-26 — Source-intent traceability
Session: R01.02. Prior coverage: New in current turn.
User intent / situation: Tích lũy riêng các yêu cầu, câu giải thích, tình huống bổ sung đi kèm lệnh Tiếp tục/Tiếp theo; không hòa tan vào câu trả lời AI.
Candidate trace: R01.02 register; ENG-15.
Open / analyst interpretation: Record original meaning, rationale, case, session, candidate mappings, status, gaps.

## Close protocol
Each substantive session records source-intent entries (including rationale, scenarios, objections and constraints), candidate mappings, open questions and changed decisions. Continue commands alone are navigation; when accompanied by new content record that content before moving on. Corrections append or explicitly supersede; do not overwrite rationale. No private chat dumps or sensitive personal details in the public repository. Do not claim full coverage of unavailable conversation history. Repo versioned register is canonical for this checkpoint; Docs is review mirror. Reconcile UC → candidate → existing DR/BC/ENG IDs → acceptance/evidence, keeping the current IDs as locators. No new technical implementation or acceptance.

## R01.03 — Historical user context recovery (2026-12-11)

Inspected base: 61f60133408d5d42a580e8d81aad880ba74e7c49. Scope: earlier user-intent summaries recovered from discussions dated 2026-12-07, 08, 10 and 11 (Part I), plus business-related context from adjacent product/design discussions. These are reconstructed paraphrases of retrieved user-message summaries, NOT verbatim transcripts, and repo anchors corroborate coverage, not original authorship. No claim of all prior conversations; earlier Part I exact headings/turns not always recoverable. All user-intent entries are business direction or reported scenarios, not independently validated efficacy or new implementation authorization. UC-01–26 preserved; UC-27–49 add 23 earlier-context locators (not 23 new requirements). Coverage refers to previously committed documents: Captured / Partial / Gap. Some concepts overlap earlier UCs intentionally as historical origin, not duplicated requirements.

<a name="uc-27"></a>

### UC-27 — Product purpose
Historical source: 11/12, Part I; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Môi trường học tập, giảng dạy, làm việc và chia sẻ cộng đồng liên quan đến ngôn ngữ; English first, có khả năng mở rộng ngôn ngữ.
Candidate / canonical trace: BC-D01/03; Part I 1.1–1.2; product-context §1.
Open / analyst interpretation: Không đồng nhất với IELTS hoặc LMS; chưa xác lập MVP.

<a name="uc-28"></a>

### UC-28 — Initial customer scenario
Historical source: 11/12, Part I; recovered user-message summary. Prior coverage: Partial.
User intent / situation: Kiểm chứng sản phẩm trước với một người tự học hướng tới IELTS 7.0; cần phục vụ nhu cầu thực tế trước khi mở rộng.
Candidate / canonical trace: Part I 1.1, 5.1, 6; CL-01/02.
Open / analyst interpretation: Mục tiêu là kịch bản phát triển sản phẩm, không phải kết quả đã đạt hoặc cam kết; không lưu dữ liệu định danh.

<a name="uc-29"></a>

### UC-29 — Fragmented study materials
Historical source: 07/12, 11/12, Part I; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Giảm thời gian tìm kiếm và phân tán học liệu khi học/ôn luyện, duy trì công việc đang thực hiện; không để việc quản trị công cụ chiếm thời gian học.
Candidate / canonical trace: P01–P06; CL-02/03; BC-D04; DR-09; ENG-11.
Open / analyst interpretation: Đo thời gian chuẩn bị, truy xuất, tiếp tục, không suy ra mọi chuyển tab đều xấu.

<a name="uc-30"></a>

### UC-30 — External and public learning sources
Historical source: 11/12, Part I; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Khai thác nguồn học liệu public, nguồn bên ngoài, nội dung đã có; lựa chọn phù hợp phương pháp của người học.
Candidate / canonical trace: RC-01/02; UC-05/18/19; BC-D20.
Open / analyst interpretation: Public access không đồng nghĩa quyền sao chép/tái phân phối; kiểm tra điều kiện nguồn.

<a name="uc-31"></a>

### UC-31 — Method autonomy and first use
Historical source: 07/12, 11/12, Part I; recovered user-message summary. Prior coverage: Partial.
User intent / situation: Người học tự chọn cách học; tình huống học lại nền tảng, đọc sách, nghe hiểu, luyện nói, khoảng 15 phút/ngày hoặc đổi phương pháp. Có thể tổ chức môi trường độc lập theo từng mục đích/phương pháp khi cần, không ép mọi phương pháp phải có workspace riêng.
Candidate / canonical trace: BC-D04; LL-04; LM-01/03/04; UP-02; Chapter 10.
Open / analyst interpretation: 15 phút là ví dụ, không quota; số lượng workspace và mẫu thiết lập còn mở.

<a name="uc-32"></a>

### UC-32 — Different learner needs
Historical source: 11/12, Part I; recovered user-message summary. Prior coverage: Partial.
User intent / situation: Mở rộng từ tự học đến người học và giáo viên tiếng Anh; có nhóm ưu tiên nghe/nói, giao tiếp hơn luyện thi. Tôn trọng nhu cầu khác nhau.
Candidate / canonical trace: Part I 5.1–5.2; LL-01/04.
Open / analyst interpretation: Phân khúc nhu cầu không phải loại tài khoản; chưa khảo sát quy mô/thị trường.

<a name="uc-33"></a>

### UC-33 — Teaching scale scenario
Historical source: 11/12, Part I; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Kịch bản lớp 43 học sinh, bốn lớp tương đương 172 lượt chỗ học; cần xét tổ chức học liệu, điều phối và phản hồi cho nhiều người.
Candidate / canonical trace: Part I 5.2; LD-04/07; UC-16; Chapter 13.
Open / analyst interpretation: 43 × 4 = 172 chỗ, không phải 172 khách hàng duy nhất, doanh thu hoặc tải runtime đã đo; không suy ra số giáo viên.

<a name="uc-34"></a>

### UC-34 — Paper-to-digital continuity
Historical source: 11/12, Part I; recovered user-message summary. Prior coverage: Gap.
User intent / situation: Người học có thể in đề ra làm tay, scan bài đưa lại vào hệ thống để khai thác, đọc/nghe/viết/dịch và tự chấm hoặc review; duy trì phương pháp đã có thay vì ép học hoàn toàn trên web.
Candidate / canonical trace: Part I 2.1; UC-05/19; LT-04; RC-01/02/03; LD-09; Chapter 13.
Open / analyst interpretation: Phân biệt file đề gốc, bài làm giấy, ảnh scan, kết quả trích xuất và bài tự chấm. OCR/đánh giá tự động là khả năng cần kiểm chứng, không mặc định.

<a name="uc-35"></a>

### UC-35 — Foundational domain map
Historical source: 07/12, 11/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Ba nhóm cốt lõi: Language, Data/Resource, Kit/Package. User → Personal Workspace; User → Team → Team Workspace; Data/Resource → Workspace; Library → modules kỹ năng → Kit/Package. AI là năng lực mở rộng khi phù hợp.
Candidate / canonical trace: BC-D03/31; product-context §3; Chapters 7, 9–14.
Open / analyst interpretation: Quan hệ nghiệp vụ, không phải schema/ERD; AI không phải điều kiện sử dụng.

<a name="uc-36"></a>

### UC-36 — Language objects
Historical source: 07/12; recovered user-message summary. Prior coverage: Partial.
User intent / situation: Đối tượng ngôn ngữ gồm bảng chữ cái/chữ viết, công thức/cấu trúc, từ vựng, ngữ pháp; cần tiếp cận các ngôn ngữ khác nhau về đặc tính.
Candidate / canonical trace: R01-language; 7.1/7.3/7.5/7.11; LL-01/02; UC-14.
Open / analyst interpretation: Không ép mô hình tiếng Anh cho mọi ngôn ngữ; công thức là khái niệm cần làm rõ theo ngữ cảnh.

<a name="uc-37"></a>

### UC-37 — Independent workspace data lifecycle
Historical source: 07/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Workspace có dữ liệu và vòng đời độc lập; theo dõi tiến trình phát sinh, phương pháp, thời gian và lịch sử ở từng cá thể/team. Tái sử dụng có chọn lọc, không trộn kết quả.
Candidate / canonical trace: BC-D06/10/15/16; DR-02/08; OW-02/06; UC-11/12.
Open / analyst interpretation: Dữ liệu độc lập không mặc nhiên là cơ sở dữ liệu riêng; quyền, retention, export mở.

<a name="uc-38"></a>

### UC-38 — Selective resource sharing
Historical source: 07/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Học liệu có thể chia sẻ/kế thừa từ personal sang team hoặc ngữ cảnh khác; không mặc nhiên chia sẻ toàn bộ lịch sử cá nhân.
Candidate / canonical trace: BC-D17/18/31; DR-05/06; OW-03/04/05; RC-07/08.
Open / analyst interpretation: Chia sẻ một object không cấp membership; không mặc định collaborative editing ở personal.

<a name="uc-39"></a>

### UC-39 — Library and composable capabilities
Historical source: 07/12, 08/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Thư viện cung cấp skill/module, bộ công cụ, giáo án, package/kit và extension AI; người dùng chọn năng lực phù hợp đưa vào workspace, kết hợp nhiều kỹ năng.
Candidate / canonical trace: BC-D03; R02 ecosystem; Chapter 12; UC-21.
Open / analyst interpretation: Chưa xác định install/pin/configure, marketplace hay entity riêng cho từng thành phần.

<a name="uc-40"></a>

### UC-40 — Workspace as a real working environment
Historical source: 08/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Workspace là bức tranh làm việc lớn; mở chức năng đọc sách có thể trải nghiệm một module hoàn chỉnh như GrowMe: Micro Learning Daily, không chỉ widget hoặc blog. Tham khảo để hình dung năng lực, không sao chép sản phẩm.
Candidate / canonical trace: R02 ecosystem §1–3; Chapter 10/12.
Open / analyst interpretation: Book Studio là ví dụ, không feature đã duyệt; chưa kiểm chứng trải nghiệm.

<a name="uc-41"></a>

### UC-41 — Content domains by skill
Historical source: 07/12; recovered user-message summary. Prior coverage: Partial.
User intent / situation: Reading: báo, sách, chủ đề/phong cách. Listening: podcast, phim, short/reel, bài giảng, đoạn trích. Writing/Speaking cũng cần phân tích đặc tính và ngữ cảnh; kết hợp các kỹ năng thay vì phân silo.
Candidate / canonical trace: R01-language; 7.5/7.8/7.15; LL-02/04.
Open / analyst interpretation: Đây là chiều phân loại nội dung/hoạt động, không workspace type hoặc catalog cứng.

<a name="uc-42"></a>

### UC-42 — Team boundary correction
Historical source: 07/12, 08/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Individual/Partner/Team/Class/Group/Community là tình huống người tham gia; personal workspace độc quyền một User; hai người muốn cùng làm việc phải tạo/tham gia Team qua lời mời, rồi sử dụng Team Workspace. Không dùng workspace_members độc lập làm cơ chế cộng tác.
Candidate / canonical trace: BC-D31; TW-01–05; OW-05; Chapter 9/10.
Open / analyst interpretation: BC-D31 supersedes old direct shared workspace candidate; số Team Workspace chưa được duyệt.

<a name="uc-43"></a>

### UC-43 — Separate team creation
Historical source: 10/12; recovered user-message summary. Prior coverage: Partial.
User intent / situation: Tạo Team không mặc nhiên sinh Workspace; mời thành viên và tạo Team Workspace là hành vi riêng sau đó, giữ độc lập mục đích quản lý Team và môi trường làm việc.
Candidate / canonical trace: BC-D30/31/32; team-collaboration.md; Chapter 9.
Open / analyst interpretation: Recovered historical summary reports this user direction; verify canonical behavior and cardinality, not runtime proof.

<a name="uc-44"></a>

### UC-44 — Account, workspace, tab and session
Historical source: 07/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Phân tích tính độc lập Account–Workspace–tab–session từ tình huống thực tế: giữ đúng ngữ cảnh đang làm việc, không mặc nhiên đồng nhất tab với phiên đăng nhập hoặc hoạt động học.
Candidate / canonical trace: product-context §2/5; R01-language; BC-D19; ENG-05/06; LS-01/02.
Open / analyst interpretation: Không tạo cơ chế session phức tạp nếu chưa có nhu cầu; concurrency and runtime acceptance open.

<a name="uc-45"></a>

### UC-45 — Google Docs learning case
Historical source: 07/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Nguồn tham chiếu do người dùng đưa: Từ 4.0 lên 8.5 IELTS chỉ với 1 file Google Docs; khai thác tự sửa, version history, voice typing, error logs và active learning với ít công cụ.
Candidate / canonical trace: human-reality.md; CL-02/03; DR-08; BC-D04.
Open / analyst interpretation: Lời kể trong video, không chứng minh nguyên nhân tăng điểm hoặc hiệu quả BESCOM. Nguồn được ghi trong repo, không kiểm chứng lại transcript lần này.

<a name="uc-46"></a>

### UC-46 — Human intent before system abstractions
Historical source: 07/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Mục đích là học và dùng ngôn ngữ chứ không quản lý mode, workspace, kit hay resource; complexity bên trong, simplicity bên ngoài. AI hỗ trợ nhưng không thay thế tư duy, tự sửa và thực hành.
Candidate / canonical trace: BC-D04; ENG-11; human-reality.md; UC-22/23/24.
Open / analyst interpretation: Không ép focus mode hoặc suy diễn năng lực; cần đo lợi ích tác vụ thực tế.

<a name="uc-47"></a>

### UC-47 — Portable business context
Historical source: 07/12, 11/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Nghiệp vụ phải có bằng chứng, quy chuẩn, tài liệu và trạng thái công việc để agent mới, phiên chat mới hoặc tài khoản khác đọc và tiếp tục mà không phụ thuộc vào lịch sử chat.
Candidate / canonical trace: BC-D07/12; ENG-15; AG-02; UC-25/26.
Open / analyst interpretation: Tài liệu tồn tại không chứng minh agent hiểu; independent evaluation NOT_RUN.

<a name="uc-48"></a>

### UC-48 — Single document and tracker
Historical source: 11/12, Part I; recovered user-message summary. Prior coverage: Partial.
User intent / situation: Một Google Docs cho tài liệu nghiệp vụ, một Google Sheet để theo dõi task/requirement; soạn từng phần rõ ràng, review trước khi công nhận quyết định. Chỉ đạo mới UC-25 cho phép lưu draft từng phiên, không tự động phê duyệt.
Candidate / canonical trace: R01 governance; UC-25/26; ENG-15.
Open / analyst interpretation: Không tạo tài liệu trùng lặp, không sửa Sheets trong checkpoint này; phân biệt lưu draft và accepted.

<a name="uc-49"></a>

### UC-49 — Settings vs working experience
Historical source: 08/12, 10/12; recovered user-message summary. Prior coverage: Captured.
User intent / situation: Settings phục vụ thiết lập Account/Personal/Team/Workspace, tách môi trường làm việc chính; chuyển Team/Workspace đúng ngữ cảnh. Trải nghiệm thao tác quản trị sâu, không phải trang blog hoặc mockup một click.
Candidate / canonical trace: BC-D32; C0 design docs; Chapter 10.
Open / analyst interpretation: Không áp đặt design/layout cụ thể, không thay đổi UI/source trong recovery.

### Recovery limits and handoff
Part I scenarios not all recovered verbatim. Historical context search is selective; unavailable exact turns and fuller teaching/assessment cases remain open. No inferred personal records, private transcripts, external evidence reinspection or implementation checks. Known conflict is explicitly governed by BC-D31; earlier research is retained as historical rather than silently rewritten. Paper-to-digital scenario UC-34 was not explicit in inspected Part I digest: carry into Chapter 11/13 for requirements, rights and test design. All candidates still need exact-ID crosswalk and owner review. Next R01.04 — UC → existing DR/BC/ENG crosswalk and 8.6 consolidation, then Chapter 9. 

<a name="uc-50"></a>

## UC-50 — Fundamental control, review and management authority
Session: 9.6; 2026-12-11. Source: direct user message. Prior coverage: New clarification (related concepts already present in 9.2/9.4).
User wording: "vẫn có các quyền hạn cơ bản của người kiểm soát và rà soát, cũng như quản lý."
User intent: Team flexibility must retain basic authority for control, review and management.
Candidate trace: 9.6.1; UA-01/02/03/07/08; TW-03; DR-04.2; DR-06.4/06.5; DR-10.3/10.7; ENG-06/13.
Open / analyst interpretation: concrete operations, reviewer/manager scopes, inspection vs modification, delegated privileges, evidence/retention; no automatic broad access to private records, new mandatory roles or approved matrix. Not approval of UC-43 or source changes.

<a name="uc-51"></a>

## UC-51 — Workspace required to start working
Session: 10.0; 2026-12-11. Source: direct user message. Prior coverage: New explicit clarification of existing working-context direction.
User wording: "phải có workspace bắt đầu làm việc."
User intent: Actual working activities in BESCOM require a Workspace before starting.
Candidate trace: Chapter 10.0; BC-D31/32; TW-01–05; DR-04.2/04.4; ENG-06/10; R01-language invariants.
Open / analyst interpretation: eligible authorized context, first provisioning, selection, preview/management versus actual work, no mandatory lengthy setup. Does not decide automatic Workspace creation with Team, minimum cardinality outside work, or personal workspace provisioning (UC-43 remains open).

<a name="uc-52"></a>

## UC-52 — Justify and evaluate purpose of the chosen direction
Session: 10.1; 2026-12-11. Source: direct user message. Prior coverage: New explicit methodological clarification; product evaluation principles already present in Part I.
User wording: "hướng đi này cũng phải có lý do và việc đánh giá về mục đích."
User intent: The Workspace-centered direction (and subsequent design decisions) must have an explicit rationale tied to purpose and an evaluation of its value, not only conceptual description.
Candidate trace: Chapter 10.1; Part I 2.2/3.1/3.2/4; BC-D04; DR-09; ENG-11/14/15.
Open / analyst interpretation: compare direct User area, folders and working context alternatives; actual evaluation not performed; first-use/return-use overhead, continuity, contextual correctness and learning evidence; no fixed KPI or auto-provisioning decision. UC-51 remains required; do not treat it as proof of value.

<a name="uc-53"></a>

## UC-53 — Evaluate Postman workspace defaults and lifecycle
Session: 10.2; 2026-12-11. Source: direct user message and two supplied screenshots. User asks whether account creation/first use establishes workspace automatically, how purpose and working environment lifecycle are evaluated, and relationship of default, Team and Personal Workspace. Screenshots described in Chapter 10.2; account identifiers excluded. Reference research is requested, not approval to copy Postman. Candidate trace: 10.2; UC-43/51/52; BC-D31/32; TW-01–05; DR-07.5/07.6; DR-09; ENG-06/10/11. Open: provisioning moment, invited account, default selection, Team cardinality, last workspace, archive/export/delete rules. Official documentation verified; signup/runtime experiments NOT_RUN.

<a name="uc-54"></a>

## UC-54 — Accountless participation, guardian-managed learners and temporary sessions
Session: 10.4; 2026-12-11. Source: direct user message.
User intent / situation: Học sinh cấp 1 có thể được phụ huynh quản lý, không nhất thiết tự đăng nhập hoặc có tài khoản. Giáo viên có thể công bố một phần môi trường để ôn tập, làm bài, nộp bài và thu thập báo cáo; người học mở link, điền mã/họ tên, sử dụng phiên tạm và hết phiên thì không còn quyền truy cập. Đánh giá hành vi, đánh đổi, độ phức tạp và giá trị vòng đời so với bắt buộc tài khoản.
Candidate trace: 10.4; UC-16/20/33/42/50/51/52; BC-D31; TW-02/03/05; DR-04.2; DR-06.4/06.5; DR-07.8/07.9; DR-10.3/10.7/10.10/10.11/10.12; ENG-05/06/11/13.
Open / analyst interpretation: distinguish guardian/account holder from learner/data subject; bounded published activity rather than full public workspace; temporary access expiry vs retention of submitted evidence; name/code assurance; stable scoped identity for longitudinal progress; child privacy/guardian authority and legal review. No approved guest membership or hidden account, no automatic erasure claim. Prior actor assumptions require review.

<a name="uc-55"></a>

## UC-55 — Duplicate naming, workspace identity and capability levels
Session: 10.5; 2026-12-11. Source: direct user message.
User wording: "việc trùng lặp tên trong hệ thống, và trong 1 team, hay trùng lặp workspace.... năng lực và mức độ."
User intent: Evaluate duplicate naming across system and within Team/workspace, and capabilities and levels of working environment. 
Candidate trace: 10.5; UC-52/54; TW-01–05; DR-04.2/04.4; DR-07.1/07.5/07.7/07.9; DR-09; ENG-06/10/11/13.
Open / analyst interpretation: display name vs unique locator vs stable identity; scoped warning vs strict uniqueness; accidental duplicate operation vs deliberate context; configuration depth vs capability maturity vs learner competence; reuse definitions, distinct data. No approved uniqueness constraint or capability tier. User wording ambiguous about which kind of level; preserve both configuration depth and capability maturity for review, not assume feature tiers.

<a name="uc-56"></a>

## UC-56 — Open-ended multi-skill capability composition
Session: 12.2; 2026-12-11. Source: direct user message.
User wording: "kết hợp và được hiểu thế nào, nếu họ học tất và nhiều hơn các phương án."
User intent: Understand how combinations work when the learner studies all skills or wants more combinations than the illustrated alternatives.
Candidate trace: Chapter 12.2; UC-21/24/39/41/46/52/55; BC-D03/04; DR-01.3; DR-05.3/05.4; DR-07.1; DR-08.1; DR-09.
Open / analyst interpretation: Skills, method, resource and capability independent; coexistence, handoff, iteration, alternatives and compatible parallel work. All skills selected does not mean all tools executed or all evidence established. Do not impose predefined Package combinations, generic workflow, arbitrary limits or a separate workspace per skill. Exact compatibility, required teacher steps and composition lifecycle pending. No implementation approved.

<a name="uc-57"></a>

## UC-57 — Learning-value justification and intent-led workspace
Session: 12.3–12.6; 2026-12-11. Source: direct user turns in current conversation, consolidated paraphrase; USER_DIRECTION, not approved implementation.
User intent / situation: User requests exact value of kit/resource/package/module/library beyond self-defined relationships, concrete behaviors, mind maps, daily intent, lifecycle, and complete Workspace formation. Distinguish human learning from tooling; justify each abstraction and compare simple workflows.
Candidate trace: Chapter 12.3–12.6; UC-21/24/39/40/52/56; BC-D03/04; DR-09; DR-04.2/04.4; DR-05.3/05.4.
Open / analyst interpretation: Value and intent examples recorded; actual evaluation, default provisioning and lifecycle policy unresolved.


<a name="uc-58"></a>

## UC-58 — Prepared domain Module and common catalog
Session: 12.6–12.9; 2026-12-11. Source: direct user turns in current conversation, consolidated paraphrase; USER_DIRECTION, not approved implementation.
User intent / situation: User asks about a GrowMe-like BESCOM-owned/provided book treasury as large Module, curated books and prepared work experience; relate Module to Resource, Library, Kit and Package, including parent/child meaning. User prefers calling book application Module.
Candidate trace: Chapter 12.6–12.9; UC-21/23/35/39/40/51/55/56; DR-01.1; DR-05.3/05.4; DR-09.3/09.4/09.8.
Open / analyst interpretation: Module as prepared domain experience; Library discovery, not ownership. No committed catalog, licensing, separate Application entity or fixed hierarchy.


<a name="uc-59"></a>

## UC-59 — Resource-context practice handoff and personalized learning
Session: 12.9–12.10; 2026-12-11. Source: direct user turns in current conversation, consolidated paraphrase; USER_DIRECTION, not approved implementation.
User intent / situation: User wants book-local highlights, vocabulary and saved sentences followed by self-organized flashcard review, writing, speaking, rereading, grammar progression and multiple-choice practice in chosen Workspace. Also import PDF/documents, adapt reading experience, read aloud with start/stop/seek and synchronized word/sentence highlighting; organize next learning after reading.
Candidate trace: Chapter 12.9–12.10; UC-21/23/24/39/41/51/56; DR-01.1/01.3; DR-03.2/03.5; DR-04.2/04.4; DR-05.3/05.4; DR-07.1/07.5; DR-08.1; DR-09.8.
Open / analyst interpretation: Explicit eligible handoff, source provenance, compatibility, advanced playback alignment and actual output boundaries; no forced copying or required setup.


<a name="uc-60"></a>

## UC-60 — Default common language interactions; avoid abstraction overload
Session: 12.11; 2026-12-11. Source: direct user turns in current conversation, consolidated paraphrase; USER_DIRECTION, not approved implementation.
User intent / situation: Final user correction: reading anything should already have lookup and highlight; dictionary should naturally provide pronunciation/phonetic transcription, audio and save. Separating unchanged common interactions into configurable kits/extensions overloads product. Revisit earlier import/kit setup assumption.
Candidate trace: Chapter 12.11; UC-23/24/39/40/52/56/59; DR-05.3/05.4; DR-09.3/09.4/09.8.
Open / analyst interpretation: Core default where compatible vs optional independently valuable practice; Tool descriptive, Extension not separate managed object yet, Package optional. Exact compatibility/availability and acceptance pending.

Recovery boundary: current visible conversation 12.3–12.11 reviewed in order; pure continuation and document-update commands do not add product intent. Assistant alternatives retained in Chapter 12 as provisional/superseded where relevant. Four grouped intent IDs, not a count of messages or functional requirements.

<a name="uc-61"></a>

## UC-61 — System Module authoring and reusable resources across Workspaces
Session: 12.11 review hold; 2026-12-11. Source: direct user message, paraphrase; USER_DIRECTION, not approved implementation.
User intent / situation: distinguish BESCOM system Modules from Workspace organization and reuse. Future Slides/presentation, Quiz/Quizlet-like authoring, exam preparation, grading, IELTS materials and supplementary thematic packages: author/create in Module, save reusable resources, use in selected Workspaces. Shared terminology and capabilities/infrastructure should be consistent without making Workspace rebuild Modules.
Candidate trace: Chapter 12.11.2; BR-05/06/07/11/12/13/14/17/18/21/22; UC-51 (authoring context vs destination), DR-01.1, DR-05.3, DR-05.4, DR-06.3, DR-07.2, DR-08.1.
Open / analyst interpretation: authoring scope under UC-51, resource custody/rights, versioned use, attempt/evaluation separation and UI/infrastructure boundaries need decisions; no implicit global authoring authorization, committed feature catalog, schema or deployment architecture. PARTIAL.

<a name="uc-62"></a>

## UC-62 — Bidirectional Module reuse, reading review and common contracts
Session: 12.11 review hold; 2026-12-11. USER_DIRECTION. System book reading, page/section/book review of saved/looked-up items and useful vocabulary/idioms/patterns/grammar; selective follow-up flashcards/grammar in chosen Workspace; import own document and reuse same Books experience with changed content. Shared templates/contracts/capabilities and varying presentation/configuration including colors, templates, participants and codes. Distinguish source-specific records, reusable configuration, semantic contracts and authority; suggestions vs saved vs verified. Candidate trace: Chapter 12.11.3; BR-02, BR-03, BR-05, BR-06, BR-07, BR-08, BR-09, BR-10, BR-11, BR-12, BR-13, BR-14, BR-17, BR-18, BR-19, BR-20, BR-21, BR-22; UC-51/58–61. Compatibility, retention, authoring and participation policy unresolved; PARTIAL. No implementation.

<a name="uc-63"></a>

## UC-63 — System learning programs, independent Workspace and Profile
Session: 12.13; 2026-12-11. Source: visible user messages, consolidated paraphrase; USER_DIRECTION, not approved implementation.
User intent / situation: System Modules may supply BESCOM-defined language levels, learning methods, curricula and IELTS learning materials; these connect with Workspace and Profile. Workspace can independently organize learning, adopt all or part of a Module, or use common templates/contracts/capabilities without a corresponding specialized Module.
Candidate trace: 12.13; BR-01, BR-02, BR-03, BR-04, BR-05, BR-06, BR-07, BR-11, BR-12, BR-13, BR-14, BR-16, BR-17, BR-22; existing DR and BC/TW anchors through BR baseline.
Open / analyst interpretation: Profile scope, level criteria, curriculum compatibility and assessment remain open. PARTIAL.

<a name="uc-64"></a>

## UC-64 — System-defined and User/Team-defined components with common semantics
Session: 12.14–12.15; 2026-12-11. Source: visible user messages, consolidated paraphrase; USER_DIRECTION, not approved implementation.
User intent / situation: Clarify independence and shared nature of Module, Package, Kit, Resource and examples of topics, basic dialogue, sentence building, pronunciation and vocabulary at system versus self-configured level. Shared capability and contract; varying content, configurations, method and actual outcomes. No new Module per topic or skill.
Candidate trace: 12.14–12.15; BR-02, BR-05, BR-06, BR-07, BR-08, BR-11, BR-12, BR-13, BR-17, BR-18, BR-21; existing DR and BC/TW anchors through BR baseline.
Open / analyst interpretation: Specific supported input, behavior, versions, customization and authority unresolved. PARTIAL.

<a name="uc-65"></a>

## UC-65 — Workspace purpose, optional Package and compact domain vocabulary
Session: 12.16–12.17; 2026-12-11. Source: visible user messages, consolidated paraphrase; USER_DIRECTION, not approved implementation.
User intent / situation: User challenges describing Package as the object formed for a learning purpose: Workspace specifies purpose and work organization. Clarify scenarios per Workspace, levels, shared concepts, important objects and lifecycle; consolidate and align documents and behavior. Package is optional reusable arrangement, not a mandatory workspace container or synonym for purpose.
Candidate trace: 12.16–12.17; BR-01, BR-03, BR-04, BR-06, BR-07, BR-08, BR-11, BR-12, BR-13, BR-14, BR-18, BR-21, BR-23; existing DR and BC/TW anchors through BR baseline.
Open / analyst interpretation: User confirms direction for consolidation; specific provisioning/cardinality, authoring authority, configuration semantics and executed acceptance remain open. PARTIAL.
