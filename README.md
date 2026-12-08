# Bescom

Bescom is an independent language-learning and working platform. English first, multilingual-ready. Its purpose is to help people understand, practice and use language with less operational friction and more continuity, not to maximize time spent managing tools.

**Status:** research baseline R01 v0.1; R02.01–15 drafts/review; R02.16 next. The inherited IAM/workspace full-stack source baseline is present; learning feature implementation and runtime acceptance are not established. See [research](docs/research/README.md), [architecture](docs/engineering/architecture.md), [backend](docs/engineering/backend.md), [frontend](docs/engineering/web-app.md) and [migration](docs/engineering/migration.md).

Repository target: one Go module at root, root main.go and package main, matching the inherited BDSPro V2 executable, browser application under app, migrations under db. No separate backend/ directory.

Development: Go server (`make server`, equivalent to direct SQLC generation followed by `go run .`) and Vite dev server are separate processes. Start from the [local migration runbook](docs/engineering/migration.md#local-development). PostgreSQL and Mailpit use independent local Compose services. Production target: built browser assets and Go API behind same-origin ingress. No deployment has been validated.

## Agent continuity
Start from [AGENTS.md](AGENTS.md), [HANDOFF.md](HANDOFF.md), [TODO.md](TODO.md), [DECISIONS.md](DECISIONS.md) at current dev HEAD. See [repo skills](.agents/skills/README.md) and [agent workflow](docs/engineering/agent-workflow.md). Start business reasoning from [product context](docs/research/product-context.md) and [claim/evidence map](docs/research/claims.md). For a fresh account or agent, use [portable bootstrap](docs/engineering/agent-bootstrap.md) and demonstrate context reconstruction before continuing. Repository access is required; independent transfer not yet evaluated.

Research prototype: [workspace preview](docs/engineering/workspace-preview.md), dev-only, synthetic data.

### Development schema — fresh baseline

The active `db/migrations` contains 19 consecutive create/drop pairs, starting at 000001; no MFA or rename migration. Use only a new empty Bescom development database with this history. An existing database created with the old 1–26 history must not be migrated or rolled back using these files, even if its version happens to be 19. Preserve it and use the matching historical source or plan a verified data transition. No reset or data deletion authorized. On a confirmed empty database run `make migrateup` (expected version 19), `make sqlc` (v1.31.1), `make server`. See [fresh baseline](docs/engineering/database/fresh-baseline.md). Runtime verification pending.
