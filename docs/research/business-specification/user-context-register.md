# User context register — R01.02
Date: 2026-12-11. Audit base: 56f05db5559ce18ececd95e13d98e3de39d9aa46.
Scope: directly visible substantive user additions to Chapter 7–8 and R01 documentation discussion. 26 trace entries from eight product input turns (7.4, 7.9, 7.11–15, 8.4) and governance turns; not a count of functional requirements or all historical messages. Vietnamese paraphrases preserve business meaning, not private transcripts. Earlier Part I and older research context not exhaustively re-audited; no claim of complete chat history. Pure continuation commands have no independent requirement and do not authorize approval or implementation. Custom Instructions changes govern response formatting, not product scope; excluded from public project register.

Coverage labels refer to the prior session digest, not acceptance: Captured = substantive intent present; Partial = nuance was condensed or missing; New = current direction. All rows are USER_DIRECTION/input, not approved implementation or verified effectiveness; referenced DL/KM/etc IDs remain analyst candidates. Preserve explicit user constraints separately from assistant-derived design safeguards.

## UC-01 — Daily Signature
Session: 7.4. Prior coverage: Captured.
User intent / situation: Một câu gắn với ngày hoạt động, vừa truyền cảm hứng vừa có giá trị ngôn ngữ.
Candidate trace: DL-01; LL-05.
Open / analyst interpretation: Phạm vi theo ngày/user/workspace, múi giờ.

## UC-02 — Daily novelty
Session: 7.4. Prior coverage: Captured.
User intent / situation: Nội dung học mới từng ngày phải khác nhau; phân biệt ôn luyện có chủ đích.
Candidate trace: DL-02/03.
Open / analyst interpretation: Khoảng chống lặp, tiêu chí tương đương.

## UC-03 — Contextual recommendation
Session: 7.4. Prior coverage: Captured.
User intent / situation: Bộ lọc kỹ năng, đề xuất tài liệu theo yêu cầu và đối tượng từng workspace.
Candidate trace: DL-04; LL-05.
Open / analyst interpretation: Nguồn, chất lượng, bộ lọc.

## UC-04 — Time budget
Session: 7.4. Prior coverage: Captured.
User intent / situation: Nội dung bổ trợ không được chiếm cả ngày hoặc làm gián đoạn hoạt động chính.
Candidate trace: DL-05/06/07; LP-06.
Open / analyst interpretation: Ngân sách thời gian và cách ước lượng.

## UC-05 — External curriculum
Session: 7.4. Prior coverage: Captured.
User intent / situation: Tiếp nhận giáo trình/file ngoài và khai thác tính năng nội bộ; khó khăn chuẩn hóa phải được xử lý có mục đích.
Candidate trace: RC-01/02/03/10; 7.14–15.
Open / analyst interpretation: Import/export, độ chính xác, quyền nguồn.

## UC-06 — AI-assisted content
Session: 7.4. Prior coverage: Captured.
User intent / situation: AI nội bộ hỗ trợ tạo card, vocab, phrasal verb, collocation, lesson thay cho thao tác thủ công tốn công.
Candidate trace: KM-05; VK-07; LD-10; UA-05.
Open / analyst interpretation: Chất lượng, lưu nháp, quyền tạo.

## UC-07 — Mascot-mediated operations
Session: 7.4. Prior coverage: Partial: mascot role not explicit in prior digest.
User intent / situation: Linh vật đại diện cho trợ lý AI có thể hỗ trợ thao tác tạo và tổ chức nội dung trong hệ thống, không chỉ trang trí.
Candidate trace: 7.4; 8.5; C0-D01.
Open / analyst interpretation: Phân biệt nhân vật UI, công cụ và authority; không mặc định mỗi linh vật là agent riêng.

## UC-08 — Action-oriented prompts
Session: 7.4. Prior coverage: Partial: prompt guidance condensed.
User intent / situation: Gợi ý lệnh chat có ngữ cảnh chính xác: tạo lesson và lưu vào vị trí đã chỉ định, giảm gánh nặng diễn đạt lệnh.
Candidate trace: 7.4; UA-01/02/05.
Open / analyst interpretation: Intent/action/object/context/constraints/destination/permission; làm rõ khi thiếu.

