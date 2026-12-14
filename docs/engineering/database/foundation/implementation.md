# DB-01 — Single runtime foundation

Date: 2026-12-14. Source before consolidation: 7f0369bfd69f6ba96f90b4247eddadb657a65f96. Current user instruction supersedes parallel staged baseline and speculative vocabulary API. Business baseline still 65 UC / 23 BR / 77 proposed DR and 26 claims; no new feature scope.

## Canonical sources

- Runtime physical schema: [db/migrations](../../../../db/migrations), only executable history; 23 consecutive up/down pairs, one table each. SQLC input and Go embedded version use the same directory. No checked-in partial SQLC bindings: `make sqlc` directly runs `sqlc generate` from migrations and queries. If stale generated files remain from an older checkout, remove only those obsolete generated files before regeneration. No second runtime migration directory.
- Runtime behavior: existing Go handlers, the [SQL query ownership and result contracts](../../../../db/query/README.md) and current app frontend contract. Each data owner defines its retention queries, and the schedule lives in `retention.go`. Identity advisory locks are handled by transaction infrastructure before the operations re-read state.
- [v0.1 logical design](v0.1/review.md), [DBML](v0.1/foundation.dbml), [SQL snapshot](v0.1/foundation.sql): archived **design evidence**, not executable migrations or current schema. Preserve all claims; future candidate tables and changed names remain for object-by-object review, not silently approved or implemented.
- Prior history available via Git revision 7f0369b; do not maintain copies of old migrations in active code.

## Current scope

23 tables = 15 identity/auth/technical tables + teams/team_members/workspaces/workspace_session_grants/team_invitations + resources/workspace_resources/workspace_notes. Keep current column types/defaults and request/response contracts. No workspace_members or workspace_invitations. No language/vocabulary API or runtime tables: these were added by the prior assistant without a frontend consumer and are now removed. No new business features. The full 50-table design has not been physically implemented in this consolidation; user/team/workspace/invitation/resource semantics remain current runtime contracts until reviewed and ported with frontend.

Primary/composite keys, NOT NULL, identity, defaults and normal indexes retained. No business CHECK, FOREIGN KEY, named CONSTRAINT or non-primary UNIQUE in active migration files. Existing ON CONFLICT targeting primary keys remain valid. Invitation upsert no longer needs UNIQUE(team_id,user_id): existing Team row lock serializes update-or-insert. Recipient User row locked and identifier rechecked before invitation creation. Team deletion explicitly revokes invites. Account deletion explicitly cleans personal notes, resource bindings, owned resources, session grants and inbound/outbound invitations in the existing transaction. Existing guards for nonempty workspace, notes and resource detach remain. Existing identity advisory locks and fail-closed scalar lookup queries retained. These changes do not establish race safety, security or coverage of arbitrary direct SQL writers. No blanket cascade or new generic abstraction.

## Fresh development history

**Not an in-place upgrade.** Previous migration versions 1–28 refer to a different history. Do not run up/down/force against those databases. Create a separate empty PostgreSQL 17 database using a new DATABASE_URL in local configuration. No reset, deletion or data migration performed here.

- `make migrateup`: applies the sole fresh history after choosing a new empty database.
- `make migratev`: verifies state, expected version 23 and dirty=false.
- `make sqlc`: regenerates SQLC from current schema and query source.
- `make server`: generates SQLC and starts current backend.
- `cd app && npm run dev`: starts existing frontend.

Run PostgreSQL clean up/down/up, `sqlc generate` and `go build ./...`. Smoke-test existing registration/login/Google/reset/profile/session/settings, Team/invite accept/revoke/delete, Workspace/read-resource/notes/delete and account deletion. Test concurrent invite/update/delete and verify no orphans. Source-only delivery directly through GitHub; no WSL/tunnel access requested or used for this follow-up. The isolated editing environment has Go 1.23.2, no PostgreSQL/SQLC and cannot resolve GitHub to download dependencies. No runtime acceptance. Do not treat a source commit as passing builds or tests.

## Next

Work with actual existing UI flows, inspect problems in plain Go/HTTP/SQL and only then design core base code. Resume object-level foundation review separately; add new storage and API only when the associated frontend/behavior is in scope.

## User deletion operation

