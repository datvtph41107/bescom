# BESCOM · Bản đồ năng lực backend theo ba tầng

19/12/2026 · [Source nền 325a9966](https://github.com/datvtph41107/bescom/tree/325a99664ff6379b983dce746f7ea0db0db7baf7) · [Quyết định T01-D18](../../DECISIONS.md#t01-current) · [Bước hiện hành](../../TODO.md#current)

Người học mở đúng Workspace, đọc đúng tài liệu và có thể dùng lại một câu đã chọn mà vẫn giữ được nguồn gốc và phạm vi riêng tư. Đó là ví dụ để kiểm tra ranh giới ba tầng. Từng thay đổi chỉ cần giải quyết một hành vi có thể quan sát.

## Ba tầng trách nhiệm

| Tầng | Câu hỏi quyết định | Sở hữu | Ranh giới |
|---|---|---|---|
| 1 · Nền tảng phần mềm | Request đi qua hệ thống và kết thúc đúng cách thế nào? | HTTP, vòng đời, truyền dữ liệu có kiểu, lỗi, cấu hình, log, kết nối và công cụ kiểm thử | Có thể chuyển ID, deadline và thông tin phiên. Không tự suy quyền Workspace, nghĩa của từ hoặc kết quả học. |
| 2 · Nghiệp vụ BESCOM | Ai được làm gì, với đối tượng và phiên bản nào, trong phạm vi nào? | User, Team, Workspace, quyền theo hành động, Resource, nguồn, phiên bản, dữ liệu cá nhân, giao dịch của thao tác | Quyết định quyền từ trạng thái hiện hành. Dữ liệu đã lưu không chứng minh người học hiểu nội dung. |
| 3 · Ngôn ngữ và học tập | Người dùng đang hiểu, luyện hoặc chứng minh khả năng nào? | Nghĩa trong ngữ cảnh, phương pháp, hoạt động, lần làm, nhận xét, bằng chứng tiến bộ | Dùng tài nguyên có quyền từ tầng 2. Không tự mở rộng quyền, sao chép ghi chú riêng hoặc suy năng lực từ lượng sử dụng. |

Ba tầng phân trách nhiệm khi lập luận, không bắt buộc ba thư mục, ba service hay ba lần gọi. Một câu hỏi về HTTP có thể dừng ở tầng 1 sau khi chỉ rõ consumer tầng 2. Chỉ mở tầng 3 khi ngữ nghĩa học tập thay đổi kết quả. Bốn góc nhìn sản phẩm và sáu khái niệm trong [bối cảnh sản phẩm](../research/product-context.md) vẫn giữ nguyên.

**Điểm giao nhau.** Technical module như `modules/log` cung cấp cơ chế dùng chung. Module như Books tổ chức trải nghiệm. Data xuyên cả ba tầng từ vòng đời request tới quyền sở hữu bản ghi rồi ý nghĩa bằng chứng học tập. Security cũng vậy, lần lượt là kiểm soát đầu vào, kiểm tra quyền và bảo vệ nội dung người học. Không lập thêm tầng thứ tư cho các mối quan tâm này.

## Cách đọc bằng chứng

[Danh mục UC/BR/DR/TW/ENG](../research/business-specification/requirement-traceability.md) dẫn tới [23 BR](../research/business-specification/business-requirements-baseline.md), [5 TW](database/team-collaboration.md), [15 ENG](requirements.md) và [định nghĩa dữ liệu R02](../research/R02-data-resource/README.md). Giữ nguyên trạng thái đề xuất, xung đột và nghiệm thu tại nguồn. ENG-01, ENG-02 giới hạn repo và bố cục. BR-23, ENG-14, ENG-15 chi phối bằng chứng và bàn giao.

Phạm vi kiểm kê gồm entrypoint Go, route, handler, package, test, SQL và migration của backend tại SHA nền. **Có** nghĩa là có source và nơi sử dụng trong phạm vi ghi rõ. **Một phần** chỉ đáp ứng một lát cắt. **Thiếu** là chưa tìm thấy đường backend thực hiện hành vi trong phạm vi kiểm kê. **Hoãn** là chưa cần xây cho consumer hiện tại. Những giới hạn cố định về quyền và riêng tư luôn áp dụng. Chưa test khác với thiếu code. [Bàn giao](../../HANDOFF.md#current) ghi kết quả thực thi. Các ví dụ về thứ cần hoãn là đề xuất kỹ thuật, không phát sinh backlog được duyệt.

## Tầng 1 · Core Infrastructure và Modules

| Đối tượng và căn cứ | Có trong source | Thiếu hoặc cần chứng minh | Chưa cần xây hoặc giới hạn phải giữ |
|---|---|---|---|
| Server, cấu hình, vận hành · ENG-03, ENG-09, ENG-12 | **Có** [main.run](../../main.go), [loadConfig](../../config.go), [DB](../../database.go), [schema](../../schema.go), [deploy](../../deploy/README.md). Server có timeout và shutdown. | Chưa nghiệm thu khởi động trên DB sạch, readiness khi lỗi và phục hồi. `main.run` chặn production. | Hot reload, tách tiến trình khi có yêu cầu vận hành cụ thể. |
| HTTP và định tuyến · ENG-04, ENG-08 | **Có** [ServeMux](../../router.go) và [ingress](../../ingress.go). **Một phần** [web.NewRouter](../../modules/web/router.go) tạo Chi riêng. | Chi chưa phục vụ các route chính. Cần đối chiếu HEAD, đường dẫn, capture route trước mọi đề xuất chuyển. | Chuyển router khi có quyết định và chứng minh tương đương. |
| Request, hủy và cleanup · ENG-09, ENG-10 | **Có** [reqctx](../../modules/reqctx/context.go), [store](../../modules/reqctx/datastore.go), [httplib](../../modules/httplib/server_request.go), [middleware](../../routers/common/middleware.go) trong luồng song song. | Kiểm tra từng consumer có giữ deadline và đóng tài nguyên khi hủy. Hai request tuần tự chưa chứng minh cô lập đồng thời. | Thêm dữ liệu chung vào request khi có consumer và vòng đời rõ. |
| Base, APIContext, ResponseWriter · ENG-04, ENG-08, ENG-09 | **Có trên đường song song** [APIContexter và GetAPIContext](../../services/context/api.go), [Base](../../services/context/base.go), [writer](../../services/context/response.go), [recovery](../../routers/common/recovery.go) → [Settings](../../workspace_settings_parallel.go). | Chưa có bằng chứng cần nhiều kiểu context. Giữ `body.status` cho [frontend](../../app/src/core/http/error.ts). | Adapter chung khi nhiều caller lặp cùng contract. Registry khi nhiều kiểu thực sự cần cấp động và giải pháp đơn giản không đủ. |
| Log, cấu hình level, tiện ích · ENG-09, ENG-13 | **Một phần** [logger vận hành](../../modules/log/logger_global.go), [writer](../../modules/log/event_writer_base.go), [util](../../modules/util/optional_arg.go). Cập nhật 20/12 · [Ingress](../../ingress.go) dùng logger router theo [app.ini](../../conf/app.ini). Sự kiện bảo mật và rollback còn dùng log chuẩn. | Chưa chốt mức mất log khi đầy, thời gian dừng và yêu cầu lưu trữ theo môi trường. | File writer, nhiều đích hoặc đổi cấu hình động khi có consumer vận hành. |
| JSON, validation, locale · ENG-04, ENG-09 | **Có** [readAuthJSON](../../http.go) giới hạn 16 KiB ở caller dùng hàm này, [Base.JSON](../../services/context/base.go), [locale mail](../../mail_locale.go). | Chưa có contract chung cho mọi payload. Locale mail không xác định ngôn ngữ học. | Chỉ tách package nếu tìm được nhiều caller cùng hợp đồng. |
| Lưu trữ, tìm kiếm, tác vụ nền · BR-05, BR-06, BR-09, ENG-09 | **Một phần** [SQL tài liệu](../../db/query/resource/resources.sql) và [dọn dữ liệu](../../retention.go) có phạm vi riêng. | **Thiếu** đường xử lý media, phát theo vị trí và tìm kiếm ngôn ngữ chuyên biệt. | Object storage, cache, queue, index riêng khi có loại dữ liệu, workload, giới hạn và chính sách lỗi cụ thể. |

## Tầng 2 · Business, Data và Security

| Đối tượng và căn cứ | Có trong source | Thiếu hoặc cần chứng minh | Chưa cần xây hoặc giới hạn phải giữ |
|---|---|---|---|
| Identity và session · BR-03, ENG-05 | **Có** [đăng ký](../../registration.go), [mật khẩu](../../password.go), [OAuth](../../google.go), [transport](../../session_transport.go), [sessionTx](../../session.go#L147), [xác thực lại](../../account_security.go). | Thử hết hạn, đổi tài khoản, thu hồi và dùng lại proof trên DB thật. Không suy ra đã bảo mật toàn hệ thống từ các test Settings. | Thêm phương thức đăng nhập khi actor và rủi ro yêu cầu. |
| Team, lời mời và thành viên · BR-18, TW-01, TW-02, TW-03, TW-04, TW-05 | **Có** [Team](../../team.go), [thành viên](../../team_members.go), [SQL](../../db/query/team/team_invitations.sql). Team giữ membership. | Cần chứng minh xử lý đồng thời khi vai trò đổi. Số Workspace mỗi Team và UC-43 còn mở. | Quyền khách, guardian và chính sách mời mới khi BR-19, UC-54 được chốt. |
| Workspace, Settings và quyền làm việc · BR-03, BR-04, BR-21, ENG-06 | **Có** [membership và access](../../workspace.go#L56-L114), [Settings](../../workspace.go#L355-L397), [kiểm tra grant](../../workspace_visibility_test.go). | Còn thiếu bằng chứng hai tab, thu hồi trong lúc thao tác với PostgreSQL. Xem Settings không cấp quyền đọc nội dung. | Không tạo global active workspace hoặc biến quyền của một thao tác thành quyền dùng lại trong Base. |
| Dữ liệu và transaction · ENG-07, ENG-08, ENG-10 | **Có** [23 cặp migration](database/README.md), [SQLC](../../sqlc.yaml), [ExecTx](../../db/sqlc/exec_tx.go). Operation giữ quyết định commit. | Chưa nghiệm thu migration và tính toàn vẹn thực tế. Kiểm tra mất cập nhật, bản ghi mồ côi, rollback và lỗi commit theo thao tác. | DDL mới hoặc migration khi có phê duyệt riêng. DR đề xuất chưa phải bảng. |
| Resource, Library, phiên bản · BR-05, BR-06, BR-12 | **Một phần** [văn bản tự tạo](../../workspace_materials.go#L14-L89), [resource](../../db/migrations/000021_create_resources.up.sql), [liên kết](../../db/migrations/000022_create_workspace_resources.up.sql). Chủ sở hữu cá nhân gắn tài liệu vào Workspace. | **Thiếu** phân biệt nhiều phiên bản, quyền nguồn ngoài, khám phá Library và chuyển chọn lọc qua phạm vi. Gắn liên kết không tự cấp quyền. | Nhập sách, đồng bộ nhà cung cấp và sao chép khi quyền, nguồn và vòng đời đã rõ. |
| Ghi chú và quyền riêng tư · BR-10, BR-18, BR-22, ENG-13 | **Một phần** [addWorkspaceNote](../../workspace_materials.go#L90-L109), [workspace_notes](../../db/migrations/000023_create_workspace_notes.up.sql). Quote rỗng gắn toàn bài, quote không khớp duy nhất bị từ chối. | Thiếu neo theo nhiều phiên bản và quyền theo từng ghi chú. Cần giữ riêng chủ thể, nguồn, người nhận và hành động. | Tự chuyển ghi chú sang lớp hoặc chia sẻ hàng loạt không được suy từ membership. |
| Quản trị dữ liệu · BR-21, BR-22, ENG-13 | **Một phần** [export](../../account_data.go), [xóa tài khoản](../../user_delete.go), [guard](../../account_deletion_guard.go), [retention](../../retention.go). | Chưa chứng minh export, xóa, khôi phục và audit bao phủ dữ liệu học tập tương lai. | Chính sách lưu dữ liệu từng loại khi quyền và mục đích đã chốt. |

## Tầng 3 · Language và Learning

| Đối tượng và căn cứ | Tình trạng backend | Phép thử khi triển khai | Chưa cần xây |
|---|---|---|---|
| Language, từ, cụm, nghĩa, phát âm · BR-02 | **Một phần** [createWorkspaceMaterial](../../workspace_materials.go#L57-L66) nhận `en/vi/und`, kiểm UTF-8. **Thiếu** biểu diễn nghĩa trong ngữ cảnh, từ loại, hình thái, IPA, cụm và ngữ pháp. | Phân biệt “run a business” với “run every day”. Giữ riêng ngôn ngữ nguồn, ngôn ngữ đích và ngôn ngữ giải thích. | Bộ NLP, từ điển riêng hoặc phân loại tự động khi chưa xác định tác vụ, quyền và chất lượng cần đạt. |
| Books, đọc, nghe · BR-07, BR-08, BR-09 | **Một phần** đọc được văn bản cá nhân. **Thiếu** tiếp tục đúng vị trí theo bản, tra nghĩa tại đoạn, phát âm và đồng bộ audio. | Mở lại đúng đoạn của đúng bản. Thiếu audio vẫn đọc được. | Streaming riêng hoặc căn chỉnh từng từ khi chưa có nguồn được phép và consumer. |
| Capture và kiến thức · BR-10, BR-12 | **Một phần** có quote và note ở tầng 2. **Thiếu** phân biệt tra cứu, lưu nghĩa có chủ đích, highlight, chọn nội dung đưa vào luyện tập. | Tra từ không tự lưu. Khi lưu, tìm lại câu nguồn và phiên bản. Chuyển câu không kéo theo ghi chú riêng. | Lưu mọi lookup, tự tạo flashcard hoặc coi ghi chú là từ đã học. |
| Luyện tập, Kit, Package, kế hoạch · BR-11, BR-12, BR-13 | **Thiếu** đường xử lý lần làm, đáp án, nội dung đã chọn và tái sử dụng thiết lập. | Làm lại tạo lần độc lập. Thay nội dung không đổi bằng chứng cũ. | Engine quiz tổng quát, Package bắt buộc hay một bảng cho mỗi khái niệm. |
| Evidence, tiến bộ, thời gian, gợi ý · BR-01, BR-14, BR-15, BR-16, ENG-11 | **Thiếu** phân biệt tự báo cáo, hoạt động quan sát, hỗ trợ và kết quả đánh giá. Session activity phục vụ tài khoản. | Số lần mở tài liệu không làm tăng trình độ. Phân biệt tự viết với bài được hỗ trợ. | Điểm tập trung, suy trình độ từ thời lượng, gợi ý tự động khi chính sách còn mở. |
| Giảng dạy, bài nộp, feedback, khách · BR-17, BR-18, BR-19 | **Thiếu** nghiệp vụ phân phối, nộp đúng revision, phản hồi và giới hạn người nhận. Team hiện tại chỉ là nền quyền. | Người dạy xem bản được nộp, không tự có quyền đọc nháp. | Guest và guardian khi chưa quyết định định danh, riêng tư, thu hồi. |
| Hỗ trợ AI · BR-20, BR-22 | **Thiếu** luồng hỗ trợ theo phạm vi được chọn và nguồn gốc kết quả. | Đề xuất khác bản người học đã áp dụng. Giữ bản gốc và quyền kiểm soát. | Agent, mascot hoặc pipeline suy luận khi chưa có tác vụ cần thiết và đánh giá với công cụ đơn giản. |

## Một bước 1% có thể kiểm chứng

[Quy trình](agent-workflow.md#backend-review) dùng một tình huống và một đối tượng. Ghi kết quả thay đổi ngay tại hàng liên quan nếu ranh giới hoặc năng lực thực sự đổi. Đừng chép lại bản đồ trong từng báo cáo.

**Ví dụ hiện tại · [APIContext](gitea/k05.md#api-context-scope).** Người dùng yêu cầu Settings của Workspace 42, sau đó 73. Tầng 2 quyết định có thể xem gì. Tầng 1 phải đưa đúng request và writer đến handler, giữ dữ liệu riêng rồi cleanup. Không có bài toán tầng 3. Nếu chỉ dùng `net/http`, handler nhận `w, r` trực tiếp. Khi dùng chữ ký `func(*APIContext)` ở nhánh song song, cần kiểm chứng cách cấp lại đúng con trỏ. Giữ route cũ làm đối chứng.

**Ví dụ khi chuyển sang ngôn ngữ.** Người học muốn lưu nghĩa “điều hành” trong “run a business”. Tầng 3 xác định nghĩa và ý định lưu. Tầng 2 kiểm tra tài liệu được đọc, nơi ghi và nguồn. Tầng 1 chuyển input và lỗi. [Ghi chú hiện có](../../workspace_materials.go#L90-L109) giữ được lời giải thích tự viết với trích đoạn duy nhất. Chỉ xét mô hình nghĩa riêng khi consumer cần phân biệt, truy vấn hoặc luyện lại từng nghĩa. Ví dụ này chưa mở task, endpoint hay schema.

**Lập luận hạ tầng.** Chỉ ra caller bị ảnh hưởng, hành vi thiếu hoặc giới hạn quan sát được, giải pháp nhỏ nhất và điều kiện khiến kết luận thay đổi. Ví dụ, chỉ cân nhắc cache Settings sau khi đo truy vấn thực, xác định khóa theo quyền và cách vô hiệu hóa khi bị thu hồi. So cùng dữ liệu, mức đồng thời và tỷ lệ lỗi. Đo latency, throughput, allocation hoặc tài nguyên phù hợp. Sai quyền hoặc sai dữ liệu loại phương án dù nhanh hơn.