## UC-09 — Compositional semantics
Session: 7.4, 7.11. Prior coverage: Partial: sentence-level concern condensed.
User intent / situation: Nghĩa của câu và tổ hợp từ phụ thuộc ngữ cảnh; dịch rời từng đơn vị có thể sai nghĩa toàn câu; luyện phản xạ hiểu câu.
Candidate trace: KM-01/02; VK-02/03/04/08; LL-02.
Open / analyst interpretation: Đánh giá ví dụ câu, ngữ cảnh và nghĩa tổng thể, không chỉ từ điển.

## UC-10 — Time states
Session: 7.9. Prior coverage: Captured.
User intent / situation: Phân biệt thời gian học/làm, nghỉ, stop/pause; người dùng chủ động điều khiển, đồng hồ có thể gây sao nhãng.
Candidate trace: LT-01/02/09/11.
Open / analyst interpretation: Ẩn timer, trạng thái không xác định.

## UC-11 — Parallel recording
Session: 7.9. Prior coverage: Captured.
User intent / situation: Ghi nhận chủ động song song với ghi nhận tự nhiên của hệ thống; cho phép hiệu chỉnh, không cộng trùng.
Candidate trace: LT-01/03/04/05.
Open / analyst interpretation: Nguồn dữ liệu và đối soát khoảng chồng lấn.

## UC-12 — Comparative analytics
Session: 7.9. Prior coverage: Captured.
User intent / situation: Dashboard liệt kê rõ lịch sử, thời gian học/nghỉ/ôn luyện, phương án học kết hợp, so sánh trước/sau để nhìn nhận quá trình phát triển khách quan hơn.
Candidate trace: LT-06/07/09; LL-08.
Open / analyst interpretation: Không suy ra năng lực hoặc attention từ duration; đối chiếu bằng chứng.

## UC-13 — Positive recognition
Session: 7.9. Prior coverage: Captured.
User intent / situation: Tổng kết và ghi nhận điểm tích cực hàng tuần/tháng, truyền cảm hứng và động lực.
Candidate trace: LT-08; LL-09.
Open / analyst interpretation: Không mặc định leaderboard, streak bắt buộc.

## UC-14 — Lexical categories
Session: 7.11. Prior coverage: Captured.
User intent / situation: Từ vựng, cụm động từ, collocation, idioms là các đối tượng cần hỗ trợ.
Candidate trace: VK-01–08; LL-02.
Open / analyst interpretation: Phân loại có thể giao nhau; không ép bảng độc lập.

## UC-15 — Authoring and targets
Session: 7.12. Prior coverage: Captured.
User intent / situation: Giáo viên/cá nhân soạn lộ trình, mục tiêu, giáo trình, phương pháp học hoặc giảng dạy; workspace đáp ứng cách tổ chức đó.
Candidate trace: LD-01/02/03/05/11.
Open / analyst interpretation: Phân biệt nội dung với hành vi thực thi.

## UC-16 — Assignment recipients
Session: 7.12. Prior coverage: Captured.
User intent / situation: Giao bài hoặc công việc theo lớp, nhóm/cá thể; cá nhân tự đặt target và công việc.
Candidate trace: LD-04/05/06/07.
Open / analyst interpretation: Phạm vi quyền, deadline, nộp và đánh giá.

## UC-17 — Experience uncertainty
Session: 7.13. Prior coverage: Partial: prior digest mainly describes AI proposals.
User intent / situation: Chưa hình dung được trải nghiệm thiết lập một giáo trình lớn hay tài liệu; cần minh họa và kiểm chứng cách dùng thực tế.
Candidate trace: 7.13; LD-11.
Open / analyst interpretation: Câu hỏi mở về trải nghiệm, không phải phê duyệt block editor hoặc mockup.

## UC-18 — Connected repository
Session: 7.14. Prior coverage: Captured.
User intent / situation: Kết nối nguồn nội bộ/ngoài hệ thống thành kho học liệu có thể khai thác theo tình huống.
Candidate trace: RC-01/04/05; 7.15.
Open / analyst interpretation: Reference/copy/derive, provenance và quyền.

