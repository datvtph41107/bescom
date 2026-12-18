# K04.06 — CB-05 · Decision review
Ngày 18/12/2026 · Gitea `fab4e500b9f56b928569a22847f72e62b1bd2c11` · BESCOM dev `12400418e183cf7e9106b97b2b606f97f2ead676`.

**PROPOSED** · [Quyết định đang xem xét](../../../DECISIONS.md#t01-handler-review) · [Master Plan 03](master-plan-03.md). Toàn bộ source thuộc phạm vi đánh giá. Chưa phê duyệt refactor.

## Căn cứ

- Gitea · [PR #24786](https://github.com/go-gitea/gitea/pull/24786) tách Base do phụ thuộc và error rendering. [PR #32956](https://github.com/go-gitea/gitea/pull/32956) tách request lifecycle.
- G05 [Web Contexter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/context.go#L145) tạo Base và phần template/session của Web. [APIContexter](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go#L183) tạo Base và phần API. Hai consumer dùng [AuthShared](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/common/auth.go#L21).
- G07 [repoAssignment](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L149), [reqAnyRepoReader](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L430), [Get](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/repo/repo.go#L470): actor và Repo.Permission thuộc context/authorization chuyên biệt, không thuộc Base.
- G08 [routes](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/api.go#L1344) gọi ReferencesGitRepo và reqRepoReader(TypeCode). [RepositoryFromRequestContextOrOpen](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/git/gitrepo.go#L34) mở, AddCloser và tái sử dụng Git repo cùng request. Quyền đọc và quản lý tài nguyên là hai trách nhiệm khác nhau. [ListBranches](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/api/v1/repo/branch.go#L279) kết hợp DB và Git, bỏ qua nhánh đã biến mất. Đây là trace tĩnh, chưa chạy G05/G07/G08.
- BESCOM · [T01-D06/D15/D17](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/DECISIONS.md#t01-current), ENG-04/06/08/09/13/14, [HTTP consumer](https://github.com/datvtph41107/bescom/blob/12400418e183cf7e9106b97b2b606f97f2ead676/app/src/core/http/error.ts). Settings hiện hành và parallel giữ body.status. Không đổi contract sang message/url.
- [K04.05 · Kiểm chứng](evidence.md#k04): Go 1.27.1, -race, 5 probe mới và các test writer/recovery/reqctx đã chọn chạy qua. Tái hiện 3 khoảng cách target: 401 message/url, encode failure plain text, panic trước ghi plain text. Không test DB, pgx, session transport hay full app trong lượt K04.05. Kết quả cũ của các phiên khác giữ nguyên phạm vi.

## Phương án

| Phương án | Giá trị | Đánh đổi | Disposition |
|---|---|---|---|
| Truyền w,r, context.Context tường minh | Ít lớp, helper trực tiếp, service không phụ thuộc HTTP | Nhiều nơi tự tổ chức response nếu thiếu contract chung | Giữ cho middleware trước context, các helper và service |
| Chỉ APIContext | Đủ cho REST nếu chỉ một context consumer | Khó giữ phần chung độc lập nếu có consumer khác | Baseline phản chứng |
| Base tối thiểu + APIContext chuyên biệt | Bám Gitea, giới hạn dependency HTTP/REST, gom trạng thái request/response | Thêm khởi tạo, context key và method promotion. Nguy cơ abstraction thiếu consumer | Ứng viên ưu tiên, chưa freeze |

Căn cứ Base của Gitea mạnh vì nhiều loại context thật. BESCOM hiện đường settings song song chỉ chứng minh APIContext. Chưa chứng minh cần một Base độc lập. Giữ ứng viên tối thiểu trong lượt thiết kế. Nếu không tìm được consumer có nhu cầu HTTP chung độc lập API contract sau K05–K07, xét thu gọn vào APIContext. Không tạo WebContext/PrivateContext chỉ để có cấu trúc như Gitea.

## Quyết định đề xuất theo trách nhiệm

| Đối tượng | Disposition | Ràng buộc / cửa kiểm chứng |
|---|---|---|
| reqctx.RequestContext + httplib.RequestWithContext | Giữ cơ chế, review implementation | Một vòng đời mỗi request. Tôn trọng child deadline. Shared store, callback và closer có ownership. Không giả định an toàn đồng thời. Không giữ transaction đến hết request |
| ResponseWriter | Giữ cơ chế, K05 quyết định implementation | Trạng thái final, byte count, flush, before hook, abort. Không ghi đè status final |
| Base | Giữ hẹp ứng viên Req, Resp, RequestContext. Review key/constructor | Chỉ tạo trong framework. Thiếu middleware, trùng, request clone và timeout có test. Không giữ actor/session/membership/Tx |
| Data và Locale | Không mở rộng. Xem xét loại field Data khỏi Base nếu không có consumer. Hoãn Locale generic | BESCOM đã có mail locale. Không nhập template map hay translation engine không có consumer. Dữ liệu chia sẻ có kiểu và scope |
| APIContext | Refactor | Giữ APIContexter/GetAPIContext và contract body.status. Không map quyền ở context. Error code khác nội dung hiển thị |
| Serialization và API error output | Hình thành chung ở HTTP/API boundary, chưa chọn package/interface | Dùng được trước APIContexter. Encode trước commit cho JSON hoàn chỉnh. Fallback JSON 500 nếu chưa commit. Khi đã commit không ghi lỗi mới. Xử lý streaming riêng. Không log lỗi thô/bí mật |
| Router, Recovery | K05/K07 | Cùng quan sát response đã commit. Recovery chọn format theo loại route trước cả APIContexter, không tin header là căn cứ duy nhất. Không tự động đổi router live |
| Form/path, pagination, CORS, redirect, CSP, file serving | Hoãn implementation, không loại khỏi coverage | Chỉ chọn theo consumer thực tế ở K07/K21/K22/K25/K28. Xét validation, content access và byte-range riêng. |
| Actor, session, scope, permission, DB, transaction | Chuyển K08–K14 | Giữ kiểm tra quyền nghiệp vụ và giao dịch hiện tại đến khi có quyết định riêng. Không đưa raw token hay q/Tx/active workspace vào Base |

## Gate và lộ trình

- K04.01–06: hoàn thành lượt phân tích/kiểm kê lịch sử, field, methods, consumers, ranh giới và probe. Bản quyết định CB-05 chờ review. Không coi K04, G05/G07/G08, K02/K03 đã nghiệm thu toàn bộ.
- CB-05: PROPOSED. CB-06, CB-04 còn phụ thuộc. Theo dõi [checkpoint K05](k05.md).
- K05: G08 + CB-04/05/06/11. Đã đối chiếu ResponseWriter và hasResponseBeenWritten. Còn mở renderPanicErrorPage. Theo status/commit, tác động wrapper/flush, Before, 1xx, abort, log và consumer. Tận dụng K04.05, không chạy lại cùng thử nghiệm vô ích.
- Tiếp sau K05: K06/K07/K13 (khởi tạo/config/router/pool), rồi K08–K12 identity và authority theo Master Plan 03.
- Gate trước refactor: ca regression nil/trùng/child deadline/cancellation/cleanup. Giữ 401 và 404 theo consumer, error trước APIContext, encode panic, sau commit/flush. Kiểm tra không leak, không đổi status. Giữ đường live. Build/test/race ở revision mục tiêu, DB integration khi cần. Chọn phương án Base cuối cùng sau caller/đánh đổi, user review và ghi quyết định đúng hồ sơ.
