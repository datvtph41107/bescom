# RDB.03.01-B — Fresh development migration baseline (historical v19)

Current development schema is v21, see [team and workspace foundation](team-workspace-foundation.md). Do not use this older order for the current branch.
Date 2026-12-08; source base [7d61124](https://github.com/datvtph41107/bescom/commit/7d61124aa03dcc8bef7a4475115fa550d0e3cc4f). User explicitly requests direct migration directory cleanup. This supersedes migration 26 as active source, not the prior naming map.

## Active order
01 users; 02 user_profiles; 03 user_oauth_accounts; 04 user_registrations; 05 google_oauth_requests; 06 user_password_reset_requests; 07 user_sessions; 08 session_reauthentication_proofs; 09 user_email_change_requests; 10 browser_contexts; 11 user_sign_in_browsers; 12 auth_rate_limits; 13 account_deletion_guards; 14 user_security_events; 15 user_notification_preferences; 16 workspaces; 17 workspace_members; 18 workspace_invitations; 19 workspace_session_grants.

One CREATE TABLE up, one DROP TABLE down per object. Six-digit contiguous versions. Retire five MFA table pairs, remove MFA retirement and rename migration from active history; no second_factor column. Historical sources remain in Git. Reuse original column declarations, keys and defaults, with canonical names and order cleanup in four tables (users, user_registrations, user_sessions, workspaces). No new constraints, fields or data, no Team/Language implementation, no API change. SQLC generation still required. No generated code hand-edit.

## Important compatibility boundary
The version numbers are a new history; old version 19 is not the same schema. Never apply up/down/force with new files against a DB created using the old history. Do not delete or reset any existing DB without separate authorization. Retain old database and matching revision, or explicitly plan a verified export/import/transition. The new server additionally checks four canonical table names to reject an old version-19 schema; this is not full drift detection and does not guard direct migrate CLI use. No automatic reset or transition.

On a new empty disposable database, inspect intended DATABASE_URL, apply make migrateup (v19), make sqlc (v1.31.1), make build. Validate all 19 table definitions and constraints, down/up on disposable DB only, then registration/login/OAuth/password/profile/session/workspace lifecycle. Do not treat down as data recovery. SQLC, Go build/test, actual database migrations and runtime NOT RUN here. No production approval. Next: isolated verification and identity invariants. Product research remains paused.
