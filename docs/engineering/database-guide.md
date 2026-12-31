# Viết và vận hành tầng database

Tài liệu hiện hành của `demo-build-dev`. [Core base backend](core-base.md) mô tả toàn bộ các tầng. Trang này trả lời cách làm việc với SQL, `sqlc` và transaction.

Số đo ghi ngày 2026-12-31 trên PostgreSQL 16 cùng máy với ứng dụng. Độ trễ mạng thật sẽ làm chênh lệch lớn hơn.

## Mỗi thứ có một nguồn

| Thứ | Nguồn duy nhất | Ai đọc nó |
|---|---|---|
| Schema | `db/migrations` | golang-migrate, `sqlc`, test |
| Câu SQL và kiểu kết quả | `db/query` | `sqlc` sinh vào `db/sqlc` |
| Mở pool, transaction, log truy vấn | `db/*.go` | `cmd`, `services`, `routers` |
| Ý nghĩa của kết quả | `services` | `routers` |

`db/sqlc` chỉ chứa code sinh và được commit. Không sửa tay. Clone về là build được, và review thấy SQL đổi thì Go đổi gì.

Không có tầng `models`. Gitea cần tầng đó vì XORM yêu cầu viết tay struct và truy vấn. Ở đây `sqlc` đã sinh cả hai.

## Thêm hoặc đổi một truy vấn

1. Đổi schema nếu cần: `make migrate name=add_x`, viết cả `up` và `down`.
2. Viết SQL trong `db/query/<nhóm>/<bảng>.sql`.
3. `make sqlc`, rồi đọc diff của `db/sqlc`.
4. Viết service: gọi truy vấn, đặt ý nghĩa cho kết quả.
5. Test service qua router với PostgreSQL, gồm ca bị từ chối và ca gọi lại lần hai.
6. `make test`, `make test-db`, `make sqlc-check`. Commit SQL và code sinh cùng nhau.

## Câu hỏi trước khi viết SQL

**1. Truy vấn này tìm dòng bằng index nào?** Tìm hồ sơ theo `username` trong 200.000 người dùng mất 0,02 ms khi có index và 8,8 ms khi không. Kiểm tra bằng `EXPLAIN` trên dữ liệu đủ lớn, vì PostgreSQL luôn quét cả bảng khi bảng nhỏ.

**2. Có gọi database trong vòng lặp không?** Đọc 50 tên bằng 50 truy vấn mất 2,15 ms, bằng một truy vấn mất 0,09 ms. Dùng `JOIN` hoặc `= ANY(sqlc.arg(ids)::bigint[])`.

**3. Hai request chạy cùng lúc thì sao?** Hai request cùng kiểm tra rồi ghi một `username`: 199 trên 200 lần cả hai đều ghi được. Khi có khóa theo tên trong transaction: 0 trên 200. Schema hiện không có ràng buộc `UNIQUE` cho `username` và `email`, nên khóa là lớp bảo vệ duy nhất.

**4. Điều kiện được phép ghi nằm ở đâu?** Đặt ngay trong `WHERE` của `UPDATE` hoặc `DELETE`, rồi đếm dòng bằng `:execrows`. Đọc trước chỉ để giải thích lý do từ chối.

**5. Kết quả có thể dài bao nhiêu?** Truy vấn `:many` cần `LIMIT`, trừ khi nghiệp vụ đã giới hạn số dòng.

**6. Cột nào thật sự cần?** Liệt kê cột khi kết quả đi ra ngoài. `SELECT *` trên `users` kéo theo `password_hash`.

| Cần gì | Annotation |
|---|---|
| Đúng một dòng hoặc không có | `:one` |
| Danh sách | `:many` |
| Biết đã ghi hay bị từ chối | `:execrows` |
| Ghi luôn hợp lệ | `:exec` |

## Mẫu cho service

Hàm đọc nhận `*sqlc.Queries`, nên chạy được cả trong và ngoài transaction. Mẫu có sẵn: [`GetPublicProfile`](../../services/user/profile.go).

```go
profile, err := q.GetPublicProfile(ctx, username)
if errors.Is(err, pgx.ErrNoRows) {
	return profile, util.ErrNotExist
}
```

Cùng một "không có dòng", hồ sơ công khai nghĩa là 404, phiên đăng nhập nghĩa là 401, lời mời nghĩa là 409. Chỉ service biết nghĩa nào đúng.

Hàm ghi nhiều bước nhận `*db.Store` và mở transaction:

```go
err := store.ExecTx(ctx, func(q *sqlc.Queries) error {
	// 1. khóa  2. đọc lại  3. ghi  4. ghi sự kiện
})
```

