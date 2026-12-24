# BESCOM · MAIN-05.07

Bản Go độc lập để debug từ main đến khi hoàn tất khởi tạo. Nền [dev 3f6a873](https://github.com/datvtph41107/bescom/tree/3f6a873dc73ce1703115ff0b3b466a1bc53879d5). Xem [quyết định theo từng file](docs/FILES.md). Mở thư mục `startup/` riêng, tránh chép đè lên backend cũ vì hai bản dùng cùng module path.

## Chạy trên WSL hoặc Linux

Cần Go 1.27.1 tương thích go.mod và GNU Make. Các module cần cho build nằm trong vendor/. Chạy tại thư mục có go.mod và conf/. Nếu thư mục cha có go.work, đặt GOWORK=off.

```bash
export GOWORK=off
make build VERSION=main05.07
./bin/bescom --version
./bin/bescom
APP_ENV=dev ./bin/bescom web
APP_ENV=production ./bin/bescom
make check-deps
make test
make vet
```

Có thể dùng Go trực tiếp với `go build -buildvcs=false -o bin/bescom .`. Bản build không đọc .env hay gọi sqlc. Makefile truyền Version và Tags bằng linker, bỏ VCS stamping để chạy được khi không có Git. Dùng `make deps` để xem dependency và `make race` trên máy hỗ trợ race detector có CGO và C compiler.

Giữ CLI `bescom` và `bescom web` cho luồng khởi tạo. Cả hai trả 0 sau khi ghi log và drain. Không có daemon, cổng HTTP, router, DB, auth, migration hay worker nghiệp vụ. Chọn production chỉ kiểm tra cấu hình startup. Không dùng binary này thay dịch vụ đang chạy.

## Debug

Mở riêng thư mục `startup/` bằng VS Code với Go extension và Delve đã cài. Trong Run and Debug chọn BESCOM · Default, Web local, Dev, Production config, Usage error hoặc Version rồi nhấn F5. Cấu hình launch dùng thư mục dự án làm cwd. Hoặc dùng:

```bash
make debug VERSION=main05.07
dlv exec ./bin/bescom-debug -- web
```

| Breakpoint | Quan sát |
|---|---|
| main.go · init và main | Version, Tags, os.Args |
| cmd/main.go · RunMainApp | context, cây command, callback parser |
| cmd/web.go · validateWebArguments | webb bị chuyển thành đối số của web |
| cmd/web.go · prepareWeb | Before chạy sau validator |
| modules/setting/common.go · InitWorkPathAndCommonConfig | paths, mode, file được chọn, logs.Level, publish sau validation |
| modules/setting/config.go · loadINI | Một lần đọc và parse |
| cmd/web.go · runWeb | Mở console và đăng ký defer |
| modules/log/logger_global.go · StartDefault | Handoff bootstrap sang manager |
| cmd/web.go · showWebStartupMessage | Dòng log được lọc theo level |
| cmd/main.go · sau app.Run | Kết quả sau khi drain, exit 0/1/2 |

## Hợp đồng cấu hình

AppPath là executable thực. AppWorkPath là cwd. Khi go run, executable có thể nằm ở thư mục tạm. Runtime tìm .env tùy chọn và conf/ dưới cwd. Không có fallback sang thư mục chứa binary.

| APP_ENV | File bắt buộc |
|---|---|
| local hoặc không khai báo | conf/app.ini |
| dev | conf/app.dev.ini |
| production | conf/app.production.ini |

APP_ENV lấy từ process rồi đến .env rồi mặc định local. Không ghép file và không dùng app.ini thay cho file production bị thiếu. .env nhận KEY=VALUE, bỏ dòng trống và dòng bắt đầu bằng #, giữ giá trị đầu tiên khi trùng key, không thực thi shell. .env.example không tự nạp.

LOG_LEVEL trong process ưu tiên hơn .env, tiếp đến [log] LEVEL trong INI, cuối cùng INFO. Section [log] bắt buộc. Giá trị rỗng hoặc sai gây lỗi. INI có LEVEL sai vẫn bị từ chối khi biến môi trường hợp lệ. Những section cũ như server hay database không có consumer. Đọc cấu hình một lần mỗi lần chạy, không reload đồng thời. Không in toàn bộ environment trong debugger.

## Kiểm tra lỗi

```bash
./bin/bescom webb; echo "$?"                 # 2
./bin/bescom web --bad; echo "$?"            # 2
LOG_LEVEL=invalid ./bin/bescom; echo "$?"    # 1
LOG_LEVEL=error ./bin/bescom; echo "$?"      # 0, ẩn log INFO
APP_ENV=unknown ./bin/bescom; echo "$?"      # 1
```

Version ghi stdout. Usage và log ghi stderr. Khi drain timeout, process trả 1 và tránh ghi thêm vào stream có thể đang kẹt. Startup không có tác vụ chờ SIGTERM. Với subcommand mới, trả error Go thông thường để không bỏ qua cleanup của RunMainApp.

## Dependency

vendor/ chứa urfave/cli v3.14.0, ini.v1 v1.67.0, go-isatty v0.0.24, x/sys v0.50.0 cùng license. Không cần go mod tidy trước khi build. Tidy có thể cần mạng để tải dependency test của thư viện bên ngoài. Việc chạy/debug bằng VS Code cần công cụ IDE cài riêng.

## MAIN-05.07 · Kiểm tra vòng đời logger

Từ root repo chạy `cd startup`. Dùng `go test -count=1 -v ./cmd ./modules/log -run "Test(BootstrapLifecycle|DefaultHandoff|DefaultDrainTimeout)$"` để quan sát startup, bàn giao và timeout. Trong VS Code mở riêng thư mục này để F5 dùng đúng cwd.

- MAIN-05.02–05.04 · Đặt breakpoint tại `prepareWeb`, `resolveAppPaths` và `envValues.lookup`. Process và .env được xét riêng cho từng key.
- MAIN-05.05–05.06 · `loadINI` đọc snapshot byte. `loadLogFrom` dùng GetSection và GetKey, không tạo LEVEL khi thiếu. Chạy TestLogLevelSnapshot và TestInvalidINILevelWithOverride trong ./modules/setting.
- MAIN-05.07 · Trước khi có manager, GetLogger trả bootstrap ghi đồng bộ vào stderr. StartDefault công bố manager sau khi gắn writer. showWebStartupMessage chạy sau StartConsole nên WARN ẩn các dòng INFO. Cleanup khôi phục bootstrap trước khi drain. Cờ timeout báo hết thời gian chờ, không đảm bảo mọi lần ghi thành công.
