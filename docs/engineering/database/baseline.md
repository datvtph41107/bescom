# Inherited schema and review boundary
Baseline a46e6d81b49ed7a764e00450eb583d9c3dc9b127. BDSPro V2 read-only migration source 9f5362b0f2a7532fe140979bc2db95294f64dcef recorded in migration.md. No old live data or secrets imported. Bescom has an inherited IAM/workspace implementation, not an accepted product schema.
DB01.02-A removed 31 db/checks files and 3 root scripts (8ea23fd). DB01.02-B source candidate removed authenticator MFA/TOTP, kept email OTP, password, Google OAuth, reauthentication and sessions. Migration 25 retires five tables and sessions.second_factor; guard rejects active TOTP credentials. Historical migrations remain; no local migration or build observed. SQLC generated bindings incomplete; regenerate before compiling. Do not reset volumes, change history or disable production guard.

## Inventory after successful migration 25 (19 application tables; schema_migrations separate)
| Current table | Responsibility | Candidate naming / review |
|---|---|---|
| users | identity, local credentials | users; canonical email/username, Google association flag |
| user_profiles | profile | user_profiles; audit fields |
| user_oauth_accounts | external identity | retain; provider/subject uniqueness |
| email_verifications | registration proof and pending data | user_registrations if responsibility confirmed |
| password_reset_links | password recovery | user_password_reset_requests if request lifecycle confirmed |
| google_oauth_requests | OAuth temporary state | retain |
| email_change_requests | email change | user_email_change_requests |
| reauthentication_proofs | session-bound proof | session_reauthentication_proofs; necessity review |
| sessions | authenticated session | user_sessions |
| browser_contexts | context/session binding | review; not a device or tab |
| user_sign_in_browsers | unfamiliar browser history | review |
| workspaces | personal/team kind, owner | redesign ownership |
| workspace_memberships | membership roles | workspace_members candidate; semantic choice |
| workspace_invitations | invitation | retain |
| workspace_session_grants | session scoped access | review necessity; no automatic removal |
| auth_rate_limits | abuse prevention | retain |
| account_deletion_guards | deletion protection | review |
| security_events | event history and Google association dependency | user_security_events; decouple only with equivalent behavior |
| notification_preferences | topic/channel preferences | user_notification_settings candidate; distinguish settings/preferences |

Historical migrations 10–14 create pending_totp_enrollments, user_totp_credentials, totp_recovery_codes, mfa_login_proofs, mfa_verification_budgets; 25 removes them. 25 pairs / 50 files, not 25 current application tables. Prior source review found PKs, NOT NULL, defaults, composite PKs and browser_contexts.session_id uniqueness; otherwise no explicit FK, CHECK or secondary CREATE INDEX in inherited create migrations. PK/unique indexes exist automatically. Application locks/queries may enforce some invariants: inspect before changing. Verify actual schema with catalog queries, not just schema_migrations.version/dirty. Startup embeds migration filenames, checks expected version and dirty, not full drift.

Current source-derived lifecycle hypotheses to recheck: normal session 12h absolute/30m idle, persistent 90d/30d, touch interval 60s; browser history 90d, security history 30d, deletion guard 10m, invitation 7d, team grant bounded 12h and session expiry. Existing workspace kind personal/team is not independent Team. Query-created personal workspace limited to one; target multiple is proposed. Notification preferences are not inbox/delivery records. security_events is read by CanRecoverGoogleAutoLink, not just logs. Do not delete any table without callers/authority/lifecycle review.

Local gate: stop old backend, check retained data and active TOTP before migrate; back up as appropriate; inspect dirty state if migration fails, no blind force. make migratev, make migrateup when safe, make sqlc (v1.31.1), make server/build, health/ready and real signup/login/Google/password recovery/session/workspace checks. No commands executed in this documentation task.

## v26 source transition
The v25 inventory above is historical evidence, not the current naming contract. See [naming transition](naming-transition.md) for all 19 target names; migration 26 renames eight existing tables, no new entities or changed column semantics. Actual catalog remains unverified.

## Current fresh v19 baseline
The v25/v26 sections above are historical only. [Fresh baseline](fresh-baseline.md) replaces active migration files with 19 create/drop pairs. Do not apply new history to old DB. Actual catalog remains unverified.

## Current v21 baseline
See [Team/Workspace foundation](team-workspace-foundation.md). v19 and v25/v26 are historical only. 21 create/drop pairs; independent Teams, exclusive Workspace owner and reverse membership indexes. No actual catalog verification yet.
