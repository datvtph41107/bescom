# Independent full-stack source migration

## Provenance and authority

Source: [BDSPro V2 dev 9f5362b0f2a7532fe140979bc2db95294f64dcef](https://github.com/datvtph41107/bdspro_v2/tree/9f5362b0f2a7532fe140979bc2db95294f64dcef). Source repository read-only. Destination: Bescom dev base b85f692cfc3ceb7811208cc8cf52bb5396cacfb6. Original migration ab20348 covered 353 frontend paths only, explicitly excluded backend. The user subsequently authorized full-stack source migration; BC-D23 supersedes that restriction for reusable IAM/workspace code and isolated development schema, not for data, secrets or old business intent.

## Source inventory

- All 353 source frontend paths are represented under app/ (previous path audit); 3 additional workspace preview files retained. This migration additionally aligns browser gate environment names.
- All 66 root Go source files, including tests, transferred. M01-R restores package main and main.go at root exactly as BDSPro V2, with only Bescom namespace, test path and profile occupation contract adaptation. The cohesive package preserves existing private functions, caller trace and go:embed paths. No cmd wrapper; no internal split.
- All 127 db/ files copied byte-for-byte by source/destination blob SHA: 48 migration files (24 up/down pairs), 25 query files, 31 check scripts, 23 generated Go files. No migration executed, no schema approved. Historical checks may describe old schema; the inherited gate checks the current embedded version.
- Mail resources/templates, Go manifests, SQLC configuration, local Compose/env/Makefile, scripts and deployment candidates transferred/adapted. Old product docs and their two legacy diagnostic SQL files are excluded; Bescom docs remain authoritative. No old database dump, credential, session, runtime state, production configuration or release artifacts copied.
- Root module github.com/datvtph41107/bescom; headers X-Bescom-Session / X-Bescom-Transport; cookies and mail branding Bescom. Browser gate and deployment paths use app/. Independent DB name bescom, Compose project/volume and host ports.
- Frontend service/RTK Query route registrations inspected against inherited router; method/path agreement is a source-level check only, not response/schema/security acceptance. Team/workspace behavior is inherited candidate, not the final Personal/Shared model.

## Local development — current fresh v23

**Read [current runtime foundation](database/foundation/implementation.md) first.** Select a NEW, empty Bescom development database in DATABASE_URL. Old migration histories, including old databases reporting version 23, are incompatible. Do not use force/down/reset to convert existing data. The steps below assume a new database; a previous Compose volume may contain old history.

Prerequisites: Go 1.27.1 or compatible, Node >=22.12, npm, Docker Compose, golang-migrate with PostgreSQL driver; sqlc v1.31.1 for explicit generation/drift check.

From repository root (fresh checkout; never overwrite an existing .env):

```sh
cp -n .env.example .env
# Generate a new key and set AUTH_OTP_KEY in .env (do not commit it).
openssl rand -hex 32
docker compose up -d --wait
make migrateup
make migratev
make server
```

The local-only defaults are PostgreSQL root/secret, database bescom, loopback port 5432. Match DATABASE_URL in .env (Makefile requires it). Existing volumes retain previous roles and schema; select a fresh database/volume without deleting retained data. Do not point it at BDSPro. Mailpit SMTP 1026 and UI 8026; API 8080; web 3000. Check port conflicts before starting. Do not copy old keys; live Google OAuth needs separate configuration.

In a second terminal at repository root:

```sh
cd app
npm install
npm run dev
```

Review and commit the generated package-lock.json before switching to npm ci. It is not present in source and could not be generated here without registry access. The Vite proxy already targets 127.0.0.1:8080. Check /health and /ready; the latter requires the clean matching schema. The runtime blocks APP_ENV=production.

## Acceptance and remaining work

Source path inventory and db blob parity verified on the staged Git tree; inspect dev HEAD after commit. Go build, gofmt, Go tests, SQLC generation, npm install/typecheck/lint/build, migration execution, browser checks, live OAuth/SMTP, deployment, secret scan and comprehensive semantic/security audit: NOT RUN. The execution environment had no GitHub/registry DNS access and only Go 1.23.2. No test success is claimed.

Run make sqlc after schema/query edits (use sqlc v1.31.1). Current server/build targets regenerate SQLC from the sole schema/query source. Generated Go files are ignored, not committed. Exercise registration, login/account switching, session revocation, password recovery, profile, notifications, workspace membership and permissions. The root script-based gate, standalone db/checks inventory and Go integration tests were retired during development cleanup. Follow the [current runtime verification steps](database/foundation/implementation.md#fresh-development-history). Preserve security checks and production block; do not use fake API success. This is an inherited source foundation, not release acceptance. Business research checkpoint remains unchanged.

## M01-R fidelity review

Source 9f5362b, pre-correction destination d88b3a7. All 66 root Go files match source content after documented namespace/path normalization and the profile occupation validator/test fixture adaptation. Restored main() and removed cmd/bescom/main.go. All 127 db files retained unchanged. 353 inherited frontend paths present: 301 byte-identical, 41 namespace-only, 11 deliberate adaptations (app README, package/tsconfig for preview, EN/VI translations, profile options, learning showcase JSX/CSS, team example text, browser/account chooser fixtures). Profile accepts current Bescom occupation codes and legacy values; no schema change. Retained app/ and three preview files, no new product features. Restore Makefile upstream generation and startup/build behavior with Defaults (DB01.02-A decoupled generation; DB01.02-B restored the direct generator prerequisite because checked-in bindings are incomplete); rollback remains one step by default. Retain established isolated local Compose ports and secrets contract rather than silently changing existing database. No BDSPro live data or old product documents imported. Do not copy old Makefile from BDSPro or run destructive migration reset. Run local `make migratev`, `make server`, `/health`, `/ready`, `make app-dev`, signup/profile/login. Install sqlc v1.31.1 and regenerate before attempting compilation. The retired bindings are intentionally removed. Actual build/runtime remains unverified.

## DB01.02-B — Retire two-factor authentication

Migration 000025 preserves historical versions, checks that there are no active TOTP credentials and removes five tables plus sessions.second_factor. Stop old backend instances first; never run against a database with active enrolled accounts. If the guard fails, inspect dirty state and disable factors with the previous application before retrying. No database commands were executed by the source edit. The down migration reconstructs empty table definitions, not deleted proofs. Keep historical migrations until a separately authorized fresh baseline. Source queries and API remove MFA; generated output requires local sqlc regeneration (v1.31.1). No production approval; build and runtime not verified in the remote editing environment.

## Historical — RDB.03.01-N naming transition
Historical target version 26. Stop older backend before migration; inspect existing version/dirty and catalog, back up retained data, honor migration 25 active-credential guard if upgrading from earlier versions. Run make migrateup only on intended Bescom DB. Regenerate with make sqlc (v1.31.1), build, then exercise authentication/account/workspace operations. v26 rollback renames objects back; use matching v25 source after rollback. No force, reset or volume deletion. See [naming transition](database/naming-transition.md). NOT RUN in remote source editing session.

## Historical — RDB.03.01-B fresh baseline
The preceding v25/v26 commands are historical, not instructions for current source. Active migration directory has new v1–19 history. Use a new empty Bescom DB; do not run up/down/force on an old-history database. Preserve old data and matching source; no automatic conversion. Check intended DATABASE_URL before running make migrateup; then make sqlc, make build and local checks. See [fresh baseline](database/fresh-baseline.md).

## Historical — RDB.03.05 v21 fresh baseline
Supersedes older migration instructions. New 1–21 history; only new empty Bescom DB. Do not run new files on v19 or legacy v1–26 databases. Preserve existing data and matching revision. `make migrateup` on confirmed empty DB, `make sqlc`, `make build`, `make server`; see [Team/Workspace foundation](database/team-workspace-foundation.md). NOT RUN remotely.
