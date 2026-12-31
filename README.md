# Bescom

> **build-dev · 2026-12-25:** This branch is the minimal corebase rebuild. Start with [BUILD-DEV-01](docs/engineering/build-dev.md), [TODO](TODO.md#current), [HANDOFF](HANDOFF.md#current), and [decisions](DECISIONS.md#build-dev-current). The old dev source and documentation are preserved at [93beb790](https://github.com/datvtph41107/bescom/tree/93beb790c9c1452f3a24ca6668ed9f3de6b711e2). Historical checkpoints below describe the old implementation, not current build-dev behavior.

Run from the repository root:

```sh
make build
make test
./bin/bescom web
```

With the sample `conf/app.ini`, `GET http://127.0.0.1:3000/` returns the welcome message and `GET http://127.0.0.1:3000/api/v1/version` returns `{"version":"development"}`. See [startup, route ownership and checks](docs/engineering/build-dev.md). [Core base backend](docs/engineering/core-base.md) covers layers, errors, logs and how to add a use case. [Database guide](docs/engineering/database-guide.md) covers SQL, sqlc, transactions and migrations.

## Historical dev checkpoints

**MAIN-05.07 · [Debug startup độc lập](startup/README.md)** — Chạy `cd startup && make build` hoặc mở `startup/` trong VS Code. Module này kết thúc sau khi khởi tạo và đóng logger. Backend HTTP vẫn ở root.

**Bắt đầu từ [AGENTS.md](AGENTS.md) trên dev.** Toàn bộ hồ sơ dự án và code nằm trong repo. [Dùng với ChatGPT, tài khoản mới hoặc IDE agent](docs/engineering/agent-bootstrap.md) · [Việc tiếp theo](TODO.md#current) · [Bằng chứng gần nhất](HANDOFF.md#current) · [Quyết định](DECISIONS.md#t01-current).

**[Bản đồ năng lực backend](docs/engineering/backend-capabilities.md)** · Từ yêu cầu tới source và phép thử theo ba tầng. Xem [APIContext trong Workspace Settings](docs/engineering/gitea/k05.md#api-context-scope) cho một ví dụ đã có test.

**T01 — phát triển song song.** [Hợp đồng kỹ thuật và đối chiếu Gitea](docs/engineering/t01-parallel-router-development.md#contract) nối middleware, recovery, APIContext, logging và Workspace settings. Các mốc dưới đây thuộc phạm vi riêng, không chỉ định bước tiếp theo. [DEV](development/README.md) là công cụ tùy chọn, không cần để khôi phục.

**Nghiên cứu corebase BESCOM và Gitea.** [Điểm vào và phạm vi](docs/engineering/gitea/README.md) · [Master Plan 03](docs/engineering/gitea/master-plan-03.md) · [Sổ kiểm chứng](docs/engineering/gitea/evidence.md). Dùng [TODO](TODO.md#current) để tiếp tục.

**Danh mục requirement hiện hành.** Tra UC, BR, DR, TW và ENG, quyết định đang mở và bằng chứng nghiệm thu tại [Danh mục và truy vết yêu cầu](docs/research/business-specification/requirement-traceability.md).

**DB-01 Runtime Foundation (2026-12-14).** The existing frontend and 70 routes define current scope. Use the single v23 migration history and SQLC generated from `db/query`. User closure passed the documented disposable PostgreSQL cases. Use a fresh development database for this history. [Implementation](docs/engineering/database/foundation/implementation.md) · [Runtime verification](HANDOFF.md#s08-user-deletion-runtime-verification)



**Historical — DB-01 requirement/design review:** DB-01 was a prior design task. Requirement admission next; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR; all acceptance NOT_RUN. No approved DDL, migration/reset or runtime claim. Older task labels are historical. [Canonical design handoff](docs/engineering/database/design-handoff.md). [Queue](TODO.md#current).


**Business baseline — Chapter 12 consolidated at 12.17 (2026-12-11):** User requested vocabulary/behavior consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; acceptance NOT_RUN. Six core concepts: Module, Workspace, Resource, Library, Kit, Package. Four responsibility viewpoints: Platform, System, Composition, Working environment; shared semantics/capabilities, independent context/authority/content/config/records. Workspace owns purpose; Package optional reusable setup; specialized Module not prerequisite for Workspace. UC-43, UC-51 authoring scope, UC-54 and R02.16 remain open. Previous 12.11 hold superseded for documentation only. No implementation, schema or further research automatically authorized. Read [current BR baseline](docs/research/business-specification/business-requirements-baseline.md).


**Historical checkpoint 12.11:** 12.11 REVIEW HOLD — reconcile and standardize; no continuation to 12.12, R02.16, Chapter 13/14 or implementation without explicit direction. [Business Requirements Baseline](docs/research/business-specification/business-requirements-baseline.md).


Bescom is an independent language-learning and working platform. English first, multilingual-ready. Its purpose is to help people understand, practice and use language with less operational friction and more continuity, not to maximize time spent managing tools.

**Status.** The runtime source uses the 23-table foundation. Chapter 12.17 owns the business vocabulary, and the 50-table logical model remains design evidence. [Implementation](docs/engineering/database/foundation/implementation.md).

Repository target: one Go module at root, root main.go and package main, matching the inherited BDSPro V2 executable, browser application under app, migrations under db. No separate backend/ directory.

Development: Go server (`make server`, equivalent to direct SQLC generation followed by `go run .`) and Vite dev server are separate processes. Start from the [local migration runbook](docs/engineering/migration.md#local-development). PostgreSQL and Mailpit use independent local Compose services. Production target: built browser assets and Go API behind same-origin ingress. No deployment has been validated.

## Agent continuity
Start from [AGENTS.md](AGENTS.md), [HANDOFF.md](HANDOFF.md), [TODO.md](TODO.md), [DECISIONS.md](DECISIONS.md) at current dev HEAD. See [repo skills](.agents/skills/README.md) and [agent workflow](docs/engineering/agent-workflow.md). Start business reasoning from [product context](docs/research/product-context.md) and [claim/evidence map](docs/research/claims.md). For a fresh account or agent, use [portable bootstrap](docs/engineering/agent-bootstrap.md) and demonstrate context reconstruction before continuing. Repository access is required; independent transfer not yet evaluated.

Research prototype: [workspace preview](docs/engineering/workspace-preview.md), dev-only, synthetic data.

### Development schema — fresh v23

Use only a new empty development PostgreSQL 17 database with the 23-pair `db/migrations` history. Old v23/v26/v28 numbers describe different histories; do not apply or force them against retained data. `make migrateup`, `make migratev`, `make server` after selecting the new database. `make server` regenerates SQLC bindings; generated files are not canonical. [Current implementation and runbook](docs/engineering/database/foundation/implementation.md).

### Application source (static evidence)
Settings navigation does not grant working access. Personal Workspace Reader and own-resource Library have source paths for text, bindings and quote notes. R03.2 records a static audit at its pinned revision. [Reader audit and limits](docs/research/business-specification/R03.2-source-readiness.md).
