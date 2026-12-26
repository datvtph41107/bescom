# Bescom — build-dev work queue

<a id="current"></a>
## BUILD-DEV-01 · Current · 2026-12-25

- **BUILD-D11** — Trong cùng bài version, yêu cầu reviewer chỉ ra bằng chứng phân biệt phiên bản binary vừa gọi với process đang phục vụ. Nếu hai giá trị khác nhau, xác định ai có thể chẩn đoán nhầm, kiểm tra đúng process trước khi đề xuất đổi code. Dùng [ca D11](docs/engineering/agent-evaluation.md#build-dev-d11) nếu cần đánh giá thêm.

- **BUILD-D09/D10** — Dùng bài version bên dưới làm ca đầu tiên trong phiên mới chỉ đọc. Reviewer đối chiếu [D10-A](docs/engineering/agent-evaluation.md#build-dev-d10) và [cách kiểm tra tiền đề D09](docs/engineering/agent-evaluation.md#build-dev-d09) sau câu trả lời đầu tiên. Ghi bằng chứng, giới hạn và điều cần sửa. Chỉ mở lại governance nếu có phát hiện cụ thể.

- HTTP corebase complete in the workspace. See [verification](docs/engineering/build-dev.md#verification-and-learning-tasks).
- Áp dụng [BUILD-D08](docs/engineering/engineering-constitution.md) khi đọc version. Dự đoán nếu có thêm nguồn VERSION trong INI, rồi kiểm tra nguồn CLI và GET thực sự dùng. Giải thích vì sao TestHead chọn HTTP server thật.
- Next learner review: trace one GET /api/v1/version from the root command to the response, then compare POST and HEAD on the same path. Keep business APIs, error schema, logging and persistence out of scope until separately reviewed.

## Historical dev queue (inactive on build-dev)

## Hiện hành · T01 · 2026-12-21

**MAIN-05.07 · 2026-12-24** — [Đồng bộ và debug startup](startup/README.md) trong `startup/`. Kiểm tra `prepareWeb`, `StartConsole` và cleanup trên WSL. Bước kế tiếp sau review là lần theo constructor của console writer và thời điểm mở queue. Chưa đổi thứ tự startup message.

**Database Logger · LOG_SQL** · [Cấu hình và test](docs/engineering/database-log-sql.md). Khi thêm câu sqlc cần hiện trên terminal, rà soát literal trước khi đăng ký mẫu.

**API-01 · Đã gom HTTP API** · [Điểm vào và cách chạy test](api/README.md). Khi review Workspace Settings, bắt đầu ở [router](api/router.go) và [handler](api/workspace.go). Giữ đường T01 song song.

**LOG-06.15 · Chi phí theo dõi request** · [Đo lại khi đổi Go hoặc thay vòng đời callback](docs/engineering/log-06-15.md). Phân biệt map đã khởi tạo với lô 100 request cùng hoạt động.

**LOG-06.14 · Tắt Router và lọc INFO** · [Cấu hình và bằng chứng](docs/engineering/log-06-14.md). Dùng WARN để giữ slow, failed và unknown-handler. Để trống logger.router.MODE khi cần tắt cả theo dõi request chậm.

**LOG-06.13 · Chi phí Router** · [Kết quả và lệnh đo lại](docs/engineering/log-06-13.md). Khi sửa formatter, kiểm tra cả writer thuần, màu và phối hợp. Tách chi phí mỗi event khỏi độ trễ request PostgreSQL.

**LOG-06.12 · Router terminal** · [Kết quả và giới hạn](docs/engineering/log-06-12.md). Khi thu log qua terminal giả lập có thể đặt COLORIZE=false ở [log.router]. Nếu cần giảm chi phí, đo riêng việc chuẩn bị đối số khi mọi writer đều tắt màu.

**LOG-06.11 · Router slow trước dispatch** · [Bằng chứng và giới hạn](docs/engineering/log-06-11.md). Nếu cần truy tìm SQL, dùng Database Logger và Request ID từ response hoặc Access. Với timeout DB mặc định 2 giây, tra session có thể hết hạn trước ngưỡng Router 3 giây.

**LOG-06.10 · Router slow và completed** · [Kết quả và giới hạn](docs/engineering/log-06-10.md). Khi cần xác định mọi request vượt ngưỡng, dùng duration_us của Access nếu đã bật. Router có thể bỏ qua cảnh báo khi request kết thúc giữa hai lần quét.

**LOG-06.09 · Router failed** · [Kết quả và giới hạn](docs/engineering/log-06-09.md). Khi điều tra JSON thiếu byte, tra Application theo Request ID. Nếu chỉ Flush lỗi, kiểm tra caller. Phần chênh lệch tiếp theo cần đánh giá riêng là slow_completed khi detector chưa kịp cảnh báo.

**LOG-06.08 · Router completed 503** · [Kết quả và giới hạn](docs/engineering/log-06-08.md). Giám sát readiness qua HTTP status. Khi Router ở WARN hoặc ERROR và Access tắt, một 503 có thể không hiện trên terminal. Không đếm ERROR để suy ra số request 5xx.

**LOG-06.07 · Unknown Handler** · [Bằng chứng và giới hạn](docs/engineering/log-06-07.md). Đăng ký route mới qua handle hoặc handleAuth để ghi nhận đúng hàm sau khi qua session. Khi điều tra ERROR unknown-handler cần phân biệt request dừng sớm và handler thiếu adapter.

**LOG-06.06 · Router completed 401/403/404** · [Kết quả và giới hạn](docs/engineering/log-06-06.md). Khi rà soát cảnh báo, phân biệt lỗi thiếu metadata với sự kiện từ chối ở Security. Các route khác cũng có thể chưa đăng ký FuncInfo. Chưa mở rộng quy tắc sang mọi HTTP status.

**LOG-06.05 · Router Output** · [Quy tắc và bằng chứng](docs/engineering/log-06-05.md). Khi cần tra theo Request ID dùng response hoặc Access. Trước khi đưa vào vận hành, rà soát quyền xem IP và ID workspace, cùng các bộ lọc đang đọc định dạng cũ của Router.

**LOG-06.04 · Đã tích hợp** · [Kiểm tra FuncInfo của Workspace Settings](api/workspace_request_record_test.go) trên router chính và đường APIContext song song.

**Đã tích hợp** · [LOG-05.05](docs/engineering/t01-parallel-router-development.md#log-05-05) chuyển sự kiện từ chối tại ingress sang security WARN và panic ngoài handler sang Application ERROR. Đã kiểm tra pipe stderr đầy, Router bật/tắt và quá tải. Queue hữu hạn có thể mất sự kiện.

**Đã tích hợp** · [LOG-05.03](docs/engineering/t01-parallel-router-development.md#log-05-03) phân biệt event chờ và lần ghi chưa trả về khi hết hạn hai giây. Đã kiểm tra ERROR của Workspace Settings còn trong queue, đang ghi và ghi xong muộn. Thống kê trong tiến trình theo từng writer.

**Đã tích hợp** · [LOG-05.02](docs/engineering/t01-parallel-router-development.md#log-05-02) cho phép ERROR đi trước DEBUG đang chờ của Database Logger ở DEBUG và TRACE. Kiểm chứng thứ tự theo Request ID trên Workspace Settings, khả năng xả và giới hạn khi đóng.

**Đã tích hợp** · [LOG-05.01](docs/engineering/t01-parallel-router-development.md#log-05-01) dành chỗ cho ERROR trở lên trong FIFO của writer hỗn hợp, đếm riêng lỗi mất khi hết chỗ. Đã kiểm chứng với Workspace Settings và PostgreSQL. Vẫn có thể mất lỗi nếu đầu ghi kẹt kéo dài.

**Đã tích hợp** · [LOG-04.04.14](docs/engineering/t01-parallel-router-development.md#log-04-04-14) đo thời gian giữ khi trả connection và ghi ID của bên giữ. Query session chậm có thêm hold_us, transaction giữ lâu có pool_hold. Chưa quan sát được lượt mượn không đi qua Release.

**Đã tích hợp** · [LOG-04.04.13](docs/engineering/t01-parallel-router-development.md#log-04-04-13) ghi trạng thái pool trước Acquire trên dòng chậm hoặc lỗi. Đã tách ca chờ trả connection, mở mới và PrepareConn thông qua thử nghiệm có kiểm soát. Chưa xác định được ai giữ connection từ một dòng log.

**Đã tích hợp** · [LOG-04.04.12](docs/engineering/t01-parallel-router-development.md#log-04-04-12) phân biệt GetBoundBrowserSession, GetSessionUser và ExecTx ngay trên dòng pool_acquire. Caller cho biết nơi yêu cầu connection. Chưa có kết luận về nguyên nhân chậm từ riêng dòng này.

**Đã tích hợp** · [LOG-04.04.11](docs/engineering/t01-parallel-router-development.md#log-04-04-11) đo riêng thời gian lấy connection khi chậm hoặc lỗi.

**Đã tích hợp** · [LOG-04.04.10](docs/engineering/t01-parallel-router-development.md#log-04-04-10) phân biệt timeout khi lấy connection với lỗi ở Conn.Begin. ExecTx trả connection sau cleanup.

**Đã tích hợp** · [LOG-04.04.09](docs/engineering/t01-parallel-router-development.md#log-04-04-09) phân biệt Commit trả ROLLBACK với mất phản hồi. Đã kiểm tra cùng HTTP 500 khi PostgreSQL đã commit hoặc đã hủy.

**Đã tích hợp** · [LOG-04.04.08](docs/engineering/t01-parallel-router-development.md#log-04-04-08) ghi riêng lỗi rollback theo Request ID và giữ lỗi query ban đầu.

**Đã tích hợp** · [LOG-04.04.07](docs/engineering/t01-parallel-router-development.md#log-04-04-07) giữ một ERROR ứng dụng kèm operation và nguyên nhân đã lọc ngay cả khi tắt DB logger.

**Đã tích hợp** · [LOG-04.04.06](docs/engineering/t01-parallel-router-development.md#log-04-04-06) thống nhất chẩn đoán lỗi ghi JSON ở logger mặc định. Đã kiểm tra khi bật, tắt và lọc router.

**Đã tích hợp** · [LOG-04.04.05](docs/engineering/t01-parallel-router-development.md#log-04-04-05) xử lý lỗi encode trước Write trên cả hai đường Workspace Settings. Đã kiểm chứng 500 JSON, lỗi ghi body dự phòng và tương quan Request ID.

**Đã tích hợp** · [LOG-04.04.04](docs/engineering/t01-parallel-router-development.md#log-04-04-04) ghi failed khi Write hoặc Flush báo lỗi dù handler trả về bình thường. Đã thử ghi một phần và ngắt TCP thật.

**Đã tích hợp** · [LOG-04.04.03](docs/engineering/t01-parallel-router-development.md#log-04-04-03) ghi ERROR cho 5xx, phân biệt handler trả lỗi với panic được phục hồi và kết nối bị ngắt. Đã kiểm tra Workspace Settings qua HTTP/1.1 và PostgreSQL tạm.

**Đã tích hợp** · [LOG-04.04.02](docs/engineering/t01-parallel-router-development.md#log-04-04-02) ghi operation=GetBoundBrowserSession và unknown-handler khi request còn chờ session. Đã thử 200, 401, timeout và 100 request chờ kết nối.

**Đã tích hợp** · [LOG-04.04.01](docs/engineering/t01-parallel-router-development.md#log-04-04-01) báo chậm một lần khi request còn chạy. Đã kiểm tra 100 GET Workspace Settings đồng thời và shutdown.

**Đã tích hợp** · [LOG-04.03](docs/engineering/t01-parallel-router-development.md#log-04-03) theo dõi các request khi bật router log. Đã kiểm tra 100 GET Workspace Settings đồng thời trước và sau dispatch.

**Đã tích hợp** · [LOG-04.02](docs/engineering/t01-parallel-router-development.md#log-04-02) cho phép quan sát handler khi đang xử lý Workspace Settings.

**Đã tích hợp** · [LOG-04.01](docs/engineering/t01-parallel-router-development.md#log-04-01) chỉ gắn vị trí khai báo getWorkspaceSettings vào router log trên đường chính. Không chuyển sang Chi hay mở rộng sang các handler khác.

**Đã tích hợp** · [Database Logger cho Workspace Settings](docs/engineering/t01-parallel-router-development.md#database-log). Đã thử với PostgreSQL 17.12 và dữ liệu tạm. Kiểm tra trên schema triển khai vẫn đang hoãn.

**Đã tích hợp** · [Access Logger tùy chọn, Router Logger và Response dùng chung](HANDOFF.md#current). Có thể theo dõi cùng con trỏ từ ingress đến APIContext trong [test Workspace Settings](api/workspace_response_trace_test.go) khi thực hành bước dưới.

**NEXT · K05.02.02 · AC-02–05 · Người học tự viết và debug duy nhất APIContext.** [Bản đồ ba tầng](docs/engineering/backend-capabilities.md) · [Bài thực hành BESCOM và Gitea](docs/engineering/gitea/k05.md#api-context-scope) · [Test đã có](services/context/api_scope_test.go). Tầng 1 giữ đúng request cho consumer Settings tầng 2. Không mở tầng 3.

Trên bản local, dự đoán rồi tự tách `ctx := &APIContext{Base: NewBaseContext(w, r)}` thành hai dòng trong [APIContexter](services/context/api.go#L101-L111). Theo con trỏ qua SetContextValue, [GetAPIContext](services/context/api.go#L90-L98) tới [handler Settings](api/workspace_settings_parallel.go#L16-L26). So với [Gitea](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/services/context/api.go#L183-L199). Dừng khi giải thích được ai tạo, lưu, đọc và cleanup, cùng điều xảy ra nếu thiếu middleware. Test tự động đã chạy không thay quan sát của người học. Giữ session, membership, transaction và `body.status`. Chưa tách adapter hoặc chuyển route.

[Quy tắc tiếp tục và quyền Git](docs/engineering/agent-workflow.md#backend-review) · [Bản đồ review APIContext và Base](docs/engineering/t01-parallel-router-development.md#review-map) · [Bằng chứng](HANDOFF.md#current).

**Đang chờ** · [LOG-00.01–06](docs/engineering/t01-parallel-router-development.md#logging-review) trước LOG-01 BaseLogger. [Review nguồn gốc](docs/engineering/t01-parallel-router-development.md#source-origin) theo từng file. Giữ LICENSE.gitea.

**Tạm dừng phát triển Router và Handler.** Khi có chỉ đạo mở lại, T01.01 còn Router.ServeHTTP. Đối chiếu normalizeRequestPath của Gitea, thử đường dẫn có slash cuối và ID được encode trên GET settings. Giữ router chính. [Hai khác biệt cần giữ khi tích hợp](docs/engineering/t01-parallel-router-development.md#chi-router) gồm HEAD và vị trí captureMatchedRoute.

**Tạm hoãn** · Kiểm tra settings với PostgreSQL thật, thu hồi membership và hai tab khác workspace. Chưa chạy migration.

**Phạm vi** · [OptionalArg](docs/engineering/t01-parallel-router-development.md#optional-arg) đã dùng tại hai caller. Chỉ mở lại File Writer nếu môi trường đích có nhu cầu lưu trữ chưa được đáp ứng. [Giới hạn hiện tại](docs/engineering/t01-parallel-router-development.md#log-delivery).

**Đánh giá riêng:** [ENG-15](docs/engineering/agent-evaluation.md#context-integrity-gate--t01-profile-2026-12-14) cần người đánh giá ở phiên trống; chưa có kết quả độc lập cho bản này. [DEV](development/README.md) chỉ mở lại khi được yêu cầu.

## Lịch sử và các nhánh khác — không dùng để suy ra bước hiện hành

**Historical — Architectural Elaboration:** [Engineering Problem Space](docs/engineering/ael-01-architectural-drivers.md#8-engineering-problem-space--from-drivers-to-design-questions) (DECISION_PENDING): twelve questions derived from existing BR/TW/ENG/AD/QS. Next EP-01/AEL-04 execution and resource lifetime; select relevant prior knowledge only after defining problem. No synthetic labs, source redesign, schema/migration changes or schedule change. Earlier research remains evidence.

**Requirement organization — 2026-12-14.** The [catalog and traceability matrix](docs/research/business-specification/requirement-traceability.md) standardize the lookup for 65 UC, 23 BR, 77 DR, 5 TW and 15 ENG. Next content decisions remain visible there, including UC-43 cardinality, UC-51 authoring, UC-54 guest scope, R02.16 and S01-02 closure policy.

**ACTIVE — DB-01 Runtime Foundation (2026-12-14):** `db/migrations` is the sole runtime history (23 create/drop pairs). `db/query` is the SQL source and SQLC bindings are generated. The existing frontend and 70 routes define current scope. Fresh development database required. User closure passed its disposable PostgreSQL check. Other application flows remain outside that run. [Implementation](docs/engineering/database/foundation/implementation.md)

**S08-01 — User closure runtime verification complete for the defined cases.** PostgreSQL 17.12 disposable migration up/down/up and twelve scenarios passed, including conflict, failure after User deletion, overlapping closure requests and both commit orders of invitation creation versus closure. Google callback concurrency, broader runtime coverage and closure policy questions remain open. [Handoff](HANDOFF.md#s08-user-deletion-runtime-verification)

**S07-01 — Legacy closure boundary removed.** User deletion now lives in `user_delete.go`. SQLC generation, Go build and ten isolated operation cases passed. The later PostgreSQL run verified the bounded route contract. [Handoff](HANDOFF.md#s07-user-deletion-ownership)

**S01-01 — Closure ownership rule implemented and verified for the tested cases.** Cross-owner notes and Resource bindings blocked closure, and the inspected data and Session remained intact. Record separate decisions for retention and shared custody before extending closure policy. [Decision register](DECISIONS.md#s01-d01--preserve-data-across-ownership-boundaries-during-account-closure)

**S01 — Query ownership organized.** Retention queries are next to their data. Resource content, Workspace bindings and notes, and Team invitations have separate owners. The transaction layer keeps existing advisory lock behavior without a standalone SQLC lock query. [Query map](db/query/README.md)

**DB-01 query organization — source verified.** The 133 queries are grouped by responsibility. SQLC generation and Go build passed. Verify affected rows, audit events and rollback on a fresh disposable database. [Query guide](db/query/README.md) · [Handoff](HANDOFF.md#db-01-query-organization-and-result-contracts)

**DB-01 backend test cleanup — complete in working tree.** Removed 12 Go test files. Fresh database and HTTP smoke checks remain open. [Handoff](HANDOFF.md#db-01-backend-test-cleanup)



**Historical — DB-01 requirement/design review:** Full BESCOM database design is the first Master Plan task. [B01–B04 admission review recorded](docs/research/R02-data-resource/R02.16-B04-admission-reconciliation.md); conceptual identity/Team/Workspace model next; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR; all acceptance NOT_RUN. No approved DDL, migration/reset or runtime claim. Older task labels are historical. [Canonical design handoff](docs/engineering/database/design-handoff.md). [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).


**Historical review entry — R02.16-A (2026-12-11):** User redirected toward full database redesign via business/requirement review. Chapter 12.17 product vocabulary closed for further open-ended exploration; not blanket acceptance. All 77 DR definition rows read, 10 family routing and RV-01–12 disposition proposals; 65 UC / 23 BR unchanged, all acceptance NOT_RUN. R03.1/2 historical delivery slice and source evidence, not target database scope. Next R02.16-B admission review of exact requirements and platform/TW/ENG obligations, then conceptual/logical design, current-vs-target inventory and physical design. No DDL/reset or implementation authorization; local runtime unverified. [Review gate](docs/research/R02-data-resource/R02.16-domain-consolidation.md).


**Historical source audit — R03.2 (2026-12-11):** Pinned source 2e806cd371df8cdb631653f13f98fe7d87f75afe. Existing personal Reader/text resource/quote notes/owner binding foundation; LTC static audit 1 PRESENT, 8 PARTIAL, 3 ABSENT; all 18 acceptance cases NOT_RUN. WSL tunnel offline; local checkout, generation/build/test and DB schema runtime unverified. Next S0 recover runnable environment and verify existing baseline; S1 proposed occurrence capture/position/review on existing text; S2 lookup/practice; S3 compatible PDF/system content after feasibility. No code/schema/manager implementation authorized; no new UC/BR/DR. See [R03.2 source audit](docs/research/business-specification/R03.2-source-readiness.md).


**Historical delivery specification — R03.1 (2026-12-11):** Chapter 12.17 remains business baseline (65 UC / 23 BR / 77 DR). User requested move from conceptual consistency to behavior and implementation-oriented review. R03.1 Learning Through Content is proposed first bounded delivery slice: existing Personal Workspace, system/imported compatible content, reading/lookup/capture/review, selected material recall and sentence practice, resume with authority/provenance. 12 LTC behavior locators, 18 A acceptance cases NOT_RUN. Next: scoped source/dependency/migration audit and feasibility, resolve slice-specific policies, then explicit implementation scope. Do not treat as approved MVP, new canonical requirement, R02.16 closure or blanket code/schema authorization. No generic managers by default. [Behavior specification](docs/research/business-specification/R03.1-learning-through-content.md).


**Business baseline — Chapter 12 consolidated at 12.17 (2026-12-11):** User requested vocabulary/behavior consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; acceptance NOT_RUN. Six core concepts: Module, Workspace, Resource, Library, Kit, Package. Four responsibility viewpoints: Platform, System, Composition, Working environment; shared semantics/capabilities, independent context/authority/content/config/records. Workspace owns purpose; Package optional reusable setup; specialized Module not prerequisite for Workspace. UC-43, UC-51 authoring scope, UC-54 and R02.16 remain open. Previous 12.11 hold superseded for documentation only. No implementation, schema or further research automatically authorized. Read [current BR baseline](docs/research/business-specification/business-requirements-baseline.md).


**Historical checkpoint 12.11.3:** UC-62 / 12.11.3: System Module capabilities, semantic contracts, reusable templates and optional packages support both system-provided resources and compatible user-imported resources. Source-bound reading reviews distinguish lookups, saves, highlights and suggested vocabulary/idioms/patterns/grammar; selected material may feed independent Workspace practice. Reusing setup with new content must preserve old records/anchors and start independent source context. Contract defines permitted semantics/configuration; theme/template/participant/access settings vary within contract, with scoped authority and no reusable secrets. UC-51 authoring and UC-54 guest scope remain open. 62 UC, 18 DIRECT/37 PARTIAL/6 GAP/1 CONFLICT; 23 BR, 77 DR; hold 12.11.


**12.11.2 — System Module / Workspace boundary:** UC-61 captured at 12.11.2: Module authoring/capability distinct from Resource custody and destination Workspace activity. 61 UC (18 DIRECT/36 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; authoring scope vs UC-51 open. Hold remains.


## Historical — 12.11 review hold (2026-12-11)
12.11 REVIEW HOLD — reconcile and standardize; no continuation to 12.12, R02.16, Chapter 13/14 or implementation without explicit direction.
[Business Requirements Baseline](docs/research/business-specification/business-requirements-baseline.md) — 23 BR review locators, 62 UC mapped, 18 DIRECT / 37 PARTIAL / 6 GAP / 1 CONFLICT; 77 proposed DR unchanged; acceptance NOT_RUN. Previous Next sections historical. Read glossary, source-intent and open gates. No implementation authorized.

One active bounded task; research and implementation states separate. No implied date commitments.

| Priority | Task | Status |
|---|---|---|
| 01 / DB-01 | Full database design (R02.16-B → C/D/E/F, conclusion G) | DOING review; B next; A DONE documentation only |

| ID | Task | State / evidence |
|---|---|---|
| BC-01/02 | Independent repo and app migration | SOURCE_PRESENT; 353 paths verified at ab20348 |
| BC-03 | Brand/domain cleanup | SOURCE_PRESENT partial; full semantic review OPEN |
| R0/R01 | Domain map and Language baseline | PROPOSED drafts, research v0.1 |
| R02.01 | Resource vs Data | PROPOSED draft; docs/research/R02-data-resource/R02.01-resource-vs-data.md |
| AG-01 | Portable agent continuity | SOURCE_PRESENT; context map, claim/evidence links, bootstrap gate, skill baseline 1.1.0; static audit only |
| R02.02 | Resource identity/classification | PROPOSED draft; docs/research/R02-data-resource/R02.02-resource-identity-classification.md |
| R02.03 | Personal data and learning data | PROPOSED draft; docs/research/R02-data-resource/R02.03-personal-learning-data.md |
| R02.04 | Ownership, authority and data scope | PROPOSED draft; docs/research/R02-data-resource/R02.04-ownership-authority-scope.md |
| UX-04 | Workspace interaction preview and Figma | SOURCE_PRESENT; browser/build NOT RUN; docs/engineering/workspace-preview.md |
| R02.05 | Reference and content granularity | PROPOSED draft; docs/research/R02-data-resource/R02.05-reference-content-granularity.md |
| R02.06 | Organization and discovery | PROPOSED draft; docs/research/R02-data-resource/R02.06-organization-discovery.md |
| R02.07 | Lifecycle and version history | PROPOSED draft; docs/research/R02-data-resource/R02.07-lifecycle-version-history.md |
| R02.08 | Personal knowledge and evidence | PROPOSED draft; docs/research/R02-data-resource/R02.08-personal-knowledge-evidence.md |
| R02.09 | Sharing and resource access | PROPOSED draft; docs/research/R02-data-resource/R02.09-sharing-resource-access.md |
| R02.10 | Cross-workspace portability | PROPOSED draft; docs/research/R02-data-resource/R02.10-cross-workspace-portability.md |
| R02.11 | Concurrent operations | PROPOSED draft; docs/research/R02-data-resource/R02.11-concurrent-operations.md |
| R02.12 | External resources and integrations | PROPOSED draft; docs/research/R02-data-resource/R02.12-external-resources-integrations.md |
| R02.13 | AI data and context | PROPOSED draft; docs/research/R02-data-resource/R02.13-ai-data-context.md |
| R02.14 | Privacy, retention and deletion | PROPOSED draft; docs/research/R02-data-resource/R02.14-privacy-retention-deletion.md |
| R02.15 | Business scenarios and invariants | PROPOSED review; docs/research/R02-data-resource/R02.15-business-scenarios-invariants.md; static exact-ID coverage 77/77, acceptance NOT_RUN |
| R02.16 | Domain consolidation | PAUSED — product checkpoint preserved |
| R03–R09 | Kit, Workspace, Human, relationships, business rules, UX, technical architecture | OPEN; see research roadmap |
| BC-07 | Full inherited frontend/API semantic audit | OPEN |
| BC-08/09 | Reproducible lockfile and Go/web build/runtime verification | OPEN; lockfile absent; NOT RUN |
| BC-11/12 | Backend contract, security, persistence design and implementation | SOURCE_PRESENT inherited IAM/workspace candidate; contract/security/domain review and runtime verification OPEN |
| BC-13/14 | Product experience, deployment | OPEN |
| AG-02 | Agent handoff behavioral evals | OPEN; AE-01–14, fresh-account/agent observation NOT_RUN; use bootstrap and human review |

| M01 | Full-stack source migration | SOURCE_PRESENT; see M01-R fidelity correction and migration runbook |
| M01-R | Restore BDSPro V2 executable and runtime contract | SOURCE_PRESENT; root main package, source normalized parity, profile contract alignment; local build/start and end-to-end verification OPEN; runtime gate remains open |

Follow docs/engineering/requirements.md; research acceptance by user and execution verification are separate. Current: DB-01 design review; R02.16 reopened. UX-04 acceptance remains separate; no automatic prototype expansion.

## DB01.02 — Source cleanup

- DB01.02-A: Remove standalone db/checks and root scripts, simplify Makefile (source change; local verification pending).
- DB01.02-B: Two-factor source removal and guarded schema transition implemented; generated bindings must be regenerated locally and build/runtime verification remains open.

## Historical database refactor — 2026-12-08

See [canonical database queue](docs/engineering/database/refactor.md). RDB.00–02.02 DOCUMENTED; RDB.03.00 ACTIVE (runtime and dependency inventory); RDB.03.01 User Foundation NEXT. Do not implement learning-domain candidates or reset migration history without separate decision. Documentation commit only.

### RDB.03.01 static preparation
[User foundation dossier](docs/engineering/database/user-foundation.md) PARTIAL — source evidence at 3323ba6; all 25 up migrations and selected identity callers read. RDB.03.00 runtime gate remains ACTIVE; no migration/code/build/test. Next: local catalog/runtime and remaining caller review before physical changes.

### RDB.03.01-N — Canonical migration naming
SOURCE_PRESENT: migration 26, query source and Go caller naming synchronized; see [naming transition](docs/engineering/database/naming-transition.md). Runtime gate RDB.03.00 remains ACTIVE (verify v26, SQLC regeneration, compile and disposable up/down/up). RDB.03.01 integrity/column review remains partial. No reset, no learning-domain implementation.

### RDB.03.01-B — Fresh migration baseline (current)
SOURCE_PRESENT: user requested direct cleanup of db/migrations; 19 create/drop pairs, no MFA/rename migration. Supersedes RDB.03.01-N forward transition as active source. [Fresh baseline](docs/engineering/database/fresh-baseline.md). RDB.03.00 runtime gate ACTIVE: use new empty DB, verify v19, SQLC/build and disposable up/down/up. Do not apply new history to old DB. Integrity/column review remains partial; no learning-domain expansion.

### Historical — RDB.03.05 first Team/Workspace slice
SOURCE_PRESENT: independent Team, team members relation, exclusive User/Team Workspace owner, multiple personal workspaces, create/list/detail Team and team-owned workspace creation, empty Team deletion, guarded existing workspace access/deletion/export. Fresh 21 pairs. [Foundation](docs/engineering/database/team-workspace-foundation.md). [Application ecosystem](docs/research/R02-data-resource/workspace-application-ecosystem.md) and CL-22–26 documented; no learning-family migrations. RDB.03.00 runtime gate remains ACTIVE: fresh disposable DB v21, SQLC/build, contract gate and HTTP smoke tests. Next: canonical Team membership/invite/transfer and UI transition after verification; no production acceptance.


## RDB.03.05-B — Collaboration boundary correction (active design)
- [x] Record user direction and supersession: [TW-01–05](docs/engineering/database/team-collaboration.md).
- [ ] Trace legacy membership/invitation/grant callers and approve physical design/cardinality.
- [ ] Implement coherent Team membership/invitation and Workspace authorization slice; verify migration, SQLC, Go, FE and runtime. No retained DB reset.


- RDB.03.05-B.02: static dependency inventory and candidate physical/authorization design documented; runtime/source replacement OPEN. See team-collaboration.md. Cardinality and retained-data decision pending.

- RDB.03.05-B.03-A: canonical Team-owned workspace authorization transition SOURCE_PRESENT; legacy storage and FE remain; SQLC/build/test NOT RUN. Next team invitations/member mutation and common lock review.

- RDB.03.05-B.03-B: Team invitation/member endpoints and additive migration 22 SOURCE_PRESENT; SQLC/build/test NOT RUN; FE, legacy removal, transfer/profile remain OPEN.

- RDB.03.05-B.03-C: canonical Team lifecycle and account export SOURCE_PRESENT; verification, FE integration and legacy removal OPEN.

- RDB.03.05-B.04: legacy collaboration cutover source + migration 23 + canonical frontend integration SOURCE_PRESENT. Preflight, SQLC, build, disposable migration and runtime verification OPEN. Multi-workspace chooser and role differentiation remain open.

- ST-01–10 Settings context consolidation: SOURCE_PRESENT, verification OPEN; no working application or learning module. See web-app.md.


## C0 — Product design consolidation (2026-12-09)
- C0.1 docs/design baseline: documentation SOURCE_PRESENT; canonical design philosophy, component, experiences, art/motion, frontend and roadmap. C00–C09 design/prototype only; production acceptance NOT_RUN.
- Next design task: C09.12–13 Figma export BLOCKED (prior Starter limit); advance C09.14 settings/Team creation visual and source gap audit, without changing auth or API. See [C-series roadmap](docs/design/roadmap.md). Existing engineering/research tasks retained; C0 does not mark them done.

- C0.2 / C09.14-A: static settings/Team source gap audit SOURCE_PRESENT ([settings-audit](docs/design/settings-audit.md)); next C09.14-B HTML visual reference, then actual runtime comparison. No implementation or Figma export.

- C0.3 / C09.14-B partial: old visual baseline rejected; external Team flow candidate produced, representative local interaction checks PASS, user visual review OPEN. See docs/design/visual-quality-review.md. Next C0.4 visual review/refinement before extending Settings. No source/Figma change.

- C0.4: Home/Library editorial visual refinement PROTOTYPE; user review OPEN. See docs/design/editorial-refinement.md. Next C0.5 component craftsmanship visual study; keep all unapproved design candidates separate from production and unresolved C09 tasks.

- C0.5: editable Figma local builder prepared; synthetic JS test PASS; remote edit blocked. Actual asset atlas, prototype, visual review and component library OPEN. See docs/design/figma-behavioral-frames.md.

## R01 — Business specification recovery (2026-12-11, documentation only)
USER-DIRECTED research documentation resumed for current checkpoint. [Session ledger](docs/research/business-specification/README.md): Part I, Chapter 7.1–7.15, Chapter 8.1–8.5 and proposed 8.6. DRAFT / UNDER REVIEW; no accepted MVP or runtime claim. Next: review 8.6, crosswalk DR/BC-D and then Chapter 9; keep R02.16, database/runtime and design verification tasks open. Docs review surface must be checked separately.

## R01.03 — Historical context recovery
[UC register](docs/research/business-specification/user-context-register.md) UC-01–49; historical summaries recovered, not transcript completeness. R01.04 exact-ID crosswalk and 8.6 consolidation NEXT; Chapter 9 after review. No implementation, acceptance, or closure of earlier work queues.

## R01.04 — Requirement traceability
[49-row crosswalk](docs/research/business-specification/requirement-traceability.md) and 8.6.1 consolidation DRAFT; exact-ID coverage verified, semantic review pending. Next Chapter 9.1 Team & Collaboration: purpose, governance, independent creation lifecycle UC-43; preserve BC-D31. R02.16, runtime and product validation stay open.

## 9.1 — Team & Collaboration
[Review draft](docs/research/business-specification/09-team-collaboration.md), source audit UC-43; no implementation/decision promotion. Next 9.2 membership, participation and lifecycle. R02.16 and runtime gates open.

## 9.2 — Team membership and participation
[Review draft](docs/research/business-specification/09-team-collaboration.md): existing membership source inspected; unresolved stale invitation terms, authority, succession and exit data. No tests or implementation. Next 9.3 collective work and coordination.

## 9.3 — Collective work and coordination
[Review draft](docs/research/business-specification/09-team-collaboration.md): actual activity vs membership, optional assignments, contribution boundaries, concurrency rules. No implementation or test. Next 9.4; distribution details Chapter 13.

## 9.4 — Collective responsibility and governance
[Review draft](docs/research/business-specification/09-team-collaboration.md): governance vs teaching, stewardship, coordination, decision impact, bounded delegation. No implementation. Next 9.5 Team lifecycle and continuity.

## 9.5 — Team lifecycle and continuity
[Review draft](docs/research/business-specification/09-team-collaboration.md): formation, purpose change, dormancy, archive, exit, succession and dissolution. No implementation. Next 9.6 domain consolidation; explicitly review UC-43.

## 9.6 — Team consolidation
Chapter 9 review draft consolidated; UC-50 recorded and mapped; UC-43 open. Next 10.0 Workspace purpose and working context. No implementation or acceptance.

## 10.0 — Workspace purpose and working context
[Review draft](docs/research/business-specification/10-workspace.md); UC-51 explicit workspace precondition, not automatic creation. Next 10.1 Personal Workspace; UC-43 remains unresolved. No source change or acceptance.

## 10.1 — Personal Workspace purpose and value
[Review draft](docs/research/business-specification/10-workspace.md); UC-52 rationale/evaluation recorded. Proposed task comparison NOT_RUN. No provisioning decision or implementation. Next 10.2 Team Workspace.

## 10.2 — Postman default and collective workspace research
[Review draft](docs/research/business-specification/10-workspace.md); UC-53 recorded. Postman docs checked, no fresh signup/runtime test. Candidate provisioning and lifecycle, no approved implementation. Next 10.3.

## 10.3 — Workspace establishment/entry/lifecycle
[Review draft](docs/research/business-specification/10-workspace.md); candidate default, explicit context, archive/restore/delete, last workspace handling. UC-43 open; no implementation. Next 10.4.

## 10.4 — Workspace participation and access
[Review draft](docs/research/business-specification/10-workspace.md); UC-54 GAP, child/guardian/accountless participation, bounded published activities, session expiry vs evidence retention. Review child-data, actor and authority before implementation. Next 10.5 configuration/composition.

## 10.5 — Workspace naming and capability composition
[Review draft](docs/research/business-specification/10-workspace.md); UC-55 PARTIAL, name policy and depth/maturity candidates; no DDL change. Next 10.6 management and context continuity.

## 10.6 — Workspace management and continuity
[Review draft](docs/research/business-specification/10-workspace.md); no implementation. Next 10.7 domain consolidation.

## 10.7 — Workspace consolidation
[Review draft](docs/research/business-specification/10-workspace.md); no decision promotion. Next 11.0 Data & Resource, reuse R02 and carry paper/guest/evidence cases.

## 11.0 — Data & Resource foundation
[Review draft](docs/research/business-specification/11-data-resource.md); reuse R02, no duplicate requirement register. Next 11.1 Resources & Provenance. R02.16 remains open.

## 11.1 — Resource and provenance review
[Review draft](docs/research/business-specification/11-data-resource.md); no mandatory ingestion or storage decision. Next 11.2 Learning Data.

## 11.2 — Learning data review
[Review draft](docs/research/business-specification/11-data-resource.md); evidence and progression, time and retention boundaries. Next 11.3 scope/ownership/authority. No implementation.

## 11.3 — Coverage review and data authority
[Review draft](docs/research/business-specification/11-data-resource.md); [coverage checkpoint](docs/research/business-specification/requirement-traceability.md): 18 DIRECT/30 PARTIAL/6 GAP/1 CONFLICT; scope gates before implementation. Next 11.4.

## 11.4 — Data lifecycle review
[Review draft](docs/research/business-specification/11-data-resource.md); retention/portability candidates and requirement trace, no implementation. Next 11.5 consolidation and requirement review.

## 11.5 — Data and resource consolidation
[Review draft](docs/research/business-specification/11-data-resource.md); 77 DR mapped, RV-01–12 review pending canonical decision, 55 UC classifications unchanged. Next 12.0 Library, Module, Kit & Package.

## 12.0 — Capability ecosystem foundation
[Review draft](docs/research/business-specification/12-library-module-kit-package.md); compare built-in direct tool vs Kit/Package, no marketplace or implementation. Next 12.1 Library & Capability Discovery.

## 12.1 — Library and capability discovery
[Review draft](docs/research/business-specification/12-library-module-kit-package.md); UC-01/02/20/54 gaps remain, UC-03/21/39/40 partial. Next 12.2 Kit & Module contracts; no implementation.

## 12.2 — Kit and Module composition
[Review draft](docs/research/business-specification/12-library-module-kit-package.md); UC-56 PARTIAL, flexible multi-skill combinations. No workflow engine or implementation. Next 12.3.

## Checkpoint 12.3–12.11 — documentation reconciliation
[Chapter 12](docs/research/business-specification/12-library-module-kit-package.md), [UC register](docs/research/business-specification/user-context-register.md), [crosswalk](docs/research/business-specification/requirement-traceability.md). Compatible core reading/lookup/highlight/save/notes/resume is default. Module = prepared specialized app-like experience; Kit = independently useful reusable practice/work; Package = optional reusable setup; Library = authorized discovery; Resource = identified material/reference. Method and plan differ from actual work. Tool/Extension/Application need no separate managed entity. Actual work requires eligible Workspace (UC-51); BC-D31 controls ownership, UC-43 cardinality remains open. 12.11 REVIEW HOLD — reconcile and standardize; no continuation to 12.12, R02.16, Chapter 13/14 or implementation without explicit direction.
