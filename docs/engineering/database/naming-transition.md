# RDB.03.01-N — Canonical database naming (historical)

Superseded as active migration instructions by [RDB.03.01-B fresh baseline](fresh-baseline.md). The naming map remains valid; v26 commands apply only to historical source at 7d61124.
2026-12-08. Base de789590477e457f548789cfa6ad504dcf4c303a. User requests clean and suitable migration naming. Source implementation; SQLC/build/runtime NOT RUN.

## Scope and method
Reviewed the 25 up migration definitions at the preceding checkpoint and their unchanged Git tree; scanned all 19 query source files and 43 root Go files for affected SQL names and generated model references. Preserve 1–25 unchanged: an unknown retained database cannot safely use a rewritten history. Add 26 as one atomic reversible operation; no data deletion, table split, new Team, or implicit acceptance of product candidates. PostgreSQL ALTER TABLE RENAME preserves existing table identity; rename existing PK constraints and identity sequences explicitly to align physical names. Fresh installations still replay history. Alternative fresh baseline deferred until explicit migration-history and data decision. No compatibility views or duplicate tables.

## Canonical target (19 tables)
| v25 | v26 | Reason |
|---|---|---|
| users | users | independent human identity |
| user_profiles | user_profiles | optional 1:1 profile |
| user_oauth_accounts | user_oauth_accounts | provider identity |
| email_verifications | user_registrations | pending registration plus completed verification replay; not a generic email proof |
| password_reset_links | user_password_reset_requests | request lifecycle, not only link |
| google_oauth_requests | google_oauth_requests | provider-specific transient request; may precede account |
| email_change_requests | user_email_change_requests | user email mutation request, session scoped |
| reauthentication_proofs | session_reauthentication_proofs | proof is bound to session/purpose |
| sessions | user_sessions | authenticated individual session |
| browser_contexts | browser_contexts | context binding, not a user or device |
| user_sign_in_browsers | user_sign_in_browsers | browser recognition history |
| workspaces | workspaces | independent working context; old kind retained for now |
| workspace_memberships | workspace_members | one member relationship per workspace/user |
| workspace_invitations | workspace_invitations | invitation state |
| workspace_session_grants | workspace_session_grants | session-scoped access grants |
| auth_rate_limits | auth_rate_limits | bucket by operation/target, not always user |
| account_deletion_guards | account_deletion_guards | hashed identity guard survives deleted user |
| security_events | user_security_events | user-attributed events, can survive user deletion |
| notification_preferences | user_notification_preferences | choices per topic/channel, not operational settings |

Keep columns and all existing keys, values, TTLs and APIs. No new FK/UNIQUE/CHECK/index or data normalization in this naming-only migration; identity integrity still requires profiling and error/transaction review. Names in v25 baseline and user foundation dossier are evidence of earlier source.

## Cross-layer trace
db/migrations/000026_normalize_table_names.{up,down}.sql -> canonical query SQL paths (including user_sign_in_browsers.sql and workspaces.sql). Existing SQLC operation annotations remain stable because they identify behavior; Go generated model references use canonical singular type names (e.g. UserSession, UserRegistration). Raw SQL fixtures updated; HTTP paths, JSON export key 'sessions', security event names, status codes unchanged. Generated files affected by SQL changes removed, not edited by hand; make sqlc regenerates and cleans obsolete filenames. Unaffected generated files retained. Prior generated snapshot was incomplete; this checkpoint does not claim a generated snapshot or compile success.

## Local acceptance / failure handling
1. Stop older backend, confirm intended DB, inspect migration state and catalog; back up retained data. If before v25, respect active-MFA guard. No blind force.
2. Disposable DB: apply fresh 1–26, verify 19 application tables and canonical PK/sequence names; seed synthetic rows at v25, upgrade to 26 and check retained rows/keys, then down one/up one and recheck. Test actual SQLC v1.31.1 generation and compile at v26; rollback requires matching v25 source. Renames take table locks; schedule with old process stopped.
3. Verify auth registration/OTP, Google association, login, reset/email change, profile, session/revoke, notifications, export, workspace membership/invite and account deletion. Check API contracts unchanged and maintenance tasks use new names. Do not publish credentials/data.
4. Run make migratev, make migrateup, make sqlc, make build, then local runtime checks only on authorized environment. No SQLC binary, PostgreSQL client/server, compatible Go toolchain or remote checkout available in this editing environment; GitHub connector used for source. NOT RUN: database migration, rollback, SQLC generation, Go build/tests, benchmarks. Static scan is not proof of runtime acceptance.

Next: local catalog/runtime gate and identity constraints; product research remains paused.
