# Foundation v0.2 — physical practice baseline

User-authorized 2026-12-14: implement the initial foundation with basic explicit Go/SQL, without business CHECK, FOREIGN KEY, named CONSTRAINT or non-primary UNIQUE constraints. Preserve v0.1 logical relations and all requirements. Keep PRIMARY KEY (including natural/composite keys), NOT NULL, defaults, identity and nonunique indexes for basic storage. This is an explicit interpretation of the instruction, not a security guarantee.

**Do not apply to the existing BESCOM database.** This directory is a fresh 50-pair history, not an upgrade from `db/migrations` v26. Existing migrations remain immutable and root backend still targets that history (now with v27/v28 additive runtime bridge) until callers are ported. No data transfer/reset authorized. A new database is required; use a separately chosen FOUNDATION_DATABASE_URL. Never point the new history at existing records. No migrations run automatically.

Run from repo root with a dedicated empty PostgreSQL 17 database:

```sh
migrate -path db/foundation/migrations -database "$FOUNDATION_DATABASE_URL" up
````

Purpose: apply the new history only. Down migrations drop their corresponding tables and are destructive; not data recovery. Do not run on valuable data. Runtime NOT_RUN.

[Logical design and relations](../../docs/engineering/database/foundation/v0.1/foundation.dbml) · [Original SQL](../../docs/engineering/database/foundation/v0.1/foundation.sql) · [Traceability](../../docs/engineering/database/foundation/v0.1/review.md).

## History

| Version | Table | Columns |
|---|---|---:|
| 000001 | `users` | 7 |
| 000002 | `languages` | 3 |
| 000003 | `registrations` | 9 |
| 000004 | `auth_rate_limits` | 3 |
| 000005 | `google_oauth_requests` | 7 |
| 000006 | `account_deletion_guards` | 2 |
| 000007 | `modules` | 4 |
| 000008 | `kits` | 4 |
| 000009 | `user_security_settings` | 5 |
| 000010 | `user_sessions` | 11 |
| 000011 | `user_settings` | 3 |
| 000012 | `notifications` | 7 |
| 000013 | `teams` | 7 |
| 000014 | `learning_profiles` | 5 |
| 000015 | `team_members` | 4 |
| 000016 | `team_invitations` | 6 |
| 000017 | `workspaces` | 9 |
| 000018 | `resources` | 11 |
| 000019 | `packages` | 8 |
| 000020 | `resource_versions` | 10 |
| 000021 | `resource_grants` | 10 |
| 000022 | `workspace_collections` | 4 |
| 000023 | `module_resources` | 3 |
| 000024 | `package_versions` | 5 |
| 000025 | `learning_plans` | 9 |
| 000026 | `resource_representations` | 10 |
| 000027 | `resource_derivations` | 4 |
| 000028 | `workspace_resources` | 5 |
| 000029 | `package_resources` | 3 |
| 000030 | `package_kits` | 6 |
| 000031 | `curriculum_units` | 6 |
| 000032 | `learning_plan_items` | 7 |
| 000033 | `assignments` | 12 |
| 000034 | `resource_segments` | 5 |
| 000035 | `workspace_collection_resources` | 4 |
| 000036 | `workspace_resource_positions` | 5 |
| 000037 | `workspace_kits` | 9 |
| 000038 | `assignment_members` | 3 |
| 000039 | `workspace_annotations` | 7 |
| 000040 | `workspace_notes` | 9 |
| 000041 | `vocabulary_items` | 13 |
| 000042 | `activities` | 13 |
| 000043 | `workspace_vocabulary_items` | 4 |
| 000044 | `activity_intervals` | 7 |
| 000045 | `attempts` | 8 |
| 000046 | `activity_artifacts` | 6 |
| 000047 | `submissions` | 3 |
| 000048 | `assessments` | 9 |
| 000049 | `attempt_feedback` | 6 |
| 000050 | `profile_attempts` | 4 |

All 50 tables are present; no seed, no API coverage claim. Logical dependency levels remain those in v0.1; physical FK count is now zero. Removing uniqueness/FK/CHECK does not remove domain invariants. Validate actor, parent existence, normalized identity and ownership in the same transaction as writes. Serialize concurrent uniqueness checks by stable lock key, consistent ordering for revoke/delete; explicit cleanup or reject dependent deletion. No reliance on ON CONFLICT for removed unique keys, no silent orphan or duplicate handling, no generic CRUD exposing credentials. Complete API port and PostgreSQL execution/negative-case verification are required before activating this history.

[Runtime bridge implementation](../../docs/engineering/database/foundation/runtime-bridge.md).
