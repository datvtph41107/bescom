# Kỷ luật ra quyết định kỹ thuật của BESCOM

Áp dụng cho developer, reviewer và agent làm việc trên build-dev. Mục tiêu là để một người mới tự dự đoán được kết quả, kiểm tra dự đoán và phản biện cả code hiện hành. [BUILD-D08](../../DECISIONS.md#build-dev-current) xác lập cách review. Mỗi policy sản phẩm vẫn cần căn cứ riêng.

<a id="problem-framing"></a>
## BUILD-D09 · Kiểm tra tiền đề trước khi so sánh giải pháp

Khi nghe “người dùng có thể nhập sai”, hãy tìm đường nhập thật. Ai có quyền thay đổi dữ liệu, qua giao diện nào, ở giai đoạn nào? Ai chịu hậu quả nếu giữ nguyên? Với công việc tự động, lần từ sự kiện kích hoạt tới tài nguyên bị tác động. Nếu chưa tìm thấy đường đó, ghi giả thuyết và kiểm tra trước khi thêm code.

Phân biệt nguồn và mức độ chắc chắn. Yêu cầu của chủ dự án và quyết định đã chốt xác lập hành vi mong muốn trong phạm vi tương ứng. Source, test và kết quả chạy cho biết implementation đang làm gì và đã kiểm chứng tới đâu. Thử nghiệm cũ, cách làm của Gitea và dự đoán của người review có thể gợi ý tình huống kiểm tra. Chúng không tự tạo nghĩa vụ cho BESCOM.

**Chi phí có tương xứng?** So hậu quả nếu giữ nguyên với chi phí xây, kiểm thử, vận hành và thay đổi về sau. Xét khả năng phát hiện, phục hồi và đảo ngược. Một lỗi local dễ sửa có thể chỉ cần thông báo từ thao tác thật. Sai quyền truy cập hoặc mất dữ liệu cần phòng ngừa khi đã biết đường gây hại, kể cả chưa có incident. Không suy ra độ tin cậy của dữ liệu chỉ từ chức danh người nhập.

**Khi nào cần hỏi?** Đọc quyết định hiện hành và caller trước. Nếu vẫn còn hai cách hiểu làm thay đổi quyền, dữ liệu, hành vi công khai hoặc chi phí khó đảo ngược, nêu tình huống cho kết quả khác nhau và hỏi đúng quyết định còn thiếu. Tiếp tục phần độc lập trong phạm vi được giao. Với chi tiết dễ đảo ngược đã nằm trong contract, tự chọn và kiểm chứng. Không biến việc xác minh thành thủ tục cho từng dòng code.

**Ví dụ tại [9513b163](https://github.com/datvtph41107/bescom/tree/9513b1636f3d21c66bd51c8fdc4f9d34ff31f915).** Người chuẩn bị [conf/app.ini](../../conf/app.ini) đặt port trước startup. [CLI](../../cmd/main.go) và [web command](../../cmd/web.go) không đăng ký `--port`. Không có căn cứ gán thao tác này cho người học. D06 yêu cầu key và miền 1–65535. Khi review, phân biệt nghĩa vụ giữ hành vi đó với lựa chọn viết từng nhánh báo lỗi. Nếu chủ dự án muốn đổi policy, tình huống cần chốt là “có file nhưng thiếu HTTP_PORT thì dừng hay dùng 8080?”. Giá trị trong file được commit chưa chứng minh có fallback trong binary. D09 giữ nguyên D06.

## Đọc hệ thống từ một revision

Khi nhận yêu cầu đọc toàn bộ source, chốt branch và SHA. Lập danh mục từ cây Git, build targets, entrypoint, imports, test và cấu hình. Phân biệt chương trình chạy, công cụ độc lập, source giữ lại, tài liệu lịch sử và phần chưa đọc. Duyệt từng nhóm trong phạm vi yêu cầu, ghi phần đã đọc và khoảng trống. Liệt kê tên file chưa đủ để tuyên bố đã đọc nội dung. Đối chiếu từng kết luận quan trọng với caller, thao tác thật và đường lỗi. Khi chỉ sửa một hành vi, thu hẹp theo đường liên quan.

Trên build-dev, [Makefile](../../Makefile) chỉ định phạm vi test Go. Đi từ [main](../../main.go) qua [CLI](../../cmd/main.go) đến [web](../../cmd/web.go). Tách việc đăng ký route khỏi lúc request chạy. Một package nằm trong tree hoặc go.mod chưa chứng minh binary gọi nó. Xác minh bằng import và call site, dùng `go list -deps .` khi có toolchain phù hợp.

Theo một giá trị từ nguồn tới nơi tiêu thụ. Với state dùng chung, tìm cả nơi ghi và thứ tự khởi tạo. Với resource, tìm ai tạo, ai nhận ownership, khi nào báo sẵn sàng, ai hủy hoặc đóng nếu khởi tạo dở, khi đang phục vụ và khi dừng. Xét restart, dữ liệu còn lại và dấu hiệu người vận hành nhìn thấy nếu có liên quan. Đừng suy ra intent chỉ từ tên package.

## Đánh đổi trước khi viết

Bắt đầu bằng hành vi cần giữ và một tình huống có thể bác bỏ phương án mình thích. So sánh giữ nguyên với thay đổi nhỏ nhất trên **cùng input**. Nêu ai hưởng lợi, điều gì có thể mất, chi phí vận hành và chi phí cho người sửa tiếp theo. Nếu lợi ích phụ thuộc vào tốc độ hoặc quy mô, đo hoặc ghi rõ chưa biết.

Ưu tiên tính đúng đắn, bảo mật, toàn vẹn dữ liệu và contract đã chốt. Trong các cách đáp ứng chúng, chọn cách đơn giản để đọc, chẩn đoán, kiểm thử và vận hành. Một rủi ro đã có căn cứ đủ để phòng ngừa trước khi có sự cố. Khả năng tương lai chưa xác định chỉ là giả thuyết.

- **Validation.** Xác định nguồn dữ liệu và invariant. Phân biệt cú pháp của parser, policy ứng dụng và kết quả chỉ thao tác thật mới biết. Thử bỏ hoặc chuyển kiểm tra trong lập luận. Nếu kết quả khác, ai bị ảnh hưởng? Giữ kiểm tra ở nơi đủ thông tin, kể cả nhiều lớp khi mỗi lớp bảo vệ một ranh giới riêng. Không mặc định mỗi key cần một chuỗi kiểm tra hoặc một default.
- **Abstraction.** Chỉ ra consumer, trách nhiệm và phần lặp hoặc rủi ro được loại bỏ. Xem Go, thư viện và code hiện có giải quyết đến đâu. Đặt tên theo hành vi. Thêm interface, manager hay package khi lợi ích đủ bù chi phí lần theo control flow.
- **State và concurrency.** Trước khi thêm global hoặc goroutine, xác định writer, reader, thời điểm công bố, điều kiện dừng và cách cô lập test. Exported var cho phép package khác ghi. Cleanup chỉ khôi phục state, không đồng bộ truy cập đồng thời. Nếu thay đổi runtime, xét cả resource đã tạo từ giá trị cũ.
- **Lỗi và vận hành.** Giữ nguyên nhân khi caller cần kiểm tra, thêm ngữ cảnh giúp xử lý, xác định ai báo lỗi và ai quyết định tiếp tục hay dừng. Kiểm tra tác dụng phụ trước khi retry. Đừng báo thành công trước khi thao tác quyết định thành công.

## Ai có quyền chốt và khi nào dừng

Developer tự quyết chi tiết triển khai trong contract và phạm vi được giao. Người đề xuất chịu trách nhiệm giải thích thay đổi. Chủ dự án chốt thay đổi contract, kiến trúc hoặc quyền thực thi vượt phạm vi đã giao. Agent tuân theo quyền của từng yêu cầu. Khi người học tự viết, hướng dẫn bằng dự đoán và phép thử rồi review code họ viết.

Reviewer yêu cầu sửa trước khi chấp nhận nếu thay đổi âm thầm đổi contract, phá invariant, làm rò resource, tạo race đã xác định hoặc làm hỏng kiểm thử liên quan. Với complexity chưa giải thích được, chỉ ra nhánh cụ thể và yêu cầu bằng chứng hoặc rút gọn. Không chặn chỉ vì sở thích cú pháp, số dòng, số điều kiện hoặc suy đoán tác giả dùng AI. Đây là quy ước review của dự án. CI chỉ thực thi những check thực sự được cấu hình.

Với thay đổi quan trọng, ghi ngắn gọn vào [DECISIONS](../../DECISIONS.md#build-dev-current) hành vi, căn cứ, phương án bị loại, đánh đổi, cách kiểm và điều kiện mở lại. Tách refactor giữ hành vi khỏi thay đổi policy. Nêu rõ đã chạy gì, kết quả và phần chưa kiểm. Khi đủ căn cứ trong thẩm quyền, chốt và làm. Khi còn bất định, chọn phép thử có khả năng đổi kết luận. Chỉ mở lại khi có yêu cầu xem xét, bằng chứng mới, regression hoặc điều kiện đã ghi. Đây là kỷ luật suy luận, không bắt mọi câu trả lời điền một mẫu.

## Đọc Gitea có phản biện

Đọc caller và callee cùng SHA, tìm mutation site và test. Dùng issue để tìm hoàn cảnh, diff để kiểm tra thay đổi, review để hiểu phương án bị phản biện. Phân biệt quy chuẩn công bố, convention quan sát được, ngoại lệ lịch sử, ý kiến cá nhân và suy luận của mình. Khi cùng vấn đề, cân nhắc tổ chức của Gitea và giải thích khác biệt theo BESCOM.

- [Quy chuẩn thêm option](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/docs/development.md#creating-new-configuration-options) yêu cầu đồng bộ source, INI mẫu và tài liệu. [Default HTTP_PORT](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/server.go#L149-L155) là lựa chọn của một loader. Hai bằng chứng này có thẩm quyền khác nhau.
- [PR 22405](https://github.com/go-gitea/gitea/pull/22405) tách loader để dễ test. [Issue 25377](https://github.com/go-gitea/gitea/issues/25377) và [PR 25395](https://github.com/go-gitea/gitea/pull/25395) liên quan đến lưu configuration sau khi đọc default. BESCOM hiện chỉ đọc INI. Chi phí của provider riêng chưa được biện minh bằng tình huống ghi file này.
- [setPort](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/cmd/web.go#L296-L325) ghi vào settings từ CLI. [PR 39915](https://github.com/go-gitea/gitea/pull/39915) minh họa lỗi cô lập state khi chạy test lặp lại. [Ý kiến review 38884](https://github.com/go-gitea/gitea/pull/38884#issuecomment-5280563934) đặt vấn đề chi phí hiểu test harness. Không suy ra Gitea cấm test loader hoặc bảo đảm mọi global bất biến.

## Tự kiểm tra bằng source BESCOM

Trước khi xem kết luận, dự đoán kết quả nếu thay đúng một yếu tố. Các ví dụ dưới đây dựa trên [snapshot 08a5c886](https://github.com/datvtph41107/bescom/tree/08a5c88614c3a6f2339d0c727f6b9d1b4c89e083). Đọc lại HEAD khi code thay đổi.

| Thay đổi giả định | Dấu hiệu phân biệt và bằng chứng |
|---|---|
| Load INI trước khi kiểm tra đối số | Chạy web extra từ thư mục thiếu INI. [Test CLI](../../cmd/main_test.go) yêu cầu lỗi đối số trước, help và version vẫn dùng được. |
| Gộp lỗi thiếu section và key, hoặc tự điền 8080 | [TestLoad](../../modules/setting/setting_test.go) chỉ đòi lỗi ở cả hai ca. Gộp có thể giảm độ chi tiết chẩn đoán. Điền default làm đổi kết quả từ lỗi thành chạy. File mẫu không tự tạo default. |
| Giao toàn bộ port cho listener | [Go Listen](https://pkg.go.dev/net#Listen) có thể chọn cổng khi port bằng 0. [Loader](../../modules/setting/server.go) hiện bảo đảm 1–65535. Port hợp lệ nhưng bận vẫn phải do bind thật xác nhận. Thử bind rồi đóng trước có khoảng đua. |
| Đổi port trong global khi web đang chạy | Listener đã bind theo địa chỉ cũ. Gán biến không chuyển socket. Trước khi đề xuất reload, xác định ai thay listener và xử lý bind mới thất bại. |
| Thêm VERSION vào INI | CLI lấy version từ build. [Router](../../routers/init.go) truyền giá trị qua [API v1](../../routers/api/v1/api.go) tới [handler](../../routers/api/v1/misc/version.go). Hai nguồn có thể báo khác nhau. So sánh CLI và GET trên cùng binary. |
| Dùng ResponseRecorder để kết luận HEAD có body trên mạng | [TestHead](../../routers/init_test.go) dùng HTTP server thật để quan sát body client nhận. Chọn phép kiểm đúng tầng. |

Khi học, giải thích một trường hợp chưa có sẵn đáp án bằng cách trên. Ví dụ nếu thêm worker ghi log, khi nào được đóng writer để tránh mất bản ghi? Tìm bằng chứng về worker thực sự hoạt động trước khi thiết kế graceful shutdown.
