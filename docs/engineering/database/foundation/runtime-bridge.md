# Foundation runtime bridge — 2026-12-14

Source base: 36902b4b70f572cb4586228d29200dd033c278a0. Direction: user authorized real code and plain SQL. No applied/reset database, no production acceptance.

## Two distinct histories

- `db/foundation/migrations`: 50 pairs, fresh database only. Logical v0.1 SQL/DBML/requirements are preserved in docs. PK/NOT NULL/defaults remain; no CHECK/FK/non-primary UNIQUE/named CONSTRAINT in the new physical history.
- `db/migrations`: existing root runtime history through v26 preserved; append 27 languages and 28 vocabulary_items. These two additions use the target names/types and no business FK/CHECK/UNIQUE. All existing IAM constraints remain until their coordinated API rewrite; existing queries depend on uniqueness and legacy columns. Do not mix migration directories or switch the running app to the 50-table history. Current root expected version = 28.

## Implemented source slice (not executed)

BR-02/03/10/11/21/22: read language catalog; create/list/update/delete a manually saved private contextual vocabulary item in an eligible Personal Workspace. Preserve current frontend and existing cookie/session transport. Explicit parameterized SQL in existing session/workspace transaction, no new framework/ORM; existing SQLC files untouched. Shared session and workspace helpers expose tx without duplicating authority checks. Mutation uses existing rate admission; list keyset cursor bounded to 100. Updates/deletes require current revision; same spelling may represent multiple meanings. Only the author in their own Personal Workspace can read/write; Team, sharing, resource source anchor and cross-workspace reuse not enabled yet. Workspace delete rejects nonempty vocabulary; account delete explicitly deletes own vocabulary inside transaction. Account export remains limited IAM export (not full learning-data export). Seed en/vi, no language create/update/delete endpoint.

| Method | Path | Body/response |
|---|---|---|
| GET | /api/v1/languages | languages array, id/code/name |
| GET | /api/v1/me/workspaces/{id}/vocabulary?after=ID | workspaceId, items, nextAfter (empty when exhausted) |
| POST | /api/v1/me/workspaces/{id}/vocabulary | languageId, optional meaningLanguageId, expression, meaning, optional example; id/revision/status |
| PUT | /api/v1/me/workspaces/{id}/vocabulary/{itemId} | same + revision; next revision/status |
| DELETE | /api/v1/me/workspaces/{id}/vocabulary/{itemId}?revision=N | status |

IDs are decimal strings to avoid JS precision loss. Follow the same auth transport as existing FE; no unauthenticated user_id input. Create is not idempotent under an ambiguous network retry yet; no auto retry. Do not claim protection from duplicate intended saves. No global vocabulary dedupe. API frontend calls not wired in this slice.

## Run and verify

On a development database already matching v26 or a fresh database using the **current** migration directory, inspect version and backup as appropriate before applying. `make migratev` reads migration state; `make migrateup` applies remaining current migrations; `make server` regenerates SQLC then runs root server. These are user-run commands, not executed here.

Verify PostgreSQL 17 clean up/down/up, SQLC generate, go build/test, register/login/Google/reset existing paths, workspace/team/read notes regression, anonymous/wrong-workspace access denied, language validation, save two senses, revision conflicts, pagination, deletion guard and account removal. WSL tunnel offline; container cannot reach GitHub/dependencies or run PostgreSQL. None of these checks executed. No verified runtime or security assertion.

## Remaining before activation of full foundation

Reconcile and port identity/email verification/password/Google/session/reauth, team signed invite and membership authority, notifications, workspace settings and lifecycle, source/version/representation/notes, composition, practice/teaching and evidence. Retain frontend contracts or explicitly change them together. Replace all implicit uniqueness/cascade dependencies with transaction-owned validation and explicit deletion. Determine data transfer/reset separately. No generic CRUD for all tables; no feature merely because a table exists. Once all callers and actual acceptance are verified, select fresh history and retire old runtime in a coordinated change.
