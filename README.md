# Bescom

Bescom is an independent language-learning and working platform. English first, multilingual-ready. Its purpose is to help people understand, practice and use language with less operational friction and more continuity, not to maximize time spent managing tools.

**Status:** research baseline R01 v0.1; R02.01–15 drafts/review; R02.16 next. The inherited IAM/workspace full-stack source baseline is present; learning feature implementation and runtime acceptance are not established. See [research](docs/research/README.md), [architecture](docs/engineering/architecture.md), [backend](docs/engineering/backend.md), [frontend](docs/engineering/web-app.md) and [migration](docs/engineering/migration.md).

Repository target: one Go module at root, root main.go and package main, matching the inherited BDSPro V2 executable, browser application under app, migrations under db. No separate backend/ directory.

Development: Go server (`make server`, equivalent to direct SQLC generation followed by `go run .`) and Vite dev server are separate processes. Start from the [local migration runbook](docs/engineering/migration.md#local-development). PostgreSQL and Mailpit use independent local Compose services. Production target: built browser assets and Go API behind same-origin ingress. No deployment has been validated.

## Agent continuity
Start from [AGENTS.md](AGENTS.md), [HANDOFF.md](HANDOFF.md), [TODO.md](TODO.md), [DECISIONS.md](DECISIONS.md) at current dev HEAD. See [repo skills](.agents/skills/README.md) and [agent workflow](docs/engineering/agent-workflow.md). Start business reasoning from [product context](docs/research/product-context.md) and [claim/evidence map](docs/research/claims.md). For a fresh account or agent, use [portable bootstrap](docs/engineering/agent-bootstrap.md) and demonstrate context reconstruction before continuing. Repository access is required; independent transfer not yet evaluated.

Research prototype: [workspace preview](docs/engineering/workspace-preview.md), dev-only, synthetic data.

### Development schema update

DB01.02 removes two-factor authentication. Stop the old backend, back up retained data, confirm no active authenticator credentials, run `make migrateup` (expected version 26), then `make sqlc` and `make server`. Migration 26 normalizes eight table names and their existing PK/identity sequence names without deleting rows. Historical migration definitions are preserved. See [naming transition](docs/engineering/database/naming-transition.md). No destructive database reset is required. Generated bindings require sqlc v1.31.1; source-only edits are not runtime acceptance.
