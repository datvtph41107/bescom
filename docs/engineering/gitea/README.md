# Nghiên cứu corebase BESCOM qua Gitea

**Checkpoint 18/12/2026 · [K05.02.01](k05.md#handler-contract) · [Điểm tiếp tục trong TODO](../../../TODO.md#current).** Đối chiếu [BESCOM dev tại 12400418](https://github.com/datvtph41107/bescom/commit/12400418e183cf7e9106b97b2b606f97f2ead676) và [Gitea tại fab4e500](https://github.com/go-gitea/gitea/tree/fab4e500b9f56b928569a22847f72e62b1bd2c11). Đọc HEAD mới trước khi dùng lại kết luận. [Bàn giao](../../../HANDOFF.md#current) · [Quyết định](../../../DECISIONS.md#t01-handler-review).

<a id="k00"></a>
## K00.01 · Giá trị sản phẩm

BESCOM giúp người học tiếp tục một hoạt động với đúng học liệu, ngữ cảnh và quyền. Gitea giúp nhóm phát triển lưu trữ, kiểm tra và cộng tác trên mã. Khi người học mở Workspace hoặc developer xem danh sách nhánh, cả hai hệ thống phải xác định người thực hiện, tài nguyên, hành động được phép và kết quả mà phía gọi hiểu được. Role của repo không định nghĩa quyền của Team trong BESCOM.

- [Mục đích BESCOM](../../research/product-context.md) → [UC-49–51](../../research/business-specification/requirement-traceability.md#L128-L130) → [Workspace §10.6](../../research/business-specification/10-workspace.md#L338-L345) → [BC-D32](../../../DECISIONS.md#bc-d32).
- [Mục đích Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/README.md#L16-L19) → [G07/G08](k00-boundaries.md) → [kiểm tra quyền đọc code](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L420-L427).

**Đơn vị phân tích là hành động của người dùng.** Chọn một ca cho phép và một ca gần giống phải bị từ chối. Truy từ consumer vào source đến nơi có thẩm quyền, rồi theo dữ liệu, lỗi và cleanup trở ra. Đặt cách hiện tại, cách đơn giản đủ dùng và cách Gitea tổ chức cạnh nhau. Theo D06/D17, giữ contract tương ứng khi yêu cầu trùng nhau. Khi khác, ghi rõ điều gì sẽ mất và cách kiểm chứng.

## Phạm vi và trình tự

[Master Plan 03](master-plan-03.md) đi theo hai chiều. Gitea cung cấp bản đồ điểm vào và consumer để kiểm kê. Requirement BESCOM xác định giá trị và ưu tiên triển khai. K là câu hỏi nghiên cứu, G là luồng Gitea, CB là hồ sơ lựa chọn kỹ thuật. 35 luồng đại diện còn cần đối soát theo K30. [Danh mục 641 đường dẫn](inventory-12400418.md) đóng băng tại revision nền. Mọi source hiện có đều thuộc phạm vi đánh giá refactor, kể cả phần tương tự Gitea. Mỗi thay đổi cần căn cứ và phạm vi riêng.

| Mốc | Giá trị đã làm rõ | Còn phải kiểm tra |
| --- | --- | --- |
| K00.02–03 | [Đọc Settings và ghi ghi chú](k00-business.md) → [biên dữ liệu, quyền, lỗi và mất phản hồi](k00-boundaries.md). Một lỗi ở client chưa đủ để kết luận transaction đã rollback. | K00.04–08 còn mở. Chưa nghiệm thu toàn bộ UC hoặc các ca khảo sát. |
| K01–02 · AC-01.01 S01–S02.03 | [Route](../../../router.go#L93) nhận HandlerFunc. Request cung cấp path, context và dữ liệu đầu vào. ResponseWriter cung cấp Header, WriteHeader và Write. [Frontend](../../../app/src/core/http/error.ts#L15-L32) dựa vào HTTP và mã nghiệp vụ. | Kiểm tra từng loại lỗi trước khi thay helper. Chưa chuyển router. |
| K03 · S03.01–03 | [Middleware](../../../routers/common/middleware.go) sở hữu vòng đời request. [RequestWithContext](../../../modules/httplib/server_request.go) đăng ký cleanup trước khi handler có thể parse multipart. Closure đọc MultipartForm của bản đã bind khi kết thúc. | Bản sao request có thể giữ field khác nhau. [Thử nghiệm](evidence.md#k03) còn để mở vấn đề đồng thời. Không trì hoãn rollback đến cleanup của request. |
| S03.04–05 · nhánh K08–14 | [Transport](../../../session_transport.go#L77) → [sessionTx](../../../session.go#L147-L168) → [membership và quyền theo action](../../../workspace.go#L56-L114). Phiên còn hiệu lực vẫn có thể thiếu quyền làm việc. | Đang tạm dừng nhánh danh tính. Chưa thử đăng nhập toàn tuyến, hai tab và thu hồi đồng thời trong checkpoint này. |
| K04.01–06 | [Lịch sử tách Base, field, method, Web/REST và consumer](k04-base.md). Base tối thiểu là ứng viên. | So với chỉ dùng APIContext sau khi xác định thêm caller chung. |
| K05.01–02.01 | [Trạng thái response, điều phối và hợp đồng handler](k05.md). [Kết quả chạy](evidence.md) tách trạng thái writer, mã client nhận và số lần endpoint chạy. | Cách cấp tham số, quy tắc dừng, recovery và quyết định CB-04/05/06 còn mở. |

## Cách tiếp quản

Đọc [quy trình](../../../AGENTS.md), [TODO](../../../TODO.md#current), [HANDOFF](../../../HANDOFF.md#current) và [DECISIONS](../../../DECISIONS.md#t01-current) cùng một SHA. Chỉ mở nhóm K/G/CB liên quan. Go chuẩn dùng để giải thích cơ chế có ảnh hưởng đến quyết định. Đường chạy được của prototype là mốc so sánh. Không suy từ số test đạt sang phê duyệt thiết kế, kết quả tự thực hành của người học hoặc quyền đổi code.
