# RDB.03.01 — User foundation: static dossier (partial)
Date 2026-12-08. Inspected dev 3323ba6f203631b0a465e08a328d6627bcb8ea41, tree 6eb42042dc64a8cfce4df5845026808a546442b6. RDB.03.00 runtime gate remains ACTIVE; this is read-only source analysis of the next task, not approved DDL or runtime acceptance.

## Source inventory
Recursive Git tree returned truncated=false: 25 up / 25 down migrations, 19 query SQL files. Read all 25 up migrations: 24 create one table each; migration 25 drops five MFA tables and sessions.second_factor after an active-credential guard, yielding expected 19 tables. No explicit FK, CHECK or secondary CREATE INDEX in the up migrations; browser_contexts.session_id has UNIQUE, PKs enforce their own uniqueness. Actual catalog unknown. Compare a46e6d8..3323ba6: 7 added, 9 modified, 0 removed, all Markdown. db/sqlc/models.go absent from tree; 15 generated paths present, some queries lack corresponding generated files. Makefile server/build depend on sqlc, Go module requires 1.27.1. No local checkout or running DB inspected.

## Actor and intent
One human account retains stable ID across email change, profile completion, password recovery and OAuth linking; Team/Workspace authority is separate. Preserve existing sign-in behavior and deletion safeguards. No separate personal_users, learning fields, Team migration or new feature here.

## Columns and keep/change candidates
users (migration 000001): id BIGINT identity PK keep; display_name TEXT NOT NULL keep (registration can insert empty before onboarding); email TEXT NOT NULL keep, candidate UNIQUE after canonical collision check; username nullable TEXT keep, candidate UNIQUE permits multiple NULL, app restricts ASCII 3–32 lower letters/digits/underscore not first; password_hash nullable TEXT keep (Google-only account); email_verified_at nullable instant keep, do not assume all accounts verified at DB boundary; google_auto_link_allowed BOOLEAN default false keep until transition reviewed; created_at instant keep; updated_at instant keep, semantics review (DisableGoogleAutoLink does not touch it). No redundant has_password/is_verified fields. No forced NOT NULL on username/password.
user_profiles (000006): user_id PK keep, candidate FK after orphan/deletion review; occupation TEXT NOT NULL keep existing contract; completed_at default NOW keep, profile row existence currently onboarding signal; is_public default false keep; bio/website/twitter_username/github_username non-null empty defaults keep until UI/privacy review. No blanket profile timestamps. GetPublicProfile requires is_public and verified user; GetProfileSnapshot joins session/users and LEFT JOIN profile, explicit non-secret projection.
user_oauth_accounts (000004): id identity PK keep; user_id BIGINT NOT NULL candidate FK; provider TEXT and provider_user_id TEXT keep, candidate UNIQUE(provider,provider_user_id), UNIQUE(user_id,provider) because current queries and operations expect at most one per provider per user; created_at keep. Do not use email as provider subject. Additional provider policy not implied.

## Caller evidence (line positions at inspected revision)
- registration.go:319–323 completeRegistration checks email and creates verified user with empty display name; user.go login resolves email/username, then email transaction and re-reads ID; username.go reserveUsername serializes username check.
- user.go normalizeEmail uses strings.ToLower(strings.TrimSpace); username.go normalizes ASCII, validates 3–32. DB collation/canonicalization equivalence is not yet proven; no automatic lower(email) rewrite.
- google.go:179 CanRecoverGoogleAutoLink; :233 provider lock; :241–244 associate; :262–307 existing and new account paths; :351–380 explicit link. Locks ordered provider -> email -> username. db/query/locks.sql uses pg_advisory_xact_lock(hashtextextended(...)).
- db/query/users.sql GetUserByEmail/GetUserByUsername use scalar subquery; duplicates can cause cardinality error, not deterministic selection. CreateVerifiedUser and AssignUsername are writers; UpdateUserPassword writes password.changed event. CanRecoverGoogleAutoLink reads positive account.created evidence within 29 days, excludes google.linked/unlinked/email.changed and existing mapping.
- profile.go:54 public, :78 snapshot, :155–164 AssignUsername, UpdateUserDisplayName, UpsertUserProfile, UpdateProfileDetails. email_change.go:147–150 checks new email then writes; email_change_requests.sql clears auto-link flag and records email.changed. password_recovery.go:49–66 lookup and update password. sign_in_methods.go:64–112 checks mapping/password and disables auto-link after unlink.
- account_lifecycle.go:38–47 looks up and locks user; db/query/account_lifecycle.sql explicitly deletes dependent data and checks remaining workspace owner/member references before deleting user. security_events records account.deleted after deletion, so blanket FK/cascade would conflict with current retention.
- schema.go checks migration state count/version/dirty only; not catalog drift. Full query/caller/test audit still pending.

## Risk and candidate direction
USR-F01 email uniqueness missing; USR-F02 username uniqueness missing; USR-F03 auto-link coupled to security events; USR-F04 updated_at coverage inconsistent; USR-F05 provider subject and user/provider uniqueness missing; USR-F06 profile/OAuth orphan prevention absent at DB level. These are static integrity gaps, not proof of live corruption. Keep minimal three-table foundation rather than speculative credential split. Keep advisory locks for multi-step operations; UNIQUE is independent DB protection. Add exact canonical UNIQUE constraints only after profiling, explicit error mapping for 23505 by constraint name, and concurrent registration/link/change tests. Potential direct lookup simplification after uniqueness; no speed claim. FK profile/OAuth candidate ON DELETE NO ACTION (explicit lifecycle), verify operation ordering; do not add event FK blindly. No automatic cleanup/dedup, reset or historical migration rewrite. No rename merely for DRX. All choices remain PROPOSED.

## Local read-only gate
Check branch, tool versions, make migratev, current schema_migrations and actual catalog. On a retained DB, stop old backend/back up and evaluate migration 25 guard before any migration. Read-only counts only, no credentials or raw email output:
```sql
SELECT version, dirty FROM schema_migrations;
SELECT count(*) FROM (SELECT email FROM users GROUP BY email HAVING count(*) > 1) d;
SELECT count(*) FROM (SELECT lower(btrim(email)) FROM users GROUP BY 1 HAVING count(*) > 1) d;
SELECT count(*) FROM (SELECT username FROM users WHERE username IS NOT NULL GROUP BY username HAVING count(*) > 1) d;
SELECT count(*) FROM (SELECT provider, provider_user_id FROM user_oauth_accounts GROUP BY 1,2 HAVING count(*) > 1) d;
SELECT count(*) FROM (SELECT user_id, provider FROM user_oauth_accounts GROUP BY 1,2 HAVING count(*) > 1) d;
SELECT count(*) FROM user_profiles p LEFT JOIN users u ON u.id=p.user_id WHERE u.id IS NULL;
SELECT count(*) FROM user_oauth_accounts o LEFT JOIN users u ON u.id=o.user_id WHERE u.id IS NULL;
```
SQL lower/btrim is only a screening approximation for Go normalization; check app-equivalence separately. Inspect pg_constraint/pg_indexes and actual columns. Regenerate SQLC v1.31.1 and build/start locally; use disposable DB for migration/rollback and concurrent regression. NOT RUN: all SQL/runtime/build/test/benchmark, external source audit. Next bounded action: close runtime baseline and complete caller/column dossier, then review guarded forward migration (no v1 edits) and API conflict behavior. Product R02.16 remains paused.
