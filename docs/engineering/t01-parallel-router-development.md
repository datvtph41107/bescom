# T01 — Parallel Router Development / HTTP architecture checkpoint

<a id="contract"></a>
## Hợp đồng T01 — 2026-12-19

[T01-D18 và ba tầng](backend-capabilities.md) · [AC-02–05 trong một request Settings](gitea/k05.md#api-context-scope). Giữ đúng quyền tầng nghiệp vụ khi kiểm tra cơ chế HTTP. [TODO](../../TODO.md#current) chọn bước hiện hành.

[Quyết định T01-D05–18](../../DECISIONS.md#t01-current) · [Trạng thái quan sát](../../HANDOFF.md#current) · [Bước kế](../../TODO.md#current) · [Catalog](../research/business-specification/requirement-traceability.md). Áp dụng ENG-04/06/08/09/13/14/15 theo phạm vi. Trạng thái bên dưới mô tả **đích thiết kế**, không khẳng định file đã tồn tại.

**Vì sao đến logging?** Đường so sánh là GET /api/v1/me/workspaces/{id}/settings. Người học cần mở đúng cấu hình của mình; quyền đọc settings không tự cấp quyền làm việc trên nội dung Team. Giữ kiểm tra phiên, membership, transaction và ranh giới dữ liệu. Dữ liệu sai, thiếu quyền, lỗi DB, JSON encode lỗi và panic đòi hỏi cách phản hồi khác nhau. Người vận hành phải phân biệt “chưa gửi gì” với “đã bắt đầu response”, truy tới nơi xử lý mà không đưa thông tin nội bộ vào API. Không biến luồng học logging thành mục tiêu thay thế sản phẩm.

- **Đường hiện hữu:** [router.go](../../router.go#L93) → [getWorkspaceSettings](../../workspace.go#L355) → workspaceRequest / session / membership → view, role, teamAccessExpiresAt nếu có. So sánh cả ca từ chối và thất bại, không mặc nhiên coi prototype là quyết định sản phẩm.
- **Phần song song có source:** [RequestContextHandler](../../routers/common/middleware.go#L16) → reqctx, ResponseWriter và next → recover gọi [handlePanic](../../routers/common/recovery.go#L12). Giữ luồng đặc biệt ErrAbortHandler, không cố ghi lại HTTP 500 nếu đã bắt đầu trả dữ liệu. Phải xác minh chỗ gắn middleware trước khi kết luận endpoint được bảo vệ.
- **Đích mở rộng:** reqctx/httplib quản lý request và cleanup → services/context.Base nắm request/response, Written/Status/Write/RespHeader/JSON → APIContext xử lý APIError, APIErrorInternal, APIErrorNotFound. Lỗi nghiệp vụ cùng HTTP status vẫn có thể khác nhau; mã số, contract public, quyền xem thông tin và ánh xạ còn mở. Theo consumer mới mở modules/json, util, translation/locale, setting (kể cả SwaggerURL), routers/api/v1/swagger. URL tài liệu không thay mã nghiệp vụ. Trace nhánh lỗi thường và panic riêng. Không log bí mật, token, raw query, đối số SQL, nội dung học riêng tư hoặc lỗi thô chưa rà soát.

### Đối chiếu corebase theo requirement

[Master Plan 03](gitea/master-plan-03.md) định vị luồng Gitea theo câu hỏi BESCOM. [K05.02.01](gitea/k05.md#handler-contract) so hai handler Settings và ListBranches. [Kiểm chứng](gitea/evidence.md) phân biệt dữ liệu người dùng thấy, số lần gọi operation và thời điểm hoàn tất transaction. Trạng thái đề xuất nằm trong [DECISIONS](../../DECISIONS.md#t01-handler-review). Các mục AC bên dưới là bản đồ đọc source. [TODO](../../TODO.md#current) giữ thứ tự thực hiện.

<a id="review-map"></a>
### Review từ APIContext · T01-D17

Theo [quy trình DEV-R01–06](agent-workflow.md#backend-review). Các mã dưới đây định vị nội dung nghiên cứu. [TODO](../../TODO.md#current) chỉ định đúng một bước đang chờ. [HANDOFF](../../HANDOFF.md#current) giữ bằng chứng từng mốc. Đọc code cũ để hiểu và xác minh trước khi đề xuất thay đổi.

| Phạm vi | Đối tượng và câu hỏi | Source BESCOM |
|---|---|---|
| AC-01 | APIContext. AC-01.01 xem đầu vào và đầu ra của một handler Go chuẩn. AC-01.02 thử gom Req và Resp. AC-01.03 xét Base có tên. AC-01.04 xét embedding, method set và nil. AC-01.05 đối chiếu hai source | [api.go](../../services/context/api.go), [caller song song](../../workspace_settings_parallel.go) |
| AC-02–05 | Con trỏ `*Base` → APIContexter → apiContextKeyType và key → GetAPIContext. Ai tạo, lưu, truy xuất và kết thúc vòng đời? | [api.go](../../services/context/api.go), [middleware](../../routers/common/middleware.go) |
| BA-01–07 | Base → RequestContext → Resp → Req → Data → BaseContextKey → NewBaseContext. Kiểm tra chia sẻ store, deadline con, thiếu middleware và tạo trùng | [base.go](../../services/context/base.go) |
| RC, HR, RW | context.Context, datastore và cleanup. Request.WithContext và multipart. Writer chuẩn, status ngầm định, 1xx, Before và flush | [reqctx](../../modules/reqctx/), [httplib](../../modules/httplib/server_request.go), [response.go](../../services/context/response.go) |
| MW, UT, LG | Thứ tự defer, panic trước/sau khi ghi, phân loại lỗi và log an toàn | [recovery](../../routers/common/recovery.go), [util](../../modules/util/), [log](../../modules/log/) |
| Hành vi | Written, WrittenStatus, Status, Write, RespHeader, JSON và các APIError. Theo dõi riêng output client và chẩn đoán nội bộ | [HTTP recovery](#http-recovery), [APIError](#api-error), [settings](#workspace-settings) |

Khi tới AC-02, đi xuống BA theo nhu cầu rồi quay lại AC. Không phát triển thêm router hoặc handler trong quá trình này. Giữ kiểm tra session, role, transaction và body.status của settings. Với cùng input, so sánh 200 cho thành viên Team hợp lệ dù có hay chưa có working grant, 401 invalid_session, 404 chung cho thiếu workspace hoặc role, 500 khi DB hoặc commit lỗi. Phân biệt lỗi encode với lỗi sau khi đã ghi.

<a id="log-05-05"></a>
### LOG-05.05 · Security Logging Ownership · 20/12/2026

**Vấn đề từ review LOG-05.04.** Trên [dev 570683cf](https://github.com/datvtph41107/bescom/blob/570683cf54dfdccbbd93211e1ccf88c2844a03d0/ingress.go#L82-L90), defer của ingress gọi log.Printf trực tiếp khi trả 401, 403, 429 hoặc khi handler panic. Nếu stderr đầy, goroutine phục vụ HTTP phải chờ ghi trước khi trả về cho net/http hoặc chuyển tiếp ErrAbortHandler. Thời lượng EndEvent được tính trước bước này nên có thể thấp hơn thời gian client phải đợi.

**Đối chiếu Gitea fab4e500.** [Đăng nhập](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/web/auth/auth.go#L309-L320) dùng Warn cho một số lỗi xác thực, chuyển qua [logger mặc định](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_global.go#L20-L47). [Router](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L67-L74) ghi kết quả panic ở WARN và [đường xử lý lỗi](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/common/errpage.go#L45-L58) có log ERROR. [SendLogEvent](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L38-L68) có fallback đồng bộ khi tràn. BESCOM giữ các trường đã chọn lọc và dùng cơ chế đếm tràn của [LOG-05.01](#log-05-01). Chính sách phân loại theo status ở ingress và queue riêng cho security là quyết định của BESCOM.

**Quyết định trong T01-D07–08.** [startHTTPLoggers](../../main.go#L34-L56) luôn đăng ký một writer console cho logger security sau StartDefault. Một worker và queue riêng nhận WARN kể cả khi LOG_LEVEL=error hoặc khi tắt Router và Access. Một đợt từ chối không chiếm chỗ trong queue lỗi ứng dụng. LoggerManager đóng cả hai theo vòng đời ứng dụng. Cả hai vẫn dùng chung stderr. Không thêm khóa INI hoặc goroutine theo request.

- [Ingress](../../ingress.go#L57-L99) ghi một sự kiện request_rejected cho 401, 403, 429 với request ID do server tạo, mẫu route và status. Nếu sessionTransport từ chối trước dispatch thì route là unmatched. HTTP 429 có thể do hết năng lực xử lý, riêng status chưa xác định nguyên nhân hay ý định của người gọi.
- Panic thoát khỏi handler đi qua Application Logger ở ERROR, chỉ ghi ID và kiểu panic. Bind logger lúc tạo ingress để tránh tra lại bootstrap khi dừng. Lấy chuỗi kiểu bằng fmt.Sprintf("%T", failure) trước khi gọi logger để [prepareArgs](../../modules/log/logger.go#L27-L43) không gọi LogString của giá trị panic. Chuyển tiếp http.ErrAbortHandler, không tự tạo response 500. Nếu đã nhận ErrAbortHandler thì không thêm dòng chẩn đoán panic. Router và Access vẫn sở hữu kết quả HTTP.
- Không thay đổi nghiệp vụ session, kiểm tra Origin, giới hạn reauth, Retry-After hay các đường log.Printf ngoài ingress. Không đưa raw URL, cookie, mật khẩu, header, giá trị panic hay địa chỉ client vào sự kiện.

**Đo trước và sau.** Go 1.27.1, PostgreSQL 17.12 tạm, HTTP loopback qua router chính. Lấp đầy pipe stderr 65.536 byte trước request. Sau khi handler bên trong kết thúc hoặc bắt đầu thoát vì panic, giữ pipe cho tới khi client nhận kết quả hoặc đủ 300 ms. Mỗi ca chạy ba lần với Router mặc định và ba lần tắt Router/Access, Application ở ERROR. Kiểm tra cả output sau khi mở pipe và xả logger. Thời gian là trung vị sáu lượt, gồm độ trễ do bài thử chủ động tạo.

| Ca thử | Trước | Sau | Hoàn tất trước khi mở pipe, trước → sau |
|---|---:|---:|---:|
| GET Settings thiếu cookie, 401 | 303,02 ms | 0,79 ms | 0/6 → 6/6 |
| GET Settings sai Origin, 403 | 303,53 ms | 0,76 ms | 0/6 → 6/6 |
| POST /api/v1/auth/reauth, 429 | 307,46 ms | 4,16 ms | 0/6 → 6/6 |
| GET Settings, panic trước Write, client nhận EOF | 302,24 ms | 1,28 ms | 0/6 → 6/6 |
| GET Settings, ErrAbortHandler chủ động, client nhận EOF | 0,73 ms | 0,54 ms | 6/6 → 6/6 |

GET Settings không có nhánh 429. Bài thử dùng [securityActor](../../account_security.go#L25-L45) trên route reauth với session hợp lệ, bảng giới hạn tạm và [semaphore đã đầy](../../user.go#L119-L127). Panic và abort dùng [store thử nghiệm](../../workspace_end_event_test.go#L20-L31) tại GetSessionUser. Với EOF, đối chiếu ID phía server vì client không nhận header. Mỗi lần từ chối có đúng một dòng security và mỗi panic bất ngờ có đúng một chẩn đoán ứng dụng. Router bật thì có thêm EndEvent cùng ID.

**Giới hạn.** Tắt Router, giữ stderr đầy, gửi 1.101 HTTP 401 rồi một panic. Ba lượt đều ghi được 1.001 cảnh báo sau khi mở pipe, gồm một đang ghi và 1.000 chờ. 100 cảnh báo bị loại, worker báo số mất khi ghi lại được. Panic vẫn ghi đúng một lần. Không có bảo đảm lưu đầy đủ cho kiểm toán. Khi đầu ra nghẽn kéo dài hoặc tiến trình thoát, xem thêm [DrainStatus](#log-05-03).

**Hồi quy.** [TestIngressSecurityOwnership](../../ingress_security_test.go) dùng testing/synctest, hai đầu ghi bị chặn và store giả lập. Test 429 đi qua nhánh hết lượt để kiểm tra Retry-After. Kiểm tra thêm 404, ErrAbortHandler, giá trị panic có LogString, không ghi qua standard logger và không lộ dữ liệu đầu vào. Chạy `go test -race -count=20 -run 'TestIngressSecurityOwnership|TestWorkspaceEndEvent|TestAccessHTTP' .` sau khi sinh sqlc. Thử pipe và tải dùng Go overlay ngoài repo.

<a id="log-05-03"></a>
### LOG-05.03 · Graceful Shutdown & Undelivered Events · 20/12/2026

**Vấn đề.** Trên [dev c4706da0](https://github.com/datvtph41107/bescom/blob/c4706da043e8686334254eeea3ded13abce20be9/modules/log/logger_impl.go#L279-L323), cùng kết quả stop() trả false, DrainTimeouts() bằng 1, DroppedErrors() và WriteFailures() bằng 0 xuất hiện cả khi mất lỗi GetWorkspaceView lẫn khi lỗi ghi xong muộn. [LOG-05.02](#log-05-02) cho ERROR đi trước DEBUG đang chờ, nhưng worker vẫn phải chờ lần ghi hiện tại kết thúc. Người kiểm tra shutdown cần biết lỗi đang ở bước nào.

**Ownership và vòng đời.**

- Gitea fab4e500 [eventWriterStopWait](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/event_writer_base.go#L140-L169) đóng queue, chờ stopped tối đa hai giây cho từng writer rồi báo fallback nếu quá hạn. [LoggerImpl.Close](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L166-L170) tháo writer riêng rồi hủy context. [Manager.Close](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/manager.go#L75-L90) quản lý cả writer dùng chung. Cảnh báo timeout không cho biết số event còn chờ.
- BESCOM [run](../../main.go) dừng producer và đóng pool trước khi dừng logger. [StartDefault](../../modules/log/logger_global.go) chuyển về bootstrap rồi [manager](../../modules/log/manager.go) đóng các logger song song. [LoggerImpl.Close](../../modules/log/logger_impl.go) chặn dispatch mới, đóng Queue, đợi các worker của cùng logger trong một hạn chung hai giây, kể cả worker đang bị tháo, rồi hủy context. RemoveWriter chỉ tháo writer và chờ, do đó sau timeout worker có thể tiếp tục xả. Hai giây là ngân sách chờ của một thao tác, không phải hạn cho toàn bộ tiến trình.
- [Writer](../../modules/log/event_writer_base.go) sở hữu cả hai queue và lần ghi hiện tại. Khi context bị hủy, worker kiểm tra lại sau receive và báo tràn trước khi xử lý tiếp. Write đã bắt đầu có thể hoàn tất muộn, trả lỗi hoặc chặn vô hạn. Không retry, không ghi thêm cảnh báo đồng bộ vào stderr đang có thể bị kẹt. Giữ nguyên kết quả thoát của ứng dụng.

**Đọc trạng thái.** Giữ tham chiếu writer trước khi gọi stop. Ví dụ với Database Logger đã bật, đọc `logCfg.Database.Writer.Base().DrainStatus()`. Đây là trạng thái tại lúc đọc trong tiến trình. Nếu tiến trình đã thoát thì không thể truy xuất lại qua API này.

| Field | Ý nghĩa |
|---|---|
| Pending | Event đã nhận đang chờ xử lý hoặc chờ lọc, chưa chuyển sang ghi. Bao gồm cả hai queue và loại trừ InFlight. |
| PendingErrors | Phần từ ERROR trở lên trong Pending. Không cộng thêm vào tổng. |
| InFlight | Level của một event đang giao cho output. UNDEFINED khi không có lần ghi đang xử lý. |
| Stopped | Worker đã hoàn tất phần dọn dẹp. Khi true, Pending còn lại là số event đã nhận nhưng chưa từng chuyển cho output. |

Mutex riêng bảo vệ thời điểm nhận, loại qua bộ lọc, chuyển sang ghi và hoàn tất. Không giữ mutex khi format, lọc, Write, Close hoặc chờ timer. Sự kiện bị loại ngay khi queue đầy thuộc Dropped(). Event đã thử ghi và gặp lỗi thuộc WriteFailures(), kể cả partial write. Timeout trong Close của output có thể đi cùng Pending bằng 0 và InFlight bằng UNDEFINED. Không suy ra dữ liệu đã lưu bền vững từ kết quả Write.

**Kiểm chứng trước và sau.** HTTP loopback qua ingress và router chính, Go 1.27.1 với race detector, PostgreSQL 17.12 tạm, pool một connection. DB DEBUG, ngưỡng chậm bằng 0, tách đầu ghi ứng dụng, bỏ qua log tạo fixture ở đầu ra. Chặn DEBUG đầu tiên, chạy 100 GET /api/v1/me/workspaces/42/settings đồng thời trả 200, đổi tên cột trên bảng tạm để GetWorkspaceView lỗi, nhận HTTP 500 internal_error và X-Request-ID, dừng HTTP và pool rồi gọi stop. Có 1.002 event của request được nhận gồm 1.001 DEBUG và 1 ERROR. 412 lần bị loại do đầy gồm cả DDL tạo lỗi, được tính riêng. Với hai ca chặn, chỉ mở lại đầu ghi sau khi stop trả về và giữ tiến trình test sống tới lúc worker dừng.

| Đầu ra | Đã ghi trước sửa | Pending / PendingErrors khi stop trả về sau sửa | InFlight | Đã ghi sau sửa khi worker dừng | Chưa ghi khi dừng | ERROR DB khớp ID sau sửa |
|---|---:|---:|---|---:|---:|---:|
| Mở ngay | 1.002 | 0 / 0 | UNDEFINED | 1.002 | 0 | 1 |
| Chặn lần ghi DEBUG đầu tiên | 1 | 1.001 / 1 | DEBUG | 1 | 1.001 | 0 |
| Chặn ERROR ở lần ghi thứ hai | 2 | 1.000 / 0 | ERROR | 2 | 1.000 | 1 |
| Mỗi Write trễ thêm 10 ms | 190 | 819 / 0 | DEBUG | 183 | 819 | 1 |

Ba ca cuối đều hết hạn, từ 2,000 đến 2,025 giây ở lượt sau. Số dòng khi thêm sleep phụ thuộc lịch chạy. Mỗi lượt giữ một lỗi ứng dụng đúng ID. Đo riêng DEBUG qua RunParallel với đích io.Discard và đích bị chặn, CPU 1 và 8, ba lượt mỗi trường hợp cho 632 B và 13 lần cấp phát mỗi thao tác ở cả hai bản. Mutex bổ sung có thể gây tranh chấp, thời gian đo dao động nên chưa kết luận throughput.

**Hồi quy.** [TestWorkspaceDrainTimeoutPostgres và đối chứng xả đủ](../../workspace_queue_postgres_test.go) dùng PostgreSQL thật qua handler, đầu ra có chặn điều khiển được. [TestDrainStatus](../../modules/log/drain_status_test.go) dùng testing/synctest để kiểm tra timeout, ERROR thành công muộn hoặc ghi một phần, lọc, tháo writer và kẹt tại Close. Sau `sqlc generate` và khi BESCOM_TEST_POSTGRES_URL trỏ đến PostgreSQL thử nghiệm, chạy `go test -race -count=1 -run 'TestDrainStatus|TestWorkspaceDrainTimeoutPostgres|TestWorkspaceQueueOverflowPostgres' ./modules/log .`. Ma trận HTTP, sleep và benchmark dùng Go overlay ngoài repo.

<a id="log-05-02"></a>
### LOG-05.02 · Error Delivery Latency & FIFO Head-of-Line Blocking · 20/12/2026

**Nhu cầu.** Khi bật DEBUG để điều tra HTTP 500 của Workspace Settings, người vận hành cần thấy lỗi GetWorkspaceView ngay sau dòng đang ghi. Trên [dev eae5be88](https://github.com/datvtph41107/bescom/blob/eae5be881a6d3df297c5a10c0e36ce395a92dbd0/modules/log/event_writer_base.go#L83-L102), [LOG-05.01](#log-05-01) giữ được ERROR nhưng [Run](https://github.com/datvtph41107/bescom/blob/eae5be881a6d3df297c5a10c0e36ce395a92dbd0/modules/log/event_writer_base.go#L162-L202) phải ghi hết 1.000 DEBUG đứng trước. Giới hạn chờ đóng là 2 giây. Khi xả quá chậm, ứng dụng có thể dừng trước lúc ghi lỗi.

**Đối chiếu source.** Gitea fab4e500 [SendLogEvent](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L38-L68) thử gửi vào một channel và fallback khi đầy. [Run](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/event_writer_base.go#L60-L133) ghi tuần tự các event đã vào queue. Với 1.000 phần tử đang chờ ở cấu hình mặc định, Gitea đi vào fallback cho event tiếp theo. Phép đo dưới đây dành cho BESCOM có chỗ dự phòng.

**Quyết định trong T01-D08.** [databaseLogConfig](../../modules/setting/log.go) bật [PrioritizeErrors](../../modules/log/event_writer.go) riêng cho DB ở DEBUG hoặc TRACE. Writer khác và DB từ INFO giữ một FIFO. Không thêm khóa INI, goroutine hay đường ghi đồng bộ từ request.

- [LoggerImpl](../../modules/log/logger_impl.go) vẫn format trước khóa, sau đó giữ khóa ghi khi kiểm tra ownership và gọi [enqueue](../../modules/log/event_writer_base.go). Hai channel dùng chung giới hạn theo tổng số event chờ. Mặc định từ 1.000 chỉ nhận ERROR trở lên và tới 1.100 thì loại cả lỗi. Một đợt toàn ERROR dùng được đủ 1.100 chỗ. Chi phí thêm một channel chứa 1.100 con trỏ, khoảng 8.800 byte cho các ô trên amd64, chưa kể metadata. Khi bật ưu tiên, len(Queue) chỉ đếm nhóm thường.
- Một worker duy nhất gọi next. Sau một dòng thường, nếu đã có ERROR trở lên đang chờ, worker lấy lỗi. Sau một lỗi, nếu có dòng thường đang chờ thì lấy dòng đó. Khi cả hai nhóm có dữ liệu, chúng luân phiên và giữ FIFO trong từng nhóm. Một select duy nhất trên hai channel sẵn sàng không đảm bảo thứ tự này. Không thể ngắt Write đang chạy.
- Thứ tự giữa hai nhóm có thể đổi ngay cả khi queue chưa đầy. Ví dụ ERROR có thể xuất hiện trước DEBUG của cùng request. Dùng Request ID và thời điểm tạo event để đối chiếu. Logger ngừng gửi cả hai nhóm trước khi đóng Queue. Worker xả cả phần lỗi còn lại, trừ khi context bị hủy. Giới hạn đóng, bộ đếm mất và xử lý lỗi Write giữ nguyên.

**Đo trước và sau.** Go 1.27.1, PostgreSQL 17.12 tạm, một connection, Go race detector, HTTP loopback qua ingress và router chính. Lab dùng DB DEBUG, SLOW_THRESHOLD=0s, bỏ qua các dòng tạo fixture, writer ứng dụng độc lập. Chặn Write đầu tiên. 100 GET /api/v1/me/workspaces/42/settings đồng thời trả 200, tạo 1.400 DEBUG gồm 1 đang ghi, 1.000 chờ, 399 bị loại. Đổi tên cột logo_color trên bảng tạm để GetWorkspaceView lỗi. Sau khi client đọc đủ HTTP 500 với status internal_error mới mở đầu ghi. Đo từ Event.Time tại LoggerImpl.Log đến khi đích thử nghiệm ghi xong ERROR khớp X-Request-ID. Mỗi dòng là một lần đo trên mỗi bản, không phải cam kết thời gian thực.

| Trễ thêm mỗi Write | HTTP 500 trước / sau | ERROR trước | ERROR sau | Vị trí trước / sau |
|---|---:|---:|---:|---:|
| 0 ms | 4,71 / 4,59 ms | 5,29 ms | 1,16 ms | 1.002 / 2 |
| 1 ms | 4,34 / 3,96 ms | 1.297,29 ms | 3,18 ms | 1.002 / 2 |
| 10 ms | 4,65 / 3,82 ms | 10.407,25 ms | 21,35 ms | 1.002 / 2 |

Với 10 ms mỗi Write, cả hai bản ghi đủ 1.002 dòng khi đợi xả xong, mất 10,41 và 10,55 giây kể từ lúc mở đầu ghi. ID lỗi xuất hiện một lần ở DB và một lần ở ứng dụng. Trong phép thử riêng gọi stop ngay khi mở đầu ghi, cả hai trả false sau hạn 2 giây. Bản cũ ghi được 192 dòng và thiếu lỗi, bản mới ghi được 194 dòng gồm lỗi ở vị trí 2. Nếu đích ghi kẹt hẳn, worker vẫn không thể giao lỗi. Chạy lại tải LOG-05.01 với DB DEBUG giữ 100/100 hoặc 100/120 ERROR, DroppedErrors tương ứng 0 hoặc 20.

**Kiểm tra lại.** [TestWorkspaceQueueOverflowPostgres](../../workspace_queue_postgres_test.go) dùng cấu hình DB qua app.ini tạm, kiểm tra vị trí 2, đúng ID và 1.000 DEBUG còn lại. [TestPriorityInterleavesAndDrains và TestPriorityErrorOnlyBurst](../../modules/log/queue_overflow_test.go) kiểm tra thứ tự, tháo writer và ngân sách chung. Với BESCOM_TEST_POSTGRES_URL trỏ đến PostgreSQL dùng riêng cho test, chạy `sqlc generate` rồi `go test -race -count=1 -run 'TestPriority|TestQueueOverflow|TestWorkspaceQueueOverflowPostgres' ./modules/log .`. Phép đo có sleep và thử đóng sớm chạy riêng qua Go overlay ngoài repo.

<a id="log-05-01"></a>
### LOG-05.01 · Log Queue Overflow & Error Delivery · 20/12/2026

**Vấn đề vận hành.** Trên [dev a58f5ac6](https://github.com/datvtph41107/bescom/blob/a58f5ac60728accc8196c92a9a08de91c202cbd7/modules/log/logger_impl.go#L256-L282), DEBUG lấp đầy queue của writer DB. Khi Workspace Settings trả 500, người vận hành còn thấy lỗi ứng dụng nếu writer mặc định vẫn ghi được, nhưng mất tên thao tác DB bị lỗi trên cùng Request ID. Bộ đếm tổng chưa cho biết có mất ERROR hay không.

**Đối chiếu.** Gitea [tạo queue mặc định 1.000](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/event_writer_base.go#L117-L133). [SendLogEvent](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L38-L68) lọc level, format, thử gửi qua select. Khi đầy, producer marshal event và [ghi thẳng stderr](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_global.go#L11-L14). Với BESCOM, cách này có thể làm request chờ stderr và đưa nội dung event ra ngoài đích đã chọn.

**Quyết định tại LOG-05.01.** Xem [LOG-05.02](#log-05-02) về thứ tự ghi của DB ở DEBUG và TRACE sau bước này. Mỗi [writer](../../modules/log/event_writer_base.go) nhận nhiều mức dưới và từ ERROR dùng một FIFO. Khi số phần tử đang chờ đạt BufferLen, chỉ ERROR trở lên được vào phần dư bằng min(100, max(1, BufferLen/10)) với phép chia nguyên. Mặc định 1.000 + 100 để chịu được đợt 100 lỗi sau tải DEBUG. Writer chỉ nhận ERROR trở lên giữ nguyên dung lượng. Không đổi app.ini, pgx, authFailure hay response.

- [LoggerImpl](../../modules/log/logger_impl.go) format ngoài khóa. Dùng khóa ghi hiện có để kiểm tra writer còn hoạt động, kiểm tra ngưỡng và thử gửi. Nếu nhiều producer cùng giữ khóa đọc, chúng có thể cùng thấy một chỗ trống và dùng lấn phần dự phòng. Producer có thể tranh khóa, nhưng không chờ queue trống hay gọi I/O khi tràn.
- Worker ghi theo thứ tự vào queue. ERROR vẫn có thể chờ sau 1.000 DEBUG. Khi worker chạy tiếp, stderr chỉ nhận tên writer và số mất tăng thêm. error_or_higher là phần nằm trong tổng. DroppedErrors() tách lỗi mất do đầy khỏi WriteFailures() và DrainTimeouts().
- Chi phí mặc định thêm 100 ô con trỏ cho mỗi writer hỗn hợp, cộng bộ nhớ các event được giữ. Format vẫn tốn chi phí cả khi bị loại. Đo riêng đường DEBUG với RunParallel, 1 và 8 CPU, đích io.Discard hoặc bị chặn, ba lượt mỗi trường hợp đều ghi nhận 632 B và 13 lần cấp phát mỗi thao tác ở cả hai bản. Thời gian dao động, chưa kết luận về throughput.

**Kiểm chứng trước và sau.** Go 1.27.1, PostgreSQL 17.12 tạm, một connection, HTTP loopback qua ingress và router chính, DB DEBUG, writer ứng dụng riêng vẫn ghi được. Mỗi lượt gửi 100 GET /api/v1/me/workspaces/42/settings đồng thời, đủ 100 HTTP 200. Đổi tên cột logo_color trên bảng tạm để GetWorkspaceView lỗi. Đợi nhận toàn bộ HTTP 500 với status internal_error trước khi mở lại đầu ghi DB. Đếm các dòng ERROR theo X-Request-ID sau khi xả queue.

| Đầu ghi DB | HTTP 500 | ERROR DB trước | ERROR DB sau | ERROR ứng dụng mỗi bản | DroppedErrors sau |
|---|---:|---:|---:|---:|---:|
| Bình thường | 1 | 1 | 1 | 1 | 0 |
| Chặn từ lần ghi đầu | 1 | 0 | 1 | 1 | 0 |
| Chặn từ lần ghi đầu | 100 | 0 | 100 | 100 | 0 |
| Chặn từ lần ghi đầu | 120 | 0 | 100 | 120 | 20 |

Cả ngưỡng chậm 500 ms và lượt đối chứng tắt cảnh báo chậm cho cùng kết quả ERROR. Ở lượt đối chứng bị chặn, 1.400 DEBUG ban đầu gồm 1 đang ghi, 1.000 trong queue và 399 bị loại ở cả hai bản. Không có lỗi ghi I/O hay hai dòng ERROR DB trùng ID. Hai đầu ghi cùng phụ thuộc stderr vẫn có thể cùng kẹt. FIFO hữu hạn không bảo đảm ghi bền vững khi quá tải kéo dài, lỗi I/O hoặc hết thời gian đóng.

**Hồi quy.** [TestQueueOverflowFIFO và TestQueueOverflowConcurrent](../../modules/log/queue_overflow_test.go) kiểm tra thứ tự, writer độc lập, giới hạn, số mất và fallback. [TestWorkspaceQueueOverflowPostgres](../../workspace_queue_postgres_test.go) kiểm tra 100 thành công rồi 1 lỗi qua handler với PostgreSQL. Ma trận HTTP nhiều lỗi ở trên là thí nghiệm riêng. Đặt BESCOM_TEST_POSTGRES_URL trỏ tới PostgreSQL kiểm thử, chạy go test -race -count=1 -run 'TestQueueOverflow|TestWorkspaceQueueOverflowPostgres' ./modules/log . sau khi sinh sqlc.

<a id="log-04-04-14"></a>
### LOG-04.04.14 · Connection Hold Duration · 20/12/2026

**Vấn đề.** Trên [dev 007cdb1f](https://github.com/datvtph41107/bescom/blob/007cdb1f2242d1053954f3cf69fdf38c56556e28/database_logging.go#L68-L110), khi một request dừng trong callback ExecTx sau BEGIN, 99 request khác chờ connection duy nhất đều ghi WARN pool_acquire. Request đang giữ connection không có dòng DB ở WARN vì từng statement đều nhanh. Khi dừng trước Scan của GetSessionUser, chính request đó đã có cảnh báo SQL. Người vận hành cần biết thời gian giữ của từng lượt mượn và phân biệt ID giữ với ID chờ.

**Source và ownership.**

1. Gitea fab4e500 [WithTx và txWithNoCheck](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/context.go#L141-L176) tái sử dụng transaction có sẵn hoặc tạo session, defer Close, Begin, chạy callback và Commit khi thành công. [Hook SQL](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_hook.go#L24-L53) từ [#27545](https://github.com/go-gitea/gitea/commit/b748d62b461f9f23823f8772bc708b44b15a23a7) đo thao tác XORM. Khoảng dừng giữa các statement không nằm trong ExecuteTime của từng statement. Trong database/sql, [Tx.close](https://github.com/golang/go/blob/go1.27.1/src/database/sql/sql.go#L2240-L2244) trả connection và [Row.Scan](https://github.com/golang/go/blob/go1.27.1/src/database/sql/sql.go#L3535-L3569) đóng Rows.
2. Hai lời gọi [session qua SQLStore](../../db/sqlc/store.go) dùng sqlc với [Pool.QueryRow](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L819-L835). Sau khi lấy được connection, [poolRow.Scan](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/rows.go#L105-L122) gọi Scan bên trong rồi Release, kể cả khi Scan lỗi hoặc panic. [Rows.Close](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/rows.go#L175-L210) kết thúc trace SQL. Dừng trước Scan làm tăng cả hai thời lượng.
3. [ExecTx](../../db/sqlc/exec_tx.go#L15-L40) defer Release ngay khi lấy được connection. Sau BEGIN, defer rollback chạy trước Release theo thứ tự LIFO. Mỗi transaction có một lần giữ xuyên suốt callback và cleanup. Commit thành công, rollback, lỗi BEGIN và panic đều đi qua defer Release sau Acquire thành công.
4. [ReleaseTracer](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/tracer.go#L25-L33) chỉ nhận pool và connection. [Release](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/conn.go#L17-L74) gọi hook trước khi quyết định tái sử dụng hay loại bỏ connection. Release lần hai bị bỏ qua. Hijack không đi qua hook này.

**Quyết định.** [Tracer](../../database_logging.go#L43-L157) bắt đầu đo cuối TraceAcquireEnd khi lấy thành công, ngưỡng dương và logger cho phép WARN. Lưu thời điểm, caller, Request ID và thời lượng query chậm nếu cần trong [PgConn.CustomData](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgconn/pgconn.go#L2297-L2300). Mỗi connection có một bên mượn tại một thời điểm. Không giữ context của request, không cần bảng chung theo connection. TraceRelease xóa đúng khóa trước khi lọc hoặc ghi. Giữ [SLOW_THRESHOLD](../../conf/app.ini) chung, không đổi pool, sqlc, transaction hay HTTP.

- Khi query session chậm, pgx không báo lỗi và operation trùng caller, TraceQueryEnd chuyển thời lượng cho TraceRelease để ghi một WARN có duration_us của query và hold_us của lượt mượn. Hai khoảng này chồng nhau. Tracer bọc ngoài phải chuyển tiếp cả Acquire và Release. Lỗi SQL vẫn ghi ngay.
- Các lượt giữ chậm còn lại ghi pool_hold với duration_us, caller và ID của bên giữ. Dòng này không kết luận transaction đã commit. Không cộng hold với SQL để tính HTTP. Không phát sự kiện giữ nhanh, Acquire thất bại hay Release không có dữ liệu tương ứng.
- Chỉ thấy kết quả khi bắt đầu Release. Không phát hiện trực tiếp lượt chưa trả, không đo thời gian xử lý sau hook và không suy ra cặp giữ/chờ trong pool nhiều connection từ ID đơn lẻ.

**Kiểm chứng trước và sau.** Mỗi lượt 14 nhóm × 100 GET Settings đồng thời, HTTP/1.1 loopback, PostgreSQL 17.12 tạm, race detector. Overlay ngoài repo chặn trước Scan trong bản thử sqlc hoặc đầu callback sau BEGIN. Probe độc lập đối chiếu lần mượn, thứ tự SQL, Release, access log và ID response. Mỗi lượt có 1.200 HTTP 200, 100 HTTP 404 rollback, 100 HTTP 500 khi hết hạn chờ. Không còn lượt mượn mở cuối nhóm. Chỉ đếm dòng DB có ID thuộc nhóm.

| Điều kiện | Dòng trước → sau | Quan sát sau sửa |
|---|---:|---|
| Pool 1, dừng 650 ms trước Scan tại GetBoundBrowserSession | 100 → 100 | 99 chờ, 1 SQL kèm hold_us 664.682 |
| Pool 1, tương tự tại GetSessionUser | 100 → 100 | 99 chờ, 1 SQL kèm hold_us 656.539 |
| Pool 1, dừng 650 ms trong ExecTx | 99 → 100 | 99 chờ, 1 pool_hold 740.028 µs |
| Như trên, workspace thiếu | 99 → 100 | 99 chờ, 1 pool_hold 671.267 µs sau rollback |
| Handler song song, hai nhóm GetSessionUser và ExecTx | 100 → 100 và 99 → 100 | Cùng quy tắc với router chính |
| Pool 100, dừng cả 100 trước Scan GetSessionUser | 100 → 100 | 100 SQL có hold_us, không thêm pool_hold |
| Pool 100, dừng cả 100 trong ExecTx | 0 → 100 | 100 pool_hold, không có statement vượt ngưỡng |
| Timeout trước BEGIN 200 ms | 100 → 100 | 100 deadline ở Acquire, không có hold cho lần thất bại |
| DEBUG dừng trong ExecTx | 1.499 → 1.500 | 1.400 SQL, 99 Acquire, 1 hold |
| Bốn nhóm gồm chạy bình thường, ngưỡng 0, ERROR và tắt DB | 0 → 0 mỗi nhóm | Không cảnh báo giữ |

Pool 1 dùng ngưỡng 500 ms trừ nhóm ngưỡng 0. Pool 100 dùng 100 connection mở sẵn, ngưỡng 1.500 ms và dừng thêm 1.650 ms sau khi cả 100 đã vào đúng vị trí. Thời lượng giữ p50/p95 lần lượt 1.675,06/1.683,18 ms ở GetSessionUser và 1.910,47/2.142,54 ms ở ExecTx. Đây là tải chủ động. Ba lượt benchmark tuần tự trên một connection ấm, WARN, không SQL hay race, Acquire và Release nhanh dùng 194 byte/4 lần cấp phát trước và 258 byte/5 lần sau. Không suy ra thông lượng production.

[Test Settings](../../workspace_acquire_postgres_test.go) kiểm tra ba lần giữ và gộp cảnh báo. [Test PostgreSQL](../../database_logging_postgres_test.go) kiểm tra truy vấn chậm, Release lặp và dọn đúng khóa ngay cả khi không ghi. [Test panic](../../workspace_begin_postgres_test.go) xác nhận rollback trước pool_hold và connection còn dùng được.

<a id="log-04-04-13"></a>
### LOG-04.04.13 · Pool Saturation · 20/12/2026

**Vấn đề.** Trên [dev 70adfd91](https://github.com/datvtph41107/bescom/blob/70adfd91486bdc2f45227210d67d02b1fcb08684/database_logging.go#L68-L98), cùng caller có thể chậm vì phải đợi trả connection, mở connection mới hoặc chuẩn bị connection đã có. Người vận hành Settings cần biết pool còn chỗ khi bắt đầu hay không. Chỉ thời lượng và Request ID chưa trả lời được câu này.

**Source và giới hạn.**

1. Gitea fab4e500 [đọc giới hạn](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/database.go#L77-L90) rồi [cấu hình XORM và gắn hook](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_init.go#L58-L74). [Cảnh báo SQL chậm từ #27545](https://github.com/go-gitea/gitea/commit/b748d62b461f9f23823f8772bc708b44b15a23a7) dùng [ExecuteTime](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_hook.go#L32-L53). Hook này không đọc [sql.DB.Stats](https://github.com/golang/go/blob/go1.27.1/src/database/sql/sql.go#L1203-L1239) để quy nguyên nhân cho pool.
2. pgxpool v5.13.0 [gọi Start trước khi xin tài nguyên](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L628-L719). Đến End thành công, connection vừa lấy đã được tính vào AcquiredConns. [Stat](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/stat.go#L16-L91) mô tả cả pool. TotalConns bằng tổng acquired, idle và constructing. Không có số request đang chờ.
3. [Puddle v2.2.3](https://github.com/jackc/puddle/blob/917e9342490a0ce3c9fc0af8f97bca07e89dcfbd/pool.go#L340-L411) cộng EmptyAcquireCount và EmptyAcquireWaitTime khi lấy được tài nguyên sau khi chờ hoặc tạo mới. Hủy lúc chờ tăng CanceledAcquireCount. Khi nhiều request chồng thời gian, chênh lệch bộ đếm thuộc cả pool. Không dùng chênh lệch đó làm thời gian chờ của một request.

**Đo trước khi sửa.** Với 100 request chờ ở ExecTx và một connection đang bị giữ, sau 100 ms có 1/1 đang dùng, 0 idle, 0 constructing, phần tăng EmptyAcquireCount vẫn bằng 0. Sau khi trả connection, phần tăng bằng 100. Khi cố ý giữ ở PrepareConn với 100 connection đã mở, cả 100 request thấy idle dương lúc Start, cả 100 thấy 100/100 đang dùng ở End và EmptyAcquireCount không tăng. Đo riêng ở End sẽ dễ gán nhầm nguyên nhân.

**Quyết định.** [AcquireTracer](../../database_logging.go#L78-L124) lấy một snapshot ngay trước khi bấm giờ và giữ trong context của lần gọi. Trên dòng pool_acquire chậm hoặc lỗi đã qua lọc, pool_acquired_start là số đang dùng, pool_max là giới hạn, pool_idle_start là số rảnh và pool_constructing_start là số đang mở. Acquired bằng max cho biết mọi connection đang được sử dụng tại thời điểm lấy mẫu. Idle bằng 0 vẫn có thể còn chỗ mở thêm. Trạng thái có thể đổi ngay sau mẫu. Không gán nguyên nhân tự động, không thêm sự kiện, bộ đếm, goroutine hay đổi pool, SQL, transaction và HTTP.

**Kiểm chứng.** Mỗi lượt 16 nhóm × 100 GET Settings đồng thời, HTTP/1.1 loopback, PostgreSQL 17.12 tạm, race detector, ngưỡng 500 ms, router logger tắt, access bật. Dùng overlay ngoài repo và probe độc lập để đồng bộ và đếm 100 Request ID. Đối chiếu trước sửa, sau sửa khi chạy cùng bộ test khác và sau sửa khi chạy riêng. Mỗi lượt 1.300 HTTP 200 với 14 statement mỗi request, 300 HTTP 500 do deadline chủ động. Không còn connection bị giữ cuối nhóm. Bảng dùng lượt chạy riêng, chỉ tính pool_acquire của ID và caller mục tiêu, p50 và p95 là mẫu thứ 50 và 95 theo ms.

| Điều kiện chủ động | Quan sát khi bắt đầu | Dòng pool | p50 / p95 |
|---|---|---:|---:|
| Giữ 1/1 trước GetBoundBrowserSession | 100/100 hết chỗ | 100 | 682,66 / 701,03 |
| Giữ 1/1 trước GetSessionUser | 100/100 hết chỗ | 100 | 677,09 / 684,26 |
| Giữ 1/1 trước ExecTx | 100/100 hết chỗ | 100 | 765,68 / 1.068,53 |
| PrepareConn, 100 connection mở sẵn, max 100 | 100/100 còn idle | 100 | 657,43 / 669,05 |
| PrepareConn, 100 connection mở sẵn, max 110 | 100/100 còn idle | 100 | 657,72 / 669,14 |
| BeforeConnect, mở từ 0, max 110 | 0 acquired, 0 idle, 99/100 thấy constructing dương | 100 | 1.085,80 / 1.142,25 |

- Giữ connection thêm 650 ms sau khi đủ 100 lần Start. Với ExecTx, tổng 14 statement có p50 2,07 ms. Một request có HTTP 725.665 µs, Acquire trước BEGIN 654.681 µs và tổng statement 10.794 µs. Bộ thử nắm connection duy nhất cho tới lúc mở chặn. Đó là bằng chứng xác định nơi gây chờ trong ca này.
- Ba nhóm tương ứng trên handler song song cũng có 100/100 cảnh báo đúng caller và pool 1/1 mỗi nhóm. Ba nhóm deadline trên router chính giữ 350 ms, hạn 200 ms. Mỗi nhóm có 100 WARN deadline và 100 lần hủy, phần tăng EmptyAcquireCount bằng 0. Không giữ chủ động có 0 WARN. Chờ ở GetSessionUser với DEBUG có 100 dòng pool và 1.400 dòng SQL. ERROR hoặc tắt DB ứng dụng có 0 dòng DB.
- Các nhóm nhiều connection giữ 650 ms tại hook thử nghiệm sau khi đủ 100 lời gọi. Lúc giữ ở BeforeConnect có 100 đang mở. Sau đó NewConnsCount và EmptyAcquireCount cùng tăng 100. Thời gian gồm thiết lập dữ liệu tạm trên từng connection. Hai nhóm PrepareConn đều không tăng hai bộ đếm này. Không dùng kết quả để chọn kích thước pool thật.
- Khi chạy cùng bộ test khác, nhóm chặn session đầu có thêm 82 cảnh báo ExecTx trên 82 ID đã cảnh báo ở session. Hai caller khác nhau, mỗi cặp ID và caller chỉ xuất hiện một lần. Trong 82 lần đó có 69 lần còn idle lúc Start. Lượt chạy riêng không có 82 cảnh báo này. Một snapshot không chứng minh nguyên nhân kéo dài suốt Acquire.

**Chi phí.** [Pool.Stat](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L768-L775) gọi [puddle.Stat](https://github.com/jackc/puddle/blob/917e9342490a0ce3c9fc0af8f97bca07e89dcfbd/pool.go#L270-L296) có khóa và duyệt tài nguyên ở mỗi Acquire khi gắn tracer, kể cả khi bỏ qua log. Ba lượt benchmark tuần tự Start/End thành công nhanh, không race hoặc I/O, với 100 connection rảnh cho 187–291 ns trước và 309–448 ns sau. Cấp phát tăng từ 72 byte/2 lần lên 176 byte/4 lần mỗi cặp. Chưa đo tranh chấp khóa ở tải production. Database Logger mặc định tắt. [Test Settings](../../workspace_acquire_postgres_test.go) kiểm tra 100 ID khi hết chỗ và trường hợp một connection rảnh trước khi lấy. [Test tracer](../../database_logging_test.go) kiểm tra pool chưa mở connection, deadline, hủy, lỗi và lọc level.

<a id="log-04-04-12"></a>
### LOG-04.04.12 · Pool Acquire Caller Ownership · 20/12/2026

**Vấn đề vận hành.** Một Request ID nối được các log của cùng GET Settings. Trên [dev 3debbba8](https://github.com/datvtph41107/bescom/blob/3debbba82de502fded3bcff8c12e7fa28bf58adb/database_logging.go#L76-L96), WARN chỉ cho biết pool_acquire chậm hoặc lỗi. Nếu hết hạn trước QueryRow hoặc BEGIN thì cũng không có statement tiếp theo để suy ra nơi chờ. Trên cả hai đường Settings, phép đo trước sửa thấy operation của router lần lượt là GetBoundBrowserSession, trống, trống. FuncInfo ở hai lần sau giống nhau.

**Đối chiếu source.**

1. Gitea [thêm hook cảnh báo SQL chậm](https://github.com/go-gitea/gitea/commit/b748d62b461f9f23823f8772bc708b44b15a23a7). Tại fab4e500, [AfterProcess](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_hook.go#L32-L53) truyền skip 8 để tìm hàm yêu cầu query. Khi Event.Caller trống, [LoggerImpl.Log](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L195-L214) gọi runtime.Caller(skip + 1) rồi tra tên hàm, tệp và dòng. [Thời gian XORM](#log-04-04-11) có thể gồm cả Acquire.
2. [pgxpool.AcquireTracer v5.13.0](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/tracer.go#L9-L23) có StartData rỗng, EndData chỉ có Conn và Err. [Acquire](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L628-L638) chuyển context từ Start tới End. Stack trước sửa có thêm [Pool.QueryRow](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L828-L835) giữa hai phương thức sqlc và Acquire. ExecTx gọi Acquire trực tiếp. Một skip cố định sẽ trỏ tới hai tầng khác nhau.

**Quyết định.** [SQLStore](../../db/sqlc/store.go) nhận diện AcquireTracer một lần khi tạo store. Nếu có tracer, mỗi lời gọi sau dùng context con với khóa riêng và nhãn cố định. Context cha giữ nguyên Request ID và deadline. Không dùng bộ đếm theo request, trạng thái router hay nội dung SQL để suy đoán.

| Vị trí gọi | caller trên dòng pool_acquire | Ai trả connection |
|---|---|---|
| [Tra session trình duyệt](../../session_transport.go#L185-L190) qua Queries.GetBoundBrowserSession | GetBoundBrowserSession | pgxpool khi Scan hoàn tất |
| [Tra user](../../session.go#L147-L152) qua Queries.GetSessionUser | GetSessionUser | pgxpool khi Scan hoàn tất |
| [Lấy connection trước BEGIN](../../db/sqlc/exec_tx.go#L15-L28) | ExecTx | ExecTx sau cleanup |

[TraceAcquireEnd](../../database_logging.go#L78-L124) giữ Event.Caller là PGX và thêm trường caller vào dòng đã qua lọc. Ngoài các lời gọi được đánh dấu, caller=-. Hai phương thức bọc phải theo chữ ký sqlc và truyền context con đến QueryRow. ExecTx chỉ dùng context con cho Acquire. SQL giữ định dạng cũ. Chi phí khi có tracer gồm ba context con trên đường thành công, kể cả khi không phát WARN. Không sửa mã sinh, không thêm log hay thay đổi HTTP.

**Runtime trước và sau.** Mỗi lượt 13 nhóm × 100 HTTP/1.1 request đồng thời trên loopback, PostgreSQL 17.12 tạm, pool một connection, race detector, router logger tắt, access bật, ngưỡng DB 500 ms. Overlay thử nghiệm chặn đủ 100 request trước đúng phương thức, giữ connection duy nhất, đợi đủ 100 ID bắt đầu Acquire rồi giữ thêm 650 ms. Nhóm deadline đặt hạn 200 ms tại bước thử và giữ 350 ms. Probe độc lập ghi thứ tự Acquire và SQL, đối chiếu với ID response, access và DB. Mỗi ô p50/p95 dưới đây tính theo ms từ 100 dòng WARN sau sửa, lấy mẫu thứ 50 và 95 khi sắp tăng dần.

| caller | Router chính p50 / p95 | Handler song song p50 / p95 | Deadline trên router chính | Số SQL đã chạy trước deadline mỗi request |
|---|---:|---:|---:|---:|
| GetBoundBrowserSession | 701,50 / 729,70 | 697,49 / 733,53 | 100 × 500 | 0 |
| GetSessionUser | 676,31 / 688,72 | 676,66 / 697,37 | 100 × 500 | 1 |
| ExecTx | 772,33 / 889,31 | 765,42 / 875,67 | 100 × 500 | 2 |

- Sáu nhóm chờ thành công đều có 100 × 200, 14 statement mỗi request, đúng một WARN pool mỗi ID. Ba nhóm deadline có một WARN deadline, một ERROR auth và response internal_error 28 byte mỗi ID. Hai log cùng phản ánh một lỗi ở hai tầng.
- Bốn nhóm còn lại đều trả 200. Không giữ connection ở WARN có 0 dòng DB. Khi giữ tại GetSessionUser, DEBUG có 1.400 dòng SQL và 100 dòng pool. ERROR hoặc tắt DB logger ứng dụng có 0 dòng DB. Probe thử nghiệm vẫn chạy. Chỉ tính ID của request.
- Mỗi lượt có 1.000 dòng pool, trước sửa không có caller, sau sửa cả 1.000 đúng nhãn, không trùng ID trong từng nhóm. Cuối mỗi nhóm không còn connection bị giữ. Đây là tải tạo có chủ đích. Thời lượng gồm toàn bộ Acquire, không xác định được riêng thời gian xếp hàng, người đang giữ connection hay nguyên nhân chậm.

**Kiểm thử trong repo.** Với BESCOM_TEST_POSTGRES_URL trỏ đến PostgreSQL dùng một lần, [test Settings](../../workspace_acquire_postgres_test.go) giữ connection ở lần đầu cho 100 request và dùng ngưỡng 1 ns ở một request riêng để kiểm tra cả ba nhãn và dòng SQL. [Test tracer](../../database_logging_test.go) kiểm tra caller=-, lỗi và lọc level. Ma trận 13 nhóm dùng overlay tạm ngoài repo.

<a id="log-04-04-11"></a>
### LOG-04.04.11 · Connection Pool Acquire Duration · 20/12/2026

**Vấn đề.** Một GET Settings có thể trả 200 sau gần một giây dù mỗi statement đều dưới ngưỡng cảnh báo. Trên [dev 69b32cab](https://github.com/datvtph41107/bescom/blob/69b32cab194de3b4afbb2085e03005805c97b002/database_logging.go#L35-L65), QueryTracer chỉ bắt đầu sau khi đã lấy connection. [BeginError](#log-04-04-10) giúp chẩn đoán thất bại, nhưng người vận hành chưa thấy lần lấy connection chậm rồi thành công.

**Đối chiếu source.**

1. Gitea thêm cảnh báo trong [PR #27545](https://github.com/go-gitea/gitea/commit/b748d62b461f9f23823f8772bc708b44b15a23a7). Tại fab4e500, [engine](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_init.go#L69-L74) gắn [EngineHook](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_hook.go#L21-L53) khi ngưỡng dương. AfterProcess so ExecuteTime với ngưỡng và ghi WARN, có SQL và đối số.
2. [XORM ContextHook](https://gitea.com/xorm/xorm/src/commit/16a18cefa1fb1fa500f592db6b12a7dd87b9ee09/contexts/hook.go#L24-L40) bắt đầu trước [DB.QueryContext](https://gitea.com/xorm/xorm/src/commit/16a18cefa1fb1fa500f592db6b12a7dd87b9ee09/core/db.go#L141-L149) của database/sql và kết thúc khi lời gọi trả về. Với query ngoài transaction, [Go lấy connection trong lời gọi này](https://github.com/golang/go/blob/go1.27.1/src/database/sql/sql.go#L1763-L1770). [BeginTx](https://gitea.com/xorm/xorm/src/commit/16a18cefa1fb1fa500f592db6b12a7dd87b9ee09/core/tx.go#L24-L36) cũng bao gồm bước lấy connection. Một cảnh báo chậm ở đây có thể bao gồm cả thời gian chờ pool.
3. pgxpool v5.13.0 [nhận diện AcquireTracer](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L267-L269) trên tracer có sẵn. [Acquire](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L628-L719) gọi Start trước khi lấy connection và hoãn End cho cả thành công lẫn lỗi. Thời lượng có thể gồm chờ, mở connection, ping hoặc chuẩn bị connection. [QueryRow](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L828-L835) mới thực hiện query sau Acquire. Không cộng vào duration_us của statement.

**Áp dụng.** Một lần đọc thành công trong bài thử có ba lần Acquire tại [GetBoundBrowserSession](../../session_transport.go#L185-L190), [GetSessionUser](../../session.go#L147-L152) và [ExecTx](../../db/sqlc/exec_tx.go#L15-L28). Các query trong transaction dùng chung connection. [Tracer DB](../../database_logging.go#L78-L172) giữ thời điểm bắt đầu theo từng lần gọi trong context bằng khóa riêng. Không lưu connection, SQL, đối số hay nội dung lỗi. Dùng chung [log.db](../../conf/app.ini) và [Request ID](../../modules/reqctx/request_id.go). Để logger.db.MODE trống thì không gắn tracer ứng dụng. Không thêm goroutine, không đổi pool, transaction hay HTTP.

| Kết quả Acquire | Dòng pool_acquire trước lọc level |
|---|---|
| Thành công dưới ngưỡng hoặc ngưỡng bằng 0 | Bỏ qua cả ở DEBUG |
| Thành công từ ngưỡng dương trở lên | WARN completed, slow=true |
| Deadline hoặc bị hủy | WARN deadline hoặc canceled, kể cả khi slow=false |
| Lỗi khác | ERROR failed |

**Thử nghiệm trước và sau.** Mỗi lượt dùng 7 nhóm, mỗi nhóm 100 HTTP request đồng thời trên loopback và PostgreSQL 17.12 tạm, một connection, ngưỡng 500 ms. Bài thử đồng bộ đủ 100 lần bắt đầu Acquire ở bước cần đo rồi giữ connection thêm 650 ms. Ca timeout dùng deadline 200 ms và giữ 330 ms. Nhóm session dùng handler song song, còn lại dùng router chính. Access Logger đo HTTP, tracer thử nghiệm riêng đo từng Acquire và query ngay cả khi tắt DB logger ứng dụng. Chỉ đếm dòng có Request ID thuộc bài thử.

| Nhóm | HTTP mỗi lượt | Dòng DB trước → sau | Dòng pool sau |
|---|---|---:|---:|
| WARN, không chủ động giữ connection | 100 × 200 | 0 → 0 | 0 |
| WARN, chờ ở ExecTx | 100 × 200 | 0 → 100 | 100 |
| WARN, chờ ở session đầu tiên | 100 × 200 | 0 → 100 | 100 |
| DEBUG, chờ ở ExecTx | 100 × 200 | 1.400 → 1.500 | 100 |
| ERROR, chờ ở ExecTx | 100 × 200 | 0 → 0 | 0 |
| DB tắt, chờ ở ExecTx | 100 × 200 | 0 → 0 | 0 |
| WARN, hết hạn tại ExecTx | 100 × 500 | 0 → 100 | 100 |

Nhóm WARN chờ tại ExecTx trước sửa có HTTP p50 983,05 ms, p50 lần Acquire thứ ba 870,42 ms và p50 tổng 14 statement 4,06 ms. Sau sửa, p50 và p95 của lần Acquire đó là 773,88 và 916,97 ms. Không dùng chênh lệch giữa hai lần chạy để kết luận tăng tốc. Một request sau sửa có HTTP 841.550 µs, log pool_acquire 773.879 µs, tổng 14 statement đo độc lập 3.965 µs. Thời gian HTTP còn gồm các lần Acquire khác, đồng bộ trong bộ thử và xử lý ứng dụng. Mỗi request timeout có một WARN thời lượng của DB và một ERROR ứng dụng, cùng ID. Không cộng hai dòng để đếm lỗi.

**Chi phí và giới hạn.** Ghi mọi lần lấy connection sẽ thêm 300 dòng trên 100 GET thành công. Chỉ ghi lần chậm hoặc lỗi thêm 100 dòng trong nhóm chờ trên. Đo riêng một cặp Start/End thành công nhanh, ba lượt benchmark Go không bật race, khoảng 192–245 ns và 72 byte, 2 lần cấp phát mỗi cặp trên máy thử. Số này không bao gồm PostgreSQL, ghi log hay I/O. Cảnh báo chỉ phát khi Acquire kết thúc. Tại LOG-04.04.11 chưa có [nhãn caller](#log-04-04-12). Dòng này không cho biết độ sâu hàng chờ hoặc nguyên nhân chậm. Không suy ra pool đầy chỉ từ duration_us.

**Kiểm tra lại.** Sau sqlc generate, trỏ BESCOM_TEST_POSTGRES_URL vào PostgreSQL dùng riêng. Chạy `go test -race -count=20 -run 'TestWorkspacePoolAcquire100Postgres|TestDatabaseLog|TestWorkspaceDatabaseLoggerPostgres' .`. [Test tích hợp](../../workspace_acquire_postgres_test.go) dùng 100 request qua ingress, ngưỡng 100 ms và một connection giữ tới khi đủ 100 lần bắt đầu. [Unit test](../../database_logging_test.go) kiểm tra lọc, ngưỡng 0, thiếu ID, lỗi và dữ liệu nhạy cảm. Ma trận HTTP, benchmark và phép đo độc lập dùng overlay tạm. Gitea được đối chiếu qua source.

<a id="log-04-04-10"></a>
### LOG-04.04.10 · Transaction Begin Error · 20/12/2026

**Vấn đề.** Trên [dev 67636546](https://github.com/datvtph41107/bescom/blob/67636546d2b24e4509520e53e7c4551c81813405/db/sqlc/exec_tx.go#L15-L29), lỗi chờ pool và hết hạn ở Conn.Begin cùng về [authFailure](../../user.go#L87-L95) với cause="context deadline exceeded". Người vận hành cần xác định giai đoạn lỗi theo Request ID khi logger db tắt hoặc lọc ở ERROR. [sessionTx](../../session.go#L147-L168) đã đọc user trước khi [emailsTx](../../user.go#L154-L171) gọi ExecTx. Giữ connection từ đầu request sẽ đo nhầm bước.

**Đối chiếu source.**

1. [Gitea WithTx và txWithNoCheck](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/context.go#L141-L176) dùng lại session nếu có. Với transaction mới, Gitea hoãn Close, trả ngay lỗi Begin và bỏ qua callback. [PR #35428](https://github.com/go-gitea/gitea/commit/e35e724e42c98172d9eee679b0cb931f1a6af833) chuyển nhiều caller sang WithTx và WithTx2.
2. [XORM Session.BeginTx](https://gitea.com/xorm/xorm/src/commit/16a18cefa1fb1fa500f592db6b12a7dd87b9ee09/session_tx.go#L10-L28) chỉ gán session.tx sau khi thành công. [core.DB.BeginTx](https://gitea.com/xorm/xorm/src/commit/16a18cefa1fb1fa500f592db6b12a7dd87b9ee09/core/tx.go#L24-L36) đặt hook BEGIN TRANSACTION quanh lời gọi [database/sql](https://github.com/golang/go/blob/go1.27.1/src/database/sql/sql.go#L1874-L1901) gồm cả lấy connection.
3. [pgxpool.Pool.BeginTx](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L859-L879) gọi [Acquire](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/pool.go#L628-L647) trước [Conn.BeginTx](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/tx.go#L121-L139). QueryTracer chỉ thấy Exec của BEGIN sau khi lấy được connection. TraceQueryStart chạy trước khi gửi SQL, nên một dòng begin chưa đủ chứng minh PostgreSQL nhận lệnh.

**Quyết định.** [ExecTx](../../db/sqlc/exec_tx.go#L15-L37) tách Acquire và [Conn.Begin](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/conn.go#L105-L113), vẫn chia sẻ cùng deadline. [BeginError](../../db/sqlc/exec_tx.go#L49-L63) giữ nguyên lỗi qua Unwrap, cung cấp nhãn cố định cho [bộ lọc](../../database.go#L89-L113). Logger mặc định ghi một ERROR ở tầng ứng dụng. Không bật thêm tracer khi tắt logger db hoặc tạo dòng SQL giả cho việc chờ pool. Acquire cũng có thể mở hay kiểm tra connection, vì vậy không suy ra pool đã đầy chỉ từ nhãn acquire.

| Kết quả | Trách nhiệm của ExecTx |
|---|---|
| Acquire lỗi | Trả lỗi trước khi có connection, không gọi Begin |
| Conn.Begin lỗi | [Release](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/conn.go#L17-L38) một lần, không gọi callback hay Rollback |
| Callback lỗi hoặc panic | Defer chạy theo thứ tự ngược, rollback trước khi Release |
| Đã gọi Commit | Rollback hoãn gặp ErrTxClosed, sau đó Release |

Thay đổi áp dụng cho mọi caller của ExecTx. Trước đây pgxpool.Tx phụ trách Release. Nay ExecTx tự trả connection, không thêm lần lấy connection, deadline hay retry. Không đổi HTTP, SQLC, mức log, quyền truy cập hoặc router.

**Runtime tại LOG-04.04.10, trước khi thêm [AcquireTracer](#log-04-04-11).** HTTP/1.1 loopback và PostgreSQL 17.12 tạm, pool tối đa một connection, hai đường Settings, ba cấu hình gồm tắt db/router/access, bật cả ba với db ERROR và bật cả ba với db DEBUG. Mỗi lượt 24 request. Số dòng DB dưới đây tính cho một Request ID, gồm cả hai truy vấn session.

| Ca, 6 lần mỗi lượt | Kết quả quan sát | DB DEBUG | DB ERROR | HTTP |
|---|---|---:|---:|---:|
| Bình thường | 1 callback, 1 commit | 14 | 0 | 200 |
| Giữ connection ngay trước ExecTx trong 80 ms | Acquire hết hạn, không có begin | 2 | 0 | 500 |
| Lấy được connection, hết hạn ở TraceQueryStart | begin deadline ở WARN | 3 | 0 | 500 |
| PostgreSQL từ chối BEGIN | begin failed ở ERROR, SQLSTATE 25P02 | 3 | 1 | 500 |

Bài thử giữ connection đến khi context 80 ms hết hạn và dùng AcquireTracer riêng để kiểm tra. Ca timeout thứ hai chờ context hết hạn trong tracer trước khi pgx gửi lệnh. Ca từ chối dùng pgconn tạo transaction lỗi do phép chia cho 0 sau khi lấy connection và trước lệnh BEGIN thật của pgx. Đây là lỗi chủ động tạo trong test. Không có bằng chứng pool bình thường cấp connection đang ở trạng thái lỗi.

24 cặp trước và sau giữ nguyên status, kích thước body và chuỗi query. 18 lỗi mỗi lượt trả JSON internal_error 28 byte gồm LF, không chạy callback, không gửi COMMIT hay ROLLBACK từ ExecTx. Sau sửa, cả 18 có đúng một ERROR mặc định theo ID, phân biệt PostgreSQL pool acquire failed và PostgreSQL BEGIN failed. Pool dùng lại PID trong 6 ca chờ, cấp PID mới trong 12 ca lỗi sau khi lấy connection. Kiểm tra bằng lần lấy connection kế tiếp vì hủy connection hỏng có thể chạy bất đồng bộ.

**Chạy lại.** Sau sqlc generate, đặt BESCOM_TEST_POSTGRES_URL trỏ tới PostgreSQL thử nghiệm riêng và chạy `go test -race -count=20 -run 'TestBeginError|TestWorkspaceBeginPostgres|TestExecTxPanicReleasesPostgres' . ./db/sqlc`. [Test tích hợp](../../workspace_begin_postgres_test.go) giữ ba lỗi trên đường chính với DB logger tắt và kiểm tra cleanup khi panic bằng bảng tạm trong session. [Unit test](../../db/sqlc/exec_tx_test.go) kiểm tra nhãn và lỗi gốc. Ma trận HTTP đầy đủ và phép đo AcquireTracer dùng overlay tạm. Đối chiếu Gitea qua source.

<a id="log-04-04-09"></a>
### LOG-04.04.09 · Transaction Commit Error · 20/12/2026

**Vấn đề.** Cả [handler chính](../../workspace.go#L135-L151) và [đường song song](../../workspace_settings_parallel.go#L35-L56) đã có kết quả Settings trước khi [sessionTx](../../session.go#L147-L168) trả về. Chỉ được trả 200 sau khi Commit thành công. Trên [dev a1ce19cb](https://github.com/datvtph41107/bescom/blob/a1ce19cb484de64eb55bbd01b2aa801e59be7532/database_logging.go#L41-L71), khi PostgreSQL trả tag ROLLBACK cho COMMIT, tracer ghi DEBUG completed, lọc mất ở ERROR. Khi mất phản hồi, tracer ghi failed. Cả hai lỗi về authFailure đều có cause="unknown".

**Đối chiếu từng nơi nhận kết quả.**

1. [Gitea WithTx và txWithNoCheck](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/context.go#L141-L176) chỉ gọi Commit ở nhánh tạo transaction mới sau khi callback thành công. [XORM Session.Commit](https://gitea.com/xorm/xorm/src/commit/16a18cefa1fb1fa500f592db6b12a7dd87b9ee09/session_tx.go#L42-L54) cập nhật trạng thái session rồi trả lỗi từ driver trước khi chạy xử lý sau commit. [PR #35428](https://github.com/go-gitea/gitea/commit/e35e724e42c98172d9eee679b0cb931f1a6af833) chuyển nhiều caller sang WithTx và WithTx2.
2. [pgx Conn.Exec](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/conn.go#L478-L497) gọi TraceQueryEnd với CommandTag và Err. Sau đó [dbTx.Commit](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/tx.go#L218-L250) đánh dấu tx đã đóng. Khi Exec trả lỗi, Commit trả lỗi đó. Khi Exec không lỗi nhưng tag là ROLLBACK, Commit trả pgx.ErrTxCommitRollback. [pgxpool.Tx](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/tx.go#L25-L44) trả connection về pool khi dùng Pool.Begin. Từ [LOG-04.04.10](#log-04-04-10), ExecTx dùng Conn.Begin và tự gọi Release. Rollback hoãn sau Commit gặp ErrTxClosed, không gửi lệnh thứ hai.
3. [ExecTx](../../db/sqlc/exec_tx.go#L15-L70) bọc lỗi từ Commit bằng *db.CommitError. Dùng errors.Is và errors.As để tra nguyên nhân, kể cả khi có thêm lớp bọc. [authFailure](../../user.go#L87-L95) ghi một ERROR mặc định với [nguyên nhân đã lọc](../../database.go#L89-L155). [Tracer](../../database_logging.go#L43-L61) bổ sung thời lượng khi bật. Không ghi thêm ERROR từ ExecTx cho cùng lỗi, không tự thử lại và không đổi response. Phạm vi áp dụng là mọi caller của ExecTx.

**Runtime trên PostgreSQL 17.12 tạm.** Dùng HTTP/1.1 loopback, hai đường Settings, mỗi đường bốn ca ở ba cấu hình gồm tắt db/router/access, bật cả ba với db ERROR và bật cả ba với db DEBUG. Mỗi request có pool tối đa một connection. Ngay trước COMMIT, bài thử lấy pg_current_xact_id(). Để tạo transaction lỗi, bài thử cố ý bỏ qua lỗi chia cho 0 (22012) qua pgconn và kiểm tra TxStatus E. Để làm mất phản hồi, lớp bọc net.Conn trong test đóng socket khi nhận byte đầu tiên và trả lỗi đọc trước khi pgx nhận được tag. Dùng pg_xact_status() sau request để kiểm tra kết quả thực tế. Chỉ bài thử tra XID.

| Ca, mỗi ca 6 request | Tag pgx nhận | PostgreSQL | Tracer sau sửa ở DEBUG | HTTP |
|---|---|---|---|---:|
| Thành công | COMMIT | committed | DEBUG completed | 200 |
| Transaction lỗi | ROLLBACK | aborted | ERROR rolled_back | 500 |
| Mất phản hồi sau commit | Trống | committed | ERROR unknown | 500 |
| Mất phản hồi sau rollback | Trống | aborted | ERROR unknown | 500 |

24 cặp trước và sau giữ nguyên status và độ dài body. Cả 18 lỗi mỗi lượt trả đúng JSON internal_error 28 byte gồm LF. Sau sửa, mỗi lỗi có một dòng mặc định cùng Request ID, ghi PostgreSQL commit rolled back hoặc PostgreSQL commit outcome unknown. Khi mất phản hồi, 12/12 truy vấn kiểm tra dùng PID khác. Mỗi request chỉ có một lần COMMIT. EndEvent completed 500 mô tả việc trả đủ response. Người vận hành không thể suy ra transaction đã hủy chỉ từ HTTP 500. Settings là thao tác đọc, chưa thử lặp thao tác ghi.

**Kiểm tra lại.** Chạy sqlc generate, đặt BESCOM_TEST_POSTGRES_URL tới PostgreSQL thử nghiệm riêng có pg_xact_status, chạy `go test -race -count=20 -run 'TestCommit|TestWorkspaceCommitPostgres|TestDatabaseLoggerCommitResult' . ./db/sqlc`. [Test chính](../../workspace_commit_postgres_test.go) giữ bốn ca trên router chính khi không có DB logger. [Unit test](../../database_logging_test.go) kiểm tra lọc ERROR, tag, lỗi transport và [SQLSTATE 08007, 40003](https://github.com/postgres/postgres/blob/REL_17_12/src/backend/utils/errcodes.txt) có kết quả chưa xác định. [Test CommitError](../../db/sqlc/exec_tx_test.go) giữ nguyên nguyên nhân khi truy bằng errors.Is và errors.As. Ma trận hai đường dùng overlay tạm. Không chạy Gitea trong thử nghiệm này.

<a id="log-04-04-08"></a>
### LOG-04.04.08 · Transaction Rollback Error · 20/12/2026

**Vấn đề vận hành.** [GetWorkspaceView](../../workspace.go#L374-L386) lỗi trong transaction. Nếu mất connection ngay sau đó, người vận hành cần biết cả lỗi đọc Settings và lỗi dọn transaction thuộc request nào. Trên [dev 51bc4e3e](https://github.com/datvtph41107/bescom/blob/51bc4e3e53bfdd5ee55323825c635f05b14de4b9/db/sqlc/exec_tx.go), dòng log.Print báo rollback thất bại thiếu cả level và Request ID. Tắt DB logger thì chỉ lỗi gốc có ID.

**Đối chiếu source.**

1. Gitea chuyển dần caller sang WithTx và WithTx2 trong [PR #35428](https://github.com/go-gitea/gitea/commit/e35e724e42c98172d9eee679b0cb931f1a6af833). [WithTx](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/context.go#L141-L176) đóng session dùng lại ngay khi callback lỗi. Khi tạo session mới, txWithNoCheck hoãn Close và chỉ Commit khi callback thành công. [XORM 1.4.3](https://gitea.com/xorm/xorm/src/commit/16a18cefa1fb1fa500f592db6b12a7dd87b9ee09/session.go#L146-L173) có thể trả lỗi Rollback từ Close. Hai nhánh trên không dùng kết quả Close để thay lỗi callback.
2. [pgx 5.13.0](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/tx.go#L218-L261) phân biệt transaction đã đóng với connection đã đóng. Sau Commit, Rollback trả ErrTxClosed trước khi gửi SQL. Khi transaction còn mở, pgx thử gửi rollback. Nếu lệnh lỗi, pgx đánh dấu transaction đã đóng và gọi conn.die(). [pgxpool.Tx](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/tx.go#L25-L44) tự gọi [Release](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/pgxpool/conn.go#L19-L38), loại connection hỏng.
3. BESCOM đặt [rollbackTx](../../db/sqlc/exec_tx.go#L15-L47) ngay sau Begin thành công bằng defer. Giữ context.WithoutCancel và giới hạn riêng 5 giây. Thành công hoặc errors.Is(err, pgx.ErrTxClosed) thì im lặng. Lỗi khác ghi một ERROR mặc định chứa kiểu Go và [ID do ingress cấp](../../modules/reqctx/request_id.go), dùng dấu trừ khi thiếu ID. Không ghi nội dung lỗi thô, SQL hay tham số. Giữ nguyên nguyên nhân lỗi của callback hoặc Commit, không retry. Từ [LOG-04.04.10](#log-04-04-10), ExecTx gọi Release sau rollbackTx.

**Runtime trước và sau.** Mỗi lượt dùng HTTP/1.1 loopback, hai đường Settings, PostgreSQL 17.12 tạm, pool tối đa một connection. Ba cấu hình gồm tắt db/router/access, bật cả ba với db ERROR và bật cả ba với db DEBUG. Đổi tên cột logo_color trên bảng tạm để buộc GetWorkspaceView trả SQLSTATE 42703. Riêng ca cuối, tracer thử nghiệm đóng đúng pgx.Conn trong TraceQueryEnd sau lỗi query và trước rollback. Số ERROR mặc định dưới đây tính cho một request sau sửa.

| Tình huống | Kết quả transaction quan sát qua pgx | HTTP | ERROR mặc định |
|---|---|---|---:|
| Settings hợp lệ | Commit thành công, không gửi rollback | 200 | 0 |
| Workspace vắng | Rollback thành công | 404 | 0 |
| Lỗi query | Rollback thành công | 500 | 1 |
| Lỗi query rồi đóng connection | Rollback trả lỗi conn closed | 500 | 2 |

24 cặp request giữ status và kích thước body. Cả 12 response 500 mỗi lượt trả đúng JSON internal_error 28 byte kể cả LF. Sau sửa, 6/6 lỗi rollback có cùng ID với lỗi gốc. SELECT pg_backend_pid() tiếp theo thành công với PID khác cả 6 lần. Đây là bằng chứng pool dùng được sau lỗi, không chứng minh server đã nhận lệnh rollback. Kiểu quan sát được là *pgconn.connLockError, chi tiết nội bộ có thể đổi theo phiên bản.

**Thông tin lặp.** Khi bật db ERROR, [tracer](../../database_logging.go) ghi GetWorkspaceView failed và rollback failed kèm thời lượng. Logger mặc định lặp kết quả rollback nhưng thêm kiểu lỗi, giữ chẩn đoán khi tắt tracer. [authFailure](../../user.go#L87-L95) giữ operation workspace_settings_read và SQLSTATE gốc. Dòng rollback có thể xuất hiện trước authFailure vì defer chạy trước khi ExecTx trả về. [EndEvent](../../modules/web/routing/logger.go) báo completed 500 vì đã ghi trọn response. Đếm request theo ID, không cộng số dòng ERROR.

**Kiểm tra lại.** Chạy sqlc generate, đặt BESCOM_TEST_POSTGRES_URL tới PostgreSQL dùng riêng, chạy `go test -race -count=20 -run 'TestRollbackTx|TestWorkspaceRollbackFailurePostgres|TestWorkspaceDatabaseLoggerPostgres|TestWorkspaceDatabaseErrorOwnership|TestDatabaseLogger|TestWorkspaceRequestManager100' . ./db/sqlc`. [Unit test](../../db/sqlc/exec_tx_test.go) gồm hủy context cha, thiếu ID, lỗi đã bọc và lọc dữ liệu. [Test PostgreSQL](../../database_logging_postgres_test.go) giữ ca đóng connection trên đường chính. Ma trận HTTP đầy đủ dùng overlay tạm.

<a id="log-04-04-07"></a>
### LOG-04.04.07 · Database Error Logging Ownership · 20/12/2026

**Vấn đề.** Khi [logger.db.MODE](../../conf/app.ini) trống, người vận hành vẫn cần biết thao tác nào trả 500 và vì sao. Trên dev ca8a4f95, [authFailure](https://github.com/datvtph41107/bescom/blob/ca8a4f95aa7cc9b205fd6810e3ce63679b6bda08/user.go#L87-L90) ghi qua log.Printf. Đường chính đánh mất nhãn workspace_settings_read khi [chuyển lỗi](https://github.com/datvtph41107/bescom/blob/ca8a4f95aa7cc9b205fd6810e3ce63679b6bda08/workspace.go#L18-L24). Đường song song đã có nhãn đó. Cả hai trả cùng HTTP 500 và body.status internal_error.

**Gitea fab4e500.** [PR #27545](https://github.com/go-gitea/gitea/commit/b748d62b461f9f23823f8772bc708b44b15a23a7) thêm cảnh báo SQL chậm. Đọc riêng từng nơi nhận lỗi.

1. [ListBranches](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/repo/branch.go#L318-L348) chuyển lỗi db.Count hoặc db.Find cho APIErrorInternal. [apiErrorAuto và apiError](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go#L90-L121) ánh xạ lỗi công khai, ghi 500 qua ErrorWithSkip và chọn thông báo cho client. BESCOM giữ mã lỗi ổn định, không chuyển err.Error() gốc vào log.
2. [Engine](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_init.go#L58-L74) gắn [XORMLogBridge](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/log.go#L21-L53) với logger xorm. [EngineHook](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_hook.go#L32-L51) cảnh báo theo thời gian, có SQL và đối số. BESCOM chỉ lấy [tên lệnh cố định](../../db/sqlc/query_name.go).
3. [logPrinter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L67-L103) xét panic, status và metadata handler. Không suy ra câu SQL hoặc nguyên nhân từ 500.

**Quyết định trên BESCOM.**

| Nơi ghi | Dữ liệu riêng | Khi tắt DB logger |
|---|---|---|
| [authFailure](../../user.go#L87-L95), tầng ứng dụng | Một ERROR mặc định kèm operation, nguyên nhân an toàn và ID. [writeRequestError](../../http.go#L61-L70) vẫn trả lỗi nghiệp vụ đã phân loại trước bước này. | Giữ |
| [pgx tracer](../../database_logging.go#L21-L172), tầng nền tảng | Tên statement, kết quả, thời lượng. Ở DEBUG còn có begin, commit hoặc rollback. | [Không tạo tracer](../../modules/setting/log.go#L139-L158) |
| [EndEvent](../../modules/web/routing/logger.go#L63-L95) | HTTP status, route, thời lượng, byte, abort và lỗi ghi. Khi trả trọn JSON 500, ERROR completed. | Phụ thuộc router |
| [Access](../../ingress.go#L72-L77) | Một bản ghi truy cập độc lập, lặp một số trường với router. | Phụ thuộc access |

[Handler chính](../../workspace.go#L355-L364) truyền nhãn cố định qua [workspaceRequest và workspaceTransaction](../../workspace.go#L115-L151) tới [writeWorkspaceError](../../workspace.go#L18-L24), cùng nhãn với [đường song song](../../workspace_settings_parallel.go#L45-L56). Các caller dùng chung workspaceRequest cũng giữ nhãn của mình. Lỗi trước dispatch giữ nhãn resolve browser session. Caller trong log là nơi gọi authFailure, ví dụ writeRequestError. [Bộ lọc](../../database.go#L78-L155) chỉ dùng deadline, canceled, connection refused hoặc SQLSTATE gồm năm chữ số hay chữ cái ASCII viết hoa. Không ghi SQL, tham số, lỗi thô hay thông tin kết nối. authFailure còn được gọi khi tạo token hoặc hash thất bại nên dùng unknown khi chưa xác định, không quy mọi lỗi cho PostgreSQL. Giữ chẩn đoán dự phòng của databaseError cho các caller riêng của DB.

**Runtime trước và sau.** Overlay HTTP/1.1 loopback với PostgreSQL 17.12 tạm và pool một connection. Mỗi cấu hình chạy hai đường Settings và sáu ca trên mỗi đường. Kiểm tra 200, sai selector 401, workspace vắng 404, giữ connection tới hết hạn 80 ms, đổi tên cột logo_color trên bảng tạm và đổi tên cột context_hash trên view tạm. Hai lỗi cột có SQLSTATE 42703, một lỗi trong transaction và một lỗi khi tra session. Dưới đây là số dòng cho một lỗi GetWorkspaceView sau sửa.

| Cấu hình | Default | DB | Router | Access |
|---|---:|---:|---:|---:|
| Tắt cả ba kênh tùy chọn | 1 | 0 | 0 | 0 |
| Chỉ bật router | 1 | 0 | 1 | 0 |
| Chỉ bật db WARN | 1 | 1 | 0 | 0 |
| Bật đủ, db ERROR | 1 | 1 | 1 | 1 |
| Bật đủ, db DEBUG | 1 | 13 | 1 | 1 |

Trong 60 cặp request, status và độ dài body giữ nguyên. Cả 30 lỗi 500 mỗi lượt đều trả đúng JSON 28 byte. Mỗi lỗi chuyển từ một dòng standard log sang một ERROR mặc định. 200, 401, 404 không tạo ERROR ứng dụng. Ở DEBUG, lỗi GetWorkspaceView có một dòng query failed và một rollback thành công trong 13 dòng DB. Trường hợp chờ pool hết hạn không có dòng pgx cùng ID vì chưa bắt đầu query. Vì vậy không bỏ log ứng dụng khi bật db, không khử trùng theo ID và không cộng số ERROR các kênh để đếm request. Khi tắt db, tên query và thời lượng từng statement không có trong log. Thứ tự dòng giữa các writer có thể khác nhau.

**Kiểm tra lại.** [Test hồi quy](../../workspace_database_error_test.go) dùng store giả lập, bao gồm lỗi commit, deadline, SQLSTATE sai định dạng và lỗi ngoài DB. [Test tích hợp](../../database_logging_postgres_test.go) cần PostgreSQL dùng riêng. Ma trận 60 request dùng overlay tạm riêng. Chạy `go test -race -count=20 -run 'TestWorkspaceDatabaseErrorOwnership|TestAuthFailureRedaction|TestWorkspaceSettingsContract|TestWorkspaceSettingsVisibility|TestWorkspaceContentWithoutGrant|TestWorkspaceEndEvent|TestDatabaseLog|TestWorkspaceDatabaseLoggerPostgres' .`.

<a id="log-04-04-06"></a>
### LOG-04.04.06 · Nơi ghi lỗi JSON · 20/12/2026

**Vấn đề.** Người vận hành tắt router cần tìm được lỗi trả JSON bằng X-Request-ID của server. Trên dev 7849d3c6, [authJSON](https://github.com/datvtph41107/bescom/blob/7849d3c65aede4430a538ac78a4c97437ca9c0ed/http.go#L30-L43) ghi lỗi Write bằng log.Printf, có ID nhưng đi ngoài logger mặc định. [Base.JSON](https://github.com/datvtph41107/bescom/blob/7849d3c65aede4430a538ac78a4c97437ca9c0ed/services/context/base.go#L74-L108) ghi ERROR kèm caller và loại lỗi nhưng thiếu ID khi ghi body thường. Cả hai đã có ID khi encode lỗi hoặc khi ghi JSON lỗi dự phòng.

**Gitea fab4e500.** [PR #17308](https://github.com/go-gitea/gitea/commit/5bf8d5445e3e3ec6b2be156654dcb233d78a570e) bổ sung tên hàm, file và dòng cho router. Truy vết lỗi render vẫn có đường riêng.

1. [Base.JSON](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/base.go#L97-L103) nhận lỗi từ MarshalWriteRelaxed và gọi log.Error. [Error và Log](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_global.go#L20-L51) chọn ERROR rồi gửi sang GetLogger(DEFAULT).
2. [initManagedLoggers và initLoggerByName](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/log.go#L191-L226) khởi tạo default, access, router và xorm riêng. MODE rỗng bỏ qua logger tương ứng. Gitea còn chuyển standard log sang default ở INFO. BESCOM giữ nguyên đích standard log cho các caller ngoài JSON.
3. [IsRouteLogEnabled](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/log.go#L268-L270) kiểm tra [IsEnabled](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L174-L178). [NewRequestInfoHandler](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/requestinfo.go#L17-L42) chỉ tạo manager và phát sự kiện nếu bật router. Việc tắt router không chặn log.Error của Base.JSON.

**Quyết định cho tầng nền tảng.** [authJSON](../../http.go#L29-L42), [Base.JSON và WriteJSONEncodingError](../../services/context/base.go#L74-L108) gọi [LogJSONWriteError](../../services/context/base.go#L110-L114) đúng một lần khi Write trả lỗi. [ErrorWithSkip](../../modules/log/logger_global.go#L67-L93) dùng logger mặc định. Bỏ qua một hàm JSON với body thường, hai hàm với body dự phòng và thêm một frame của helper để [runtime.Caller](../../modules/log/logger_impl.go#L208-L225) trỏ tới workspaceTransaction hoặc getWorkspaceSettingsAPI. Chỉ ghi loại lỗi và ID từ header response của [ingress](../../ingress.go#L46-L53). Không ghi giá trị lỗi, cookie, URL hoặc JSON. Không đổi status, body, transaction hay cấu hình mặc định.

| Quan sát | Nơi chịu trách nhiệm | Khi tắt router |
|---|---|---|
| Marshal thất bại | WriteJSONEncodingError ghi một ERROR | Vẫn có |
| Write trả lỗi | LogJSONWriteError ghi một ERROR | Vẫn có |
| Ghi JSON dự phòng cũng thất bại | Một lỗi encode và một lỗi ghi khác nhau, cùng ID | Giữ cả hai |
| Kết thúc request | EndEvent ghi status, action, thời lượng, byte và write_failed khi có | Không có |
| Bản ghi truy cập | Access lặp một số trường của router, hữu ích khi cần thống kê riêng | Phụ thuộc logger.access.MODE |

Không có bằng chứng một lỗi JSON bị ghi hai lần vào logger mặc định. Cờ write_failed trên router lặp tín hiệu lỗi ghi, nhưng không chứa loại lỗi. Lọc bỏ dòng mặc định khi bật router sẽ mất chi tiết, đặc biệt khi router chỉ nhận ERROR và lọc WARN failed 200. Không thêm cơ chế khử trùng lặp theo ID.

**Đo trước và sau.** Overlay tạm, HTTP/1.1 loopback và PostgreSQL 17.12 tạm. Dùng bản sao [app.ini](../../conf/app.ini), [LoadLogConfig](../../modules/setting/log.go#L68-L78) và [startHTTPLoggers](../../main.go#L34-L56), logger mặc định ở ERROR. Mỗi cấu hình có tám GET, kết hợp hai đường Settings, hạn grant năm 9999 hoặc 10000 và writer bình thường hoặc trả lỗi sau 7 byte. Mỗi đường có bốn ca lần lượt tạo 0, 1, 1 và 2 chẩn đoán. Cấu hình tắt phải ghi rõ `logger.router.MODE =`, bỏ hẳn key sẽ dùng MODE chung.

| Cấu hình | Default trước → sau | Standard trước → sau | Router sau | Access sau |
|---|---|---|---|---|
| Tắt router, access và db | 7 → 8 | 1 → 0 | 0 | 0 |
| Chỉ bật thêm access | 7 → 8 | 1 → 0 | 0 | 8 |
| Router DEBUG | 7 → 8 | 1 → 0 | 8 | 0 |
| Router ERROR | 7 → 8 | 1 → 0 | 4 | 0 |
| Router DEBUG, access và db DEBUG | 7 → 8 | 1 → 0 | 8 | 8 |

Đã so 40 cặp status và độ dài body, không thay đổi. Trước sửa mỗi nhóm có một lỗi ghi của Base.JSON thiếu ID. Sau sửa mọi dòng chẩn đoán khớp ID, caller và số lỗi từng loại. Khi bật db, cả tám ID đều có commit thành công. Thứ tự giữa các writer bất đồng bộ không được bảo đảm. [Test hồi quy](../../workspace_json_logging_test.go) dùng store giả lập và đích log riêng, kiểm tra sau khi drain. Chạy `go test -race -count=20 -run 'TestWorkspaceJSONLoggingOwnership|TestWorkspaceJSONEncodingError|TestWorkspacePartialWrite|TestWorkspaceClientDisconnect|TestAccessHTTP|TestAuthJSONEncodingAfterCommit' .`.

**Ngắt TCP thật sau sửa.** Tắt router, access và db. Dùng JSON lớn qua PostgreSQL tạm, đặt SetLinger(0) trên client rồi đóng trước khi writer máy chủ ghi vào socket. Cả hai đường đều gặp broken pipe, mỗi đường ghi đúng một ERROR với loại *net.OpError, caller và ID. Không đưa địa chỉ socket vào log ứng dụng. [Giới hạn bộ đệm](#log-04-04-04) vẫn áp dụng nếu Write chưa báo lỗi.

<a id="log-04-04-05"></a>
### LOG-04.04.05 · JSON Encoding Error · 20/12/2026

**Vấn đề.** Trên dev 4a49667c, [workspaceTransaction](../../workspace.go#L135-L151) đã ra khỏi sessionTx khi [authJSON](https://github.com/datvtph41107/bescom/blob/4a49667c218c21cfae8bc1b0aef0ebe5d981b3e3/http.go#L28-L35) chọn 200 rồi gọi Encode. [Encoder.Encode của Go](https://github.com/golang/go/blob/go1.27.1/src/encoding/json/stream.go#L216-L249) có thể trả lỗi ở bước marshal trước khi chạm vào writer. Khi đó log cũ báo lỗi ghi, response 200 rỗng và EndEvent ghi INFO completed. [Base.JSON cũ](https://github.com/datvtph41107/bescom/blob/4a49667c218c21cfae8bc1b0aef0ebe5d981b3e3/services/context/base.go#L74-L92) marshal trước nên trả 500, nhưng http.Error tạo văn bản. [Frontend](../../app/src/core/http/error.ts#L8-L23) cần mã ổn định trong body.status.

**Đối chiếu Gitea fab4e500.** [PR #35392](https://github.com/go-gitea/gitea/commit/151ef80e28fce55a2b56b13427d42f17114c304f) đưa JSON v2 vào Gitea.

1. [Base.JSON](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/base.go#L97-L103) đặt Content-Type và gọi WriteHeader trước khi render. [Response.WriteHeader](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/response.go#L59-L71) đã chuyển status cho writer bên dưới.
2. [MarshalWriteRelaxed](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/json/json.go#L39-L43) chuyển cho DefaultJSONHandler. [JSONv2](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/json/jsonv2.go#L25-L61) cho phép thay UTF-8 lỗi và gọi jsonv2.MarshalWrite trực tiếp trên writer. Lỗi time.Time hoặc JSON thiếu dữ liệu vẫn có thể xảy ra.
3. Base.JSON log lỗi render rồi return. [logPrinter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L69-L103) không nhận lỗi encode qua WrittenStatus. Thử riêng method Base.JSON, Response và modules/json đã đối chiếu source, dùng Base tối giản, log thay thế, Go 1.27.1 với GOEXPERIMENT=jsonv2. Với hạn năm 10000 trên dữ liệu nhỏ, status 200 và không gọi Write. Mở rộng tên lên 65536 byte, writer đã nhận 65560 byte trước lỗi, JSON thiếu phần cuối. Không chạy cả ứng dụng Gitea.

**Dữ liệu và giới hạn.** [readWorkspaceSettings](../../workspace.go#L374-L397) dùng json.RawMessage từ [GetWorkspaceView](../../db/query/workspace/workspaces.sql#L69-L79) và time.Time từ [GetActiveWorkspaceGrantDeadline](../../db/query/workspace/workspace_session_grants.sql#L40-L70). Một view hỏng được giả lập trong store, vì truy vấn thật tạo jsonb. Với PostgreSQL 17.12 tạm, chèn trực tiếp hạn grant năm 9999 rồi 10000 vào bảng tạm. Cả hai đọc được qua pgx và sqlc. [time.Time.MarshalJSON](https://github.com/golang/go/blob/go1.27.1/src/time/time.go#L1591-L1601) yêu cầu [năm bốn chữ số](https://github.com/golang/go/blob/go1.27.1/src/time/format_rfc3339.go#L66-L73). Đây là phép thử biên có chủ đích. [IssueWorkspaceGrant](../../db/query/workspace/workspace_session_grants.sql#L1-L19) giới hạn hạn dùng theo phiên và 12 giờ từ lúc xác thực.

| HTTP/1.1, PostgreSQL tạm | Trước | Sau |
|---|---|---|
| Năm 9999, đường chính / song song | 200 JSON, 186 / 185 byte | 200 JSON, 186 / 185 byte |
| Năm 10000, đường chính | 200, không gọi Write, INFO completed | 500 JSON, Write một lần 28 byte, ERROR completed |
| Năm 10000, đường song song | 500 text/plain, 22 byte, ERROR completed | 500 JSON, Write một lần 28 byte, ERROR completed |

**Quyết định.** Tầng nền tảng chịu trách nhiệm tạo một response hoàn chỉnh. [authJSON](../../http.go#L29-L42) và [Base.JSON](../../services/context/base.go#L74-L91) marshal trước khi chọn status. Giữ newline của authJSON và charset của Base.JSON khi thành công. Các caller dùng chung hai hàm này đều nhận cách xử lý mới. Marshal tạo bản sao trong bộ nhớ, phù hợp response JSON đơn, chưa đo chi phí với payload lớn.

- [WriteJSONEncodingError](../../services/context/base.go#L93-L108) ghi loại lỗi và Request ID, không log giá trị hoặc nội dung lỗi. Nếu wrapper đã ghi status cuối thì dừng. Nếu còn có thể trả lỗi, xóa Content-Length cũ, đặt no-store, ghi 500 và JSON cố định `{"status":"internal_error"}` kèm newline. Không gọi lại encoder.
- Trong từng request thử nghiệm, commit đã thành công. Cùng ID nối SQL, log encode, access và router. Log encode cho biết nguyên nhân. [EndEvent](../../modules/web/routing/logger.go#L63-L95) ghi ERROR completed vì body lỗi đã ghi trọn. Khi giả lập chỉ ghi được 7/28 byte, EndEvent chuyển ERROR failed với write_failed=true. Không retry, đổi transaction hoặc thêm cờ encode vào writer.

**Kiểm chứng lại.** [Test HTTP](../../workspace_settings_parallel_test.go) có bốn ca lỗi encode thất bại trước khi sửa, đạt sau sửa. [Test log](../../workspace_json_encoding_test.go) kiểm tra hai đường, ID, lỗi ghi body dự phòng và response đã commit. Chạy `go test -race -count=20 -run 'TestWorkspaceJSONEncodingError|TestAuthJSONEncodingAfterCommit|TestWorkspaceSettingsContract|TestWorkspacePartialWrite|TestWorkspaceEndEvent|TestAPIError' . ./services/context`. Phép đo PostgreSQL và Gitea dùng chương trình thử tạm riêng.

<a id="log-04-04-04"></a>
### LOG-04.04.04 · Response Write Error · 20/12/2026

**Vấn đề.** Trên dev 1205d785, GET Workspace Settings có thể trả JSON dở dang. [workspaceTransaction](../../workspace.go#L135-L151) đã ra khỏi sessionTx trước khi [authJSON cũ](https://github.com/datvtph41107/bescom/blob/1205d785b5eebc0cc2eca72237a053a1cdcd33fc/http.go#L28-L35) chọn status và gọi Encode. Encoder trả lỗi, handler ghi log rồi return bình thường. Người vận hành lại thấy INFO completed 200. Tầng nền tảng cần phản ánh lỗi ghi đã quan sát trong EndEvent, giữ quyết định transaction của tầng nghiệp vụ.

**Đối chiếu Gitea fab4e500 theo đường gọi.** [PR #33346](https://github.com/go-gitea/gitea/commit/6fe4d1c038dd699269cfbeb1ef435288e2ddf457) bỏ Status trùng với WrittenStatus. Giá trị này chỉ cho biết mã HTTP.

1. [Base.JSON](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/base.go#L97-L103) đặt header, gọi WriteHeader, chuyển writer cho [MarshalWriteRelaxed](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/json/json.go#L39-L43) và log nếu render lỗi. [JSONv2](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/json/jsonv2.go#L59-L61) chuyển tiếp lỗi từ MarshalWrite.
2. [Response.WriteHeader và Write](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/response.go#L35-L71) chạy callback trước lần ghi đầu tiên. Write cộng n kể cả khi lỗi rồi trả n, err cho caller. Chỉ khi thành công và status còn 0 mới gán 200 ngầm. Với JSON đã ghi header, status giữ nguyên. [Flush](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/response.go#L81-L91) gọi http.Flusher, không trả error.
3. [Manager](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger_manager.go#L69-L90) bắt panic khi kết thúc. [logPrinter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L69-L103) đọc panicError và WrittenStatus. Lỗi đã trả cho caller không tới printer. Với handler Settings đã biết và level mặc định, router Gitea vẫn ghi INFO completed.

**Ownership trong BESCOM.**

- [Response.Write](../../services/context/response.go#L49-L62) chuyển tiếp n và lỗi gốc. Nếu writer trả thiếu byte kèm nil trái [hợp đồng io.Writer](https://pkg.go.dev/io#Writer), trả io.ErrShortWrite để [Encoder.Encode](https://github.com/golang/go/blob/go1.27.1/src/encoding/json/stream.go#L245-L249) thấy lỗi. Cộng đúng n. [FlushError](../../services/context/response.go#L64-L84) nhận lỗi khi có flush qua ResponseController. ErrNotSupported chỉ phản ánh thiếu hỗ trợ flush. Cờ WriteFailed giữ nguyên sau lần lỗi đầu tiên, không lưu thông tin socket.
- authJSON trên router chính và [Base.JSON](../../services/context/base.go#L74-L91) trên đường song song xử lý lỗi tại nơi ghi. Không retry, ghi body thứ hai, đổi status đã chọn hay rollback transaction đã commit. Lỗi mã hóa trước Write được xử lý ở [LOG-04.04.05](#log-04-04-05).
- [Ingress](../../ingress.go#L72-L85) lấy cờ từ cùng Response khi kết thúc. Chỉ gửi bool cho [router](../../modules/web/routing/logger.go#L63-L95), không mở rộng interface, requestRecord hoặc detector. Lỗi ghi ưu tiên hơn slow_completed, cho WARN failed với write_failed=true, 5xx giữ ERROR. Aborted vẫn biểu thị panic thoát đến ingress. Giữ format access và log của caller khi router bị tắt. Cờ áp dụng chung cho response qua ingress.

**Kiểm chứng trước và sau.** HTTP/1.1 loopback Linux, Go 1.27.1. Overlay tạm dùng store giả lập, handler Settings thật, bọc bằng Response, manager và printer Gitea đã đối chiếu source, thay dịch vụ nền và đích log. Ca flush dùng trực tiếp writer Go dưới wrapper BESCOM để nhận error. Không chạy cả ứng dụng Gitea. Chặn ngay trước Write của net/http, client đóng TCP với SetLinger(0), đợi context bị hủy rồi tiếp tục ghi. JSON lớn dùng fixture phóng đại để vượt bộ đệm. Lặp sau sửa 10 lần với race detector.

| Tình huống | Quan sát tại writer | BESCOM trước | BESCOM sau |
|---|---|---|---|
| 200 bình thường | 139/139, nil | INFO completed | INFO completed |
| 200, giả lập partial write | 7/139, error, client đọc 7 byte | INFO completed | WARN failed |
| 200, writer vi phạm hợp đồng | 7/139, nil | INFO completed | WARN failed, caller nhận io.ErrShortWrite |
| 500, lỗi ghi JSON lỗi | 7/28, error | ERROR completed | ERROR failed |
| Reset TCP, JSON nhỏ | 139/139, nil | INFO completed | INFO completed |
| Reset TCP, ép flush trong test | 139/139, flush báo broken pipe | INFO completed | WARN failed |
| Reset TCP, JSON lớn | 3814/65671, broken pipe | INFO completed | WARN failed |

**Đối chứng PostgreSQL 17.12 tạm sau sửa.** Không bọc Gitea. Trong từng request, cùng request_id nối GetBoundBrowserSession, GetWorkspaceView, commit thành công, access và router. Partial write nhận 7/141 byte. Reset với JSON lớn nhận 3814/65670 và broken pipe. Cả hai giữ 200, aborted=false và ghi WARN failed. Reset với JSON nhỏ nhận 141/141, nil và INFO completed. Số byte phụ thuộc fixture và bộ đệm.

**Giới hạn.** [net/http.write](https://github.com/golang/go/blob/go1.27.1/src/net/http/server.go#L1659-L1692) có thể chỉ ghi vào bộ đệm. [finishRequest](https://github.com/golang/go/blob/go1.27.1/src/net/http/server.go#L1694-L1705) flush sau khi [ServeHTTP trả về](https://github.com/golang/go/blob/go1.27.1/src/net/http/server.go#L2137-L2144), lúc EndEvent đã phát. Không suy ra lỗi ghi từ context canceled, không ép flush trong ứng dụng. WrittenBytes không xác nhận số byte client nhận.

**Chạy lại.** [Test Settings](../../workspace_write_error_test.go) kiểm tra partial write trên cả hai đường, log không chứa lỗi thô và TCP reset sau Write trước flush. [Test wrapper](../../services/context/response_contract_test.go) kiểm tra short write, giữ lỗi và flush. [Test router](../../modules/web/routing/logger_test.go) kiểm tra ưu tiên mức log. Chạy `go test -race -count=20 -run 'TestWorkspacePartialWrite|TestWorkspaceClientDisconnect|TestResponseContract|TestResponseWriteFailure|TestRouterOutcome|TestWorkspaceEndEvent' . ./services/context ./modules/web/routing`.

<a id="log-04-04-03"></a>
### LOG-04.04.03 · EndEvent, HTTP 500 và panic · 20/12/2026

**Vấn đề.** Với GET Workspace Settings, [workspaceTransaction](../../workspace.go#L135-L151) có thể nhận lỗi đọc dữ liệu hoặc commit rồi trả JSON 500 qua [writeRequestError](../../http.go#L61-L70) và [authFailure](../../user.go#L87-L95). Handler trả về bình thường. Trên dev a29859a8, routerOutcome chỉ xét aborted, cảnh báo chậm và thời lượng. Khi đặt router ở ERROR, người vận hành mất dòng kết thúc của request 500. Tầng nền tảng cần giữ mã HTTP, trạng thái kết thúc và mức log riêng. Tầng nghiệp vụ vẫn quyết định response.

**Đọc source Gitea.** [PR #17308](https://github.com/go-gitea/gitea/commit/5bf8d5445e3e3ec6b2be156654dcb233d78a570e) đã phân biệt failed, completed và trường hợp thiếu handler. Đối chiếu bản fab4e500 theo thứ tự thực thi.

1. [handleRequestRecord](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger_manager.go#L69-L90) trả callback dùng với defer. Callback bắt panic còn truyền ra, gỡ record, phát EndEvent rồi chuyển tiếp panic.
2. Khi [middleware](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/common/middleware.go#L82-L86) đã bắt panic, [renderPanicErrorPage](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/common/errpage.go#L48-L67) dùng [UpdatePanicError](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/context.go#L82-L92) để lưu dấu cho logger bên ngoài.
3. [logPrinter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L43-L76) lấy metadata dưới khóa. Sau khi loại nhánh StillExecutingEvent, nếu có panic thì ghi WARN failed và return trước khi đọc status.
4. [Nhánh completed](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L78-L102) đọc WrittenStatus, lấy logLevel của record, mặc định INFO. Một route polling của runner có thể xuống TRACE khi status dưới 400. Thiếu FuncInfo thì chuyển ERROR. Với handler đã biết, 500 tự nó không đổi level.

**Quyết định của BESCOM.** [Ingress](../../ingress.go#L57-L99) sở hữu response và việc ngắt kết nối. [Recovery của luồng song song](../../routers/common/recovery.go#L12-L36) chỉ đánh dấu [RecoveredPanic](../../modules/web/routing/context.go#L96-L104) dưới khóa của [record](../../modules/web/routing/requestrecord.go). Không chuyển lỗi thô hay stack vào router log. [EndEvent](../../modules/web/routing/logger.go#L62-L90) giữ một dòng cuối. Action phản ánh đường thực thi. Mọi status 500–599 nâng level của dòng đó lên ERROR, kể cả khi đã cảnh báo chậm. Đây là lựa chọn riêng cho BESCOM. Thiếu FuncInfo có thể chỉ là session bị từ chối trước dispatch.

| Tình huống quan sát | Client | Router trước | Router sau |
|---|---|---|---|
| Thành công, session hết hiệu lực, sai Origin, thiếu workspace | 200, 401, 403, 404 | INFO completed | INFO completed |
| Hết hạn tra session, lỗi GetWorkspaceView, lỗi commit giả lập | 500 JSON | INFO completed | ERROR completed, aborted=false |
| Panic khi GetSessionUser trên router chính hoặc ErrAbortHandler | EOF trước header | WARN failed | WARN failed, status=0, aborted=true |
| Gây panic sau khi flush kết quả Settings trên HTTP/1.1 | 200 rồi unexpected EOF | WARN failed | WARN failed, status=200, aborted=true |
| Panic được middleware của luồng song song bắt trước khi ghi | 500 văn bản | INFO completed | ERROR failed, aborted=false |

Status 0 chỉ biểu diễn chưa ghi mã cuối. Status 200 đã gửi không bảo đảm client đọc hết body. Aborted cho biết ingress bắt được panic hoặc tín hiệu ngắt. Một lỗi Write được handler xử lý riêng không tự đặt cờ này. Khi request chậm kết thúc giữa hai lần quét, action vẫn là slow_completed. Nếu đã báo slow thì không phát cảnh báo chậm lần hai.

**Bằng chứng.** Dùng Go overlay tạm trước và sau thay đổi, HTTP loopback và store giả lập cho 11 tình huống. Bọc router chính bằng manager và printer Gitea đã đối chiếu SHA, thay dịch vụ nền và đích ghi log bằng bộ thử. Luồng song song được kiểm tra riêng. Không chạy toàn ứng dụng Gitea. Với PostgreSQL 17.12 tạm, tạo độ trễ GetBoundBrowserSession vượt timeout 2 giây và thử riêng bảng tạm thiếu cột logo_color. GetWorkspaceView lỗi SQLSTATE 42703, rollback thành công, access ghi 500 và router ghi ERROR completed cùng ID dù cấu hình router ở ERROR. JSON lỗi giữ nguyên 28 byte. Trước thay đổi ở cùng level, không có dòng router cho request này.

**Chạy lại.** [Test HTTP](../../workspace_end_event_test.go) dùng store giả lập và kiểm tra ID giữa router, access và response khi có header. [Test timeout](../../workspace_session_slow_test.go) kiểm tra cả cảnh báo trước khi trả 500. [Test phân loại](../../modules/web/routing/logger_test.go) kiểm tra các mốc và thứ tự ưu tiên. Chạy `go test -race -count=20 -run 'TestWorkspaceEndEvent|TestWorkspaceSlowBrowserSession|TestRouterOutcome' . ./modules/web/routing`.

<a id="log-04-04-02"></a>
### LOG-04.04.02 · StillExecutingEvent và LogPrinter · 20/12/2026

**Vấn đề.** Người vận hành thấy `slow route="unknown"` nhưng không biết HTTP đang đợi bước nào. [sessionTransport](../../session_transport.go#L132-L147) phải xác minh cookie và session trước khi gọi ServeMux. [Adapter Settings](../../router.go#L14-L20) chỉ công bố pattern và FuncInfo sau khi router chọn handler. Một request bị từ chối ở bước này có thể không bao giờ tới Settings. Tầng nền tảng ghi tên thao tác đang thực hiện. Quyết định xác thực, quyền và JSON của tầng nghiệp vụ giữ nguyên.

**Đối chiếu Gitea fab4e500**

| Phần source | Gitea | BESCOM |
|---|---|---|
| Đăng ký | [Event và logPrinterFunc](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger_manager.go#L16-L36) phân biệt ba thời điểm. [NewRequestInfoHandler](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/requestinfo.go#L18-L42) gắn printer vào manager. | [startHTTPLoggers](../../main.go#L35-L56) tạo một [LogPrinter](../../modules/web/routing/logger.go#L14-L43) cho router. Tên viết hoa để main gọi được. Ingress và detector dùng chung closure, mỗi lần truyền bản sao RequestLog. |
| StartEvent | [logPrinter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L23-L40) lọc TRACE và ghi method, RequestURI, RemoteAddr. | [Ingress](../../ingress.go#L100-L107) chỉ gửi method và ID do server tạo. Chưa có route hoặc handler. |
| StillExecutingEvent | [Đọc record và ghi cảnh báo](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L41-L66) dùng WARN cho slow, INFO cho long polling rồi return trước khi đọc status. [FuncInfo.String](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/funcinfo.go#L29-L35) nhận nil và trả unknown-handler. | [Detector](../../modules/web/routing/logger_manager.go#L99-L118) chụp metadata khi giành quyền cảnh báo dưới cùng khóa, nhả khóa rồi [gọi printer](../../ingress.go#L130-L132). [Cảnh báo](../../modules/web/routing/logger.go#L48-L61) có method, route mẫu nếu đã biết, elapsed, operation nếu đang chờ, ID và tên handler hoặc unknown-handler. Không đọc writer, raw URL, query, địa chỉ IP, header hay cookie. Settings chưa có long polling. |
| EndEvent | [Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L69-L103) xử lý panic, lấy status và nâng mức ERROR khi thiếu handler ở nhánh completed. | [Ingress](../../ingress.go#L57-L99) giữ ownership response và recovery. [Printer](../../modules/web/routing/logger.go#L62-L90) giữ quy tắc completed, slow_completed và failed. Thiếu handler là hợp lệ khi session bị từ chối. 401 giữ log bảo mật riêng. |

**Giới hạn của operation.** [lookupBrowserSession](../../session_transport.go#L183-L190) đặt [nhãn cố định dùng chung với pgx](../../db/sqlc/query_name.go#L3-L11) bằng [RecordOperation](../../modules/web/routing/context.go#L78-L94). Callback defer khôi phục nhãn trước khi kiểm tra kết quả và gọi tiếp. Nhãn xác định lời gọi store đang chờ, kể cả khi đang đợi lấy kết nối. Không đủ để kết luận PostgreSQL đang chạy SQL chậm. Router đo từ ingress, DB logger đo từng thao tác. Có thể tắt DB logger mà vẫn thấy tên lời gọi trong router log.

**Kiểm chứng trước và sau trên GET Workspace Settings.** Go overlay tạm dùng HTTP loopback và PostgreSQL 17.12. Tạo độ trễ 4,35 giây trong view tạm browser_contexts. Dùng source detector, printer và FuncInfo Gitea đã đối chiếu SHA, thay phần quản lý process và đầu ra log bằng bộ thử. Chỉ gắn tên handler Gitea tại lúc ServeMux dispatch. Không chạy toàn bộ ứng dụng Gitea.

- Mặc định timeout DB 2 giây, ngưỡng router 3 giây. Cả hai lượt hết hạn trước ngưỡng, trả HTTP 500 theo luồng lỗi hiện có. Không có StillExecutingEvent. DB logger bật trong thử nghiệm ghi deadline.
- Tăng timeout lên 8 giây riêng cho phép thử. Trước thay đổi, Gitea in unknown-handler và cả URI, BESCOM chỉ có route unknown, elapsed và ID. Sau thay đổi, cùng lúc pattern rỗng và FuncInfo nil, BESCOM ghi `method=GET operation=GetBoundBrowserSession` và `@ unknown-handler`. Khi session hợp lệ, log cuối có handler Settings và 200. Sai selector trả 401, không gắn handler. Không đổi ngưỡng trong repo.
- Phép thử bổ sung giữ kết nối duy nhất của pool 5,1 giây, timeout thử nghiệm 20 giây. 100 ID đều đang chờ GetBoundBrowserSession. Mỗi ID có một cảnh báo chưa biết handler, sau đó một completed có handler đúng. 100 HTTP 200, 100 access, 1.400 thao tác pgx có ID và 0 record còn theo dõi. Không đo thông lượng.
- Chạy lại `go test -race -count=100 -run '^TestWorkspaceSlowBrowserSession$' .`. [Test hồi quy](../../workspace_session_slow_test.go) dùng store giả lập, đồng hồ ảo và ngưỡng router 1 giây để kiểm tra đúng thứ tự cả 200, 401 và timeout 500. Đọc bộ đệm chỉ sau khi đóng logger.

<a id="log-04-04-01"></a>
### LOG-04.04.01 · StartSlowQueryDetector · 20/12/2026

**Vấn đề.** Khi Workspace Settings chờ trong session hoặc transaction, người vận hành cần biết request nào đã vượt ngưỡng ngay cả khi chưa có response. Router đo toàn request ở tầng nền tảng. DB logger đo từng thao tác pgx. Hai thao tác dưới thời hạn riêng 2 giây vẫn có thể đưa tổng thời gian HTTP qua 3 giây. Quyền và dữ liệu Settings giữ nguyên.

**Đối chiếu source Gitea fab4e500**

| Phần | Gitea | BESCOM |
|---|---|---|
| Owner | [NewRequestInfoHandler](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/requestinfo.go#L18-L26) gắn manager với middleware, gọi startSlowQueryDetector một lần khi bật router log. | [run](../../main.go#L144-L154) khởi động detector sau khi mở listener, trước Serve. Tên StartSlowQueryDetector viết hoa để main gọi được. Router tắt hoặc [SLOW_THRESHOLD](../../conf/app.ini) bằng 0 hay bỏ trống thì không tạo goroutine. |
| Context | [RunWithShutdownContext](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/graceful/manager.go#L59-L65) thêm goroutine vào WaitGroup. [AddTypedContext](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/process/manager.go#L104-L119) đăng ký tác vụ hệ thống và trả về finished để dọn đăng ký. | [Context của server](../../main.go#L90-L98) nhận interrupt và SIGTERM. Detector có context con để chủ động dừng khi Serve lỗi. Không gắn với context của một request. BESCOM chưa cần bảng process. |
| Thời gian | [startSlowQueryDetector](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger_manager.go#L39-L67) dùng một ticker 1 giây. Mỗi lượt lấy một mốc now và duyệt sync.Map. | [StartSlowQueryDetector](../../modules/web/routing/logger_manager.go#L56-L97) dùng cùng chu kỳ, ngưỡng trong file mẫu là 3 giây. Kiểm tra cả khi duyệt để có thể dừng sớm. Ticker có thể bỏ nhịp khi bận. Không bảo đảm báo đúng giây thứ ba. |
| Phát cảnh báo | [StillExecutingEvent](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L43-L67) phát slow rồi detector xóa entry để tránh lặp. | [reportSlow](../../modules/web/routing/logger_manager.go#L99-L118) giành quyền báo bằng CompareAndDelete trước khi phát. [logSlowRequest](../../ingress.go#L130-L132) chuyển snapshot cho printer của LOG-04.04.02. Trước dispatch, route là unknown. Không đọc writer, URL, cookie hay status. |
| Shutdown | [doShutdown](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/graceful/manager.go#L104-L127) hủy context rồi chờ WaitGroup. | Goroutine sở hữu ticker, defer Stop rồi đóng done khi thoát. [Shutdown HTTP](../../main.go#L183-L210) có thời hạn riêng cho request đang chạy. Hàm stopDetector hủy và chờ done trước khi xả logger, kể cả khi thoát vì lỗi. |

**Tranh chấp lúc kết thúc.** Range có thể đã đọc một entry mà handler vừa gỡ. Nếu [end](../../modules/web/routing/logger_manager.go#L30-L46) gỡ trước, detector bỏ qua entry cũ. Nếu detector gỡ trước, nó công bố slowDone dưới khóa của [record](../../modules/web/routing/requestrecord.go), nhả khóa rồi mới gửi cảnh báo. End chờ kênh này đóng trước khi ingress ghi kết quả. Chỉ request bị phát hiện chậm mới cần kênh đó. Callback không được chờ handler. [Snapshot](../../modules/web/routing/context.go#L48-L76) giữ cờ SlowReported cho log cuối. Cờ này xác nhận detector đã nhận việc báo chậm. Hàng đợi writer đầy vẫn có thể làm mất log.

**Tại LOG-04.04.01.** Request đã báo slow ở WARN thì khi trả về bình thường ghi completed ở INFO. Nếu vượt ngưỡng và kết thúc giữa hai lần quét, giữ slow_completed ở WARN. Panic vẫn ghi failed. [LOG-04.04.03](#log-04-04-03) nâng level lên ERROR cho 5xx. Khi chỉ bật WARN, completed có thể bị lọc. Access log là kênh tùy chọn để xem kết quả độc lập. [Các ca phân loại](../../modules/web/routing/logger_test.go).

**Kiểm chứng**

- [Test đồng bộ](../../modules/web/routing/slow_detector_test.go) dùng testing/synctest để ép thứ tự khi cảnh báo, kết thúc và hủy cùng xảy ra. Chạy `go test -race -count=20 -run SlowDetector ./modules/web/routing`.
- [Test HTTP](../../workspace_request_manager_test.go) dùng store giả lập. Chạy `go test -race -count=1 -v -run '^TestWorkspaceSlowDetector100$' .`. Giữ 100 request đồng thời ở GetSessionUser, mới bật detector với ngưỡng 1 giây để cố định điểm quan sát. Hủy context, gọi Server.Shutdown trong lúc các handler còn chờ, rồi cho chạy tiếp. Kiểm tra đúng thứ tự started, slow, completed theo từng ID.
- Phép thử riêng qua Go overlay tạm dùng HTTP loopback, PostgreSQL 17.12 và bảng tạm. Bật TRACE router, access và DB, ngưỡng router 3 giây. Khởi động detector trước request. Dùng timeout thử nghiệm 20 giây, giữ 100 handler tại đầu ExecTx trong 5,6 giây. Gửi SIGTERM cho tiến trình test khi còn 100 request, xác nhận detector đã dừng, HTTP vẫn đang chờ, sau đó thả handler. Đo được 100 cảnh báo sau 3,948–4,001 giây, 100 HTTP 200, 141 byte mỗi response, 100 completed, 0 slow_completed, 100 access, 1.400 thao tác pgx có ID. Một kết nối dùng lần lượt cho các transaction. Không đo thông lượng hoặc kiểm chứng toàn bộ binary production.

<a id="log-04-03"></a>
### LOG-04.03 · loggerRequestManager và handleRequestRecord · 20/12/2026

**Nhu cầu.** Khi 100 lượt GET Workspace Settings cùng chờ, một goroutine quan sát không có context của từng request. LOG-04.02 cho phép đọc một record nếu đã có context. LOG-04.03 cho phép duyệt các record theo dõi qua một manager chung ở tầng Software Engineering Foundation. Handler và quyền xem Settings vẫn thuộc tầng nghiệp vụ. Trong bước này chỉ test gọi Range. Chưa bật detector hay thêm dòng log.

**Nguồn Gitea.** [PR #17308](https://github.com/go-gitea/gitea/commit/5bf8d5445e3e3ec6b2be156654dcb233d78a570e) tạo requestRecordsManager với map, bộ đếm và Mutex. Bản đối chiếu fab4e500 dùng sync.Map và bộ đếm atomic riêng. [PR #26137](https://github.com/go-gitea/gitea/commit/3e4a4f9c67ebc08fed0b4dff90c707ddbc608832) minh họa lỗi gửi nhầm sang logger mặc định. BESCOM giữ đường ghi router hiện có.

| Thời điểm | Gitea fab4e500 | BESCOM |
|---|---|---|
| Khởi tạo | [NewRequestInfoHandler](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/requestinfo.go#L18-L42) tạo một manager khi bật router log. Closure giữ nó qua nhiều request. Mỗi request có index từ atomic.Uint64. | [startHTTPLoggers](../../main.go#L35-L56) giữ một con trỏ LoggerRequestManager khi có router writer. Tên viết hoa để package main dùng được. Tắt router vẫn tạo record trong context cho từng request, bỏ qua đăng ký. |
| Bắt đầu | [handleRequestRecord](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger_manager.go#L69-L90) Store theo index rồi gọi StartEvent. [logPrinter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L24-L67) lọc started ở TRACE. | [Ingress](../../ingress.go#L100-L107) gọi [Track](../../modules/web/routing/logger_manager.go#L20-L46) rồi defer end trước khi kiểm tra proxy và chạy session. Dùng ID 128 bit do server sinh, cùng ID với pgx. Map chỉ giữ ID và con trỏ record, không giữ request, writer, context hoặc cookie. |
| Đang chạy | [Detector](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger_manager.go#L34-L67) duyệt mỗi giây, ngưỡng 3 giây. Sau StillExecutingEvent nó xóa entry để tránh lặp dù handler vẫn chạy. | [Range](../../modules/web/routing/logger_manager.go#L48-L54) gọi [snapshot](../../modules/web/routing/context.go#L48-L76) trước khi chuyển cho callback. Request giữ record tới khi không còn tham chiếu. Hủy context chưa bảo đảm handler đã thoát. |
| Thoát | Callback được defer trực tiếp, recover nếu cần, ghi lỗi dưới lock, Delete rồi gọi EndEvent và chuyển tiếp panic. | Các defer chạy theo thứ tự ngược. CompareAndDelete gỡ đúng con trỏ trước khi [ingress xử lý kết quả](../../ingress.go#L57-L99). Cleanup cũ không xóa được record mới nếu tái dùng khóa. Context vẫn có metadata cho log cuối. Ingress là nơi duy nhất recover ở biên này, chỉ log loại panic và chuyển tiếp ErrAbortHandler. |

**Hai phạm vi đồng bộ.** [sync.Map](https://pkg.go.dev/sync#Map) phù hợp với nhiều goroutine ghi và gỡ khóa riêng. Không sao chép manager sau khi dùng. RWMutex của từng record bảo vệ pattern và FuncInfo thay đổi sau Store. Không giữ khóa khi gọi callback. [Range](https://pkg.go.dev/sync#Map.Range) không bảo đảm ảnh chụp nhất quán của toàn map khi request đang vào và ra. Chỉ đếm chính xác khi giữ các request ở điểm chờ ổn định. Chưa đo hiệu năng so với map có khóa.

**Bằng chứng trên GET /api/v1/me/workspaces/42/settings.**

1. Trước khi sửa dev e816ad87, dùng Go overlay và HTTP loopback, store giả lập. Bọc ingress bằng handleRequestRecord nguyên bản Gitea với bộ đếm sự kiện thay printer và không khởi chạy detector. 100 ID riêng cùng dừng tại GetSessionUser. Manager Gitea có 100 entry, 100 StartEvent, 0 EndEvent. Sau khi thả có 100 HTTP 200, 100 EndEvent, 0 entry. Dev nền chưa có manager riêng.
2. Sau khi sửa, chạy `go test -race -count=20 -run RequestManager -v ./modules/web/routing .`. [Test HTTP](../../workspace_request_manager_test.go) dùng store giả lập. Ở [GetBoundBrowserSession](../../session_transport.go#L138-L146) có 100 record chưa có pattern hay handler. Tại [GetSessionUser](../../session.go#L147-L154) cùng 100 ID và thời điểm bắt đầu, tất cả có pattern Settings và handler workspace.go:355. 100 HTTP 200, 100 started, 100 completed, 0 còn theo dõi. Kiểm tra cả 401, panic, abort và hủy context. [Test ownership](../../modules/web/routing/logger_manager_test.go) kiểm tra manager riêng, khóa tái dùng và callback đọc xong có thể ghi.
3. Phép thử bổ sung qua overlay tạm với PostgreSQL 17.12, bảng tạm và một kết nối. Lượt đầu hết hạn vì chờ FuncInfo khi đang giữ kết nối duy nhất. Session cần kết nối trước dispatch. Đo lại khi giữ kết nối thấy 100 record chưa có FuncInfo. Thả kết nối rồi chặn tại đầu ExecTx thấy cùng 100 ID có handler. Sau khi tiếp tục, mỗi ID có 14 thao tác pgx gồm begin và commit, 2 dòng router, 1 dòng access. 100 HTTP 200, mỗi response 141 byte, map rỗng. Đây là 100 request HTTP đồng thời, các transaction dùng lần lượt một kết nối.

**Tại LOG-04.03.** slow_completed xét lúc trả về. [LOG-04.04.01](#log-04-04-01) đã bổ sung cảnh báo trong lúc chạy. Không suy ra số request đang chạy từ số entry còn lại sau khi có detector.

<a id="log-04-02"></a>
### LOG-04.02 · requestRecord và RecordFuncInfo · 20/12/2026

**Trường hợp cần quan sát.** Developer cần biết GET Workspace Settings đã vào handler nào trong lúc chờ GetSessionUser. Trước thay đổi, matchedRoute có suffix của handler nhưng pattern còn trống cho tới khi ServeMux trả về. Trên nền 244019a7 luồng tuần tự qua test. Khi bổ sung một goroutine thử nghiệm đọc cả hai trường trong lúc request chạy, `go test -race` báo xung đột với hai nơi ghi là bindAuthHandler và captureMatchedRoute. Chính tình huống đọc đồng thời này cần đồng bộ.

**Lần theo Gitea fab4e500.** [requestinfo.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/requestinfo.go#L17-L42) tạo [requestRecord](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/requestrecord.go#L13-L31) cho từng request rồi đặt con trỏ vào context. [logger_manager.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger_manager.go#L39-L91) lưu record đang theo dõi trong sync.Map, kiểm tra định kỳ và xóa sau cảnh báo hoặc khi kết thúc. Xóa khỏi map không làm mất con trỏ mà handler đang dùng. [handler.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/handler.go#L153-L182) đăng ký FuncInfo rồi gọi [RecordFuncInfo](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/context.go#L25-L55) trước khi thực thi. GetRequestRecordInfo của Gitea dùng RLock để đọc cờ long polling. [logPrinter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L43-L83) dùng Lock khi lấy tên handler, cờ và lỗi panic. Trường hợp StillExecutingEvent trả về trước bước đọc status.

| Vòng đời BESCOM | Chủ sở hữu và giới hạn |
|---|---|
| Đăng ký | [bindAuthHandler](../../router.go#L12-L21) giữ con trỏ FuncInfo bất biến từ cache, dùng chung cho các request. |
| Nhận request | [ingress](../../ingress.go#L40-L56) tạo ID và gọi [WithRequestRecord](../../modules/web/routing/context.go#L17-L25) một lần. Mỗi request sở hữu một [record](../../modules/web/routing/requestrecord.go). Context con như deadline của sessionTx nhìn thấy cùng record. |
| Vào handler | Ghi pattern của ServeMux rồi ghi FuncInfo bằng hai lần khóa riêng. Có thể quan sát pattern trước khi có FuncInfo. Trong `defer routing.RecordFuncInfo(ctx, info)()`, Go gọi RecordFuncInfo ngay. Hàm trả về chạy khi wrapper thoát, giữ nguyên handler cuối. Gitea có thể đóng span ở đây. BESCOM chưa có profiler nên callback rỗng. |
| Đọc khi đang chạy | [GetRequestRecordInfo](../../modules/web/routing/context.go#L48-L76) trả bản sao của startTime, pattern và con trỏ tới FuncInfo bất biến. Khi thiếu record, HasRecord là false. HasRecord cho biết context có record, không cho biết request còn chạy. |
| Kết thúc | [captureMatchedRoute](../../ingress.go#L22-L29) thu pattern cuối, kể cả route chưa dùng adapter. [Ingress](../../ingress.go#L57-L99) recover, đọc status và số byte, lấy snapshot rồi format. Nếu bị chặn trước khi vào handler, không gắn nhãn handler. Không lưu request, writer hoặc giá trị panic trong record. Record được GC thu hồi khi hết tham chiếu. |

**Vì sao RWMutex.** Context truyền con trỏ, không tự khóa dữ liệu sau con trỏ. Mỗi request có khóa riêng, mỗi lần ghi giữ Lock trong một phép gán, nhiều người đọc có thể cùng giữ RLock. Không giữ khóa khi gọi handler, chờ DB, format hoặc ghi log. Mutex thường cũng bảo đảm đúng. Chưa có benchmark so sánh. Không tạo detector, ticker, goroutine nền hoặc danh sách request toàn cục trong bước này.

**Kiểm chứng.** Chạy `go test -race -count=20 -run RequestRecord ./modules/web/routing .`. [Test lifecycle và đọc đồng thời](../../modules/web/routing/requestrecord_test.go) cùng [test Workspace Settings](../../workspace_request_record_test.go) kiểm tra context con, đọc khi handler đang dừng ở GetSessionUser, giữ metadata khi trở về, tách request và tránh lộ URL gốc. Nguồn điều chỉnh từ Gitea theo [MIT](../../modules/log/LICENSE.gitea).

<a id="log-04-01"></a>
### LOG-04.01 · FuncInfo cho Workspace Settings · 20/12/2026

**Consumer và giới hạn.** Developer muốn từ dòng router log tìm được khai báo [getWorkspaceSettings](../../workspace.go#L355) để đặt breakpoint. Tầng nền tảng chỉ gắn vị trí khi ServeMux đã vào handler của GET Settings trên đường chính. Đường APIContext song song, Access Logger, Database Logger, kiểm tra session và quyền Workspace giữ nguyên. Request bị chặn trước handler không mang nhãn của handler đó.

**Đọc Gitea ở fab4e500.** [PR #17308](https://github.com/go-gitea/gitea/commit/5bf8d5445e3e3ec6b2be156654dcb233d78a570e) nêu nhu cầu hiển thị file, dòng và tên hàm. [FuncInfo gốc](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/funcinfo.go) được điều chỉnh theo MIT, xem [thông báo bản quyền](../../modules/log/LICENSE.gitea).

| Bước | Gitea | BESCOM |
|---|---|---|
| Đăng ký | [toHandlerProvider](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/handler.go#L151-L182) gọi GetFuncInfo trước khi tạo wrapper | [bindAuthHandler](../../router.go#L12-L21) nhận method expression có receiver tường minh. Chính method đó dùng cho cả nhãn và lời gọi method(auth, w, r). |
| Tra cứu | reflect.ValueOf(fn).Pointer() lấy địa chỉ mã. Cache theo địa chỉ hoặc tên hiển thị. | [GetFuncInfo](../../modules/web/routing/funcinfo.go#L43-L87) kiểm tra đầu vào, cache theo cặp địa chỉ và tên. Dùng RWMutex và kiểm tra lại khi có khóa ghi. Chỉ dùng tên tĩnh lúc đăng ký. |
| Vị trí | runtime.FuncForPC(pc), FileLine(f.Entry()), Name() | [convertToFuncInfo](../../modules/web/routing/funcinfo.go#L89-L101) lưu file, shortFile, line, name, shortName. Giữ hai thành phần cuối đường dẫn, bỏ đường dẫn import và hậu tố .funcN. Tên hiển thị tùy chọn chỉ thay shortName trên bản sao. |
| Khi có request | [RecordFuncInfo](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/context.go#L26-L40) cập nhật requestRecord để [logPrinter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/logger.go#L97-L103) đọc | LOG-04.02 lưu con trỏ FuncInfo trên [requestRecord](#log-04-02). [Ingress](../../ingress.go#L78-L85) nối nhãn vào cuối router log sau khi nhả khóa. Không dùng reflect.Call hoặc chạy lại reflection theo request. Chưa có detector đọc song song. |

**Kiểm chứng trước khi tích hợp.** Chạy file funcinfo.go gốc với Go 1.27.1 linux/amd64 trên handler BESCOM. Cả `auth.getWorkspaceSettings` và chuyển nó thành http.HandlerFunc đều cho wrapper có hậu tố -fm ở `<autogenerated>:1`. Method expression `(*authService).getWorkspaceSettings` trỏ tới `workspace.go:355`. Thay tên hiển thị không đổi được file và dòng. Thử đặt cùng một alias cho getWorkspaceSettings rồi getWorkspace trong code gốc cho thấy lần hai trả lại thông tin hàm đầu. [Test cache](../../modules/web/routing/funcinfo_test.go) kiểm tra cách ly hai hàm và tra cứu đồng thời.

**Thử lại.** Chạy `go test -v -count=1 -run FuncInfo . ./modules/web/routing`, thêm `-trimpath` để kiểm tra khi bỏ đường dẫn checkout. [Test trên handler thật](../../router_funcinfo_test.go) đối chiếu dòng khai báo với source hiện hành, kiểm tra 200, 403 trước handler, health và 404. Trong go test tên có thể bắt đầu bằng bescom, trong binary ứng dụng thường là main. Địa chỉ, đường dẫn, hậu tố -fm và dòng của wrapper phụ thuộc bản build. Dòng của handler được tra lúc đăng ký, không gắn cứng trong code.

<a id="database-log"></a>
### Database Logger · Workspace Settings · 20/12/2026

**Nhu cầu vận hành.** Với một X-Request-ID, cần biết bước nào trong [sessionTx](../../session.go#L147) hoặc [readWorkspaceSettings](../../workspace.go#L374) chậm hay lỗi. Router và access chỉ cho biết thời gian chung. Tầng nền tảng ghi nhận thao tác, tầng nghiệp vụ quyết định 401, 404 hoặc 200. Một truy vấn hoàn tất có thể trả về 0 hàng. Ví dụ, thiếu grant vẫn có thể trả 200 cho người được xem Settings.

**Đối chiếu.** [Gitea #27545](https://github.com/go-gitea/gitea/commit/b748d62b461f9f23823f8772bc708b44b15a23a7) thêm ngưỡng để người vận hành nhận cảnh báo mà không phải bật toàn bộ SQL. Tại fab4e500, [engine](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_init.go#L58-L74) gắn [XORMLogBridge](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/log.go) và [EngineHook](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_hook.go). Cảnh báo của hook có cả SQL và tham số. BESCOM có hash phiên và khóa theo email trong tham số. [QueryName](../../db/sqlc/query_name.go) đối chiếu chính xác hằng SQL do sqlc sinh hoặc lệnh cố định, trả nhãn định trước và dùng `other` cho phần còn lại. Không ghi SQL, đối số, dữ liệu trả về, DSN hay thông báo lỗi gốc.

**Vòng đời.** [main](../../main.go) khởi tạo logger db trước khi mở pool. [openDatabase](../../database.go) gắn [tracer](../../database_logging.go) vào ConnConfig nếu bật. Logger áp dụng cho cả pool. [Ingress](../../ingress.go) đặt ID do server sinh vào context. [ExecTx](../../db/sqlc/exec_tx.go) giữ ID khi rollback với hạn riêng 5 giây. Tác vụ thiếu ID dùng `-`. Pool đóng trước khi manager xả hàng đợi. QueryTracer và AcquireTracer dùng chung logger db.

**Cách dùng.** Đặt `logger.db.MODE = console` dưới `[log]` trong [app.ini](../../conf/app.ini) rồi khởi động lại. Khóa trống hoặc thiếu sẽ tắt tracer. Lọc stderr theo `[db]` và `request_id`. Trong `[log.db]`, dùng `LEVEL = debug` khi cần theo dõi cả chuỗi. Mức warn ghi thao tác chậm, hủy, hết hạn và lỗi. Mức error chỉ ghi lỗi. Với [Commit](#log-04-04-09), rolled_back là rollback được xác nhận, unknown là chưa đủ bằng chứng kết luận, kể cả khi hết hạn hoặc hủy lúc chờ phản hồi. `SLOW_THRESHOLD = 500ms` là ví dụ cho local, dưới thời hạn [DB_QUERY_TIMEOUT mặc định 2s](../../config.go#L136). Đặt 0 hoặc bỏ ngưỡng để tắt cảnh báo chậm.

**Giới hạn đo.** pgx v5.13.0 đo từ lúc bắt đầu Query, QueryRow hoặc Exec tới kết thúc thao tác, gồm thời gian đọc hàng tới [Rows.Close](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/rows.go#L175-L210). `duration_us` có thể gồm thời gian mạng và chờ khóa. Thời gian [lấy connection từ pool](#log-04-04-11) được đo riêng. Dùng cùng ngưỡng SLOW_THRESHOLD, chỉ ghi pool_acquire khi chậm hoặc lỗi, kể cả ở DEBUG. Không dùng log này để kết luận nguyên nhân chậm hay kiểm toán đầy đủ. Hàng đợi có thể bỏ sự kiện.

**Kiểm tra lại.** Chạy `sqlc generate` và `go test -v -count=1 -run 'TestDatabaseLog|TestWorkspaceDatabaseLoggerPostgres' .`. [Test tích hợp](../../database_logging_postgres_test.go) chỉ chạy khi có `BESCOM_TEST_POSTGRES_URL` trỏ đến PostgreSQL thử nghiệm riêng. Dữ liệu giả lập dùng bảng và view tạm trong một connection. Không cần migration. Test tạo độ trễ 40ms ở GetSessionUser, ngưỡng 20ms, kiểm tra 200, 404, commit và rollback.

<a id="access-log"></a>
### Access Logger · 20/12/2026 · ENG-09, ENG-13

Khi người dùng báo lỗi mở Workspace Settings, người vận hành có thể tra X-Request-ID từ phản hồi. [Test Router ở WARN](../../router_logging_test.go) cho thấy cả 200 và 404 thông thường đều bị lọc. Nếu cần tra các lượt này trong khi chỉ nhận cảnh báo từ router, đặt `logger.access.MODE = console` dưới `[log]` trong [conf/app.ini](../../conf/app.ini) rồi khởi động lại. Để trống hoặc bỏ khóa để tắt. Khi router đã ghi INFO, bật thêm access có thể tạo hai bản ghi cho cùng request.

Gitea fab4e500 [bật middleware theo logger](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/common/middleware.go#L37-L39), [đọc status và size sau handler](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/access_log.go#L98-L130) rồi ghi INFO. [Mẫu mặc định](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/log.go#L33) có URI, danh tính, IP, Referer và User-Agent. BESCOM giữ kênh riêng và chỉ dùng thông tin vận hành cần thiết theo [R02.03](../research/R02-data-resource/R02.03-personal-learning-data.md).

[Ingress](../../ingress.go) dùng chung Response và ghi trong defer, kể cả khi từ chối sớm hoặc panic. Một sự kiện INFO cho mỗi request đi qua ingress khi bật. Lọc stderr theo `[access]` và request_id do server sinh. Thời gian UTC, duration_us tính bằng micro giây, route là mẫu hoặc unmatched, written_bytes là số byte Write nhận. Status 0 khi abort trước khi ghi. Không suy ra quyền thành viên từ 404. [Hàng đợi](../../modules/log/logger_impl.go) có thể bỏ sự kiện khi đầy nên kênh này không đảm bảo lưu vết kiểm toán.

<a id="logging-review"></a>
### LOG-00 · Điều kiện áp dụng logging trước LOG-01

Đối chiếu [Gitea fab4e500](https://github.com/go-gitea/gitea/tree/fab4e500b9f56b928569a22847f72e62b1bd2c11). Phân loại từng cơ chế theo yêu cầu tương ứng, cần thích nghi, chờ nhu cầu hoặc ngoài phạm vi. Đây là câu hỏi review, không phải danh sách package phải tạo.

| Bước | Căn cứ và kết quả cần xác định |
|---|---|
| LOG-00.01 · Caller | Lần từ [main](../../main.go), [config](../../config.go), recovery, Base và APIError tới level, caller, thông báo, đích ghi. Theo dõi [ingress](../../ingress.go) và [rollback dùng logger mặc định](#log-04-04-08). So sánh default, router, access, database với [bản đồ source](#logging-sources) |
| LOG-00.02 · Môi trường | So sánh server, CLI, worker, terminal và redirect. Xác định ai đọc stdout/stderr, có cần lưu hoặc xoay file theo [D11](#log-delivery) không. Giữ giới hạn production của main |
| LOG-00.03 · Vòng đời | Đối chiếu setting, [process và TraceCallback](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/init.go), [graceful trên Unix](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/graceful/manager_unix.go) với signal.NotifyContext, HTTP shutdown và drain của BESCOM. Kiểm tra vòng gọi ngược và log bị mất khi dừng |
| LOG-00.04 · Database | [XORM Logger và slow query hook](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_init.go#L58-L74) đối chiếu [SQLC](../../sqlc.yaml) sinh code và [pgxpool](../../database.go) thực thi. [QueryTracer](https://github.com/jackc/pgx/blob/1e38d71d74e94fd3b35cbe5b3415109a870d5b91/tracer.go) đã dùng cho [Database Logger](#database-log). Chưa đo thời gian lấy connection qua AcquireTracer. |
| LOG-00.05 · Lịch sử | Kiểm tra nguyên nhân viết lại logger [#24726](https://github.com/go-gitea/gitea/commit/4647660776436f0a83129b4ceb8426b1fb0599bb), thay đổi context [#24924](https://github.com/go-gitea/gitea/commit/18f26cfbf7f9b36b838c0e8762bfba98c89b9797) và trace khởi động [#24952](https://github.com/go-gitea/gitea/commit/7314726babecb04da7f5e38db79c2115f8eedafe). Đối chiếu diff trước khi kết luận về hành vi |
| LOG-00.06 · Chốt phạm vi | Chốt API gọi trực tiếp, logger theo tên, interface, chuyển log chuẩn và writer nào có consumer. Kiểm tra caller, lọc level, dữ liệu nhạy cảm và shutdown. Khi so hiệu năng, đo cùng workload, latency, throughput, allocation, số event mất và thời gian drain |

Sau LOG-00 mới xét LOG-01 BaseLogger → LevelLogger → Logger, đối chiếu [contract Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger.go) với [LoggerImpl](../../modules/log/logger_impl.go) hiện có. D07 là đích vận hành. D08–11 ghi nhận những phần đã triển khai và giới hạn.

<a id="source-origin"></a>
### Review nguồn gốc và giấy phép

Tại nền 111f7620, sáu file dẫn tới [LICENSE.gitea](../../modules/log/LICENSE.gitea). Trong modules/log có event_writer.go, event_writer_base.go, event_writer_console.go, event_format.go, logger_impl.go. File thứ sáu là [modules/util/io.go](../../modules/util/io.go). Kiểm tra thêm flags.go, color.go, modules/reqctx/datastore.go và services/context/response.go. Tương đồng về tên hoặc cấu trúc chỉ là dấu hiệu cần kiểm tra.

Với từng file, truy lịch sử và nguồn upstream → mô tả contract cùng ca lỗi → đánh giá giữ, thích nghi hoặc tự viết bằng Go chuẩn → so output, test và ghi nguồn phần còn dùng. Kiểm tra cả bản phân phối. Giữ thông báo bản quyền và cấp phép nếu còn áp dụng. Đổi tên hay di chuyển file không tự giải quyết nghĩa vụ. Chưa phê duyệt xóa, di chuyển hoặc thay thế giấy phép.

<a id="chi-router"></a>
### T01.01 · Chi, web.Router và NewRouter

**Nguồn** · Gitea [Routes](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L950-L967) gọi [web.NewRouter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/router.go#L68-L109). [go.mod](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/go.mod#L36) và hai checksum trong go.sum khớp Chi v5.5.0, commit 3a33ba57. [chi.NewRouter](https://github.com/go-chi/chi/blob/3a33ba578e0dd93444e0ff386cc26e665d92e31e/chi.go#L62-L64) gọi [NewMux](https://github.com/go-chi/chi/blob/3a33ba578e0dd93444e0ff386cc26e665d92e31e/mux.go#L21-L92).

| Field chi.Mux | Sau NewMux | Consumer |
| --- | --- | --- |
| tree | node gốc rỗng | InsertRoute khi đăng ký, FindRoute khi match |
| pool | sync.Pool có New | ServeHTTP lấy và reset routing context nếu request chưa có context của router cha, trả lại sau khi handler kết thúc bình thường |
| handler | nil | ServeHTTP dùng 404 khi chưa có handler. Chi tạo chuỗi middleware và routeHTTP khi đăng ký route thường đầu tiên hoặc khi gọi With |
| middlewares | nil | Use thêm middleware trước khi tạo chuỗi |
| notFoundHandler | nil | Dự phòng 404 khi thiếu đường dẫn |
| methodNotAllowedHandler | nil | Dự phòng 405 khi sai method |
| parent | nil | With tạo mux con tham chiếu mux cha |
| inline | false | With bật cho mux dùng chung tree và pool với middleware riêng |

[BESCOM](../../modules/web/router.go) giữ chiRouter riêng, gọi constructor trong lúc lắp router. Giá trị zero có con trỏ nil. Sao chép Router theo giá trị vẫn chia sẻ mux. Muốn bảng route độc lập phải gọi NewRouter lần nữa. Đăng ký xong mới nhận request. Không giữ user, session hay workspace trên Router. Gitea có thêm afterRouting tích lũy middleware sau match, curGroupPrefix và curMiddlewares được Group lưu rồi khôi phục khi dựng route. Chưa có consumer tương ứng trong wrapper BESCOM.

**Tái hiện** · `go test -mod=readonly -race -count=1 -v ./modules/web`. [Test](../../modules/web/router_test.go) truy cập mux nội bộ cùng package. Router A trả 200 cho GET settings với id 42, router B trả 404, POST và HEAD trên A trả 405. Mỗi lượt có 32 GET loopback đồng thời với ID riêng. Chưa có Router.ServeHTTP.

**Thử nghiệm riêng ngoài repo** · Dùng go test -overlay thay mux trong [test settings](../../workspace_settings_parallel_test.go) bằng chi.NewRouter và mux.Method("GET", pattern, handler), giữ nguyên handler và dữ liệu thử. Cả 24 ca qua. So sánh thêm cùng pattern với recorder cho thấy hai khác biệt.

1. ServeMux nhận HEAD cho GET, Chi thuần trả 405. Với [GetHead](https://github.com/go-chi/chi/blob/3a33ba578e0dd93444e0ff386cc26e665d92e31e/middleware/get_head.go), Chi trả 200 và handler vẫn thấy HEAD. Chưa bật middleware mặc định.
2. [Chi routeHTTP](https://github.com/go-chi/chi/blob/3a33ba578e0dd93444e0ff386cc26e665d92e31e/mux.go#L483-L492) gọi SetPathValue và đặt Pattern trên request bên trong, không kèm method. [captureMatchedRoute](../../ingress.go#L22-L29) bọc ngoài ServeMux lấy được pattern kèm GET. Bọc ngoài Chi nhận chuỗi rỗng do Chi tạo request qua WithContext. Thử mux.With(captureMatchedRoute).Get(...) lấy được pattern không kèm GET. Phải kiểm tra lại với chuỗi middleware hoàn chỉnh trước khi chuyển router.

<a id="workspace-settings"></a>
### T01 · GET /api/v1/me/workspaces/{id}/settings

**Consumer thực tế** · [WorkspaceSettings](../../app/src/views/workspaces/WorkspaceSettings/WorkspaceSettings.jsx#L48-L57) dùng [workspaceService.settings](../../app/src/services/workspaceService.ts#L12) cho detail. RTK Query workspace.api.ts đang phục vụ danh sách. [Schema](../../app/src/schemas/workspace.schema.ts#L25-L42) kiểm tra ID chuỗi khớp request, role, kind và ownership. View đối chiếu tiếp ownerTeamID hoặc ownerUserID với scope. Không dùng kiểm tra phía client để cấp quyền.

**Khi request lỗi** · [request.ts](../../app/src/core/http/request.ts#L90-L102) truyền HTTP status và body cho [ApiError](../../app/src/core/http/error.ts#L15-L33). body.status hợp lệ trở thành error.code. [useScopedRead](../../app/src/hooks/useScopedRead.ts#L51-L56) chọn [thông báo theo mã](../../app/src/core/i18n/message.js) và gọi onInvalidSession khi HTTP 401 kèm invalid_session. Thử cùng 401 với message thay cho status cho kết quả unexpected_response và isSessionInvalid=false. D12–14 vẫn dùng được cho consumer chấp nhận message/url.

| Điều kiện | HTTP và JSON |
| --- | --- |
| Đọc thành công | 200, workspace và role ở cấp ngoài. teamAccessExpiresAt là ngày giờ khi Team có grant, bỏ trường nếu không có. Không bọc data |
| ID sai định dạng, ví dụ 042 | 400, status invalid_workspace |
| Thiếu credential, selector khác session cookie hoặc phiên bị thu hồi | 401, status invalid_session |
| Origin sai khi dùng selector | 403, status invalid_request_origin từ sessionTransport |
| Workspace vắng mặt hoặc không có role hợp lệ | 404, status workspace_not_found |
| Lỗi truy vấn hoặc commit mô phỏng | 500, status internal_error |

**Triển khai** · [parallelWorkspaceSettings](../../workspace_settings_parallel.go) dùng sessionTransport → RequestContextHandler → APIContexter → getWorkspaceSettingsAPI. Chỉ đăng ký GET trên mux riêng trong test. authService, sessionTx và kiểm tra membership thuộc package main, chưa tách package hay tạo router mới. [readWorkspaceSettings](../../workspace.go#L374) dùng cùng q trong transaction cho membership, kind, view và grant của phiên. Thiếu grant không chặn đọc settings. Chỉ ánh xạ ErrNoRows từ thao tác đọc ở đây thành requestProblem 404. Trả lỗi sau khi sessionTx kết thúc qua [writeRequestError và writeStatus](../../http.go#L44-L70). Khi thành công dùng Base.JSON. So sánh JSON đã decode, media type application/json và Cache-Control no-store. Charset và newline có thể khác. Lỗi encode đã có [test riêng](#log-04-04-05). Panic theo cơ chế recovery.

**Tái hiện** · Từ gốc repo với SQLC và dependencies frontend đã chuẩn bị.

```bash
sqlc generate
go test -mod=readonly -race -count=1 -v -run '^TestWorkspaceSettingsContract$' .
node --test app/tests/contract/workspace-contract.test.js
```

[Test Go](../../workspace_settings_parallel_test.go) dùng HTTP client thật và cookie thử, giả lập db.Store và pgx.Tx. [Test frontend](../../app/tests/contract/workspace-contract.test.js) kiểm tra schema và cách chọn mã lỗi. Thử nghiệm riêng ngoài repo phát lại status và body của 12 ca song song bằng mock fetch qua workspaceService.settings, decoder, isSessionInvalid và renderMessage tiếng Anh. Node nạp JSON qua hook. Hai ca 404 đều cho cùng thông báo. Không chạy React, SQL thật, ingress đầy đủ hoặc kiểm tra cạnh tranh giữa các phiên.

<a id="http-recovery"></a>
### T01 · HTTP recovery qua kết nối thật

[handlePanic](../../routers/common/recovery.go) dùng [WrittenStatus](../../services/context/response.go) để quyết định còn được trả 500 hay phải dừng bằng `http.ErrAbortHandler`. Giá trị 0 nghĩa là chưa chọn status cuối. WrittenSize cộng số byte Write chấp nhận. Cả hai đều không xác nhận client đọc thành công.

| Trước panic | Client HTTP/1.1 trong thử nghiệm |
| --- | --- |
| Chưa ghi, chỉ gửi 103 hoặc Before panic trước khi ghi | 500 và `Internal Server Error\n`. Với Early Hints, client quan sát 103 trước 500 |
| Chỉ chọn 200 hoặc ghi 7 byte còn trong buffer | Lỗi EOF trước khi nhận status cuối |
| Flush khi body trống hoặc sau khi ghi `partial`, chưa khai báo độ dài | 200, đọc được phần đã gửi rồi gặp unexpected EOF |
| Content-Length bằng 7, ghi đủ `partial` rồi Flush | 200 và 7 byte, đọc thành công dù server ghi một ERROR |
| Write vượt Content-Length ngay lần đầu | Server đã chọn 200, Write trả 0 byte và ErrContentLength. Client gặp EOF sau khi recovery dừng kết nối |
| Chủ động panic(http.ErrAbortHandler) trước khi ghi | EOF, không có log panic |

**Ba lỗi đã tái hiện trên nền 96dccb6.** 103 từng chặn 500. Write lỗi làm mất dấu 200 khiến recovery ghi header lần hai. Before panic từng chạy lại khi ghi 500, gây panic thứ hai trong net/http. Wrapper giờ chuyển tiếp 1xx, chỉ coi 101 là kết thúc trong nhóm này, theo dõi 200 ngầm định kể cả khi Write trả lỗi và đánh dấu đã bắt đầu Before trước khi gọi callback. Nếu một callback panic, các callback còn lại cũng không chạy lại trong recovery. [Unit test](../../services/context/response_test.go) kiểm tra thêm chuỗi 102 → 103 → 201, 101 và callback tự ghi 403.

**Đối chiếu** · Go 1.27.1, `src/net/http/server.go`, ResponseWriter, response.WriteHeader, response.write và conn.serve. [Gitea Response](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/response.go) giữ status đầu tiên và đánh dấu Before sau khi gọi. [Middleware](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/common/middleware.go#L81-L85) chuyển panic sang [renderPanicErrorPage](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/common/errpage.go#L49-L71). BESCOM giữ API wrapper, tránh ghi thêm lỗi vào body đã bắt đầu và giữ giá trị panic ngoài thông báo log.

**Tái hiện** · [TestRecoveryHTTP1](../../routers/common/recovery_http_test.go) chạy từng ca trên một kết nối mới, kiểm tra cleanup đúng một lần, log và lỗi đọc body. Chạy từ gốc repo để xem output từng ca.

```bash
go test -mod=readonly -race -count=1 -v -run '^TestRecoveryHTTP1$' ./routers/common
go test -mod=readonly -race -count=1 ./services/context
```

Kết quả giới hạn ở middleware song song với Go 1.27.1 trên loopback, dữ liệu nhỏ, không qua proxy. Trong thử nghiệm TLS riêng với HTTP/2, client báo lỗi stream INTERNAL_ERROR ngay cả sau khi nhận đủ 7 byte đã flush. Bộ test lưu trong repo chỉ cố định các quan sát HTTP/1.1. [main.go](../../main.go) vẫn dùng [ingress](../../ingress.go).

### T01 · Request HTTP và APIContext

Trong luồng song song, [RequestContextHandler](../../routers/common/middleware.go) sở hữu finished và recovery. [RequestWithContext](../../modules/httplib/server_request.go) lưu bản request truyền cho handler, đọc MultipartForm khi cleanup để thu hồi file tạm phát sinh muộn. [NewBaseContext](../../services/context/base.go) dùng chung store và giữ deadline khi middleware tạo bản sao. Nếu request đã gắn đúng, không tạo bản sao thứ hai. [APIContexter](../../services/context/api.go) tạo APIContext một lần bên trong RequestContextHandler, lưu vào store và đặt Cache-Control no-store. Thứ tự mẫu, chưa gắn vào router chính:

```go
handler := common.RequestContextHandler()(context.APIContexter()(http.HandlerFunc(
    func(w http.ResponseWriter, r *http.Request) {
        ctx := context.GetAPIContext(r)
        ctx.JSON(http.StatusOK, map[string]bool{"ok": true})
    },
)))
```

Đối chiếu Gitea [httplib](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/httplib/server_request.go), [Base](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/base.go), [APIContext](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go). BESCOM gọi JSON(status, content) một lần cho response hữu hạn. Không gọi Status trước JSON. Marshal toàn bộ trước khi ghi status tốn bộ nhớ theo kích thước payload, cho phép trả 500 chung khi encode thất bại. Lỗi ghi sau khi gửi chỉ log kiểu lỗi. Thiếu middleware hoặc tạo Base trùng là lỗi lập trình. Chưa quyết định APIError công khai, locale, Swagger hoặc ánh xạ quyền truy cập.

<a id="api-error"></a>
### T01 · APIContext.APIError(status, msg)

**Vấn đề thực tế** · [getWorkspaceSettings](../../workspace.go#L355) đang gọi [writeStatus](../../http.go#L44) với 400 và `invalid_workspace` nếu ID không hợp lệ. [writeWorkspaceError](../../workspace.go#L18) ánh xạ pgx.ErrNoRows sang 404. Khi lỗi hệ thống qua [writeRequestError](../../http.go#L63) đến [authFailure](../../user.go#L87), client nhận 500 và `internal_error`. Router hiện tại dùng trường status. Không thay trực tiếp bằng message vì client có thể đang phân nhánh theo status. Không suy ra quyền truy cập từ 404.

**Gitea** · [Caller khi search mode sai](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/repo/repo.go#L175-L177) gọi APIError rồi return. [APIContext](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go#L57-L104) dùng message để hiển thị, lấy url từ setting.API.SwaggerURL, log message với 500 và làm rỗng message ở production trừ admin. [Base.JSON](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/base.go#L96-L104) ghi status rồi encode.

**BESCOM** · Ví dụ cho handler dự kiến sau khi kiểm tra ID. Chỉ [test](../../services/context/api_test.go) đang gọi phương thức này.

```go
if !ok {
    ctx.APIError(http.StatusBadRequest, "Invalid workspace ID")
    return
}
```

1. Handler chọn status và message 4xx đã duyệt. Không truyền err.Error(), input thô hay nội dung riêng tư. return dừng nghiệp vụ sau khi trả lỗi.
2. [APIError](../../services/context/api.go#L15-L40) truyền skip bằng 1 cho apiError. Với đầu vào ngoài 400–599, dùng 500 để tránh báo thành công do nhầm status.
3. Mọi 5xx gọi ErrorWithSkip với skip+1 để bỏ qua hai hàm trên, ghi vị trí handler, status yêu cầu và committed. Không đưa msg vào log. Dùng http.StatusText cho client, dự phòng Internal Server Error nếu không có mô tả. Chưa có ngoại lệ admin hay SwaggerURL. URL rỗng. Mất chi tiết nguyên nhân, cần xem lại chỗ xử lý error ở bước kế.
4. [Base.JSON](../../services/context/base.go) kiểm tra Written trước khi marshal. Nếu đã chọn status cuối, giữ nguyên body. committed=true chỉ phản ánh trạng thái wrapper ở thời điểm gọi. APIError không tự abort kết nối hay xử lý panic.

**Tái hiện** · `go test -mod=readonly -race -count=1 -v -run '^TestAPIError$' ./services/context` chạy RequestContextHandler → APIContexter → handler thử với HTTP client và writer bộ nhớ. Mỗi ca kiểm tra JSON, Content-Type và Cache-Control no-store.

| Input mô phỏng | Client | Log APIError |
| --- | --- | --- |
| 400 hoặc 404 | Giữ status và thông báo công khai | Không có |
| 500, 503, 599 | Giữ status, lần lượt Internal Server Error, Service Unavailable, Internal Server Error | Một ERROR, committed=false |
| 200 truyền nhầm vào APIError | 500, Internal Server Error | Một ERROR, status=500 |
| Đã trả 200 rồi gọi APIError(500, ...) | 200 và `{"ok":true}` | Một ERROR, status=500 committed=true |

<a id="api-internal"></a>
### T01 · APIErrorInternal(err) và APIErrorAuto(err)

**Caller hiện hữu** · [GetWorkspaceView](../../db/query/workspace/workspaces.sql#L69) đọc một hàng. Khi Scan lỗi, [readWorkspaceSettings](../../workspace.go#L383-L386) trả err khỏi callback. Sau sessionTx, [workspaceTransaction](../../workspace.go#L135) giao lỗi cho [writeWorkspaceError](../../workspace.go#L18). Tại đây pgx.ErrNoRows thành 404. [writeRequestError](../../http.go#L63) nhận requestError đã phân loại hoặc chuyển cho authFailure. Không ghi response từ giữa transaction. Chưa chuyển handler này sang APIContext.

**Gitea** · [Caller](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/repo/repo.go#L255-L264) dùng APIErrorAuto và APIErrorInternal. [Hai hàm](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go#L106-L121) cùng gọi apiErrorAuto. [ErrorUnwrapForUser](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/util/error.go#L79-L91) tìm kiểu lỗi, có thể lấy err.Error() của lớp bọc và hỗ trợ dịch. Gitea dựa vào nơi tạo lỗi để giữ message an toàn.

**BESCOM** · [Test handler](../../services/context/api_test.go) là caller hiện tại. Khi operation trả lỗi, handler dự kiến gọi ctx.APIErrorInternal(err) rồi return sau khi đã xử lý ánh xạ nghiệp vụ.

1. [ErrorUnwrapForUser](../../modules/util/error.go) lần theo Unwrap() error, trả message cố định từ ErrInvalidArgument (400) hoặc ErrNotExist (404). Không chuyển tiếp nội dung lớp bọc, không dịch, không dò theo chuỗi. Dừng ở lỗi nhiều nhánh để tránh che lỗi hệ thống. Đánh đổi là cả lỗi ghép chỉ gồm lỗi công khai cũng về 500.
2. [apiErrorAuto](../../services/context/api.go) chuyển lỗi còn lại sang 500. errors.Is nhận diện deadline_exceeded, canceled và connection_refused theo thứ tự, mặc định unknown. Kể cả nil cũng về 500 nếu gọi sai. Chỉ gọi khi err khác nil. Không phân loại pgx.ErrNoRows ở tầng HTTP dùng chung.
3. Hàm riêng apiError nhận thêm nhãn cause, chỉ ghi một ERROR ở nhánh 5xx trước khi gọi Base.JSON. Hai lần tăng skip bỏ qua hai helper và phương thức ngoài để log đúng caller. Không in lỗi thô. committed=true giữ body đã ghi. APIError(status, msg) cũ vẫn yêu cầu caller duyệt msg 4xx.

**Kiểm chứng** · `go test -mod=readonly -race -count=1 -v -run '^TestAPIError' ./services/context`. Lỗi bọc ErrNotExist trả 404 không log, cùng câu chữ từ errors.New trả 500 cause=unknown. Timeout trả 500 cause=deadline_exceeded. Lỗi hủy mô phỏng sau 200 giữ nguyên JSON và ghi committed=true. Đây là thử nghiệm HTTP với lỗi đưa vào handler, chưa chứng minh hành vi khi client thực sự ngắt kết nối.

<a id="api-not-found"></a>
### T01 · APIErrorNotFound và quyền xem workspace

**Gitea** · Sau khi tìm cả redirect, [repo không tồn tại](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L182-L198) và [không có quyền xem](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L223-L226) cùng gọi APIErrorNotFound() rồi return. [Helper](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go#L76-L82) dùng [OptionalArg](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/util/util.go#L292-L302) và SwaggerURL.

**BESCOM hiện hữu** · Giả sử ID hợp lệ, phiên còn hiệu lực. [Settings](../../workspace.go#L355) kiểm tra membership trong transaction, trước khi đọc view.

| Tình huống | Căn cứ | Kết quả |
| --- | --- | --- |
| Workspace vắng mặt | [GetWorkspaceTeamID](../../db/query/workspace/team_workspaces.sql#L48) không có hàng. [writeWorkspaceError](../../workspace.go#L18) xử lý pgx.ErrNoRows | 404 workspace_not_found |
| Có workspace, không có role hợp lệ | [GetWorkspaceRole](../../db/query/workspace/workspaces.sql#L49) trả chuỗi rỗng. [workspaceMembership](../../workspace.go#L56) trả requestProblem | 404 workspace_not_found |
| Thành viên Team, thiếu grant | [Settings](../../workspace.go#L379) bỏ qua deadline vắng mặt. [workspaceAccess](../../workspace.go#L79) yêu cầu grant khi đọc nội dung | Có thể đọc settings nếu các bước khác thành công. Đọc nội dung trả 403 team_access_required |

**Luồng song song** · [APIErrorNotFound](../../services/context/api.go#L28) dùng [util.OptionalArg](../../modules/util/optional_arg.go) rồi gọi Base.JSON một lần. Không truyền msg thì nhận `{"message":"not found","url":""}`. Truyền chuỗi rỗng giữ message rỗng. Chỉ dùng thông báo công khai. URL để rỗng như D12. Handler phải return sau khi phản hồi. Với GET settings, [D15](#workspace-settings) giữ cùng body.status sau transaction để tương thích client. Với API dùng message/url, dùng cùng helper không đối số cho hai nhánh. APIErrorInternal(util.ErrNotExist) trả message khác, nên trộn hai cách sẽ tiết lộ sự khác biệt. Không quy mọi pgx.ErrNoRows thành 404 hay đổi lỗi hệ thống thành lỗi quyền.

**Tái hiện** · `go test -mod=readonly -race -count=1 -v -run '^(TestAPIErrorNotFound|TestWorkspaceSettingsVisibility|TestWorkspaceContentWithoutGrant)$' . ./services/context`. [Test root](../../workspace_visibility_test.go) mô phỏng Scan, chạy kiểm tra membership, grant và ánh xạ lỗi thật. [Test helper](../../services/context/api_test.go) chạy HTTP loopback kiểm tra status, JSON, no-store, log và trường hợp đã trả 200. Hai nhóm kiểm tra độc lập, chưa xác nhận endpoint tích hợp, thời gian phản hồi hay quyền trên dữ liệu thật.

<a id="optional-arg"></a>
### T01 · util.OptionalArg

[Helper](../../modules/util/optional_arg.go) giữ cách gọi của [Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/util/util.go#L285-L302). Ưu tiên đối số đầu, đến giá trị mặc định, cuối cùng là zero value của T. Chỉ kiểm tra độ dài slice. Khi caller truyền rõ `""`, false, 0 hoặc nil, giữ nguyên giá trị đó. Nên truyền tối đa một giá trị mỗi nhóm. Không dùng cho danh sách như nhiều writer.

- [APIErrorNotFound](../../services/context/api.go#L28) truyền mặc định "not found". Giữ nguyên D14, D15 và URL rỗng.
- [writeLoginSession](../../session_transport.go#L150) không truyền mặc định. [Đăng nhập mật khẩu](../../user.go#L255) bỏ qua sự kiện, [Google](../../google.go#L334) truyền chuỗi sự kiện. [notifyLogin](../../auth_notifications.go#L74) vẫn quyết định việc thông báo.

[Kiểm thử](../../modules/util/optional_arg_test.go) bằng `go test -race -run 'TestOptionalArg|TestAPIErrorNotFound' ./modules/util ./services/context`. Go 1.27.1 Linux amd64 với `-gcflags='github.com/datvtph41107/bescom...=-m'` xác nhận inline tại hai caller. Thử riêng bằng testing.AllocsPerRun(10000, ...) cho slice nil, một chuỗi rỗng và một chuỗi có chữ, cả cách cũ lẫn helper đều 0 allocs/run khi chọn chuỗi. Chưa đo latency hay cấp phát của cả request.

### Cách review một hàm

1. Từ một sự cố hoặc thao tác thật, chỉ ra thiếu cơ chế thì ai mất gì. Xác định caller đang dùng hay mới là target. Mở file và method hai phía cùng revision của từng repo; lịch sử PR giúp hiểu bối cảnh, không thay bằng chứng trong source.
2. Cho một input, theo giá trị qua từng tham số và dòng có tác dụng tới consumer, cả nhánh lỗi. Chỉ ra output người học/client thấy và output phục vụ debug. Phân biệt kết quả dự đoán với output đã chạy. Khi hướng dẫn, đưa đoạn nhỏ tại đúng file, giải thích lệnh, để người dùng tự viết và review diff. Không tự tạo test/lab hay đổi code.
3. Giữ cách tổ chức và API tương ứng. So sánh cách cũ với phương án Go hiện có trên cùng dữ liệu. Ví dụ AppendFormat thay itoa cho giờ phải bảo toàn padding, flags, UTC và microseconds. Không suy ra ít allocation hay nhanh hơn từ số dòng. Nếu đổi contract, ghi lý do, caller bị tác động, tương thích, cách kiểm tra và trạng thái quyết định trước khi đổi.
4. Đóng phạm vi khi đã trả lời vấn đề, nêu phần chưa kiểm chứng và cách quay lại caller gốc. Không thay cả framework từ một ví dụ.

<a id="logging-sources"></a>
### Bản đồ source đối chiếu và đầu ra

Gitea pin cho nhánh API/log là [fab4e500](https://github.com/go-gitea/gitea/tree/fab4e500b9f56b928569a22847f72e62b1bd2c11). Phần router cũ dùng v1.24.7, không trộn hai revision.

| Nơi tiêu thụ | Căn cứ Gitea | Target BESCOM và giới hạn |
|---|---|---|
| JSON và lỗi HTTP | [Base.JSON](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/base.go#L97-L103), [APIError](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go#L85-L117) | Log lỗi encode và sự cố hệ thống tại nơi có ý nghĩa. Không ghi trùng nguyên nhân ở mọi tầng. Tách log nội bộ, status, message công khai và tài liệu. |
| Contract logging | [logger_global.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_global.go#L20-L64), [LoggerImpl.Log](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L195-L239) | Giữ log.Info(format, args...), log.Error, log.ErrorWithSkip(skip, format, args...), log.GetLogger(name). Skip chọn vị trí gọi; không tái tạo nơi lỗi ban đầu. Panic cần stack riêng. |
| Cơ chế | [Manager](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/manager.go#L15-L90), [SendLogEvent](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L39-L69), [setting/log.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/log.go#L207-L258) | Tách khởi tạo sớm, cấu hình theo môi trường, named logger và writer. Manager quản lý vòng đời, dùng chung destination. Xem xét nghẽn, mất log, đóng và flush nếu buffer. Không mặc định cần mọi primitive concurrency. |
| Hiển thị | [Flags](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/flags.go#L22-L89), [EventFormatTextMessage](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/event_format.go#L90-L204), [TTY](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/color_console_other.go#L14-L20) | Giữ hợp đồng Event, WriterMode, Flags, EventFormatter. Mẫu với stdflags là `2026/12/17 08:30:01 .../workspace/settings.go:42:GetSettings() [E] status=503`. Đường dẫn từ caller, tên logger dành cho điều phối. Nhãn đầy đủ và microseconds là tùy chọn. ERROR đỏ, WARN vàng khi bật màu. Đích vận hành là phát hiện terminal, giữ file, JSON, redirect và CI sạch mã màu. |
| Từng tầng | [Router](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/web/routing/requestinfo.go#L15-L30), [Access](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/access_log.go#L99-L118), [XORM](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/log.go#L17-L33) | Phân biệt default, router (trạng thái request), access (kết quả, status/bytes), database. [Logger db](#database-log) dùng pgx.QueryTracer với nhãn thao tác Workspace Settings. |

### T01 · Từ recovery đến một dòng log

1. [handlePanic](../../routers/common/recovery.go) giữ nguyên nhánh ErrAbortHandler. Với panic khác, truyền method qua %q, tên kiểu thay cho giá trị panic và [Stack(0)](../../modules/log/stack.go). Dòng đầu chỉ nơi xử lý, frame sau runtime.gopanic giúp tìm nơi phát sinh. Tối đa 64 frame. Khác [Stack của Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/stack.go), không đọc source trên máy triển khai, không in địa chỉ hay đối số. Mất nội dung dòng code, cần tra đúng revision khi điều tra.
2. [Error](../../modules/log/logger_global.go) gọi Log(1, ERROR, ...). Log cộng 1 và [LoggerImpl.Log](../../modules/log/logger_impl.go) dùng runtime.Caller(3) để qua LoggerImpl.Log, Log và Error. ErrorWithSkip(1, ...) bỏ thêm một hàm bọc. Ngưỡng INFO chặn DEBUG trước khi lấy caller và định dạng. Go vẫn tính đối số tại nơi gọi trước khi vào hàm.
3. [prepareArgs](../../modules/log/logger.go) dùng LogString cho đối số trực tiếp, kể cả khi dùng %#v. URL HTTP(S) truyền riêng mất userinfo, query và fragment. Không dựa vào cơ chế này để lọc path, cấu trúc lồng nhau, lỗi thô hay thông tin riêng tư. ColoredValue chỉ phục vụ hiển thị. Chỉ truyền dữ liệu được phép ghi.
4. [Flags](../../modules/log/flags.go) phân biệt mặc định và none. [Formatter](../../modules/log/event_format.go) dùng cùng logic dựng text cho logger và EventFormatTextMessage. Đường dẫn [trong project](../../modules/log/init.go) rút từ tiền tố của chính binary. Khi không nhận diện được tiền tố, chỉ hiện tên file. Medfile có thể trùng hậu tố, chọn longfile để điều tra. Màu có thể bật qua WriterMode. Logger ban đầu ghi đồng bộ vào stderr, dùng [CanColorStderr](../../modules/log/color_console.go) và có thể bị chặn bởi đầu ra chậm. Không retry nếu stderr ghi lỗi.
5. Giữ INFO dưới dạng printf. Ví dụ `log.Info("status=%d aborted=%t", 503, false)` tạo message `status=503 aborted=false`. [slog](https://pkg.go.dev/log/slog) coi đối số tiếp theo msg là thuộc tính. Nếu cần lọc theo status dạng số, giữ dữ liệu có tên ngay ở caller như [ingress](../../ingress.go#L72-L85), đánh giá slog.Attr và JSONHandler trước khi thêm API. Không parse ngược chuỗi và không thay hợp đồng hiện tại. Chưa chọn JSON hoặc thay đổi ingress.

<a id="log-delivery"></a>
### T01 · Ghi lỗi, dừng tiến trình và lưu lịch sử · F04.04.03.05.05–06

**Xác định nơi mất dữ liệu.** [Run](../../modules/log/event_writer_base.go) dùng checkedOutput để bổ sung io.ErrShortWrite nếu output trả sai số byte nhưng không báo lỗi. [Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/event_writer_base.go#L99-L112) chỉ kiểm tra err và fallback có kèm message. BESCOM không gửi lại payload. Nếu console dùng stderr, bỏ qua fallback cho lỗi Write của chính stream đó. Writer khác chỉ báo kiểu lỗi. Mỗi event lỗi tăng WriteFailures một lần. Đọc bộ đếm qua writer.Base() khi còn giữ writer. Chưa xuất metrics ra ngoài process.

| Quan sát | Ý nghĩa | Giới hạn |
|---|---|---|
| Dropped() | Tổng số mất do hết chỗ cho level đó | Không đếm lỗi I/O |
| DroppedErrors() | Phần ERROR trở lên trong Dropped() | Không cộng hai số |
| WriteFailures() | Worker gặp lỗi khi ghi event | Write đang kẹt chưa trả lỗi. Không đếm lỗi Close |
| DrainTimeouts() | Hết hạn chờ worker | Không thể ngắt một Write đang chặn |
| [DrainStatus()](#log-05-03) | Số event chờ, phần ERROR, level đang ghi và trạng thái dừng của writer | Chỉ kết luận số chưa chuyển cho output khi Stopped |

**Kết thúc.** [main.go](../../main.go) đăng ký dừng logger trước các cleanup khác. Nếu ứng dụng gặp lỗi và stopLogging trả false, không chờ thêm một lần ghi đồng bộ vào stderr. Nếu chưa timeout, một timer ở biên process giới hạn lần ghi lỗi cuối trong 2 giây sau cleanup. Không cam kết toàn bộ shutdown dưới 2 giây. Trạng thái trả về phụ thuộc kết quả ứng dụng. Một timeout khi dừng bình thường không tự gây lỗi cho [mẫu service](../../deploy/bescom.service) có Restart=on-failure. Không dùng làm kênh kiểm toán bảo đảm ghi đủ.

**Thực nghiệm lưu log.** Cùng binary Linux amd64, thư mục tạm, DEBUG, DATABASE_URL sai cú pháp. Mỗi lượt phát sinh một DEBUG và một ERROR. Dữ liệu bên dưới là kết quả của ca thử, không phải cấu hình dung lượng đề xuất.

| Nơi nhận stderr | Kết quả | Ai giữ lịch sử |
|---|---|---|
| PTY, 3 process | Mỗi lượt có 2 dòng, thư mục làm việc vẫn rỗng | Terminal hoặc công cụ ghi phiên nếu có |
| Bash 2>>bescom.log, 3 process | 6 dòng, 522 byte, đọc lại được 3 lỗi | Người chạy quản lý file và dung lượng |
| Supervisor 4.3.0, 8 lượt khởi động lại cả trình quản lý và process | Sau lượt 8, file hiện tại trống và hai bản xoay vòng 348 byte mỗi bản giữ tổng cộng 4 lỗi gần nhất | Trình quản lý thu stderr và xoay file |

Supervisor chạy độc lập trong thư mục tạm, không có control server. Dùng autostart=true, autorestart=false, startsecs=0, stderr_logfile_maxbytes=320 và stderr_logfile_backups=2 để ép rotation. Có lúc file vượt ngưỡng trước khi xoay. Cần tìm cả bản lưu. Không đưa Supervisor vào dependency BESCOM. [Mẫu systemd](../../deploy/README.md) chưa triển khai. Cần kiểm tra đích stderr, khả năng tìm lại sau restart, quyền đọc và chính sách giữ log trên môi trường thực trước khi kết luận.

**Tái hiện với Bash** từ root đã tạo mã sqlc. Chỉ dùng dữ liệu thử trong thư mục tạm. Dự kiến mỗi lần exit 1 trước kết nối DB. Lệnh cuối đếm 3 lỗi trong file.

```bash
(
  umask 077
  d=$(mktemp -d) || exit 1
  go build -mod=readonly -o "$d/bescom" . || exit 1
  cd "$d" || exit 1
  run_demo() {
    env -i APP_ENV=local LOG_LEVEL=debug NO_COLOR=1 \
      SMTP_TLS_MODE=none SMTP_HOST=127.0.0.1 SMTP_PORT=2525 \
      SMTP_FROM=check@example.invalid DATABASE_URL='postgres://%zz' \
      AUTH_OTP_KEY="$(openssl rand -hex 32)" ./bescom
  }
  run_demo || test "$?" = 1 || exit 1
  for i in 1 2 3; do
    run_demo 2>>bescom.log || test "$?" = 1 || exit 1
  done
  pwd
  grep -cF '[E]' bescom.log
)
```

<a id="log-level"></a>
### T01 · Ngưỡng console khi khởi động · F04.04.03.05.04

- [Gitea loadLogGlobalFrom](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/log.go#L35-L39) mặc định INFO. [loadLogModeByName](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/log.go#L126-L134) cho phép từng writer kế thừa hoặc ghi đè. [LevelFromString](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/level.go#L110-L116) trả INFO nếu không nhận diện được tên.
- BESCOM có một writer mặc định. [config.go](../../config.go) dùng loadEnv hiện có và LookupEnv. [LOG_LEVEL](../../.env.example) đọc từ process trước .env. Thiếu biến dùng INFO, có biến thì bỏ khoảng trắng hai đầu, bỏ phân biệt hoa thường và nhận trace, debug, info, warn, warning hoặc error. Sai tên hoặc rỗng thì dừng khởi động để tránh âm thầm chạy sai ngưỡng. Không nhận fatal, none và undefined. Đổi giá trị cần khởi động lại.
- [main.run](../../main.go) truyền mức đã kiểm tra cho console khi StartDefault. DEBUG cho thấy ứng dụng bắt đầu mở pool, INFO báo khi kết nối được xác minh. Từ WARN trở lên các dòng INFO về vòng đời sẽ bị lọc. Không ghi URL, tham số kết nối hay giá trị LOG_LEVEL sai. Ngưỡng này không điều khiển bootstrap, standard log, slog hoặc writer riêng. Giữ nguyên giới hạn môi trường production.
- [TestLogLevelEnv và TestStartupLogLevel](../../config_logging_test.go) kiểm tra parser và chạy main trong process riêng tại thư mục tạm với URL database sai cú pháp. Từ root đã tạo mã sqlc, chạy `go test -race -v -run 'Test(LogLevelEnv|StartupLogLevel)' .` để quan sát từng ca.

<a id="default-logging"></a>
### T01 · Logger mặc định và recovery · F04.04.03.05.02–03

1. [Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/manager.go#L29-L50) lưu con trỏ mặc định và tra logger theo tên. [Setting](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/log.go#L217-L258) thay tập writer trên logger có context. Trong BESCOM, bootstrap ghi thẳng ra stderr. installWriters bỏ qua logger thiếu context nên thay danh sách writer tại chỗ không chuyển được đường ghi.
2. [StartDefault](../../modules/log/logger_global.go) tạo logger riêng rồi công bố con trỏ nguyên tử. Con trỏ nil chọn bootstrap. Thiếu writer hoặc cài hai lần là lỗi lập trình. Nếu xung đột, đóng logger vừa tạo trước khi panic. [main.run](../../main.go) dùng cfg.LogLevel (mặc định INFO) và màu theo terminal sau loadConfig và kiểm tra môi trường. Không chuyển hướng standard log hay slog của package khác. Không thay router hiện hành.
3. Worker có context riêng để tín hiệu dừng HTTP không hủy queue. Dừng producer trước. Thứ tự defer giúp đóng server, dừng retention và đóng pool trước khi dừng logging. Hàm dừng trả đường ghi về bootstrap, đóng logger cũ và chờ tối đa 2 giây cho cả đợt. Gọi lại nhận cùng kết quả. false báo timeout, true chỉ xác nhận không hết hạn chờ. run giữ exit code cũ và không ghi ngược cảnh báo vào stderr có thể đang nghẽn. Xem [xử lý lỗi cuối](#log-delivery) khi stderr bị chặn. Sự kiện đang format lúc đóng, queue đầy hay I/O lỗi vẫn có thể mất.
4. [TestDefaultHandoff](../../modules/log/logger_global_test.go) kiểm tra hai chiều. [TestRecoveryUsesOperationalLogger](../../routers/common/recovery_logging_test.go) gắn writer bộ nhớ và gọi middleware bằng httptest. Đây là consumer kiểm thử của luồng song song. Chưa xác nhận router chính đi qua middleware này.

<a id="async-logging"></a>
### T01 · Logger bất đồng bộ · F04.04.03.04.10.01

[NewLoggerWithWriters](../../modules/log/logger_impl.go) nhận context ứng dụng và các writer riêng, mới tạo, tên khác nhau. Mỗi writer chạy một lần. Giữ nguyên cấu hình khi đã giao quyền sở hữu. [Console](../../modules/log/event_writer_console.go) nhận WriterConsoleOption bằng value, mượn stream qua [NopCloser](../../modules/util/io.go). Chỉ đăng ký provider lúc init. Tính lại ngưỡng Level và StacktraceLevel thấp nhất riêng biệt khi thay danh sách writer. Tạo logger này không thay đổi logger mặc định.

```go
w := log.NewEventWriterConsole("errors", log.WriterMode{
    Level: log.ERROR, Colorize: log.CanColorStderr,
    WriterOption: log.WriterConsoleOption{Stderr: true},
})
logger := log.NewLoggerWithWriters(appCtx, "api", w)
defer logger.Close()
logger.Log(0, &log.Event{Level: log.ERROR}, "status=%d", 503)
```

1. Theo [Gitea SendLogEvent](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L38-L68), Log chuẩn bị caller, text và đối số trên goroutine gọi. Mỗi lời gọi đang chạy cần Event riêng. SendLogEvent nhận event đã chuẩn bị, giữ một bản chụp chỉ đọc không có đối số cho mọi worker. Bỏ qua writer dưới ngưỡng trước khi format. Formatter phải trả buffer riêng. Expression áp dụng khi worker lấy sự kiện ra, regex sai sẽ cảnh báo rồi bỏ lọc.
2. RWMutex bảo vệ cấu hình và danh sách worker. [Kiểm tra ngưỡng và gửi](#log-05-01) dùng khóa ghi để đồng bộ producer với nhau và với thao tác đóng queue. Worker báo số mất trên stderr khi có thể. Không dùng cho dữ liệu bắt buộc ghi đủ.
3. Dừng producer rồi gọi Close trước khi hủy appCtx. Close chặn gửi mới, đóng các queue một lần và chờ tối đa 2 giây chung cho các worker, khác mốc từng writer của [Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/event_writer_base.go#L161-L169). Sự kiện còn đang format có thể chưa tới mọi writer khi đóng. Cancel có thể bỏ bản ghi còn chờ và không ngắt được Write đang nghẽn. DrainTimeouts() đếm số lần hết hạn chờ, kể cả khi gỡ hoặc thay writer.

#### Thêm và thay writer riêng trong lúc chạy

- [Gitea AddWriters và addWritersInternal](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/logger_impl.go#L89-L117) giữ khóa khi gỡ và chờ từng writer riêng. [LoggerManager](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/manager.go#L108-L125) quản lý writer dùng chung bên Gitea. BESCOM hiện chỉ hỗ trợ writer riêng.
- [AddWriters](../../modules/log/logger_impl.go) giữ tên khác, thay tên trùng và bỏ qua việc khởi động lại cùng instance. updateWriters đọc getter trước khóa. Trùng tên trong cùng đầu vào hoặc cấu hình thiếu là lỗi lập trình. installWriters giữ khóa ghi, sao chép map để các producer có thể duyệt bản cũ, chỉ công bố cấu hình khi giành được quyền sở hữu mọi writer mới. Xung đột khiến cả đợt bị từ chối và cảnh báo qua fallback. Writer đã gỡ không thể dùng lại. Logger đã đóng hay context đã hủy bỏ qua cập nhật hợp lệ.
- Logger đóng queue cũ dưới khóa, khởi động worker mới và cập nhật ngưỡng. Sau khi nhả khóa, caller chờ tối đa 2 giây chung cho đợt. Close theo dõi cả worker đã gỡ đang ghi. Cách này tốn thêm bản sao map khi thêm writer và cho phép đầu ra cũ và mới ghi xen kẽ. Caller phải chọn đầu ra an toàn nếu có ghi đồng thời.
- [TestReplacedDuringFormat](../../modules/log/logger_lifecycle_test.go) kiểm tra producer đang format cho writer vừa bị thay. Trước khi gửi, producer giữ khóa đọc và so sánh con trỏ base hiện tại với bản đã đọc. Nếu khác thì bỏ qua đích cũ, không chuyển sự kiện sang đích mới và không tính là đầy queue.

## Hồ sơ router trước đây — 2026-12-14

Evidence base BESCOM dev `7528c3aea98b6af6fc8497bf8786c90b1283d1b2`; Gitea tag `v1.24.7`. Sections 1–6 and AE-R01 below are dated evidence. For current policy and queue use the links above. In particular the absence of Chi at that older base is historical.

## 1. Authority and scope

User directions (ACCEPTED as scoped working decisions; see DECISIONS):
- Preserve the existing backend and router; build the new architecture alongside it, verify before cutover, remove old code gradually only with evidence of no remaining callers. No mass refactor, schema change, migrations, reset, deployment or feature expansion.
- User personally writes code; agent reads actual source, explains each component independently, reviews and supports verification. User approved top-level routers/ and modules/ and reports creating them locally; local Gitea clone also reported. Neither local state nor clone revision verified. Do not treat directory creation as proof of working code.
- Gitea is primary architectural/source reference, not a mandatory clone. Compare actual mechanism and its costs with standard HTTP/Chi and existing BESCOM. Develop through real problems, not a prebuilt Core checklist or synthetic language labs.
- First concrete target: routers and existing getWorkspaceSettings(w http.ResponseWriter, r *http.Request). New implementation in parallel; existing endpoint behavior is a comparison baseline, not unconditional business truth.
- Use a shared numeric application error-code contract (user preference accepted); exact numbers, registry, names, schema and HTTP mapping still PROPOSED. Do not assign five-digit ranges as if approved.
- Each turn one bounded component: problem -> requirement -> existing mechanism -> source-backed comparison -> minimal implementation -> verification -> decision when enough. Identify actual limitations; stop before unrelated work.

No new UC/BR/DR/TW/ENG definitions or approval. Preserve Chapter 12.17 vocabulary, 65 UC / 23 BR / 77 proposed DR / 5 TW / 15 ENG. Personal Workspace exclusive to User; Team owns collaboration authority (BC-D31); resource sharing is not membership. Current account, tab and workspace scope are independent. UC-43/51/54 and R02.16 remain open. Relevant ENG-04/05/06/07/08/09/10/14/15. SQLC Store and current DB runtime history unchanged; prior S08 execution covers only its documented closure cases.

## 2. Verified static observations in BESCOM

| Source at evidence base | Observed mechanism and implication |
|---|---|
| [router.go](https://github.com/datvtph41107/bescom/blob/7528c3aea98b6af6fc8497bf8786c90b1283d1b2/router.go#L11) | Root newRouter uses http.NewServeMux, full-path registrations and authService methods; wrapped with withMailLocale, sessionTransport, captureMatchedRoute. GET /api/v1/me/workspaces/{id}/settings at L81. Preserve wrappers and routing semantics (including method/path params, 404/405, slash and HEAD) when comparing Chi. |
| [workspace.go](https://github.com/datvtph41107/bescom/blob/7528c3aea98b6af6fc8497bf8786c90b1283d1b2/workspace.go#L211) | getWorkspaceSettings parses r.PathValue("id"), invalid -> 400 invalid_workspace; workspaceRequest -> workspaceTransaction -> sessionTx, membership, kind, view; returns workspace raw JSON, role, optional teamAccessExpiresAt. Team grant absence is tolerated for settings read, not general Team work; unexpected grant query error propagates. |
| [workspace.go](https://github.com/datvtph41107/bescom/blob/7528c3aea98b6af6fc8497bf8786c90b1283d1b2/workspace.go#L18) | writeWorkspaceError maps pgx.ErrNoRows to workspace_not_found; possible loss of exact query meaning. workspaceMembership locks Team (if applicable) then Workspace and resolves canonical role. Do not bypass existing session or transaction authority for convenience. |
| [user.go](https://github.com/datvtph41107/bescom/blob/7528c3aea98b6af6fc8497bf8786c90b1283d1b2/user.go) / session.go / account_security.go | authService owns unrelated auth and Team/Workspace behavior; work semaphore cap 4 shared for admitted sensitive mutations. Static inference: concurrent login work may block unrelated admitted operations; no production reproduction. GET/HEAD workspaceRequest uses bearerHash, mutations securityActor. sessionTx revalidates session under existing lock discipline. |
| [http.go](https://github.com/datvtph41107/bescom/blob/7528c3aea98b6af6fc8497bf8786c90b1283d1b2/http.go) / ingress.go | Existing strict JSON helper (16 KiB, unknown fields/trailing JSON checks), status response, requestError, request ID, matched route capture, response status tracking, logging and recovery. Not a blank slate. |
| [registration.go](https://github.com/datvtph41107/bescom/blob/7528c3aea98b6af6fc8497bf8786c90b1283d1b2/registration.go) | Verification transaction may commit before email delivery fails; 503 delivery_failed carries browser token and retry timing/header. Do not erase outcome metadata, assume rollback, or auto-retry mutations. |
| [database.go](https://github.com/datvtph41107/bescom/blob/7528c3aea98b6af6fc8497bf8786c90b1283d1b2/database.go) / db/sqlc/exec_tx.go | pgx pool, explicit transactions, cleanup rollback context, SQLSTATE/constraint checks. databaseError sanitizes diagnostics and may lose original type; preserve causes when needed, do not publish raw DB detail. |
| [go.mod](https://github.com/datvtph41107/bescom/blob/7528c3aea98b6af6fc8497bf8786c90b1283d1b2/go.mod) | Go 1.27.1 declared; Chi not yet in remote go.mod; do not claim installed/build verified. |

These findings are static source evidence, not runtime, security, latency, concurrency or acceptance measurements. Prototype is not accepted design authority.

## 3. Gitea primary source findings

Source tag v1.24.7 inspected; local checkout version unknown. Use pinned links below; read exact methods before adopting.

| Source | Mechanism / value / trade-off |
|---|---|
| [modules/web/router.go](https://github.com/go-gitea/gitea/blob/v1.24.7/modules/web/router.go#L42) | Router has private chiRouter *chi.Mux, curGroupPrefix string, curMiddlewares []any. NewRouter calls chi.NewRouter. Group saves prefix/middleware slice, appends scope, executes declaration function, restores prior scope. These are construction-time state, not per-request state. getPattern combines prefix and normalizes trailing slash. Methods uses Chi With/Method; Combo supports same-path method declarations. Chi already groups/matches; wrapper justified only by actual application declaration/execution needs. |
| [modules/web/handler.go](https://github.com/go-gitea/gitea/blob/v1.24.7/modules/web/handler.go) | toHandlerProvider adapts stdlib middleware or reflection-called functions; registered ResponseStatusProvider resolves typed contexts; preCheckHandler validates supported args and no returns at registration. After adapted function returns, calls next only if no response written. It does not stop the running function. Startup checks rather than typed compile-time matching; no automatic form argument injection. |
| [routers/common/middleware.go](https://github.com/go-gitea/gitea/blob/v1.24.7/routers/common/middleware.go#L25) | Protocol middleware ordering: Chi path, request context/recovery, trusted proxy conditional, logging. RequestContextHandler tracks lifecycle/tracing/cache and multipart cleanup. |
| [modules/reqctx/datastore.go](https://github.com/go-gitea/gitea/blob/v1.24.7/modules/reqctx/datastore.go) | RequestContext embeds context.Context and RequestDataStore; preserves derived cancellation/deadline; mutable request values, cleanup registry and process tracking. ContextData map[string]any explicitly not thread-safe. Do not introduce registry/process manager absent real need. |
| [services/context/base.go](https://github.com/go-gitea/gitea/blob/v1.24.7/services/context/base.go) / [api.go](https://github.com/go-gitea/gitea/blob/v1.24.7/services/context/api.go) | Base embeds RequestContext, Req, Resp, Data, Locale; APIContext adds Doer, auth flags, visited ContextUser, Repo/Org/Package, cache. APIContexter initializes per request; provider registration avoids lower web importing higher API context. Different lifetime from pool/config/transaction. |
| [routers/api/v1/api.go](https://github.com/go-gitea/gitea/blob/v1.24.7/routers/api/v1/api.go#L892) | Application route declarations compose security headers, optional CORS, APIContexter, apiAuth, eligibility, token scopes, resource assignment, authority and binding. repoAssignment at L137 loads owner/repo and permission, can conceal existence; reqAdmin/reqToken gates; this is application boundary, not all domain invariants. |
| [API bind](https://github.com/go-gitea/gitea/blob/v1.24.7/routers/api/v1/api.go#L762) | REST bind[T] creates new(T), binding.Bind, first error 422, stores form via web.SetForm; handler reads web.GetForm(ctx).(*T). HTML web.Bind has different form/template validation behavior. Typed adapter is a candidate alternative, not implemented. |
| [repo.CreateUserRepo](https://github.com/go-gitea/gitea/blob/v1.24.7/routers/api/v1/repo/repo.go#L241) | Explicit service error classification to 409/422/500; converts model to response DTO. Reload failure branch writes APIErrorInternal but lacks return before success rendering; static risk only, not reproduced. |
| [services/context/response.go](https://github.com/go-gitea/gitea/blob/v1.24.7/services/context/response.go) | Response wraps http.ResponseWriter; status, written size, before hooks, Flush. Repeated WriteHeader guarded, body writes not automatically stopped. Base.JSON writes status then encodes, logs encoding failure. Avoid claiming response state guarantees full control flow. |
| [services/convert/user.go](https://github.com/go-gitea/gitea/blob/v1.24.7/services/convert/user.go) / [repository.go](https://github.com/go-gitea/gitea/blob/v1.24.7/services/convert/repository.go) | DTO conversion separates model from API and filters private user fields by viewer; some repo conversion performs reads. Make I/O explicit instead of assuming converters pure. |

## 4. HTTP research conclusions (candidates, not implementation)

HTTP-D01: Chi routing engine; no new matcher. HTTP-D02: router declares scope/conditions, composes preparation/enforcement and dispatch, does not own transaction or business rule. HTTP-D03: typed request APIContext (actor, request, response, ID as needed), no service locator or global active workspace; pass Go context plus explicit inputs to operations. HTTP-D04: typed generic JSON adapter can infer input/output and return http.HandlerFunc; no reflection by default; Go generic functions, not methods with independent type parameters. Native HTTP remains available for redirects/streaming/special outcomes. User's immediate target signature GetWorkspaceSettings(ctx *APIContext) is illustrative, not a final contract. Do not impose generic adapter before first real need.
HTTP-D05: separate decode/binding/normalization/field validation/business invariants/DB integrity. encoding/json + validator/v10 candidate, not selected dependency. Preserve existing limits and semantics; distinguish missing/null/zero/unknown/duplicate/trailing fields. Field errors for frontend/i18n, no password normalization by default, no arbitrary DB validation inside tags.
HTTP-D06: operations interpret cause (e.g. no rows != universally 404); preserve cause, classify meaning, map HTTP at boundary, sanitize and log once as appropriate. Numeric code preference accepted, implementation open. HTTP-D07: direct DTO success candidate; structured errors; no universal envelope or Swagger URL required by default; actual response compatibility before change. Gitea APIError renders message and Swagger documentation URL, not a domain error; APIErrorInternal hides message in prod for non-admin, logs; NotFound may include errors:null or other shape. HTTP status expresses protocol; application numeric code identifies specific condition for FE action/i18n. No stable numeric allocation adopted. Gitea success 200/201 direct DTO, 204 no body; errors 401/403/409/422 message/url, 404 special, 500 internal. No claim Gitea contract fully consistent. No performance claims without measurement.

## 5. Development sequence and verification

T01.01 Router engine · [Router và NewRouter đã triển khai](#chi-router). Tiếp theo là ServeHTTP. Các số dưới đây mô tả thứ tự nghiên cứu ban đầu, xem TODO cho công việc hiện hành.
- T01.02 Group/Route/middleware declaration; only add construction state if actual API needs it.
- T01.03 Handler adaptation and context on actual endpoint; settle typed signature and dependency injection from demonstrated need.
- T01.04 Write parallel GetWorkspaceSettings (same real request/operation). Do not migrate all handlers or create a framework upfront.
- T01.05 Compare source and actual old/new behavior. Establish isolated safe test route/server or in-process HTTP comparison when explicitly agreed; don't change active endpoint before verification. Check valid/invalid ID, absent/expired session, unauthorized/missing resource, Personal owner, Team member settings with/without grant, DB failure, cancellation, JSON fields/status/headers, matched route, middleware chain, route edge cases. Respect ENG-06 authority and transaction checks. Avoid live data, migration/reset or speculative benchmark. Record actual commands and outcomes; no artificial tests claimed.
- T01.06 After explicit cutover authorization and passing comparison, route endpoint through new path; retain rollback path as needed.
- T01.07 Remove obsolete code only after verified callers/behavior; separate approval for broad removal.

Sequence is provisional, ordered by dependency discovered in code, not an obligation to implement every abstraction. Original research AEL/EP remains historical evidence; active work pointer T01 supersedes earlier EP-01 pointer without closing unresolved decisions.

## 6. Handoff / evidence

Remote dev inspected at evidence SHA above. User reports local routers/ and modules/ directories and local Gitea clone; no tracked paths under those directories at base. Historical WSL MCP attempt was disconnected; user now explicitly prohibits WSL MCP; no local inspection, code write, build, test, runtime comparison, migration or cross-account acceptance executed in this checkpoint. Status NOT_RUN for all new checks. Current update is documentation, not code delivery. Provide small snippets/commands with purpose for the user to run locally when relevant; do not invent checkout state or attempt WSL MCP. Current policy: see [T01-D05](../../DECISIONS.md#t01-current).

New agent reads AGENTS, README, HANDOFF, TODO, DECISIONS and this file at same dev SHA. Read relevant requirement and exact source (including local diff only if supplied or authorized). First response report reconstructed state, source revision, access limits, accepted vs candidate, current target, next bounded step, no automatic changes. Follow repository AGENTS.md and agent-bootstrap.md; no external operating guide dependency. User leads implementation; no blanket authority to edit. Preserve old code and unrelated work. Verify each actual milestone before advancing.


## Follow-up source correction (AE-R01, 2026-12-14)

At Chi v5.2.2 [mux.go](https://github.com/go-chi/chi/blob/v5.2.2/mux.go#L472-L478) invokes setPathValue when supportsPathValue; [path_value.go](https://github.com/go-chi/chi/blob/v5.2.2/path_value.go) calls r.SetPathValue for Go >=1.22 and !tinygo, while fallback is no-op. Prior cold-start report's inference of incompatibility was incomplete. BESCOM declares Go 1.27.1; do not assume PathValue will fail with this version of Chi, nor claim runtime acceptance. Exact selected dependency and path/method behavior still require T01 comparison. No expansion of NewRouter scope.
