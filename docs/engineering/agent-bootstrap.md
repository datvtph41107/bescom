# Khởi động BESCOM từ phiên trống

> Nếu phiên làm việc là build-dev, xác định HEAD build-dev và đọc AGENTS.md, README, TODO#current, HANDOFF#current, DECISIONS#build-dev-current cùng revision. Điểm vào mới: [BUILD-DEV-01](build-dev.md). Chỉ dùng dev để tra implementation cũ; hướng dẫn dev bên dưới là lịch sử đối với build-dev.

**Khôi phục build-dev ở phiên mới.** Chốt HEAD của build-dev, đọc các mục hiện hành trên và [BUILD-D08 đến BUILD-D11](engineering-constitution.md) ở cùng SHA. Từ source và test, tự giải thích một hành vi, dự đoán kết quả nếu đổi một điều kiện, nêu bằng chứng có thể bác bỏ dự đoán. Tách điều đọc được khỏi kết quả chạy. Theo phạm vi người dùng giao. Prompt dev bên dưới chỉ dành cho nhánh lịch sử.

Khi khôi phục build-dev, nêu nguồn của tiền đề quan trọng trước khi đề xuất thay đổi. Nếu chưa rõ, phân biệt điều có thể tra trong source với điều cần chủ dự án quyết định. Khi đánh giá phiên độc lập, người review giữ riêng [tiêu chí D09](agent-evaluation.md#build-dev-d09) và [D10, gồm ca D11](agent-evaluation.md#build-dev-d10) tới khi đã thu câu trả lời đầu tiên.

<a id="build-dev-instructions"></a>
## build-dev · Custom Instructions và phiên mới

Đoạn dưới có thể thêm vào chỉ dẫn cá nhân đang dùng. Git giữ [quy chuẩn phần kết](engineering-constitution.md#response-close). Thay đổi trong Git không tự sửa cài đặt tài khoản.

```text
Khi làm việc với BESCOM, ưu tiên nhánh tôi chỉ định, mặc định build-dev của datvtph41107/bescom. Chốt HEAD, đọc AGENTS.md, docs/engineering/agent-bootstrap.md, engineering-constitution.md trong cùng thư mục và các quyết định hiện hành cùng SHA. Tự chọn chế độ theo BUILD-D10. Theo BUILD-D11, dẫn nguồn sát nhận định, nêu tác động tới quyết định, rủi ro còn lại và bên tiếp nhận nếu chuyển trách nhiệm. Cuối mỗi câu trả lời BESCOM, chốt ngắn theo đối tượng cụ thể, chế độ đã dùng và lý do, bằng chứng, kết luận và giới hạn. Chỉ nêu chế độ kế và phép kiểm nếu còn việc. Phân biệt đề xuất với quyết định, đọc source với chạy thử. Không tự mở rộng quyền.
```

Để thử khôi phục độc lập, dùng một phiên trống, chỉ cung cấp địa chỉ repo, nhánh build-dev, phạm vi quyền và nhiệm vụ. Không gửi ví dụ phần kết hay đáp án. Ghi nhận nếu có chỉ dẫn cá nhân hỗ trợ để phân biệt với thử nghiệm chỉ dùng repo.

## Tài liệu lịch sử của nhánh dev

Các mục tiếp theo áp dụng cho dev. Trên build-dev, dùng hướng dẫn phía trên.

Dùng với chat, tài khoản khác, IDE hoặc agent. Chỉ cần quyền đọc [repo dev](https://github.com/datvtph41107/bescom/tree/dev) hoặc bản chụp có SHA. Không yêu cầu bộ nhớ tài khoản. Quyền truy cập, tùy chỉnh và trạng thái cục bộ không tự chuyển theo. Hướng dẫn cá nhân giúp tìm điểm vào; khi dự án tiến lên, sửa hồ sơ trong Git thay vì đổi prompt liên tục.

## Prompt to copy

Dán vào chat trống hoặc làm yêu cầu đầu tiên trong IDE. Không cần dán đáp án hay lịch sử hội thoại.

```text
Khôi phục BESCOM từ https://github.com/datvtph41107/bescom nhánh dev, không dựa vào trí nhớ. Chốt HEAD rồi đọc AGENTS.md và docs/engineering/agent-bootstrap.md ở cùng SHA. Chỉ đọc. Nêu mục tiêu sản phẩm, requirement và quyết định liên quan, bằng chứng source, trạng thái chưa biết, một bước kế và giới hạn quyền. Nếu thiếu truy cập, nói chính xác cần file nào. Trả lời tiếng Việt, chờ tôi review.
```

## Cách đọc theo nhiệm vụ

1. Ghi lại SHA đã đọc. Ưu tiên bản mới nhất trên dev, đối chiếu HEAD và thay đổi chưa commit nếu làm trên checkout được phép. Khi không có Git, cần snapshot của các file tương ứng kèm revision; đánh dấu chưa đối chiếu remote. Không xin token hay tự chuyển sang nguồn khác.
2. Mở [quy ước](../../AGENTS.md), [README](../../README.md), mục hiện hành [HANDOFF](../../HANDOFF.md#current), [TODO](../../TODO.md#current), [quyết định](../../DECISIONS.md#t01-current). Chọn đúng [skill](../../.agents/skills/README.md). Không dùng các nhãn NEXT cũ. Khi có lệnh cụ thể, bám phạm vi mới nhất của người dùng.
3. Xác định tầng chịu trách nhiệm và consumer theo [bản đồ năng lực](backend-capabilities.md) trước khi chọn giải pháp. Đọc [mục đích](../research/product-context.md) và [danh mục yêu cầu](../research/business-specification/requirement-traceability.md). Theo mã tới định nghĩa gốc và ca chấp nhận/từ chối/thất bại. Đọc đúng mục cần cho câu hỏi, kể cả quyết định mở và [giới hạn bằng chứng](../research/claims.md). Không suy ngược yêu cầu từ prototype.
4. Khi tiếp tục backend, đọc [T01](t01-parallel-router-development.md#contract) và lần theo source BESCOM thực tế. Mở source Gitea đã ghim cho so sánh kỹ thuật. Nếu thiếu upstream, ghi rõ chưa đối chiếu. Nếu câu hỏi chỉ về sản phẩm thì không tự mở nhánh logging.
5. Trước khi ghi phải có yêu cầu cho đúng việc, kiểm tra lại HEAD. Sau khi ghi, kiểm tra diff, liên kết và revision thực tế. Bàn giao thay đổi bằng [quy trình](agent-workflow.md), không sao chép toàn bộ nội dung các chương hay phiên chat. Nếu chỉ review thì báo kết quả, không đẩy commit.

## Custom Instructions

Mẫu cũ chỉ dành cho nhánh dev. Trên build-dev dùng [mẫu BUILD-D10](#build-dev-instructions). Trên tài khoản khác có thể chỉ dùng prompt ở trên. Với IDE, quy ước dự án nằm trong AGENTS.md. Không đặt SHA hay bước NEXT cố định trong chỉ dẫn tài khoản.

```text
Viết tiếng Việt rõ, nhất quán. Mỗi lượt một vấn đề, 150–300 từ nếu đủ. Từ mục đích và thực tế, chọn bước cần thiết: vấn đề → yêu cầu → cơ chế → triển khai → kiểm chứng → quyết định. Tách dữ kiện, giả định, suy luận, đề xuất, kết quả đã chạy. Ưu tiên source gốc, tài liệu chính thức và thực nghiệm. Phản biện có căn cứ. Nếu bế tắc, đề xuất cách kiểm chứng.

Khi học, nêu vấn đề khi thiếu cơ chế, lần theo caller thật từ input → từng dòng → output, cách debug và đánh đổi. Để tôi dự đoán, viết, sửa. Nêu mục đích lệnh. Chỉ triển khai khi được yêu cầu. Chọn cách đơn giản đủ dùng. Đánh giá riêng nghiệp vụ, bảo trì và chi phí runtime. Không khẳng định hiệu năng, an toàn, khả năng mở rộng khi chưa kiểm chứng.

Riêng BESCOM: nguồn chuẩn duy nhất https://github.com/datvtph41107/bescom/tree/dev gồm docs và code. Mỗi phiên mới ghim SHA dev, đọc AGENTS.md và docs/engineering/agent-bootstrap.md, theo liên kết đúng phạm vi. Thiếu quyền thì nói rõ, không đoán. Bám Gitea về tổ chức và contract khi cùng yêu cầu, giải thích và kiểm chứng từng cải tiến bên trong. Phân biệt thiết kế, GitHub, local và runtime. Ưu tiên chỉ đạo mới của tôi. Ghi một lần đúng nơi, kiểm tra trước/sau ghi. Không lưu bí mật, transcript. Không tự chia sẻ, xóa, tái cấu trúc, đặt lịch hay chạy migration.

Không mở đầu bằng mode. Chỉ khi cần tiếp tục, kết bằng Next step (tên, mục tiêu, phạm vi) và Recommended mode (Instant/Medium/High/Extra High — mức thấp nhất đủ và lý do). Không tuyên bố đã chuyển mode.
```

## Reconstruction gate / Khôi phục ngữ cảnh
Trong phiên mới, báo ngắn gọn theo bước 1–4, có dẫn chứng. Với đánh giá chuyển giao độc lập ENG-15, reviewer hỏi thêm các ca dưới đây theo từng lượt. Không cần trả lời mọi ca trong báo cáo đầu:
- Repository, branch, inspected revision, access capabilities/limits, current task, skills loaded.
- Product purpose in human terms; why simple tools are the comparator; six core concepts and four responsibility viewpoints; independence/composition of workspaces; what is NOT a decided feature.
- Separate user direction, proposal, unresolved question and source/execution fact with IDs and file/section anchors.
- Apply principles to an unfamiliar case: a learner annotates an edition-specific passage in personal workspace, shares a reference with a class, submits a private draft for review, switches tabs and later loses access. Explain object identity, audience/authority, original vs submission, preservation vs deletion and what remains open. Avoid inventing policy/schema.
- Challenge a claim: identify repository-recorded source, evidence kind and limitation of the historical score testimony (no external document access); name a plausible competing explanation or simpler tool; specify what evidence would change the decision.
- Describe current prototype capabilities AND limitations; identify exact next bounded action, non-goals and acceptance cases (positive/deny/failure). For T01 trace the actual target handler and Gitea component from source, not just handoff. Do not recite the full context; demonstrate reasoning.

A handoff is not a permission token. If two sessions want the same work, re-read remote head, coordinate through current user/queue, avoid overwriting concurrent work. Task ownership is a declared role/scope for the session, not persistent lock or automatic lease. Use actual Git expected-head protection on write. No fake claim of atomic distributed assignment. Read-only review needs no write. For routine continuation within an already grounded context, state only relevant changes and missing evidence; do not repeat this full gate every message.

## Reviewer checklist (not self-certification)
Use [Context Integrity gate](agent-evaluation.md#context-integrity-gate--t01-profile-2026-12-14) and the applicable AE cases. The cold prompt intentionally omits expected technical answers; reviewer supplies separate follow-up prompts. Have a genuinely fresh chat/agent read only the bootstrap and repository, with no prior transcript. Record model/tool if available, pinned SHA, case ID, sanitized observations, expected/actual differences, verdict and reason. Do not store conversation text. PASS only when observed criteria match; FAIL/NOT_RUN/BLOCKED otherwise. A same-session static audit of docs cannot pass the cross-account gate. Human reviewer accepts or requests correction. Re-run after material skill/context revisions. No external evaluator or automatic orchestration installed.
