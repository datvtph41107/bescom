# Bescom

**ACTIVE — 2026-12-14 / DB-01 Foundation implementation:** User explicitly authorized source implementation, a plain SQL foundation and basic Go API port, not applying/resetting the existing database. [Foundation v0.2 migrations](db/foundation/README.md) · [v0.1 design and requirement trace](docs/engineering/database/foundation/v0.1/review.md). Full 50-table fresh history staged; existing runtime migration history remains active until compatible API port. No runtime acceptance. Older active/hold headers below are historical where conflicting.


**ACTIVE — DB-01 / R02.16-B:** Full BESCOM database design is the first Master Plan task. Requirement admission next; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR; all acceptance NOT_RUN. No approved DDL, migration/reset or runtime claim. Older task labels are historical. [Canonical design handoff](docs/engineering/database/design-handoff.md). [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).


**Business baseline — Chapter 12 consolidated at 12.17 (2026-12-11):** User requested vocabulary/behavior consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; acceptance NOT_RUN. Six core concepts: Module, Workspace, Resource, Library, Kit, Package. Four responsibility viewpoints: Platform, System, Composition, Working environment; shared semantics/capabilities, independent context/authority/content/config/records. Workspace owns purpose; Package optional reusable setup; specialized Module not prerequisite for Workspace. UC-43, UC-51 authoring scope, UC-54 and R02.16 remain open. Previous 12.11 hold superseded for documentation only. No implementation, schema or further research automatically authorized. Read [current BR baseline](docs/research/business-specification/business-requirements-baseline.md).


**Historical checkpoint 12.11:** 12.11 REVIEW HOLD — reconcile and standardize; no continuation to 12.12, R02.16, Chapter 13/14 or implementation without explicit direction. [Business Requirements Baseline](docs/research/business-specification/business-requirements-baseline.md).


Bescom is an independent language-learning and working platform. English first, multilingual-ready. Its purpose is to help people understand, practice and use language with less operational friction and more continuity, not to maximize time spent managing tools.

**Status:** Chapter 12.17 business baseline; R02.16-A review entry completed; DB-01.B requirement admission next. Existing personal Reader and IAM/Workspace source present; runtime unverified. See [research](docs/research/README.md), [architecture](docs/engineering/architecture.md), [backend](docs/engineering/backend.md), [frontend](docs/engineering/web-app.md) and [migration](docs/engineering/migration.md).

Repository target: one Go module at root, root main.go and package main, matching the inherited BDSPro V2 executable, browser application under app, migrations under db. No separate backend/ directory.

Development: Go server (`make server`, equivalent to direct SQLC generation followed by `go run .`) and Vite dev server are separate processes. Start from the [local migration runbook](docs/engineering/migration.md#local-development). PostgreSQL and Mailpit use independent local Compose services. Production target: built browser assets and Go API behind same-origin ingress. No deployment has been validated.

## Agent continuity
Start from [AGENTS.md](AGENTS.md), [HANDOFF.md](HANDOFF.md), [TODO.md](TODO.md), [DECISIONS.md](DECISIONS.md) at current dev HEAD. See [repo skills](.agents/skills/README.md) and [agent workflow](docs/engineering/agent-workflow.md). Start business reasoning from [product context](docs/research/product-context.md) and [claim/evidence map](docs/research/claims.md). For a fresh account or agent, use [portable bootstrap](docs/engineering/agent-bootstrap.md) and demonstrate context reconstruction before continuing. Repository access is required; independent transfer not yet evaluated.

Research prototype: [workspace preview](docs/engineering/workspace-preview.md), dev-only, synthetic data.

### Development schema — source v26, runtime unverified

At pinned source revision 2e806cd, 26 migration pairs; migration 23 removes legacy workspace collaboration tables and 24–26 add resources, workspace_resources and workspace_notes. 23 application tables by static accounting, not live database inspection. Historic v19/v21/v23 and earlier migration histories are not current schema instructions. Verify actual DB target/version/dirty state and retained-data needs; use disposable database for validation, no reset or migration application without authorization. Generate SQLC with existing Makefile. [R03.2 audit](docs/research/business-specification/R03.2-source-readiness.md).

### Application source (static evidence)
Settings navigation does not grant working access. Personal Workspace Reader and own-resource Library have source paths for text, bindings and quote notes. See R03.2 for limitations. Runtime verification pending.
