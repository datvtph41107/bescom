# HTTP API của BESCOM

[main.go](../main.go) quản lý vòng đời server, pool, kiểm tra schema và shutdown. [NewHandler](handler.go) khởi tạo auth, đăng ký [70 route](router.go) rồi bọc bằng [ingress](ingress.go). Thứ tự xử lý request là ingress → locale → session transport → captureMatchedRoute → ServeMux → handler. Slow detector dừng trước khi đóng logger.

GET /api/v1/me/workspaces/{id}/settings vẫn gọi [getWorkspaceSettings](workspace.go). [getWorkspaceSettingsAPI](workspace_settings_parallel.go) chỉ chạy trên đường song song. Tên package và thư mục trong log phản ánh vị trí mới của handler.

[Pool](../db/database.go), [tracer](../db/database_logging.go) và hàm lọc lỗi PostgreSQL dùng chung giữa ứng dụng và kiểm thử. [resources/mail.go](../resources/mail.go) nhúng catalog và template ở đường dẫn gốc của tài nguyên.

Từ root, chạy `sqlc generate` rồi `go build ./...` và `go test ./...`. Dùng `go test ./api -run 'TestNewHandler|TestWorkspaceSettingsContract'` cho constructor và hợp đồng Settings. Các test PostgreSQL cần `BESCOM_TEST_POSTGRES_URL` trỏ tới database thử nghiệm riêng. Benchmark HTTP trước đây chạy ở root nay chạy với `go test ./api -run '^$' -bench BenchmarkWorkspaceSettingsRouter`.
