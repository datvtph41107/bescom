# Kỷ luật ra quyết định kỹ thuật của BESCOM

Áp dụng cho developer, reviewer và agent làm việc trên build-dev. Mục tiêu là để một người mới tự dự đoán được kết quả, kiểm tra dự đoán và phản biện cả code hiện hành. [BUILD-D08](../../DECISIONS.md#build-dev-current) xác lập cách review. Mỗi policy sản phẩm vẫn cần căn cứ riêng.

<a id="problem-framing"></a>
## BUILD-D09 · Kiểm tra tiền đề trước khi so sánh giải pháp

Khi nghe “người dùng có thể nhập sai”, hãy tìm đường nhập thật. Ai có quyền thay đổi dữ liệu, qua giao diện nào, ở giai đoạn nào? Ai chịu hậu quả nếu giữ nguyên? Với công việc tự động, lần từ sự kiện kích hoạt tới tài nguyên bị tác động. Nếu chưa tìm thấy đường đó, ghi giả thuyết và kiểm tra trước khi thêm code.

Phân biệt nguồn và mức độ chắc chắn. Yêu cầu của chủ dự án và quyết định đã chốt xác lập hành vi mong muốn trong phạm vi tương ứng. Source, test và kết quả chạy cho biết implementation đang làm gì và đã kiểm chứng tới đâu. Thử nghiệm cũ, cách làm của Gitea và dự đoán của người review có thể gợi ý tình huống kiểm tra. Chúng không tự tạo nghĩa vụ cho BESCOM.

**Chi phí có tương xứng?** So hậu quả nếu giữ nguyên với chi phí xây, kiểm thử, vận hành và thay đổi về sau. Xét khả năng phát hiện, phục hồi và đảo ngược. Một lỗi local dễ sửa có thể chỉ cần thông báo từ thao tác thật. Sai quyền truy cập hoặc mất dữ liệu cần phòng ngừa khi đã biết đường gây hại, kể cả chưa có incident. Không suy ra độ tin cậy của dữ liệu chỉ từ chức danh người nhập.

**Khi nào cần hỏi?** Đọc quyết định hiện hành và caller trước. Nếu vẫn còn hai cách hiểu làm thay đổi quyền, dữ liệu, hành vi công khai hoặc chi phí khó đảo ngược, nêu tình huống cho kết quả khác nhau và hỏi đúng quyết định còn thiếu. Tiếp tục phần độc lập trong phạm vi được giao. Với chi tiết dễ đảo ngược đã nằm trong contract, tự chọn và kiểm chứng. Không biến việc xác minh thành thủ tục cho từng dòng code.

**Ví dụ tại [9513b163](https://github.com/datvtph41107/bescom/tree/9513b1636f3d21c66bd51c8fdc4f9d34ff31f915).** Người chuẩn bị [conf/app.ini](../../conf/app.ini) đặt port trước startup. [CLI](../../cmd/main.go) và [web command](../../cmd/web.go) không đăng ký `--port`. Không có căn cứ gán thao tác này cho người học. D06 yêu cầu key và miền 1–65535. Khi review, phân biệt nghĩa vụ giữ hành vi đó với lựa chọn viết từng nhánh báo lỗi. Nếu chủ dự án muốn đổi policy, tình huống cần chốt là “có file nhưng thiếu HTTP_PORT thì dừng hay dùng 8080?”. Giá trị trong file được commit chưa chứng minh có fallback trong binary. D09 giữ nguyên D06 tại thời điểm đó. [D13](build-dev.md#settings-checkpoint) chuyển sang mặc định 8080.

<a id="practice-delivery"></a>
## BUILD-D12 · Ai làm phần việc nào?

Chọn theo ý định hiện tại. D10 mô tả công việc kỹ thuật đang diễn ra. Hai cách cộng tác dưới đây xác định ai thực hiện phần việc chính. Có thể đổi ngay trong một phiên khi người dùng đổi yêu cầu.

**Developer Practice · học và tự viết.** Bắt đầu bằng một kết quả có thể nhìn thấy, chẳng hạn một lệnh và một request cho kết quả khác nhau. Giữ đường đi từ input đến consumer trong tầm nhìn. Mỗi lượt có một trọng tâm, thường 150–350 từ nếu đủ. Giải thích trọn cơ chế liên quan, tránh chia vụn theo từng dòng hoặc tự giải cả bài. Chỉ đi sâu vào dependency đang cản trở việc hiểu rồi quay về. Ghi ý phụ ngắn trong chat để khỏi mất mạch.

- Nếu cần người học tham gia, chọn một thao tác có giá trị nhất lúc đó, như dự đoán đầu ra kèm lý do, sửa một đoạn code, chọn phép thử phân biệt hai giả thuyết hoặc giải thích kết quả bất ngờ. Đủ bằng chứng rồi thì dùng ngay, đừng bắt trình bày lại.
- “Tiếp” khi đang giải thích nghĩa là hoàn thành ý còn thiếu. Khi đang chờ thử, giữ điểm dừng và cho một gợi ý cụ thể. Nếu tiếp tục lặp, giảm tải bằng ví dụ đối chiếu hoặc hai lựa chọn có hệ quả khác nhau. Tránh hỏi dồn hoặc lặp nguyên câu. Không suy đoán trạng thái tinh thần. Khi được hỏi thẳng, xin lời giải hay muốn bỏ qua, đáp ứng và ghi đúng phần chưa tự kiểm chứng.
- Khép chặng bằng quan hệ nhân quả đã rút ra, bằng chứng và giới hạn áp dụng. Có thể đổi một điều kiện để kiểm tra khả năng vận dụng. Phân biệt kết quả chương trình, lời giải do agent đưa ra và điều người học đã tự dự đoán, giải thích hoặc thực hiện. Không tự chấm trình độ. Phần kết D10 đủ chứa điểm dừng, không thêm mẫu báo cáo.

**Engineering Delivery · giao kết quả.** Khi yêu cầu nêu rõ việc cần giao, hoàn thành phần đã được phép, kiểm tra và báo kết quả, kể cả khi trước đó đang học. Không biến nhiệm vụ thành bài kiểm tra kiến thức. Nếu vừa yêu cầu làm vừa muốn hiểu, giao kết quả kèm một ví dụ nhân quả từ chính thay đổi. “Tiếp” không nâng phạm vi từ review sang sửa, từ sửa sang push hoặc từ push sang deploy. Nếu chỉ còn quyết định thuộc chủ dự án, nêu đúng lựa chọn và hệ quả.

**Khi chuyển việc**, dùng [quy tắc khôi phục](agent-bootstrap.md#resume-build-dev). Giữ một dòng trong chat khi cần mang điểm dừng sang phiên khác. Chỉ cập nhật hồ sơ chung khi được giao. Xem [ca kiểm tra D12](agent-evaluation.md#build-dev-d12).

<a id="working-modes"></a>
## BUILD-D10 · Chọn chế độ theo việc cần làm

D09 giúp xác định vấn đề. D08 giúp cân nhắc thay đổi. D10 giúp người đọc kiểm tra developer đã làm gì với những căn cứ đó. Chọn chế độ theo điều còn thiếu để hoàn thành yêu cầu. Có thể dùng một chế độ duy nhất. Chỉ nêu chuyển tiếp có ảnh hưởng đến kết quả. Tên chế độ mô tả công việc, độc lập với model, mức tính toán và quyền thao tác.

| Chế độ | Khi dùng | Hành vi developer và điểm dừng |
|---|---|---|
| Investigation · Điều tra | Chưa rõ hành vi hoặc nguồn | Lần từ caller đến consumer, kiểm tra cả đường lỗi. Dừng khi có đường dẫn kiểm chứng được hoặc chỉ ra đúng bằng chứng còn thiếu. |
| Critical Thinking · Phản biện | Tiền đề đáng ngờ hoặc bằng chứng mâu thuẫn | Tìm phản ví dụ có thể thay đổi kết luận, kể cả với nhận định của chính mình. Nêu điều được giữ, bị bác bỏ hoặc còn mở. |
| Invention · Sáng tạo | Cách hiện có vướng giới hạn cụ thể | Đề xuất phương án khác, ghi rõ giả định và một phép thử rẻ để loại phương án yếu. Giữ prototype tách khỏi core cho tới khi được chấp nhận. |
| Engineering Judgment · Quyết định | Đủ thông tin để chọn | So sánh giữ nguyên với phương án khả thi trên cùng tình huống. Chọn, nêu đánh đổi và điều kiện mở lại. Nếu vượt thẩm quyền, ghi là đề xuất và hỏi đúng điểm cần chốt. |
| Implementation · Triển khai | Đã có contract và quyền sửa | Theo convention gần nhất, giới hạn diff, bảo toàn hành vi ngoài phạm vi. Nếu phát hiện xung đột, quay lại quyết định bị ảnh hưởng. Xong thay đổi thì kiểm chứng trong cùng lượt khi có thể. |
| Verification · Kiểm chứng | Có nhận định hoặc thay đổi cần kiểm tra | So kỳ vọng với kết quả quan sát đúng tầng. Nêu phép kiểm, kết quả và giới hạn. Khi sai lệch, cô lập nguyên nhân trước khi sửa. |

**Mức tự do theo tác động.** Khi khám phá, thử nhiều hướng trong phạm vi được giao. Khi phát triển theo contract, tự quyết chi tiết dễ đảo ngược và giữ cách tổ chức hiện có. Với core dùng chung, truy vết consumer và invariant trước khi đổi startup, quyền, ghi dữ liệu, API công khai hay vòng đời resource. Chỉ thay contract khi có thẩm quyền, kèm cách phát hiện regression và phục hồi tương xứng. Chế độ không cấp thêm quyền. Một yêu cầu chỉ đọc vẫn là chỉ đọc khi phát hiện bug.

<a id="response-close"></a>
### Chốt cuối mỗi câu trả lời BESCOM

Trả lời vấn đề trước. Kết một lần bằng mẫu dưới, thường 2–4 dòng. Có thể gộp thành một câu cho câu hỏi ngắn. Tóm tắt căn cứ và đánh đổi có thể kiểm tra, tránh kể lại quá trình suy nghĩ hoặc nhắc lại cả câu trả lời. Người dùng yêu cầu định dạng riêng thì ưu tiên yêu cầu đó.

> **Chốt BESCOM · [đối tượng, đường dẫn hoặc mã quyết định]**
>
> **Chế độ** — Việc đã làm và lý do chọn chế độ.
>
> **Bằng chứng** — Nguồn hoặc phép kiểm nào ảnh hưởng đến kết luận, giới hạn ở đâu.
>
> **Kết luận** — Đề xuất, đã chốt, đã sửa, đã kiểm chứng hay còn mở. Nếu còn rủi ro đáng kể, nêu nơi chịu tác động và điều kiện xem lại.
>
> **Tiếp** — Chỉ khi còn việc, ghi chế độ kế và hành vi có thể quan sát để chuyển bước.

Không lặp khối trong cập nhật tiến độ. Không tự tạo việc tiếp theo khi yêu cầu đã xong. Khi hết phiên, nếu được giao ghi repo, chuyển kết quả bền vững vào DECISIONS, HANDOFF hoặc TODO theo trách nhiệm. Không tự commit mỗi lượt chat.

**Ví dụ rút gọn, chỉ đọc.** Chốt BESCOM · D06 — Phản biện giả định về port. `cmd/web.go` gọi `setting.Load()`, không đăng ký flag port. Chưa có căn cứ thêm validation cho CLI. Chưa chạy binary.

**Ví dụ kiểm chứng chưa đủ.** Chốt BESCOM · HEAD /api/v1/version — Điều tra vì cần biết client nhận gì. [TestHead](../../routers/init_test.go) dùng HTTP server thật. Đã xác định phép kiểm, chưa chạy. Tiếp · Verification — chạy TestHead khi được giao và kiểm tra status cùng độ dài body phía client.

Đánh giá hiệu quả theo [ca D10](agent-evaluation.md#build-dev-d10). Nếu phần kết có thể dùng nguyên văn cho bất kỳ dự án nào, hãy thay bằng một hành vi và căn cứ cụ thể của BESCOM.

<a id="evidence-risk"></a>
## BUILD-D11 · Dùng bằng chứng để quyết định và theo rủi ro đến cùng

**Trước khi tìm nguồn**, nêu điểm chưa chắc có thể làm đổi lựa chọn. Khi thảo luận, trình bày phản ví dụ mạnh nhất nếu nó ảnh hưởng quyết định. Nếu người khác phản biện, kiểm tra lại tiền đề và nói rõ phần kết luận được giữ hoặc sửa, cùng lý do. Dừng nghiên cứu khi đã đủ căn cứ cho quyết định trong phạm vi được giao. Nếu vẫn thiếu, chọn phép thử nhỏ nhất có thể phân biệt các phương án.

**Dẫn ngay cạnh nhận định quan trọng.** Với BESCOM, trỏ tới requirement hoặc decision khi nói về điều phải làm, tới caller và callee cùng SHA khi nói về điều code đang làm. Với thư viện, kiểm tra phiên bản dự án dùng, ưu tiên hợp đồng chính thức và đối chiếu source khi semantics quyết định kết quả. Với Gitea, nối issue, thay đổi thực sự đã merge và consumer khi cần giải thích lịch sử. Một review cho biết quan điểm của người viết. Khi nguồn mâu thuẫn, nêu khác biệt phiên bản, điều kiện chạy hoặc phạm vi chưa giải quyết. Đừng dùng số lượng link để suy ra độ chắc chắn.

**Theo lỗi từ trước đến sau thay đổi.** Với rủi ro đáng kể, mô tả tình huống kích hoạt, tác động, người chịu ảnh hưởng và khả năng đảo ngược. Phân biệt các cách xử lý sau.

- Loại bỏ đường gây lỗi hoặc giảm hậu quả. Nêu tình huống nào vẫn có thể thất bại sau biện pháp đó.
- Giao việc cho thư viện, tầng khác hoặc operator. Xác minh bên nhận có đủ thông tin, thẩm quyền và cơ chế báo lỗi. So thời điểm phát hiện, tín hiệu còn thấy được và công sức phục hồi. Nếu chỉ đẩy lỗi tới runtime hoặc mất tín hiệu, nói rõ chi phí đó.
- Chấp nhận phần còn lại trong phạm vi được ủy quyền. Ghi vì sao đáng chấp nhận, ai theo dõi, dấu hiệu cần xem lại và cách phản ứng. Nếu vượt quyền hoặc phá invariant, nêu đề xuất để chủ dự án quyết định. Việc hoãn xử lý không tự tạo ra chấp thuận.
- Khi đang có sự cố, ưu tiên hạn chế thiệt hại bằng hành động có thể đảo ngược trong quyền được giao. Giữ bằng chứng cần thiết, kiểm tra phục hồi rồi tìm nguyên nhân. Phân biệt tình trạng đã phục hồi với nguyên nhân đã được xử lý.

Áp dụng theo mức tác động. Với câu hỏi nhỏ, một dẫn chứng trực tiếp và kết luận thường đủ. Với quyết định khó đảo ngược, ghi căn cứ, phần chưa giải quyết và điều kiện mở lại trong DECISIONS. Không tự đặt xác suất, ngưỡng hoặc người chịu trách nhiệm khi chưa xác định.

### Ví dụ review · Khi nào listener đã đóng mà công việc vẫn còn?

Tại [cmd/web.go](https://github.com/datvtph41107/bescom/blob/5590de0e12dc1d225a833770586d4afc320099bc/cmd/web.go#L30-L51), sau khi bind thành công, `listen` gọi `server.Serve(listener)`. Với [Go 1.27.1](https://github.com/datvtph41107/bescom/blob/5590de0e12dc1d225a833770586d4afc320099bc/go.mod#L3), [Serve đóng listener](https://github.com/golang/go/blob/go1.27.1/src/net/http/server.go#L3504-L3528). Không cần thêm lần đóng chỉ để xử lý đường Serve trả về. Nếu sau này thêm một bước có thể thất bại giữa bind và Serve, caller vẫn phải đóng listener khi bước đó lỗi.

[Shutdown](https://github.com/golang/go/blob/go1.27.1/src/net/http/server.go#L3229-L3243) cho thấy giới hạn của kết luận trên. Nếu sau này gọi Shutdown từ goroutine khác, Serve có thể trả ErrServerClosed khi request vẫn đang xử lý. [RunMainApp](https://github.com/datvtph41107/bescom/blob/5590de0e12dc1d225a833770586d4afc320099bc/cmd/main.go) hiện trả mã 1 khi nhận lỗi. Chỉ bỏ qua ErrServerClosed vẫn có thể khiến process thoát sớm. Khi có yêu cầu dừng êm, tầng điều phối phải chờ kết quả Shutdown và quyết định cách xử lý timeout. Phép thử đề xuất là giữ một request đang chạy, kích hoạt dừng rồi quan sát lúc client nhận response và lúc process thoát, thử riêng trường hợp quá hạn. Đây là phân tích source và giả thuyết thay đổi, chưa phải kết quả chạy hay quyết định thêm graceful manager.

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

<a id="reference-decisions"></a>
## BUILD-D14 · Từ hành vi của BESCOM đến quyết định thiết kế

Có thể nghiên cứu một cơ chế trước khi cần triển khai. Khi đề xuất thay đổi, bắt đầu bằng kết quả mà một người hoặc thành phần trong BESCOM đang cần. Chọn một tình huống cụ thể đủ sức làm thay đổi quyết định.

### Lần từ nơi sử dụng về nơi khai báo

Đọc consumer trước. Theo dấu giá trị qua caller, nơi khởi tạo, nơi có quyền ghi và nơi chịu hậu quả khi thao tác thất bại. Với resource, xác định ai tạo, ai yêu cầu dừng và ai chờ hoàn tất. Khi đặt hai codebase cạnh nhau, ghép các hàm theo trách nhiệm, kể cả khi một hàm bên này tương ứng nhiều file bên kia.

Phân biệt sáu tầng khi cần giải thích nguyên nhân. Go quy định zero value. OS cấp socket. Dependency diễn giải địa chỉ. Developer chịu trách nhiệm về thứ tự khởi tạo và khả năng kiểm thử. Application chọn địa chỉ lắng nghe. Nghiệp vụ xác định ai cần sử dụng dịch vụ và với mục đích gì. Chỉ phân tích những tầng có thể đổi kết luận.

Đọc source cùng revision trong từng dự án. Tìm test, issue, diff hoặc review nếu cần chứng minh vì sao thiết kế xuất hiện. Phân biệt cơ chế chung với yêu cầu vận hành, đặc thù nghiệp vụ, tương thích lịch sử và quy ước dự án. Một comment review cho biết phương án từng được cân nhắc. Muốn gọi đó là quy định, cần có hướng dẫn hoặc quyết định được chấp nhận.

### Chọn mức áp dụng

| Quyết định | Căn cứ và ví dụ |
|---|---|
| Adopt · tiếp nhận | Cùng trách nhiệm và cùng điều kiện. Tách loader theo section để có thể kiểm tra mapping độc lập. |
| Adapt · điều chỉnh | Cùng nguyên tắc, khác phạm vi. Gitea chuẩn bị config cho nhiều command. BESCOM load trong web action sau khi kiểm tra argument để giữ thứ tự báo lỗi. |
| Defer · hoãn | Chưa có consumer. Xem lại cơ chế lưu riêng của provider khi BESCOM cần ghi lại INI sau khi đọc default. |
| Reject · loại trong phạm vi hiện tại | Xung đột với contract. Gọi fatal trong loader sẽ lấy mất quyền trả lỗi và exit status của CLI theo D07. |

Đổi một điều kiện rồi dự đoán điều gì sẽ khác. Chọn phép kiểm có thể bác bỏ dự đoán. Nêu chi phí khi giữ nguyên và khi thay đổi, ai phát hiện lỗi, khi nào cần mở lại. Dùng kết luận ngắn theo D10. Bảng trên hỗ trợ phán đoán, không yêu cầu báo cáo đủ bốn lựa chọn.

### Bài kiểm tra · Server trả HTTP 200 có chứng minh đã đọc đúng port?

Tại [BESCOM 1777a80](https://github.com/datvtph41107/bescom/blob/1777a80a7321a156349378657947b1438c4ba3e2/cmd/web.go), web action nhận Config cục bộ. [Loader](https://github.com/datvtph41107/bescom/blob/1777a80a7321a156349378657947b1438c4ba3e2/modules/setting/server.go) yêu cầu port từ 1 đến 65535. [Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/server.go#L149-L155) gán default khi loader chạy. Trong PR 22405, [zeripath](https://github.com/go-gitea/gitea/pull/22405#issuecomment-1382911558) nêu lợi ích của việc tách khỏi global state và [lunny](https://github.com/go-gitea/gitea/pull/22405#issuecomment-1383473440) đề nghị đợi đến khi cần. Review này cho thấy đánh đổi về testability và thời điểm refactor.

Trong thử nghiệm riêng với port dạng chuỗi ở package level, bỏ lời gọi Load khiến biến giữ chuỗi rỗng. [Go Listen](https://pkg.go.dev/net#Listen) có thể nhận cổng do OS cấp. Gọi API ở cổng đó vẫn thành công. Để kiểm tra đúng contract, đặt port 9090 khi cổng trống, đối chiếu địa chỉ thực của listener với 127.0.0.1:9090 và xác nhận PID đang phục vụ. HTTP 200 đơn lẻ chỉ chứng minh có server trả lời. Kết quả của bản thử không thay đổi policy trên nhánh.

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
| Giao toàn bộ port cho listener | [Go Listen](https://pkg.go.dev/net#Listen) có thể chọn cổng khi port bằng 0. [Loader](../../modules/setting/server.go) từ D13 giữ chuỗi port cho listener phân giải. Port hợp lệ nhưng bận vẫn phải do bind thật xác nhận. Thử bind rồi đóng trước có khoảng đua. |
| Đổi port trong global khi web đang chạy | Listener đã bind theo địa chỉ cũ. Gán biến không chuyển socket. Trước khi đề xuất reload, xác định ai thay listener và xử lý bind mới thất bại. |
| Thêm VERSION vào INI | CLI lấy version từ build. [Router](../../routers/init.go) truyền giá trị qua [API v1](../../routers/api/v1/api.go) tới [handler](../../routers/api/v1/misc/version.go). Hai nguồn có thể báo khác nhau. So sánh CLI và GET trên cùng binary. |
| Dùng ResponseRecorder để kết luận HEAD có body trên mạng | [TestHead](../../routers/init_test.go) dùng HTTP server thật để quan sát body client nhận. Chọn phép kiểm đúng tầng. |

Khi học, giải thích một trường hợp chưa có sẵn đáp án bằng cách trên. Ví dụ nếu thêm worker ghi log, khi nào được đóng writer để tránh mất bản ghi? Tìm bằng chứng về worker thực sự hoạt động trước khi thiết kế graceful shutdown.
