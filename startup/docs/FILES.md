# MAIN-05.01 · Quyết định theo từng file

Đối chiếu [BESCOM dev tại 3f6a873](https://github.com/datvtph41107/bescom/tree/3f6a873dc73ce1703115ff0b3b466a1bc53879d5). Các liên kết trong bảng dẫn về bản gốc. Gói này là module chạy riêng. “Tách” có nghĩa là để nguyên chức năng tại repo cũ, ngoài module mới. “Bỏ” áp dụng cho phần dư thừa ở checkpoint này. Không xóa file trên dev.

Go biên dịch cả package. Chỉ bỏ lời gọi serveAPI vẫn buộc package cmd biên dịch các file import pgx và SQLC. Tương tự, modules/util/error.go kéo theo net/http dù writer chỉ dùng NopCloser. Logger có các test dùng tên router để mô phỏng nhiều logger. Các test này không import HTTP router.

## Root

| File | Quyết định | Lý do |
|---|---|---|
| [Makefile](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/Makefile) | Sửa | Build, debug, run, test, race, vet, deps, check-deps. Bỏ include .env, SQLC, Docker và migration. Tắt VCS stamping để dùng được cả khi không có repo Git. |
| [go.mod](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/go.mod) | Sửa | Bốn module ngoài dùng cho CLI, INI và console đa nền tảng. |
| [go.sum](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/go.sum) | Sửa | Chỉ giữ checksum của bốn dependency dùng để build. |
| [main.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/main.go) | Sửa | Giữ entrypoint, Version, Tags và os.Exit. Định dạng lại lời gọi NewMainApp. |

## cmd

| File | Quyết định | Lý do |
|---|---|---|
| [api.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/cmd/api.go) | Tách | Kết nối PostgreSQL, schema, handler và workers. |
| [logging_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/cmd/logging_test.go) | Sửa | Kiểm tra hai lần chạy, khôi phục bootstrap và dừng trước Action khi thiếu INI. |
| [main.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/cmd/main.go) | Sửa | Dispatch, signal, một nơi báo lỗi, exit 0/1/2. Loại callback rỗng. |
| [main_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/cmd/main_test.go) | Sửa | Kiểm tra version, sai input trước Before, nguyên nhân lỗi, cleanup và exit code. |
| [retention.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/cmd/retention.go) | Tách | Truy vấn dọn dữ liệu theo lịch. |
| [server.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/cmd/server.go) | Tách | TCP, HTTP, drain kết nối. |
| [server_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/cmd/server_test.go) | Tách | Phụ thuộc listener và HTTP server. |
| [web.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/cmd/web.go) | Sửa | ArgValidator, Before đọc cấu hình, Action mở logger và drain. Bỏ mọi lệnh gọi API, schema và worker. |

## modules/setting

| File | Quyết định | Lý do |
|---|---|---|
| [common.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/common.go) | Sửa | Bỏ nhánh initSettings(bool), WebConfig và Server. Chỉ publish sau khi toàn bộ cấu hình hợp lệ. |
| [config.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/config.go) | Giữ | Đọc snapshot INI, không đưa nội dung dòng lỗi vào diagnostic. |
| [config_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/config_test.go) | Sửa | Kiểm tra chọn file, priority, fallback, lỗi bảo mật và không publish dở dang. |
| [env.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/env.go) | Sửa | Đọc .env theo work path. Bỏ helper của web cũ. |
| [env_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/env_test.go) | Gộp | Chuyển ca ưu tiên environment sang config_test.go. Bỏ hành vi file tùy chọn của ResolveLogConfig. |
| [log.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/log.go) | Sửa | Chỉ đọc mức log mặc định. Bỏ cấu hình database, router và access. |
| [log_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/log_test.go) | Tách | Test cấu hình writer của router và access. |
| [log_writers.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/log_writers.go) | Tách | Bridge writer cho API và pgx, đường đọc INI cũ. |
| [path.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/path.go) | Sửa | Executable, cwd và chọn một file INI theo APP_ENV. |
| [path_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/path_test.go) | Gộp | Thay kỳ vọng dùng một app.ini cho mọi mode bằng TestStartupPaths trong config_test.go. |
| [priority_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/priority_test.go) | Gộp | Chuyển ưu tiên log sang config_test.go. Tách bài test override theo router. |
| [provider_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/provider_test.go) | Tách | Bài kiểm tra hành vi kế thừa cấu hình writer INI. |
| [server.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/server.go) | Tách | HTTP_ADDR, port, validate địa chỉ. |
| [server_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/server_test.go) | Tách | Kiểm tra HTTP server settings. |
| [setting.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/setting.go) | Giữ | Metadata binary được gán trong main.init. |
| [web.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/setting/web.go) | Tách | WebConfig, DB, SMTP, OAuth và authentication. |

## modules/log

| File | Quyết định | Lý do |
|---|---|---|
| [LICENSE.gitea](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/LICENSE.gitea) | Giữ | Bảo toàn thông báo bản quyền. |
| [color.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/color.go) | Giữ | Kiểu dữ liệu và mã màu console. |
| [color_console.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/color_console.go) | Giữ | Chọn màu cho stdout/stderr. |
| [color_console_other.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/color_console_other.go) | Giữ | Phát hiện terminal trên Unix. |
| [color_console_windows.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/color_console_windows.go) | Giữ | Hỗ trợ console Windows. |
| [color_router.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/color_router.go) | Tách | Màu HTTP method, status, thời lượng. |
| [color_router_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/color_router_test.go) | Tách | Test formatter chuyên HTTP. |
| [console_config.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/console_config.go) | Giữ | Tạo console writer và bắt đầu managed logging. |
| [drain_status_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/drain_status_test.go) | Giữ | Trạng thái drain và timeout. |
| [event_format.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/event_format.go) | Giữ | Định dạng event, timestamp và caller. |
| [event_writer.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/event_writer.go) | Giữ | Hợp đồng và registry writer. |
| [event_writer_base.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/event_writer_base.go) | Giữ | Queue, worker, giới hạn drain. |
| [event_writer_console.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/event_writer_console.go) | Giữ | Ghi vào stream qua util.NopCloser. |
| [event_writer_failure_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/event_writer_failure_test.go) | Giữ | Lỗi writer và ghi thiếu. |
| [flags.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/flags.go) | Giữ | Cờ định dạng log. |
| [format_args_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/format_args_test.go) | Giữ | Dùng lại message và bảo vệ thông tin trong URL. |
| [init.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/init.go) | Giữ | Xác định prefix của caller. |
| [level.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/level.go) | Giữ | Mức log và biểu diễn chuỗi. |
| [logger.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/logger.go) | Giữ | Chuẩn hóa tham số ghi log. |
| [logger_global.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/logger_global.go) | Giữ | Bootstrap, StartDefault và bàn giao manager. |
| [logger_global_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/logger_global_test.go) | Giữ | Bàn giao, concurrency và timeout. |
| [logger_impl.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/logger_impl.go) | Giữ | Dispatch event và quản lý writer. |
| [logger_lifecycle_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/logger_lifecycle_test.go) | Giữ | Ownership, thay writer và đóng logger. |
| [logger_manager_global_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/logger_manager_global_test.go) | Giữ | Đăng ký logger theo tên, kiểm tra timeout. |
| [manager.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/manager.go) | Giữ | Tạo và đóng logger theo tên. |
| [manager_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/manager_test.go) | Giữ | Kiểm tra manager đồng thời. |
| [queue_overflow_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/queue_overflow_test.go) | Giữ | Kiểm tra tràn queue và ưu tiên event. |
| [stack.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/log/stack.go) | Giữ | Định dạng stack trace. |

## modules/util

| File | Quyết định | Lý do |
|---|---|---|
| [error.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/util/error.go) | Tách | Error mapping phụ thuộc net/http. |
| [io.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/util/io.go) | Giữ | NopCloser cho stream mượn của process. |
| [optional_arg.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/util/optional_arg.go) | Tách | Không có consumer trong startup. |
| [optional_arg_test.go](https://github.com/datvtph41107/bescom/blob/3f6a873dc73ce1703115ff0b3b466a1bc53879d5/modules/util/optional_arg_test.go) | Tách | Đi theo optional_arg.go. |

## Bổ sung

main_test.go chạy binary con từ thư mục tạm. conf/ chứa ba INI mẫu độc lập. .env.example chỉ mô tả hai biến được hỗ trợ. .vscode/launch.json cấu hình debug. vendor/ chứa mã dependency để build offline. README.md hướng dẫn debug và chạy kiểm tra.

