# SQL queries

Start from the `q.Method` call in Go and search for `-- name: Method` here. Each annotation identifies one SQLC method. The query directories are registered in [`sqlc.yaml`](../../sqlc.yaml). The generated methods share the `sqlc` Go package. Read the [database guide](../../docs/engineering/database-guide.md) before adding a query. File names below that are not on this branch belong to `dev`.

| Directory | Responsibility | Examples |
|---|---|---|
| [`account`](account) | User identity, profile, preferences, export and security history | `GetUserByID`, `GetOwnAccountExport`, `DeleteUser` |
| [`auth`](auth) | Registration, credential changes, OAuth, proofs and authentication limits | `CompleteEmailVerification`, `UpdateUserEmail`, `ConsumeReauthenticationProof` |
| [`session`](session) | Session issuance, browser bindings, activity and revocation | `GetActiveSession`, `BindBrowserContext`, `RevokeSessionByID` |
| [`team`](team) | Team ownership, membership, invitations and invitation expiry | `GetTeamRole`, `AcceptTeamInvitation`, `PurgeTeamInvitations` |
| [`workspace`](workspace) | Workspace ownership, grants, resource bindings and notes | `GetWorkspaceRole`, `AttachOwnedResource`, `DeleteOwnWorkspaceNote` |
| [`resource`](resource) | Content and ownership of Resources | `GetOwnResource`, `DeleteUnusedOwnedResource` |

Retention queries live alongside the state they remove. For example, `PurgeSessions` lives in `session/user_sessions.sql` and `PurgeTeamInvitations` lives in `team/team_invitations.sql`. [`retention.go`](../../retention.go) schedules the batches. Advisory locks for identity changes run inside a transaction. On `dev` they live in `db/sqlc/exec_tx.go`. The calling operations choose their key and keep the read after lock acquisition in a separate statement.

## Read a write query

1. Find the Go caller and its transaction. Go validates input, acquires operation locks and decides how to handle the returned value. SQL checks the current row state and enforces data-dependent conditions for the write.
2. Identify the target row, the eligibility criteria and the mutation. For an `INSERT … SELECT` with substantial criteria, put the candidate rows in a named CTE such as `eligible_invitation`. For a conditional `UPDATE` or `DELETE`, keep predicates that guard the row on the mutation itself. A preliminary read can explain a denial, while the guarded mutation remains the final decision.
3. Read the final statement for the return contract. Use `:execrows` for the affected count of a top-level write. When one statement also writes an audit event, count the main mutation's `RETURNING` rows explicitly. Use the same rows to drive the audit insert so a zero-effect operation emits no event.
4. Follow `RETURNING` between data-modifying CTEs. The statements share a PostgreSQL snapshot and their written order does not define their execution order. Keep operation locks and rollback in the existing Go transaction. [PostgreSQL `WITH`](https://www.postgresql.org/docs/17/queries-with.html#QUERIES-WITH-MODIFYING) · [SQLC annotations](https://docs.sqlc.dev/en/latest/reference/query-annotations.html)

## Verify the return contract

| Operation | Successful result | Denied or repeated operation |
|---|---|---|
| `DeleteUser` | `:execrows` counts deleted rows in `users`. The Go operation continues with verified registration cleanup, notification preference cleanup and the security event after exactly one deletion. All steps share the transaction. | A surviving ownership, membership or other guarded reference gives `0`. Any count other than `1` or any later query error rolls the closure back. |
| `DeletePersonalWorkspaceData` | Returns `true` if cleanup is allowed and deletes only owned personal workspaces, owned resources and their eligible dependents. Zero personal rows is a valid result. | Returns `false` for a binding or note outside the user's ownership scope. Both deletion sets are empty, and the closure operation rolls back. |
| `UpdateUserEmail`, `DeleteGoogleAccountWithPassword`, session revocation | Count updated or deleted rows from the main operation. | A predicate that does not match gives `0` and produces no audit event. |
| `PutTeamInvitation`, `AcceptTeamInvitation` | Invitation renewal or creation returns an ID. Acceptance counts inserted memberships. | An ineligible recipient gives no invitation row. Expired or invalid invitations and an existing membership yield `0` on acceptance. The existing Go transaction coordinates membership and invitation consumption. |
| `IssueWorkspaceGrant`, `AttachOwnedResource` | Grant issuance counts new grants. Resource attachment returns the eligible resource ID. | An existing grant gives `0` on issuance. An existing resource attachment still returns the eligible ID. An ineligible attachment gives no row. |
| `GetOwnAccountExport`, `GetWorkspaceResource` | An eligible account or resource row feeds the existing JSON projection in the same statement. | No eligible row gives no result. The Go caller maps the failure to the existing HTTP response. |

Source verification runs `sqlc compile`, `sqlc generate` and `go build ./...`. Runtime verification on a fresh disposable database covers success, denial and a repeat attempt. For multi-table writes, inspect the affected rows and audit events after commit and after rollback. For Team invitation writes and session or grant changes, include concurrent requests through the Go entry points so the operation locks are exercised.

When updating a checkout that generated SQLC output for a previous layout, remove the obsolete generated files if present and regenerate. The files are `account_lifecycle.sql.go`, `account_retention.sql.go`, `auth_retention.sql.go`, `collaboration_retention.sql.go`, `session_retention.sql.go`, `locks.sql.go` and `maintenance.sql.go`.
