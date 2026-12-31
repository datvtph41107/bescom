# Core base backend

Tài liệu hiện hành của nhánh `demo-build-dev`, dựng từ `build-dev` tại [a4056fb](https://github.com/datvtph41107/bescom/commit/a4056fb2ab5d52d2c591d94649fbaabaace1380f). Phạm vi là backend. Gitea tham chiếu tại `fab4e500b9f56b928569a22847f72e62b1bd2c11`.

## Tầng và trách nhiệm

Một package chỉ import các tầng bên phải nó. [`layers_test.go`](../../layers_test.go) kiểm tra điều này. Chiều phụ thuộc theo [quy chuẩn backend của Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/docs/guidelines-backend.md#L36-L47).

```text
cmd → routers → services → db → modules
```

| Tầng | Chịu trách nhiệm | Không làm |
|---|---|---|
| `cmd` | Thứ tự khởi động và dừng, exit code, báo lỗi CLI một lần | Nghiệp vụ, HTTP |
| `routers/common` | Lớp ngoài cùng của request: `Response`, panic, thời hạn | Biết nghiệp vụ |
| `routers/api/v1` | Đọc request, gọi service, chọn status, trả một JSON | SQL, kiểm tra nghiệp vụ |
| `services` | Quy tắc nghiệp vụ, kiểm tra đầu vào, ranh giới transaction, ý nghĩa của "không có dòng" | Biết HTTP hoặc JSON |
| `db` | Pool, transaction, log truy vấn | Chọn status, biết nghiệp vụ |
| `db/sqlc` | Code `sqlc` sinh từ `db/query` | Sửa tay |
| `modules` | Hạ tầng dùng chung: `log`, `setting`, `graceful`, `context`, `util`, `structs` | Import tầng trên |

`modules/context` chỉ giữ request và response. Khi `APIContext` cần giữ người dùng hoặc Workspace, chuyển nó sang `services/context` như Gitea, vì `modules` không được import `db`.

## Đường đi của một request

```text
RequestContextHandler   tạo Response, bắt panic
  Router Logger         đo thời gian, ghi kết quả
    Chi                 chọn route, 404, 405
      RequestDeadline   chỉ với route dùng database
        APIHandler      tạo APIContext
          handler → service → sqlc → PostgreSQL
```

Thứ tự này là bắt buộc. Router Logger cần `Response` để đọc status. Khi có panic, Router Logger ghi `failed` rồi chuyển tiếp, `RequestContextHandler` mới ghi nguyên nhân và trả lời client.

## Lỗi và response

Service trả lỗi, không ghi log. Handler gọi `ctx.APIErrorAuto(err)` rồi `return`. Nhờ vậy ứng dụng ghi một lỗi đúng một lần, tại nơi biết request nào hỏng. Database logger ghi thêm câu SQL nếu lỗi đến từ truy vấn.

| Tình huống | Nơi quyết định | Client nhận | Log |
|---|---|---|---|
| Không có dữ liệu | `services` trả `util.ErrNotExist` | 404 JSON | Router |
| Lỗi nội bộ, SQL, quá hạn | `APIErrorAuto` | 500, câu chung | `[E] APIError` và `[Failed SQL]` |
| `APIError` với mã 5xx | `apiError` | Câu chung của status | `[E] APIError` |
| Client bỏ đi | `APIErrorAuto` | Không ai đọc | `[Canceled SQL]` mức Warn, dòng API mức Debug |
| Handler panic, chưa ghi response | `RequestContextHandler` | 500 JSON | `[E] PANIC` kèm stack |
| Handler panic, đã ghi response | `RequestContextHandler` | Kết nối bị ngắt | `[E] PANIC` kèm stack |
| Sai path dưới `/api/v1` | Chi | 404 JSON | Router, `@ /api/v1/*` |
| Sai method | Chi | 405 và `Allow` | Router |

Goroutine do handler tạo không nằm trong vùng bắt panic. Nơi tạo goroutine phải tự xử lý, như Gitea đã sửa ở [#11291](https://github.com/go-gitea/gitea/commit/4a04740dafb1da047300dfbb9da596fee16af948).

## Log

`modules/log` có bốn phần: event, logger theo tên, writer và manager. Nơi gọi chọn mục đích qua tên logger, `app.ini` chọn nơi ghi. `modules/log` không biết HTTP hay database.

| Logger | Nơi phát | Trả lời câu hỏi |
|---|---|---|
| `default` | `cmd`, `RequestContextHandler`, `APIContext` | Ứng dụng hỏng vì sao? |
| `router` | `modules/web/routing` | Request có kết quả gì, mất bao lâu? |
| `database` | `db` | SQL nào chậm, lỗi hoặc bị hủy? |
| `access` | Chưa có | Chưa có người đọc |

```text
2026/12/31 10:05:02 Database [E] [Failed SQL] GetPublicProfile: SELECT … - 2000.4ms, context deadline exceeded
2026/12/31 10:05:02 routers/api/v1/user/profile.go:16:PublicProfile.func1() [E] APIError: get public profile: …
2026/12/31 10:05:02 HTTPRequest [I] router: completed GET /api/v1/profiles/lan for 127.0.0.1:42230, 500 Internal Server Error in 2000.6ms @ /api/v1/profiles/{username}
```

- Đường dẫn file tính từ gốc repo, vì nhiều package có file trùng tên.
- Console có màu khi `stderr` là terminal: mức log, method, status và thời gian, theo bảng màu của Gitea. File, pipe và systemd nhận đúng nội dung đó, không có mã màu. `COLORIZE` trong `[log.console]` ghi đè. Trên Windows mặc định tắt, còn WSL thì bật.
- Nơi gọi chỉ đánh dấu giá trị bằng `log.ColoredMethod`, `log.ColoredStatus` hoặc `log.ColoredTime`. Writer quyết định có tô hay không.
- Thời gian luôn là `ms`, như [Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/log/color_router.go).
- Phần sau `@` là route khớp. Nó phân biệt dữ liệu không tồn tại với gọi sai đường dẫn, nhưng không chứng minh handler đã chạy.
- Router log không in query string. Database log không in tham số và thông báo của driver. Đây là hai chỗ cố ý khác Gitea.

Writer ghi đồng bộ, nên log không mất khi process thoát và request phải chờ nơi ghi. Để ghi cả console và file, đặt `MODE = console,file`. BESCOM không tự xoay file.

## Cấu hình và vận hành

`conf/app.ini` được đọc một lần từ thư mục làm việc. Muốn đổi thì khởi động lại. Người viết cấu hình chịu trách nhiệm viết đúng. Xem [app.example.ini](../../conf/app.example.ini).

```sh
docker compose up -d postgres
migrate -path db/migrations -database "postgres://root:secret@127.0.0.1:5432/bescom?sslmode=disable" up
```

Thêm `URL` vào `[database]` để bật database. Khi `URL` trống, server vẫn chạy và không có route cần database. Khi `URL` có mà không kết nối được trong 5 giây, server dừng với exit 1. Không commit mật khẩu thật.

`QUERY_TIMEOUT`, mặc định 2 giây, tính cả thời gian chờ kết nối trong pool. Giữ giá trị này dưới 6 giây, để request đang chạy kịp xong khi server dừng.

## Kiểm thử

```sh
make test
DATABASE_URL="postgres://root:secret@127.0.0.1:5432/bescom?sslmode=disable" make test-db
```

Lệnh thứ hai chạy thêm test qua đủ các tầng với PostgreSQL. Mỗi test tạo schema riêng, chạy đủ migration rồi xóa, không đụng dữ liệu có sẵn.

## Vòng đời

Thứ mở trước sống lâu hơn thứ dùng nó. Thứ tự này nằm ngay trong cấu trúc hàm, nên không cần nơi đăng ký:

```text
main        mở log ............................. đóng log
  runWeb    mở pool ................. đóng pool   (defer)
    listen  nhận request ... chờ request xong
      request   ctx
        transaction   ExecTx
```

| Bảo đảm | Nơi giữ |
|---|---|
| Request đã nhận thì được trả lời | `graceful.ServeHTTP`: ngừng nhận mới, chờ tối đa 6 giây |
| Tài nguyên chỉ đóng khi không còn ai dùng | Hàm mở thì hàm đó `defer` đóng |
| Transaction không ghi dở | `ExecTx` và PostgreSQL |
| Process chắc chắn dừng | `limitStop` trong `cmd`: 10 giây sau tín hiệu thì thoát với exit 1 và ghi vị trí của mọi goroutine |
| Việc đã hứa với người dùng không mất | Ghi vào database trong cùng transaction |

Tín hiệu thứ hai dừng process ngay. Client có 5 giây để gửi xong request, nên hãy đọc và kiểm tra đầu vào trước khi mở transaction.

**Việc làm sau khi trả lời**, như gửi mail: service ghi việc đó vào database cùng transaction. Một worker đọc và làm. Service không tự chạy goroutine, vì goroutine mất theo process còn dòng trong database thì không. Worker có thể làm lại một việc sau sự cố, nên việc đó phải chịu được làm hai lần. [`layers_test.go`](../../layers_test.go) không cho `services` và `routers` dùng `go` hoặc `context.Background()`.

**Khi có worker đầu tiên**, `runWeb` chạy nó cạnh HTTP server bằng `errgroup`. Hợp đồng của một phần chạy lâu là `func(ctx context.Context) error`: chạy đến khi `ctx` xong, rồi trả về sau khi đã dọn phần của mình.

## Thêm một use case

1. Viết SQL trong `db/query`, chạy `make sqlc`. [Hướng dẫn tầng database](database-guide.md) có các câu hỏi cần trả lời trước.
2. `services/<nhóm>`: quy tắc nghiệp vụ. Hàm đọc nhận `*sqlc.Queries`, hàm ghi nhiều bước nhận `*db.Store`.
3. `modules/structs`: kiểu JSON công khai.
4. `routers/api/v1/<nhóm>`: handler, đăng ký trong nhóm có `RequestDeadline`.
5. Test qua router với PostgreSQL, gồm ca không có dữ liệu.

`GET /api/v1/profiles/{username}` là mẫu đầy đủ: [route](../../routers/api/v1/user/profile.go), [service](../../services/user/profile.go), [SQL](../../db/query/account/user_profiles.sql), [test](../../routers/profile_test.go).

## Phần để lại và điều kiện mở lại

| Phần | Mở lại khi |
|---|---|
| Request ID | Cần ghép log của nhiều request chạy cùng lúc |
| Access log | Có proxy, công cụ hoặc người đọc |
| Queue, xoay file, đổi cấu hình khi đang chạy | Có số đo cho thấy cần |
| Kiểm tra phiên bản schema khi khởi động | Trước lần triển khai đầu tiên |
