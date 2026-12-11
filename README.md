# Bescom

**CURRENT — Chapter 12 consolidated at 12.17 (2026-12-11):** User requested vocabulary/behavior consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; acceptance NOT_RUN. Six core concepts: Module, Workspace, Resource, Library, Kit, Package. Four responsibility viewpoints: Platform, System, Composition, Working environment; shared semantics/capabilities, independent context/authority/content/config/records. Workspace owns purpose; Package optional reusable setup; specialized Module not prerequisite for Workspace. UC-43, UC-51 authoring scope, UC-54 and R02.16 remain open. Previous 12.11 hold superseded for documentation only. No implementation, schema or further research automatically authorized. Read [current BR baseline](docs/research/business-specification/business-requirements-baseline.md).


**Historical checkpoint 12.11:** 12.11 REVIEW HOLD — reconcile and standardize; no continuation to 12.12, R02.16, Chapter 13/14 or implementation without explicit direction. [Business Requirements Baseline](docs/research/business-specification/business-requirements-baseline.md).


Bescom is an independent language-learning and working platform. English first, multilingual-ready. Its purpose is to help people understand, practice and use language with less operational friction and more continuity, not to maximize time spent managing tools.

**Status:** research baseline R01 v0.1; R02.01–15 drafts/review; R02.16 next. The inherited IAM/workspace full-stack source baseline is present; learning feature implementation and runtime acceptance are not established. See [research](docs/research/README.md), [architecture](docs/engineering/architecture.md), [backend](docs/engineering/backend.md), [frontend](docs/engineering/web-app.md) and [migration](docs/engineering/migration.md).

Repository target: one Go module at root, root main.go and package main, matching the inherited BDSPro V2 executable, browser application under app, migrations under db. No separate backend/ directory.

Development: Go server (`make server`, equivalent to direct SQLC generation followed by `go run .`) and Vite dev server are separate processes. Start from the [local migration runbook](docs/engineering/migration.md#local-development). PostgreSQL and Mailpit use independent local Compose services. Production target: built browser assets and Go API behind same-origin ingress. No deployment has been validated.

## Agent continuity
Start from [AGENTS.md](AGENTS.md), [HANDOFF.md](HANDOFF.md), [TODO.md](TODO.md), [DECISIONS.md](DECISIONS.md) at current dev HEAD. See [repo skills](.agents/skills/README.md) and [agent workflow](docs/engineering/agent-workflow.md). Start business reasoning from [product context](docs/research/product-context.md) and [claim/evidence map](docs/research/claims.md). For a fresh account or agent, use [portable bootstrap](docs/engineering/agent-bootstrap.md) and demonstrate context reconstruction before continuing. Repository access is required; independent transfer not yet evaluated.

Research prototype: [workspace preview](docs/engineering/workspace-preview.md), dev-only, synthetic data.

### Development schema — fresh v21 baseline

The active migrations have 21 create/drop pairs. Teams and team_members precede workspaces; a Workspace references exactly one User or Team. Use only a confirmed empty development database with this baseline. Historical v19 and older v1–26 histories are incompatible; do not run up/down/force against them. No existing database reset or data deletion is authorized. On the intended empty DB: `make migrateup` (v21), `make sqlc` (v1.31.1), `make build`, `make server`. [Foundation and API contracts](docs/engineering/database/team-workspace-foundation.md); [Workspace application library](docs/research/R02-data-resource/workspace-application-ecosystem.md). Runtime verification pending.

### Settings application (current source)
After login, /account opens the unified SettingsLayout. The Header switches account settings, personal workspaces, teams and their workspaces. Team workspace URLs carry both IDs. Settings navigation never issues a working grant; working application UI is not implemented. Database target is v23 (20 application tables), subject to legacy-data preflight; the historical v21 instructions above do not describe current HEAD. See docs/engineering/database/team-collaboration.md and docs/engineering/web-app.md. Runtime verification pending.
