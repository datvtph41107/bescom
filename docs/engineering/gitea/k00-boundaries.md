# K00.03 · Biên hệ thống của BESCOM và Gitea

[Master Plan 03](master-plan-03.md) · Phân tích tĩnh · 18/12/2026 · [BESCOM dev 12400418](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/docs/engineering/ael-01-architectural-drivers.md#L103-L113) · [Gitea fab4e500](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/README.md#L16-L19)

**Câu hỏi quyết định.** Khi người dùng bấm một nút, thành phần nào có đủ dữ kiện để quyết định, quyết định đó còn đúng đến khi nào và nếu thao tác bị ngắt thì kết quả nào còn tồn tại?

K00.02 đã phân biệt xem Settings, mở Workspace và lưu ghi chú. K00.03 lần theo các điểm giao dữ liệu của ba thao tác ấy. Gitea bổ sung các trường hợp mà một giao dịch DB không kiểm soát hết kết quả. Phân tích tĩnh tại hai revision nêu trên, các ca thử ở cuối chưa chạy. Không thay đổi code, Git hoặc dữ liệu.

## 1. Đọc bản đồ theo dữ kiện

| Dữ kiện cần biết | Ai cung cấp ban đầu | Nơi có căn cứ quyết định | Giới hạn |
| --- | --- | --- | --- |
| Tab muốn tiếp tục phiên nào | Tab gửi ID phiên dự kiến | BESCOM so ID với phiên liên kết qua hai cookie | Khớp liên kết chưa chứng minh phiên còn hoạt động |
| Ai thực hiện việc này | HTTP mang chứng thực | Backend kiểm tra phiên hoạt động trong giao dịch, lấy user ID từ phiên | Quyền của người đó còn tùy Workspace và hành động |
| Có được vào Team lúc này | Người dùng chọn Workspace | Backend xét vai trò, tình trạng phiên và grant trong PostgreSQL | Xem Settings thành công không cấp grant |
| Ghi chú thuộc về ai và nguồn nào | Người học nhập nội dung, chọn tài liệu | Backend xác định tác giả, kiểm tra Personal, quan hệ Workspace–resource và nội dung nguồn | ID tài liệu hợp lệ ở nơi khác chưa đủ |
| Ghi chú đã tồn tại chưa | Giao diện có bản nháp | PostgreSQL giữ bản ghi sau commit, API đọc lại theo phạm vi | Mất phản hồi làm phía gọi thiếu bằng chứng |
| Nhánh đang trỏ đến commit nào | Gitea có bản ghi nhánh trong DB | Kho Git giữ ref thực tế, handler đối chiếu Git | DB có thể chưa đồng bộ |
| Runner có thể nhận job không | Runner cung cấp thông tin nhận dạng và phiên bản tác vụ | Gitea xác thực, đọc lại runner, xét điều kiện và ghi nhận phân công | Phân công và thực thi là hai kết quả riêng |
| Bên nhận webhook đã xử lý chưa | Gitea biết đã thử gửi và có thể nhận phản hồi | Dịch vụ đích biết tác động trong hệ thống của mình | Timeout để ngỏ tác động bên đích |

Quyền sở hữu nghiệp vụ và nơi giữ bản ghi là hai câu hỏi riêng. Ví dụ, người học sở hữu nội dung ghi chú cá nhân trong ca này. PostgreSQL giữ bản ghi. Backend áp điều kiện ai được đọc hoặc sửa. Trình duyệt quản lý bản nháp và quyết định phản hồi nào còn phù hợp để hiển thị.

## 2. BESCOM · Đọc Settings khi Team grant đã hết

**Yêu cầu.** [UC-49](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/docs/research/business-specification/user-context-register.md#L403-L407) tách thiết lập khỏi nơi làm việc. [BR-03](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/docs/research/business-specification/business-requirements-baseline.md#L67-L72) và [BR-21](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/docs/research/business-specification/business-requirements-baseline.md#L229-L234) buộc ta xét phạm vi và thay đổi theo thời gian.

Giữ nguyên thành viên, Team Workspace 42 và phiên hoạt động. Giả sử grant hết hạn, request hợp lệ và DB bình thường.

| Biên | Dữ liệu qua biên | Quyết định và consumer |
| --- | --- | --- |
| Tab → HTTP | [workspaceService](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/services/workspaceService.ts#L11-L13) chọn đường dẫn. [transport](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/core/http/transport.ts#L49-L52) gửi [X-Bescom-Session](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/config/http.config.ts#L2-L8). [fetch](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/core/http/request.ts#L60-L80) dùng credentials cùng origin. | ID trên header diễn đạt phiên tab đang mong đợi. Ca này dùng nhánh trình duyệt có cookie. |
| HTTP → Go | [sessionTransport](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/session_transport.go#L75-L102) xét loại transport và origin. [Nhánh đọc cookie](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/session_transport.go#L132-L147) đối chiếu ID, cookie ngữ cảnh và cookie phiên qua [GetBoundBrowserSession](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/session/browser_contexts.sql#L16-L23). | Sai liên kết hoặc lệch ID thì trả 401 trong nhánh này. Nếu khớp, Go gắn thông tin phiên đã đối chiếu vào request. |
| Go → giao dịch | [bearerHash](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/user.go#L253-L260) lấy hash đã gắn. [workspaceRequest](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace.go#L115-L151) đi tới [sessionTx](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/session.go#L147-L167), khóa ngữ cảnh trình duyệt nếu có, gọi [GetActiveSession](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/session/user_sessions.sql#L55-L67). | Truy vấn thứ hai xét thu hồi, hạn tuyệt đối, hạn không hoạt động và email đã xác minh. Hàm nghiệp vụ nhận phiên đang hoạt động. |
| Nghiệp vụ → quyền | [workspaceMembership và workspaceAccess](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace.go#L55-L114) tra [vai trò](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/workspace/workspaces.sql#L49-L62). [readWorkspaceSettings](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace.go#L374-L397) xem hạn grant là tùy chọn. [getWorkspace](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace.go#L202-L234) yêu cầu grant Team. | Settings trả 200, thiếu trường hạn. GET Workspace trả 403 team_access_required. Cả hai dùng GetWorkspaceView. GET Workspace trong handler này chưa tải nội dung học liệu. |
| HTTP → UI | [Settings](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/views/workspaces/WorkspaceSettings/WorkspaceSettings.jsx#L188) hiển thị hạn hoặc trạng thái thiếu grant. [useScopedRead](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/hooks/useScopedRead.ts#L44-L65) kiểm tra lần đọc còn hiện hành. | UI chỉ xử lý phiên hết hiệu lực theo [401 kèm invalid_session](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/core/http/error.ts#L29-L39). Không diễn giải 403 của Team thành hết phiên toàn tài khoản. |

**Điểm dễ bỏ qua.** [GetBoundBrowserSession](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/session/browser_contexts.sql#L16-L23) có thể tìm thấy hàng của phiên đã kết thúc. Nếu chỉ chuyển kết quả này thành một cờ đăng nhập rồi bỏ lần kiểm tra trong giao dịch, ta làm mất điều kiện có thật. Nếu hai tab đổi tài khoản, nhánh lệch ID cũng tránh xóa cookie mà phiên mới đang dùng. Đây là lý do đọc consumer của từng dữ kiện trước khi đưa thêm field vào APIContext.

**Quyền làm việc có thể thay đổi.** [POST access](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace.go#L313-L352) thử cấp rồi đọc lại grant. [Khóa chính](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/migrations/000019_create_workspace_session_grants.up.sql#L1-L7) gồm Workspace và phiên. [SQL cấp](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/workspace/workspace_session_grants.sql#L1-L38) bỏ qua xung đột. [SQL thu hồi](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/workspace/workspace_session_grants.sql#L72-L92) có thể tạo sẵn hàng đánh dấu thu hồi cho cả phiên chưa từng vào Team. Vì vậy giao diện thấy thiếu hạn chưa đủ để biết thử cấp có thành công. Đây là hành vi tại revision đang đọc.

### Gitea G07/G08 · Cùng là GET, dữ liệu có thể đến từ hai nguồn

[APIContexter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go#L182-L198) khởi tạo khung request. [Thứ tự middleware](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L967-L974), [apiAuth](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L883-L895), [phạm vi token](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L1578-L1580) và [repoAssignment](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L208-L226) cho thấy danh tính, phạm vi token và quyền repo được xác định ở các bước riêng. [GET repo](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L1270) và [GET branches](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L1344-L1351) dùng [hai điều kiện đọc](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L419-L437).

- [ListBranches](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/repo/branch.go#L315-L367) lấy danh sách từ DB rồi đọc commit của nhánh từ Git. Nếu nhánh vừa biến mất thì giảm tổng và bỏ qua. Lỗi Git khác đi theo nhánh lỗi nội bộ.
- Khi repo được đánh dấu có dữ liệu nhưng phép đếm trả 0, handler có thể gọi [SyncRepoBranches](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/repository/branch.go#L29-L49). Hàm đồng bộ có đường [thêm, cập nhật và loại nhánh trong DB](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/repository/branch.go#L151-L178). Người dùng yêu cầu xem danh sách, nhưng quá trình xử lý có thể sửa dữ liệu phụ trợ.

**Giới hạn suy rộng.** Quyền Code của Gitea và grant theo phiên của BESCOM phục vụ hai chính sách khác nhau. Điểm có thể học là xác định dữ kiện có thẩm quyền cho từng quyết định, kể cả khi action chỉ có tên “đọc”.

## 3. BESCOM · Lưu ghi chú cá nhân khi mất phản hồi

Đổi sang Personal Workspace, chủ sở hữu và văn bản tự tạo. [personalMaterialAccess](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace_materials.go#L14-L21) yêu cầu đúng loại Workspace và vai trò. Đây là ca độc lập với Team. [AEL-01](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/docs/engineering/ael-01-architectural-drivers.md#L103-L113) mô tả yêu cầu rộng hơn về nguồn, phiên bản, đồng thời và phục hồi.

```mermaid
sequenceDiagram
    participant UI as Reader
    participant GO as Go
    participant DB as PostgreSQL
    UI->>GO: Chọn tài liệu, gửi quote và body
    GO->>DB: Mở giao dịch, kiểm tra phiên và quyền
    GO->>DB: Đọc nguồn theo Workspace, tài liệu và chủ sở hữu
    alt Trích dẫn mơ hồ
        GO->>DB: Dừng trước INSERT, rollback
        GO-->>UI: 409 quote_not_unique
    else Ghi thành công
        GO->>DB: INSERT và COMMIT
        DB-->>GO: Commit thành công
        alt UI nhận và giải mã được
            GO-->>UI: 200, note_created và ID
            UI->>GO: Làm mới chi tiết nếu còn đúng phạm vi
        else Mất phản hồi
            GO--xUI: Không nhận được xác nhận
            UI->>GO: Đọc lại nếu kết quả chưa rõ và còn đúng phạm vi
        end
    end
```

1. [Reader](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/views/workspaces/Workbench/ReaderWorkspace.jsx#L69-L81) kiểm tra đoạn chọn để phản hồi ngay. [resourceService](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/services/resourceService.ts#L5-L19) truyền ID trên đường dẫn và nội dung trên body. [Router chính](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/router.go#L71-L88) chọn handler. Với POST, [securityActor](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/account_security.go#L25-L46) còn xét giới hạn tiếp nhận trước sessionTx.
2. [addWorkspaceNote](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace_materials.go#L90-L108) lấy tác giả từ phiên và [đọc lại văn bản](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/workspace/workspace_resources.sql#L75-L81) theo Workspace, tài liệu và chủ sở hữu. Quote rỗng là ghi chú toàn tài liệu. Quote khác rỗng phải xuất hiện đúng một lần. Không có hoặc lặp lại thì trả 409 trước khi ghi. Ngoài ra còn giới hạn số ghi chú.
3. [CreateWorkspaceNote](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/workspace/workspace_notes.sql#L7-L16) trả ID trong giao dịch. [emailTx và emailsTx](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/user.go#L144-L166) dùng [SQLStore.ExecTx](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/sqlc/exec_tx.go#L12-L34). Callback lỗi thì bỏ qua commit, defer thử rollback bằng context dọn dẹp riêng có hạn 5 giây. Callback thành công mới gọi Commit. Có ID từ INSERT vẫn chưa phải xác nhận commit.
4. [workspaceTransaction](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace.go#L135-L151) gọi [authJSON](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/http.go#L28-L35) sau khi giao dịch báo thành công. Lỗi ghi JSON có thể được log kèm request ID. Không có bước hủy bản ghi đã commit vì lỗi gửi phản hồi.
5. [decodeNoteCreated](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/schemas/resource.schema.ts#L30) đòi ID và trạng thái hợp lệ. [isMutationOutcomeUnknown](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/core/http/error.ts#L58-L65) phân loại kết quả chưa rõ. [reconcile](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/views/workspaces/Workbench/ReaderWorkspace.jsx#L52) yêu cầu đọc lại nếu còn đúng phạm vi. [Truy vấn chi tiết](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/query/workspace/workspace_resources.sql#L55-L71) lọc ghi chú theo tài liệu, Workspace và tác giả.

**Điểm phản biện.** [Migration](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/db/migrations/000023_create_workspace_notes.up.sql#L1-L13) mô tả nguồn bất biến ở phiên bản đầu. Không có cột vị trí hay phiên bản riêng trong bảng này chưa đủ để kết luận lỗi. Câu hỏi mở là lúc hỗ trợ nguồn thay đổi, [BR-10](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/docs/research/business-specification/business-requirements-baseline.md#L130-L135) sẽ giữ liên kết bằng cách nào. Tương tự, đọc lại giảm mơ hồ nhưng nếu hai ghi chú giống nhau cùng hợp lệ, nội dung giống nhau chưa chứng minh ghi chú nào thuộc lần gửi bị mất phản hồi.

## 4. Bốn biên bổ sung của Gitea

### G11 · Issue đã ghi, nhưng chưa chắc người gửi nhận được 201

[NewIssue](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/issue/issue.go#L40-L99) đặt phần tạo issue trong WithTx. [WithTx](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/context.go#L143-L176) dùng giao dịch có sẵn nếu có, nếu tự mở thì commit khi callback thành công. Sau khối này vẫn có xử lý mentions, thông báo và [đọc lại issue trước 201](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/repo/issue.go#L599-L622). Với đường đã commit, lỗi đọc lại có thể khiến caller thấy lỗi sau khi issue đã có. Cần xác định giao dịch ngoài cùng trước khi kết luận.

**Đối chiếu.** Reader BESCOM có thể mất xác nhận ở đường truyền. Gitea còn có thể gặp lỗi nghiệp vụ phụ hoặc lỗi đọc lại trước khi server tạo kết quả HTTP. Cả hai đặt ra cùng một câu hỏi cho consumer về cách kiểm tra kết quả trước khi gửi lại.

### G20–21 · SSH, API nội bộ, kho Git và DB

[runServ](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/cmd/serv.go#L245-L255) hỏi dịch vụ nội bộ trước khi [chạy tiến trình Git](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/cmd/serv.go#L295-L344). [Routes nội bộ](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/private/internal.go#L74-L88) dẫn tới [ServCommand](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/private/serv.go#L178-L263). Xác thực bên gọi nội bộ và kiểm tra quyền của chủ khóa hoặc deploy key là hai quyết định khác nhau.

Đối với receive-pack của Code, source giải thích vì sao còn phải kiểm tra theo ref để hỗ trợ AGit. [Pre-receive](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/private/hook_pre_receive.go#L76-L117) phân loại ref và có [kiểm tra bảo vệ nhánh](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/private/hook_pre_receive.go#L154-L209). [Post-receive](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/private/hook_post_receive.go#L52-L102) đồng bộ nhánh sang DB và có đường ghi log khi đồng bộ lỗi. Khi ref đã đổi, rollback một giao dịch DB không đưa ref về vị trí cũ. Cần đối chiếu ref và DB. Chưa chạy SSH, Git hoặc hook.

### G28 · Runner đã được xác thực, nhưng có thể đã bị vô hiệu hóa

[withRunner](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/actions/runner/interceptor.go#L40-L87) xác minh runner cho đường nhận việc, gắn runner vào context. [FetchTask](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/actions/runner/runner.go#L178-L226) dùng runner để lấy phạm vi. Khi phiên bản tác vụ khác nhau và sắp chọn việc, nó đọc lại runner. [PickTask](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/actions/task.go#L70-L115) kiểm tra IsDisabled trước khi nhận việc. Hai lần đọc giải quyết hai thời điểm khác nhau. Vẫn phải kiểm thử trường hợp thay đổi sau lần đọc cuối.

Nếu đã nhận job nhưng dựng payload thất bại hoặc phát hiện request bị hủy trước khi trả, [service](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/actions/task.go#L101-L135) thử [dọn dẹp với thời hạn riêng](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/actions/task.go#L59-L68). [ReleaseTaskForRunner](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/actions/task.go#L406-L440) thực hiện giao dịch mới, chỉ trả job về chờ khi task ID và trạng thái đang chạy còn khớp. Đây là **thao tác bù có điều kiện**. Nó có thể thất bại và không chứng minh mọi trường hợp đứt mạng sau khi gửi đều được xử lý. Phần runner thực thi bên ngoài chưa được khảo sát.

### G25 · Đã đánh dấu gửi chưa có nghĩa bên nhận đã xử lý

Khi có notifier và webhook phù hợp, [thông báo issue](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/notify/notify.go#L89-L96) có thể dẫn tới [webhook cho issue mới](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/webhook/notifier.go#L309-L329), [tạo task và đưa vào hàng đợi](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/webhook/webhook.go#L161-L206).

[MarkTaskDelivered](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/webhook/hooktask.go#L253-L261) cập nhật có điều kiện. [Deliver](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/webhook/deliver.go#L201-L264) gọi bước này trước khi gửi HTTP, rồi dùng mã 2xx để xác định IsSucceed. Khi context đã bị hủy, nhánh defer có thể bỏ qua cập nhật kết quả. Cần phân biệt lượt gửi đã được chiếm, phản hồi HTTP đã nhận và hành động thực ở bên đích. Khi mất phản hồi, chỉ bên đích mới có dữ liệu trực tiếp về tác động của nó. Không suy ra bảo đảm giao đúng một lần.

## 5. Phân biệt các cách xử lý khi thất bại

| Điểm dừng | Điều có thể kết luận | Hành động cần xét |
| --- | --- | --- |
| BESCOM từ chối quote trước INSERT | Lần gọi này chưa tạo note | Sửa lựa chọn, giữ bản nháp |
| Callback lỗi trước commit | ExecTx bỏ qua commit, có đường thử rollback | Kiểm tra DB và lỗi dọn dẹp |
| Kết quả commit không xác định do mất kết nối | Phía gọi thiếu căn cứ kết luận | Đọc lại và đối soát, tránh phát lại mù |
| Commit thành công, phản hồi mất | Bản ghi đã tồn tại tại thời điểm commit | Đọc lại đúng phạm vi. Nếu cần xóa phải có hành động mới hợp lệ |
| Git đổi ref, DB chưa đồng bộ | Git và DB có thể lệch | Xác nhận ref thực rồi đồng bộ dữ liệu phụ thuộc |
| Job đã nhận nhưng chưa giao được | Phân công có thể còn hiệu lực | Thử thao tác bù khi task và trạng thái còn khớp |
| Webhook timeout | Chưa biết bên ngoài đã xử lý chưa | Đối soát với bên nhận trước khi quyết định gửi lại |

## 6. Quyết định đề xuất cho BESCOM

- **Giữ đường native Go làm mốc.** [Router đang chạy](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/router.go#L76-L88) nối sessionTransport với handler. [Handler APIContext song song](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/workspace_settings_parallel.go#L14-L56) cũng gọi sessionTx và readWorkspaceSettings. Có consumer thử nghiệm. Chưa có căn cứ chuyển router chính.
- **Phân biệt dữ kiện theo thời hạn.** Ngữ cảnh request mang dữ kiện về lần gọi vừa đối chiếu. Phiên hoạt động, tư cách và grant được xét nơi thực hiện hành động. Nếu đề xuất gom chúng vào một struct, cần nêu ai tạo, lúc nào hết hiệu lực và caller nào thực sự cần. Thử phương án truyền tham số hiện có trước.
- **Giữ việc xác nhận lưu tách khỏi xác nhận hiển thị.** Quan sát ID ghi chú, kết quả giao dịch, kết quả HTTP và dữ liệu sau đọc lại. Đối chiếu bằng request ID khi có. Tránh đưa cookie, token hoặc nội dung ghi chú vào dữ liệu debug.
- **Hoãn queue, cơ chế bù, thay schema và middleware mới.** Chỉ xem lại khi có công việc hoặc ca lỗi cụ thể khiến giải pháp hiện tại không đủ. Thời hạn dọn dẹp trong hai source phụ thuộc tác vụ và cách dừng dịch vụ.

## 7. Ca kiểm chứng đề xuất, chưa chạy

| Mã | Chỉ thay một điều kiện | Dấu hiệu cần ghi nhận |
| --- | --- | --- |
| V1 | Giữ cookie hiện tại, dùng ID phiên trước của tab | Nhánh trình duyệt trả 401 khi ID lệch. Đối chiếu tab mới còn dùng được phiên |
| V2 | Giữ phiên, thành viên và Workspace, cho grant hết hạn | Settings 200 thiếu hạn, Workspace 403. Kiểm tra bảng grant trước và sau hai GET |
| V3 | Giữ quyền, đổi trích dẫn từ duy nhất sang lặp | UI có thể chặn trước. Kiểm tra riêng handler với fixture, kỳ vọng 409 và không thêm hàng |
| V4 | Giả lập lỗi ghi phản hồi sau commit tạo ghi chú | So ID, số hàng, log ghi phản hồi và lần đọc lại của UI. Kiểm tra không tự POST hai lần |
| V5 | Cho phản hồi A về sau khi đã chuyển sang B | Kết quả A không thay nội dung của B. Kiểm tra dữ liệu A riêng |
| V6 | Để một nhánh biến mất giữa đọc DB và đọc Git | Phân biệt bỏ qua nhánh, giảm tổng với lỗi Git khác |
| V7 | Tắt runner sau xác thực, trước lần nạp lại khi sắp chọn việc | Runner bị tắt không nhận job mới trong nhánh này. Thử riêng lỗi dựng payload sau khi nhận |
| V8 | Dùng bên nhận webhook giả, ghi nhận yêu cầu rồi ngắt phản hồi | Đối chiếu số lần nhận, trạng thái task và kết quả HTTP phía gửi |

**Điểm dừng.** Các ca trên là thiết kế kiểm chứng. Chưa build, chạy test, benchmark, migration hay thao tác với hệ thống bên ngoài. K00.04 còn mở, dự kiến dùng cùng các ca để phân biệt điểm vào, thứ tự gọi, hủy và trả kết quả. Không đánh dấu hoàn tất độ phủ Gitea từ số biên đã khảo sát.
