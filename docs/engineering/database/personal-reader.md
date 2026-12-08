# W01 — Personal Reader vertical slice
Source base db0b0874661fb36ddd82a0373af65590806118c4. User asked to move beyond Workspace Overview into real working interactions. Implements a bounded first candidate based on R02.01, R02.03, R02.05, R02.10, R02.15/C01, C07, C08 and Workspace & Application Ecosystem, not approval of all R02/R03 requirements.

## Scope
User supplies short text they own or are authorized to store (no fetch, third-party content, public publication or dictionary ingestion). Source immutable revision 1; resource independent of workspace; explicit reuse into another personal workspace by reference. Basic reader and annotation are built-in capabilities, no mandatory kit install. Resource note can be general or anchored to a unique exact quote. No automatic mastery, progress, translation, AI or telemetry. Team content denied until audience/authorship/exit/retention contracts reviewed, BC-D31 unchanged.

## Schema and lifecycle
Forward migration 24 resources, 25 workspace_resources, 26 workspace_notes. Resource owner user; binding association; notes separate by workspace/resource and acting user. Each protected operation checks current session + workspaceAccess in same transaction and independently filters owner. Existing sessionTx serializes operations by account email and locks browser context; workspace locks serialize binding/note operations. SQLC generates types at make server/build. No reset of existing database. Fixed initial caps: 100 resources per user, 100 notes per binding, 6000/2000/1000 UTF-8 bytes respectively for text/note/quote, 16 KiB HTTP JSON cap inherited. These are product limits of the first small-text slice, not performance measurements.
- Attach is idempotent reference, not copy; original unchanged, target notes empty unless previously authored there.
- Detach fails if notes remain; source stays in own library. Note deletion explicit. Resource deletion fails while any binding remains. Personal Workspace deletion fails while bound materials remain. Account deletion intentionally removes user's personal data via FK cascades, consistent with explicit password/email confirmation. No team data in these tables via supported endpoints.
- Existing IAM export is limited; user can read original text and notes in product. Full personal-data export, rights/retention and backup erasure review remain open. Do not claim privacy/legal acceptance.
- No resource editing/version lifecycle yet. No arbitrary HTML rendering; plain text only. Quote uniqueness checked server-side; ambiguous occurrence denied, general note allowed.

## API
GET /me/resources; GET/DELETE /me/resources/{resourceId}; GET/POST /me/workspaces/{id}/resources; GET/PUT/DELETE /me/workspaces/{id}/resources/{resourceId}; POST /me/workspaces/{id}/resources/{resourceId}/notes; DELETE /me/workspaces/{id}/resources/{resourceId}/notes/{noteId}.
All IDs strings on wire, responses decoded, no automatic mutation replay on unknown outcome. Auth, team grants and settings transport unchanged.

## Acceptance gates (NOT RUN)
1. Migrate v23 to v26 on disposable DB; SQLC generate, Go build, frontend typecheck/build.
2. Personal owner creates resource+binding atomically, opens and saves note, reloads and sees actual content. Another personal workspace explicitly attaches same resource ID; notes do not travel.
3. Outsider, guessed ID, cross-workspace note deletion, Team workspace request denied. Session invalidated and late reads discarded.
4. Repeated attach idempotent; quote ambiguous rejected; limits checked; detach with notes denied; note deletion then detach retains source. Unbound resource delete; workspace delete blocked if nonempty. Account deletion cleanup tested.
5. Lost mutation response: read reconciliation, no retry by system; retain draft unless confirmed. Keyboard/dialog/resize and layout check at 1440/1280/mobile. Verify current auth and team regression.
6. Extend only after evidence: source versioning, language context periods, resource authorization beyond owner, package/kit bindings, real team work, individual versus shared activity and progress. No new generic engine/table per screen.

## Reader UI
ApplicationLayout retains the actual left and right panel visibility, size and focus controls. React Router outlet composition forwards slot elements only (not business state); ReaderWorkspace renders the resource tree and note inspector through those slots. Document tabs and drafts are scoped to the exact visit and resource. Selecting a unique passage prepares an anchored note; save explicitly persists it. The source is plain text. Navigation away can discard unsaved drafts; browser reload warns, closing a dirty tab asks confirmation. No automatic saving or false completion. Library links must explicitly select a personal workspace. Team reader remains gated. Current source is not browser/build verified.

## Library and Kit boundary
Library / Resources lists the actual owned resources, with search, grid/list, preview and an explicit personal workspace picker. Attach is reference reuse and does not copy notes. Library / Kits exposes the one working built-in Reader & Annotation capability; no install, version-composition engine or invented package records. Library / Packages remains an explicit unavailable state. The application shell remains the approved V2 design; no theme token changes.
