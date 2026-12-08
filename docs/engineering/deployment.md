# Deployment and operational architecture (proposal)

## Local workflow
From root: follow migration.md local development. Start independent PostgreSQL/Mailpit via make infra-up, configure .env, apply migrations, then make server (pinned SQLC and Go 1.27.1; root go run .). Health and readiness must be checked after startup; actual responses not verified. In app/: generate and review package-lock.json first (npm install --package-lock-only --ignore-scripts), npm ci, npm run dev. Vite listens on localhost:3000 and proxies /api, /health and /ready to 8080. Inherited IAM/workspace source exists, learning API not implemented. Node >=22.12. Local Compose definitions present, deployment not executed.

## Production options
A. Single origin reverse proxy with app/dist static artifacts and Go binary /api, /health, /ready. Recommended initial target. Independent UI/API build and restart; version compatibility and consistent release manifest required. SPA fallback only for navigation, never for /api or missing assets.
B. Single Go binary with go:embed: build UI first, generate assets within embedding package (cannot embed ../), then build Go. Simple artifact distribution but UI updates require new binary. Not selected yet.
C. CDN/static host and separate API origin: independent caching and release, but CORS/cookie/CSRF complexity; adopt only with need and explicit origin contract. Same repo is compatible with all three.

## Build and release
Root build context if Dockerfile needs both Go and app. COPY app/package*.json before app sources; npm ci with reviewed lock; build dist; Go module download before Go source; compile with pinned toolchain. Multi-stage final image ships only required artifact(s); no Node/npm or development source in runtime image. .dockerignore excludes generated data, env files, node_modules, local dist, git. Never expose repo root or Vite dev port to production. No Dockerfile is committed yet because dependencies and deployment target are not accepted.
Cache HTML with revalidation; content-hashed JS/CSS immutable. Deploy artifacts atomically; keep old asset URLs available during rollout or handle stale chunk loads. Public bundle cannot protect secrets or access control. Production secrets via runtime env/secret store, no browser prefix. TLS and same-origin auth. Build path names themselves do not affect runtime performance.
 
## Measurement and operations
Record bundle size and chunk graph, build cold/warm times, request count, LCP/INP, API p50/p95/p99, DB query plans, memory/CPU and image size on comparable workload. Do not claim improvements from renaming folders. Logs structured, request correlation, no secrets; health vs readiness; backup restore drill after DB exists; rollback must consider schema compatibility. CI/path filters are optional future work, not enabled here.
