# Independent full-stack source migration

## Provenance and authority

Source: [BDSPro V2 dev 9f5362b0f2a7532fe140979bc2db95294f64dcef](https://github.com/datvtph41107/bdspro_v2/tree/9f5362b0f2a7532fe140979bc2db95294f64dcef). Source repository read-only. Destination: Bescom dev base b85f692cfc3ceb7811208cc8cf52bb5396cacfb6. Original migration ab20348 covered 353 frontend paths only, explicitly excluded backend. The user subsequently authorized full-stack source migration; BC-D23 supersedes that restriction for reusable IAM/workspace code and isolated development schema, not for data, secrets or old business intent.

## Source inventory

- All 353 source frontend paths are represented under app/ (previous path audit); 3 additional workspace preview files retained. This migration additionally aligns browser gate environment names.
- All 66 root Go source files, including tests, transferred with package/module and namespace adaptation. The cohesive package remains at root to preserve existing private functions, caller trace and go:embed paths; cmd/bescom/main.go is the executable entry. Internal package refactor deferred pending dependency evidence.
- All 127 db/ files copied byte-for-byte by source/destination blob SHA: 48 migration files (24 up/down pairs), 25 query files, 31 check scripts, 23 generated Go files. No migration executed, no schema approved. Historical checks may describe old schema; the inherited gate checks the current embedded version.
- Mail resources/templates, Go manifests, SQLC configuration, local Compose/env/Makefile, scripts and deployment candidates transferred/adapted. Old product docs and their two legacy diagnostic SQL files are excluded; Bescom docs remain authoritative. No old database dump, credential, session, runtime state, production configuration or release artifacts copied.
- Root module github.com/datvtph41107/bescom; headers X-Bescom-Session / X-Bescom-Transport; cookies and mail branding Bescom. Browser gate and deployment paths use app/. Independent DB name bescom, Compose project/volume and host ports.
- Frontend service/RTK Query route registrations inspected against inherited router; method/path agreement is a source-level check only, not response/schema/security acceptance. Team/workspace behavior is inherited candidate, not the final Personal/Shared model.

## Local development

Prerequisites: Go 1.27.1 or compatible, Node >=22.12, npm, Docker Compose, golang-migrate with PostgreSQL driver; sqlc v1.31.1 for explicit generation/drift check.

From repository root (fresh checkout; never overwrite an existing .env):

```sh
cp -n .env.example .env
# Generate a new key and set AUTH_OTP_KEY in .env (do not commit it).
openssl rand -hex 32
make infra-up
make migrateup
make migratev
make server
```

The example uses a loopback-only, local development database with a non-production default password. If changing BESCOM_POSTGRES_PASSWORD, set the matching DATABASE_URL in .env before creating the fresh Compose volume. Do not point it at BDSPro. Mailpit SMTP 1026 and UI 8026; PostgreSQL host 5433; API 8080; web 3000. Stop any process occupying 8080/3000 or configure both Go and Vite coherently. Do not copy old keys; MFA enrollment and live Google OAuth need separate configuration.

In a second terminal at repository root:

```sh
cd app
npm install
npm run dev
```

Review and commit the generated package-lock.json before switching to npm ci. It is not present in source and could not be generated here without registry access. The Vite proxy already targets 127.0.0.1:8080. Check /health and /ready; the latter requires the clean matching schema. The runtime blocks APP_ENV=production.

## Acceptance and remaining work

Source path inventory and db blob parity verified on the staged Git tree; inspect dev HEAD after commit. Go build, gofmt, Go tests, SQLC generation, npm install/typecheck/lint/build, migration execution, browser checks, live OAuth/SMTP, deployment, secret scan and comprehensive semantic/security audit: NOT RUN. The execution environment had no GitHub/registry DNS access and only Go 1.23.2. No test success is claimed.

Run make build, make sqlc-check, app checks, and the isolated scripts/auth-gate.sh gate when the correct local toolchain is available; exercise registration, login/account switching, session revocation, recovery, MFA, profile, notifications, workspace membership and permissions. Preserve security checks and production block; do not use fake API success. This is an inherited source foundation, not release acceptance. Business research checkpoint remains unchanged.
