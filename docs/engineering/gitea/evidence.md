# Sổ kiểm chứng · K01–K05

**18/12/2026** · [BESCOM 12400418](https://github.com/datvtph41107/bescom/commit/12400418e183cf7e9106b97b2b606f97f2ead676) · [Gitea fab4e500](https://github.com/go-gitea/gitea/tree/fab4e500b9f56b928569a22847f72e62b1bd2c11) · [Phân tích](k05.md). Go 1.27.1 linux/amd64, HTTP/1.1 loopback. PASS xác nhận điều test quan sát, kể cả khi test mô tả hạn chế.

## Test có sẵn trong BESCOM · chạy lại khi đồng bộ

Bản sao tạm đã đối chiếu các source liên quan với blob Git. Dùng SQLC đã sinh, store và pgx.Tx giả, Node 24.24.0, Zod 4.1.12. Từ gốc bản làm việc có sẵn SQLC và dependency, chạy riêng từng nhóm.

```bash
go test -mod=readonly -race -count=1 -v -run '^TestWorkspace(SettingsContract|SettingsVisibility|ContentWithoutGrant)$' .
go test -mod=readonly -race -count=1 -v -run '^TestRecoveryHTTP1$' ./routers/common
node --test app/tests/contract/workspace-contract.test.js
```

| Nguồn | Quan sát |
| --- | --- |
| [Settings](../../../workspace_settings_parallel_test.go#L113-L184) | PASS 12 tình huống × 2 handler. Personal, Team có/không grant trả 200. ID sai 400. Thiếu credential, sai selector, revoked trả 401. Origin khác 403. Missing và non-member cùng 404. DB và commit lỗi cùng 500 internal_error. |
| [Giới hạn của store giả](../../../workspace_settings_parallel_test.go#L40-L107) | Commit lỗi được tạo sau callback. Test chủ động báo lỗi khi đọc view trước quyền ở ca missing, non-member hoặc revoked. Không mô phỏng đầy đủ khóa hoặc isolation của PostgreSQL. |
| [Visibility](../../../workspace_visibility_test.go) | PASS 3 ca membership. TestWorkspaceContentWithoutGrant PASS ở mức workspaceAccess và ánh xạ lỗi 403 team_access_required. Chưa gọi HTTP nguyên tuyến cho ca đọc nội dung này. |
| [Frontend](../../../app/tests/contract/workspace-contract.test.js) | PASS 6 ca. Decoder Settings chấp nhận thiếu thời hạn grant. Decoder working detail từ chối. 401 với message/url đơn thuần thành unexpected_response, không đánh dấu invalid_session. |
| [Recovery](../../../routers/common/recovery_http_test.go) | PASS 10 ca gồm trước ghi, header và body còn buffer, flush, body đủ, abort, 103, lỗi ghi và panic trong hook. Sau khi chọn 200, client vẫn có thể gặp EOF. |

<a id="k03"></a>
## K03 · Bằng chứng đã thu trước lần đồng bộ

S03.02–03 dùng thử nghiệm tạm trên hai revision với Go race detector. Dọn multipart bằng closure trên bản request được bind thành công trong ca thử. Bản sao chưa bind còn file tạm. Probe cố ý cho đăng ký cleanup chồng với lúc kết thúc, hoặc hai goroutine khởi tạo GetData cùng lúc, đã báo DATA RACE ở cả hai source. Ca Set/Get được kiểm tra riêng. Chưa khẳng định các đường thật có lịch thực thi đó. S03.04–05 có kiểm tra riêng về selector, cookie và phiên trên store giả. Chưa chạy lại các probe lịch sử này khi đồng bộ.

<a id="k04"></a>
## K04.05 · Khoảng cách với mục tiêu CB-05

Năm probe cũ trên tập package tách riêng quan sát JSON thành công, APIError 401 có message/url, lỗi encode và panic trước ghi trả 500 text/plain, APIError muộn giữ response 200 đã ghi. Cleanup chạy một lần trong từng ca. Ba khoảng cách cần xử lý là schema 401 và hai lỗi plain text. Bộ này không bao gồm api_test.go, DB hay endpoint Settings. Kết quả Settings ở trên thuộc đợt kiểm tra khác.

## K05.01 · Writer cô lập

Chạy lại 16 ca, PASS. Dùng hai file services/context/response.go, interface Gitea và đoạn responseStatus trong ingress.go của BESCOM. [Cách dựng lại](k05-probes.md#writer). Mỗi cặp dưới đây là status writer ghi nhận / mã cuối client nhận.

| Thao tác | Gitea | BESCOM |
| --- | --- | --- |
| 201 kèm body, hoặc ghi body trực tiếp | 201/201 hoặc 200/200 | 201/201 hoặc 200/200 |
| 103 rồi thử 403 | 103/200 | 403/403 |
| Flush trước Write | 0/200, hook 0 lần | 200/200, hook 1 lần |
| Content-Length 1, ghi 2 byte | 0/200, size 0, client gặp unexpected EOF | 200/200, size 0, client gặp unexpected EOF |
| Hook ghi lồng có giới hạn | Hook 2 lần | Hook 1 lần |

Bọc thêm responseStatus có thể che http.Flusher. Thử Flush rồi 409 trên BESCOM, client nhận 200 khi có Flusher và 409 khi wrapper thử nghiệm che khả năng đó. Đây là phép ghép có kiểm soát.

## K05.02 · Điều phối cô lập

Chạy lại 24 ca, PASS. Đợt trước có 240 lượt qua 10 vòng với -race -shuffle=on. [Cách dựng lại](k05-probes.md#dispatch). Chi v5.5.0, handler.go thật, một phần router.go, bỏ qua chuẩn hóa URL, dùng hàm thay thế cho tracking, log và cấu hình. Context thử nhúng Response Gitea. Các ca BESCOM dùng APIContext và middleware thực trong module tạm. Không có đăng ký kiểu BESCOM vào Gitea trên ứng dụng.

- 7 ca handler nhận context. Return trống hoặc Header.Set cho chạy tiếp. Ghi 403, 204 hay body thì dừng. Khi chạy tiếp, hai lượt lấy context nhận cùng con trỏ.
- 4 ca middleware tường minh. Không gọi next thì dừng. Ghi 403 rồi gọi next vẫn chạy endpoint.
- 5 ca so sánh BESCOM tường minh và đăng ký thử. 4 ca kiểm tra chữ ký và lỗi thiếu context lúc chạy.
- 4 ca HTTP/1.1 dưới đây giữ nguyên router Gitea, chỉ đổi writer. Endpoint cuối nếu được gọi sẽ thử ghi 202.

| Writer và thao tác | Status trước quyết định | Lượt vào endpoint | Status writer sau chuỗi | HTTP cuối |
| --- | --- | --- | --- | --- |
| Gitea · 103 | 103 | 0 | 103 | 200 |
| BESCOM · 103 | 0 | 1 | 202 | 202 |
| Gitea · Flush | 0 | 1 | 202 | 200 |
| BESCOM · Flush | 200 | 0 | 200 | 200 |

**NOT_RUN trong checkpoint** · PostgreSQL thật, migration, kiểm tra thu hồi đồng thời, browser React toàn tuyến, Gitea G05/G07/G08 toàn tuyến, HTTP/2, proxy, benchmark, CI và đánh giá tiếp quản độc lập. Chưa thay đổi router hoặc điều kiện truy cập.
