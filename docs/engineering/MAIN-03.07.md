# MAIN-03.07 · Đồng bộ và debug trên WSL

Gói thay đổi tích lũy áp dụng tại thư mục gốc BESCOM dev, mốc e4b8670ef8873c3dc902f3f6d90af3a69b7b3224. Gói cần các package hiện hữu của repo. Không chứa .env, binary hay dữ liệu PostgreSQL. Không cần áp dụng các ZIP từ checkpoint cũ.

## Đồng bộ

Chạy trong thư mục repo. Đặt đường dẫn ZIP theo vị trí tải về. So sánh trước khi ghi vì một số file đã có thay đổi local. Các lệnh dưới đây lưu bản sao những file sắp bị thay thế ở thư mục tạm.

```bash
archive="$HOME/Downloads/MAIN-03.07-BESCOM.zip"
stage=$(mktemp -d)
backup=$(mktemp -d)
unzip -q "$archive" -d "$stage"
git status --short
while IFS= read -r file; do
    if [ -f "$file" ]; then
        cp --parents "$file" "$backup/"
        diff -q "$file" "$stage/$file" || true
    fi
done < <(cd "$stage" && find . -type f)
echo "$backup"
```

Sau khi kiểm tra các file khác nhau, chép từ thư mục tạm trong cùng phiên shell.

```bash
cp -R "$stage"/. .
git status --short
go test ./cmd -run 'TestListenConflictAndRebind|TestServeHTTPShutdown' -v -count=1
go test ./... -count=1
go vet ./...
```

Nếu bạn đã tạo thêm file ngoài các checkpoint, kiểm tra định nghĩa Go trùng tên. Gói không xóa file cũ, không commit và không push.

## Chạy API

Cần Go và sqlc theo repo, .env local hợp lệ và PostgreSQL đã migrate đúng phiên bản. Makefile include .env. Xem .env.example, cung cấp AUTH_OTP_KEY đúng định dạng và thông tin database, SMTP local. Không commit secrets. Chỉ dùng database phát triển riêng, vì retention worker thực sự dọn dữ liệu hết hạn. Giữ chốt chặn production trong cmd/web.go.

Chạy từ thư mục gốc có conf/app.ini. Có thể xem ví dụ trong examples/main03.06/conf/app.ini. HTTP_ADDR trong environment hoặc .env là host:port, có ưu tiên cao hơn hai key riêng trong INI. Bỏ dòng HTTP_ADDR trong .env và unset HTTP_ADDR khi thử INI.

```bash
make build VERSION=main03.07
APP_ENV=local LOG_LEVEL=info HTTP_ADDR=127.0.0.1:18080 ./bin/bescom web
```

Trong terminal thứ hai ở cùng thư mục repo, khi đã thấy Listen, kiểm tra HTTP và xung đột.

```bash
curl -i http://127.0.0.1:18080/health
curl -i http://127.0.0.1:18080/ready
APP_ENV=local LOG_LEVEL=info HTTP_ADDR=127.0.0.1:18080 ./bin/bescom web
echo "$?"
```

Kỳ vọng process thứ hai báo address already in use và trả 1. Ctrl+C tại terminal đầu tiên, kiểm tra exit 0. Chạy lại cùng địa chỉ để kiểm tra port được giải phóng. Để thử TERM với đúng PID, khởi động binary ở background rồi chỉ gửi sau khi thấy Listen.

```bash
APP_ENV=local LOG_LEVEL=info HTTP_ADDR=127.0.0.1:18080 ./bin/bescom web &
pid=$!
# Sau khi thấy Listen và xác nhận /ready
kill -TERM "$pid"
wait "$pid"
echo "$?"
```

## Breakpoint

1. cmd/web.go trong runWeb, xem ctx và cfg sau InitWebSettings.
2. cmd/api.go trong serveAPI, xem kết quả VerifySchema và server.Addr.
3. cmd/server.go trong listen, xem err và listener.Addr() sau Listen.
4. serveHTTP trong nhánh ctx.Done(), xem Shutdown rồi giá trị nhận từ done.
5. cmd/api.go trong defer dừng detector, retention và pool.
6. cmd/web.go tại stopLogging, sau đó RunMainApp và main.

Test drain dùng request đang xử lý. Test deadline buộc đóng connection sau 100 ms. Timeout này chỉ áp dụng cho HTTP. Handler cần tôn trọng request context để ngừng công việc bên trong. Không dùng SIGKILL để kiểm tra graceful shutdown.
