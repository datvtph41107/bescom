# Database Logger · Xem SQL trên terminal

Khi điều tra Workspace Settings, bật SQL để thấy câu lệnh nào chạy chậm hoặc thất bại trong cùng một request. Sửa các khóa trong những section hiện có của [app.ini](../../conf/app.ini) rồi khởi động lại server.

```ini
[log]
logger.db.MODE = console

[database]
LOG_SQL = true

[log.db]
LEVEL = info
SLOW_THRESHOLD = 500ms
```

Để tắt phần SQL, đặt `LOG_SQL = false`. Để tắt cả tracer, để trống `logger.db.MODE` như cấu hình mặc định. `LEVEL = warn` lọc các câu thành công nhanh ngay cả khi đã bật SQL.

## Đối chiếu Gitea

Gitea [đọc LOG_SQL](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/database.go) với mặc định false, [bật ShowSQL và hook đo thời gian](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_init.go). [AfterProcess](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/models/db/engine_hook.go) truyền cả SQL, tham số và thời gian cho cảnh báo chậm.

BESCOM dùng [pgx tracer](../../db/database_logging.go). Một câu lệnh đã nhận diện được ghi một lần với thời gian, operation, outcome và request_id. Câu thành công nhanh dùng INFO `[SQL]`. Câu thành công từ ngưỡng chậm dùng WARN `[Slow SQL Query]`. Lỗi PostgreSQL thông thường dùng ERROR. Giữ phân loại riêng cho hủy, timeout và kết quả commit chưa xác định. Thời gian pgx đến khi đóng Rows có thể gồm thời gian đọc kết quả. Với QueryRow chậm dùng trực tiếp trên pool, Release bổ sung hold_us vào cùng cảnh báo. Thời gian chờ lấy connection được đo riêng.

Chỉ in [mẫu đã duyệt](../../db/sqlc/query_name.go) khớp toàn bộ câu lệnh, giữ nguyên $1, $2. Không in giá trị tham số, chuỗi lỗi thô hoặc SQL tùy ý. Khi thêm truy vấn sqlc, kiểm tra literal và thêm hằng sinh ra vào danh sách nếu cần hiển thị. Danh sách được tạo một lần khi dùng chế độ SQL. Dòng SQL dài làm tăng lượng dữ liệu ghi và có thể tiết lộ cấu trúc bảng. Chỉ bật khi cần và giới hạn người xem log.

## Kiểm chứng

Với PostgreSQL dành cho test đã cấu hình BESCOM_TEST_POSTGRES_URL, chạy từ gốc repo.

```sh
go test -count=1 -v ./api -run '^TestWorkspaceSQLTemplatesPostgres$'
go test -count=1 ./db -run '^TestDatabaseSQL'
```

Test API dùng bảng và view tạm, đặt ngưỡng 30 ms, trì hoãn GetSessionUser 60 ms và tạo lỗi tại GetWorkspaceView. Đối chiếu HTTP 200 với COMMIT và HTTP 500 với ROLLBACK theo từng request_id. Test db kiểm tra cấu hình, tham số nhạy cảm và câu lệnh giả mạo nhãn sqlc.
