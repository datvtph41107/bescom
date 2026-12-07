# Bescom development instructions

Read README.md, docs/research/README.md, docs/research/R01-language.md, docs/engineering/architecture.md, backend.md and web-app.md before changing code. Keep docs and source aligned. Work only inside Bescom; other repositories are read-only sources of reference. No real estate business requirements or credentials, production data, external account sessions, or inherited history belong here.

Start with an observed human task and requirement ID. Inspect callers and contracts before changes. Specify owner, scope, lifecycle, error and authorization behavior; choose simplest sufficient implementation. No speculative domain tables, microservices, internal frameworks, or UI mode selectors. Explicit request-scoped workspace identity, server-side authorization, scoped cache, cancellation and conflict detection. One owner per state and capability; remove duplicates only after checking callers. Do not expose secrets or log raw credentials/proofs.

Frontend: React/Vite, TS incrementally, router owns navigation, Redux/RTK Query where shared state actually needs it, forms local, schemas at boundaries, native fetch only through transport. Use component props matching native semantics; scoped CSS modules; EN/VI parity. Keep source paths traceable and prefer direct component imports unless measured need justifies lazy loading. Do not change security contracts by renaming labels.

Backend: Go stdlib first, explicit dependency construction, typed context, handlers decode/authorize, application operations own transactions, SQL explicit, no hidden retries of mutations. Use internal packages for real responsibilities, avoid speculative interfaces. New persistence requires documented invariants and concurrency strategy.

Report requirement, files, evidence, limitations and remaining work. Never claim test/build/CI success without execution. Do not commit secrets, generated node_modules/dist, local databases or credentials. Use dev for development; do not deploy or rewrite history by default.