## UC-19 — Existing teaching practice
Session: 7.14. Prior coverage: Captured.
User intent / situation: Giáo viên đã có giáo trình, lộ trình, chuyên đề và phương pháp duy trì lâu dài; không bắt nhập lại hoặc soạn lại mọi thứ.
Candidate trace: RC-01/02/09; LD-08.
Open / analyst interpretation: Kiểm chứng chi phí setup thực tế.

## UC-20 — Avoid repeated assignment
Session: 7.14. Prior coverage: Captured.
User intent / situation: Giao bài mỗi ngày không mặc nhiên là hành vi cần thiết; hỗ trợ môi trường đã thiết lập và học viên khai thác chủ động.
Candidate trace: RC-06/09; LD-04.
Open / analyst interpretation: Self-paced, scheduled, guided, targeted assignment.

## UC-21 — Module-resource connections
Session: 7.14. Prior coverage: Captured.
User intent / situation: Mỗi module được thiết lập có thể kết nối nguồn học liệu rõ ràng, người khác truy cập theo cấu hình và tính chất từng phần.
Candidate trace: RC-04/05/06/07; Chapter 12.
Open / analyst interpretation: Phân biệt access grant và Team membership; kit/package reconciliation.

## UC-22 — Reject indiscriminate bulk processing
Session: 7.15. Prior coverage: Captured.
User intent / situation: Không import một đống tài liệu rồi yêu cầu AI chia nhỏ và đưa vào từng resource khi không có mục đích cụ thể.
Candidate trace: RC-02/10; 7.15.
Open / analyst interpretation: Selective extraction; bounded batch use not prohibited when purpose clear.

## UC-23 — Property-based utilization
Session: 7.15. Prior coverage: Captured.
User intent / situation: Xuất phát từ công việc thực tế, tình huống và đặc tính học liệu để chọn năng lực phù hợp.
Candidate trace: 7.15; RC-04/05/09.
Open / analyst interpretation: Use before transform, minimum setup.

## UC-24 — Evolution of work methods
Session: 8.4. Prior coverage: Captured.
User intent / situation: Ví dụ ba nhiệm vụ: ban đầu chọn làm tuần tự khi không có thứ tự bắt buộc; kinh nghiệm giúp nhận ra nhiệm vụ nào làm trước rút ngắn đường tới nhiệm vụ sau; khi hiểu bản chất và phần dùng chung có thể khởi động/kết hợp ba nhiệm vụ. Không áp đặt trình tự, không giả định đồng thời luôn tốt hơn.
Candidate trace: UP-02/03/04/05/06/07.
Open / analyst interpretation: Case rationale explicitly retained; distinguish parallelism and shared activity; dependencies/constraints.

## UC-25 — Durable session documentation
Session: R01. Prior coverage: Captured.
User intent / situation: Lưu chi tiết từng phiên lên repo và Docs khi context tăng dần; không đợi tất cả được phê duyệt.
Candidate trace: R01 governance; ENG-15.
Open / analyst interpretation: Versioned record, review copy, verify each surface.

## UC-26 — Source-intent traceability
Session: R01.02. Prior coverage: New in current turn.
User intent / situation: Tích lũy riêng các yêu cầu, câu giải thích, tình huống bổ sung đi kèm lệnh Tiếp tục/Tiếp theo; không hòa tan vào câu trả lời AI.
Candidate trace: R01.02 register; ENG-15.
Open / analyst interpretation: Record original meaning, rationale, case, session, candidate mappings, status, gaps.

## Close protocol
Each substantive session records source-intent entries (including rationale, scenarios, objections and constraints), candidate mappings, open questions and changed decisions. Continue commands alone are navigation; when accompanied by new content record that content before moving on. Corrections append or explicitly supersede; do not overwrite rationale. No private chat dumps or sensitive personal details in the public repository. Do not claim full coverage of unavailable conversation history. Repo versioned register is canonical for this checkpoint; Docs is review mirror. Reconcile UC → candidate → existing DR/BC/ENG IDs → acceptance/evidence, keeping the current IDs as locators. No new technical implementation or acceptance.
