# Workspace research preview — UX-04
Status SOURCE_PRESENT only, not browser verified. R02.04 business source: ../research/R02-data-resource/R02.04-ownership-authority-scope.md.
Design: https://www.figma.com/design/79tE1M7HW2ireSKgruZjfH ; UX-04A 1:20, UX-04B 1:61, UX-04C 1:102. Figma is editable visual reference; not automatic code generation/sync. Prototype adds navigation and behavior beyond static frames.

Run locally: from repo root, make app-dev (install app dependencies first with npm install if no lockfile). Open http://localhost:3000/dev/workspace/index.html . Go server optional; no API calls. Existing production entry remains app/index.html; Vite config selects only that entry, publicDir false, preview additionally guarded by import.meta.env.DEV. Do not expose development server publicly. No real account, credentials or storage; use only synthetic data. Hash identifies per-tab context; in-memory state resets on refresh, no cross-tab persistence or synchronization. Prototype is deliberately not an authorization mechanism. Teacher preview is a simulation, not identity switching. No new dependencies.

| Scenario | Requirement | Manual acceptance (NOT RUN) |
|---|---|---|
| Open personal resource and edit note | DR-04.2 | note visible only in personal context |
| Share reference to Study Partner | DR-06.1 | destination shows resource, not note; membership unchanged |
| Revoke reference and return to partner | DR-06.1 | no accessible resource |
| Class private draft; preview teacher | DR-10.3 | no draft; no submission initially |
| Submit, then edit draft and preview teacher | DR-07.2 | submitted text unchanged until explicit re-submit |
| Open two tabs with different hash routes | DR-04.2 | navigation in one does not change other's URL; no synced state claimed |
| Build production | DR-09.3 | existing dist artifact contract and no workspace prototype entry |

Source organization: dev/workspace/main.tsx owns research-local state and view composition; WorkspacePreview.module.css uses existing tokens; Button reused from src; separate HTML entry mirrors dev/components. No production router/Redux/API modification. New UI copy is English-only research fixture, not production localization; EN/VI required for promotion. Before promotion: user observation, requirement acceptance, real server authorization and contracts, accessibility/keyboard/mobile review, i18n, dependency and build checks, real persistence/concurrency tests. Do not migrate simulated authority checks into real authorization.

Future iterations: one research decision -> scenario IDs -> Figma frame/state -> runnable interaction -> manual evidence -> requirement revision. Extend this preview rather than create one app per research chapter. Keep research and runtime acceptance separate. No live browser, npm build/typecheck or user study executed in this session.