[`user_delete.go`](../../../../user_delete.go) coordinates the existing session transaction. Authentication owns the [deletion guard](../../../../account_deletion_guard.go). The guarded `DeleteUser` query deletes one User before registration cleanup, notification preference cleanup and `account.deleted` recording. These are separate queries in the same transaction, so an error in any of them still rolls back the entire closure. An ownership conflict in personal Workspace data prevents closure before dependent writes. The existing route and response use the same contract. Migration v23 is unchanged. [SQL return contracts](../../../../db/query/README.md#verify-the-return-contract)

### S08 disposable PostgreSQL verification

`migrate up`, `migrate down -all` and `migrate up` passed on a newly initialized PostgreSQL 17.12 cluster. The connection used a private Unix socket. Bescom `verifySchema` passed at version 23 with a clean migration state. The temporary Go overlay ran twelve scenarios through the real router and cookie transport using fixture records and a loopback SMTP sink. [Zonky Linux AMD64 testing bundle](https://central.sonatype.com/artifact/io.zonky.test.postgres/embedded-postgres-binaries-linux-amd64/17.12.0)

| Case | Observed result |
|---|---|
| Close and retry with the same cookie | `200 account_deleted`, target rows removed, independent data preserved, one audit event and one notice. Reused cookie returned `401`. |
| Missing cookie, wrong password, expired Session | `401`. The inspected closure data stayed unchanged and no notice was delivered. |
| Team owner or Team member | `409 leave_teams_before_deletion`. The inspected closure data stayed unchanged. |
| Note by another author or cross-owner Resource binding | `409 account_data_resolution_required`. Linked data and Session stayed intact. |
| Audit insertion fails after deleting User | `500 internal_error`. An injected trigger confirmed execution after the User deletion. The inspected domain rows matched their pre-request state, and no notice was delivered. |
| Two closure requests overlap at the same email advisory lock | One `200`, one `401`, one deletion event and one closure notice. |
| Team invitation creation and closure overlap at the User row lock | If the invitation commits first, closure removes it. If closure commits first, the invitation request returns `404 invite_account_not_found`. Neither commit order leaves a dangling invitation. |

The state comparison excludes authentication rate-limit counters because admission writes them before the closure transaction. The run covered only the route and concurrency case above. It used no existing database and left no running cluster.

## Source consistency follow-up

Pinned input c7515386c2ac6980bce80089467dcdb2472d1973. Kept the exact existing router and frontend service/RTK Query paths. Inspected the current create migrations, SQL upserts and identity locks, and the invitation and deletion handlers. Corrected the registration primary-key error name; reused normalized login identifier lookup for invitation creation; reject self-invite and revalidate recipient identity after locking. Invitation renewal fails on ambiguous duplicate rows; acceptance checks current owner and a supported role. Workspace/team/resource deletion checks dependent material/notes and final User deletion checks remaining owned material/invite references. Startup checks contiguous migration history, expected table presence from embedded create filenames, and absence of prohibited FK/CHECK/non-primary uniqueness/exclusion rules on those application tables. No new table, endpoint, framework or runtime feature. Derived SQLC output is untracked; generation is required before direct go build/run/test. These are source-level safeguards, not verified behavioral claims. Build, SQLC, PostgreSQL, browser flows and concurrent negative cases remain NOT_RUN. Historical files remain accessible through Git, not through a second migration path.

## Local command simplification

The Makefile directly includes .env and exposes only SQL generation, migration, build and server targets. Create .env from .env.example if absent; existing .env is not overwritten. PostgreSQL 17 uses the local-only root/secret credentials, database bescom and loopback port 5432. Start dependencies with docker compose up -d --wait. The healthcheck uses root. Existing PostgreSQL volumes retain the database and role initialized previously; this change does not convert old data or roles. Use a new empty database/volume for the fresh history and do not delete retained data. migrate down now means all versions (confirmation handled by migrate); migratedown1 rolls back one. No runtime commands executed.

## SQLC Store ownership

Reference: [Simple Bank store.go](https://github.com/techschool/simplebank/blob/master/db/sqlc/store.go), [exec_tx.go](https://github.com/techschool/simplebank/blob/master/db/sqlc/exec_tx.go) and [tx_transfer.go](https://github.com/techschool/simplebank/blob/master/db/sqlc/tx_transfer.go). Source inspected 2026-12-14. BESCOM input commit 95bec7867b2414de8e2af9319fa7e061473b2fea.

- `db/migrations` and `db/query` remain canonical. SQLC generates `Queries`, `Querier`, models and bindings; `emit_interface: true`. Only handwritten `db/sqlc/store.go` and `db/sqlc/exec_tx.go` are tracked, not generated Go bindings.
- `main.go` creates and closes the pool; creates one `db.NewStore(pool)` and passes it to auth and maintenance. Infrastructure health/schema probes still use the pool directly. Production handlers do not create pool-backed Queries independently.
- `Store` embeds generated `Querier` and exposes `ExecTx(ctx, func(*Queries) error)`. `SQLStore` embeds `*Queries`, holds the pool privately and owns transaction begin/commit/rollback. Callback queries are transaction-bound; never use the pool-backed Store for operations that must participate in the callback transaction. The bounded rollback context is independent of request cancellation; rollback failure logging does not reveal SQL/PII. No retry or nested transaction abstraction.
- Existing email and Google subject locks remain application operation boundaries. Both use Store.ExecTx with the same caller-owned timeout and lock ordering as before. Their callbacks now receive the transaction-bound Queries directly, not pgx.Tx; session-based operations still revalidate the actor and execute within that transaction. No changed endpoints, schema, frontend or domain behavior intended.
- Simple Bank also defines named business transactions such as TransferTx. BESCOM intentionally does not extract every handler into a named transaction API yet: session verification/authority and business mutation must remain atomic. Review actual operation boundaries before moving those methods into the Store. No new generic repository, ORM or service layer.

The Store change received source validation only. Go 1.23.2 was available in the isolated environment, SQLC and PostgreSQL were unavailable, and dependency downloads failed at DNS resolution. For the current source, run `make sqlc`, `go build ./...`, and the fresh database and HTTP smoke checks above. The Go test files, including the disposable auth integration suite, were subsequently removed.