- **Chỉ dùng `q` trong callback.** Gọi `store` ở đó sẽ xin thêm một kết nối trong khi đang giữ một kết nối. Khi pool đầy, request chờ chính nó đến hết hạn.
- **Không gửi mail, gọi HTTP hoặc ghi response trong callback.** Transaction giữ kết nối và khóa trong suốt thời gian đó, và rollback không thu hồi được mail.
- **Khóa theo một thứ tự cố định.** Hai transaction khóa ngược thứ tự sẽ khóa chéo nhau.
- **Khóa trước, đọc lại sau.** Khóa và câu đọc phải là hai câu lệnh, vì mỗi câu lệnh có ảnh chụp dữ liệu riêng.
- **Lỗi khi commit không luôn có nghĩa là chưa ghi.** Mất kết nối đúng lúc commit thì không biết kết quả. Đừng tự chạy lại một thao tác không an toàn khi lặp.

## Migration

- Sáu chữ số, liên tiếp. `sqlc` xếp file theo chữ, golang-migrate xếp theo số. Test kiểm tra tên file và chạy `up`, `down`, `up`.
- Không sửa migration đã chạy ở nơi giữ dữ liệu thật. Viết migration mới.
- Đổi hoặc xóa cột đang dùng cần hai lần phát hành: thêm cái mới và chuyển code trước, xóa cái cũ sau. Bản cũ vẫn chạy trong lúc triển khai.
- Tạo index trên bảng lớn đang phục vụ cần `CREATE INDEX CONCURRENTLY`, đặt riêng trong một migration.

## Vận hành

| Hiện tượng trong log | Đọc là | Xem tiếp |
|---|---|---|
| `[Slow SQL] TênTruyVấn` | Quá `SLOW_QUERY_THRESHOLD` | `EXPLAIN (ANALYZE, BUFFERS)` câu đó, câu hỏi 1 và 2 |
| `[Failed SQL] …, SQLSTATE 23505` | Trùng khóa chính hoặc `UNIQUE` | Thiếu khóa hoặc `ON CONFLICT` |
| `[Failed SQL] …, SQLSTATE 40P01` | Khóa chéo | Thứ tự khóa |
| `[Failed SQL] …, context deadline exceeded` | Câu lệnh chạy hoặc chờ khóa quá lâu | `pg_stat_activity`, `pg_locks` |
| `[E] APIError … deadline exceeded`, không có dòng `Database` | Không lấy được kết nối từ pool | Transaction giữ kết nối lâu, kích thước pool |
| `[Canceled SQL]` | Client bỏ đi | Thường không cần xử lý |

Tên sau nhãn là tên trong `db/query`. Tìm `-- name: Tên` để tới đúng câu SQL.

Kích thước pool đặt trong URL: `&pool_max_conns=20`. Mặc định của `pgxpool` là số CPU, tối thiểu 4. Tăng khi log cho thấy chờ kết nối mà PostgreSQL còn rảnh. Tổng của mọi process phải dưới `max_connections`.

## Hiện trạng của 135 truy vấn

Cả 135 truy vấn hợp lệ với schema hiện tại. 123 truy vấn tìm được index. 12 truy vấn phải quét cả bảng:

| Nhóm | Truy vấn | Đánh giá |
|---|---|---|
| Dọn dữ liệu hết hạn | `PurgeSessions`, `PurgeSignInBrowsers`, `PurgeAuthRateLimits`, `PurgeAccountDeletionGuards`, `PurgeGoogleOAuthRequests`, `PurgeReauthenticationProofs`, `PurgeEmailChangeRequests`, `PurgePasswordResetLinks` | Chạy nền. `PurgeSessions` quét 1 triệu phiên mất 123 ms mỗi lượt khi không có gì để xóa. Thêm index khi bảng lớn |
| Trong request | `DeleteExpiredGoogleOAuthRequests`, `DeleteAccountOAuthRequests`, `DeleteVerifiedRegistrationsByUserID`, `DeletePersonalWorkspaceData` | Xem lại khi làm use case tương ứng, trước khi có dữ liệu lớn |

Chưa sửa schema. Index làm mỗi lần ghi chậm hơn, nên thêm khi có số đo.

## Khi nào xem lại thiết kế

| Dấu hiệu | Cân nhắc |
|---|---|
| Hai service viết cùng một chuỗi khóa và đọc lại | Tách hàm chung trong `services`, nhận `*sqlc.Queries` |
| Cần phân biệt commit thất bại với commit không rõ kết quả | Kiểu lỗi riêng cho commit, như nhánh `dev` |
| Database nằm ở máy khác | Bắt buộc `sslmode=verify-full`, như nhánh `dev` |
| Nơi khác ngoài ứng dụng cùng ghi vào database | Ràng buộc `UNIQUE` và khóa ngoại |
| Code sinh làm diff khó đọc | Vẫn commit, đánh dấu `linguist-generated` |
