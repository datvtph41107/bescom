# RDB.03.05 — Team and Workspace foundation
Base 9b9284468287319e810311ba8dd800bf324b2f9c; 2026-12-08. User-authorized first source slice. NOT RUN runtime.

## Model and decisions
User authenticates, Team is a collective identity, Workspace is a working environment. Existing source conflated Team with kind=team Workspace and allowed only one personal Workspace; this slice separates canonical Team creation and removes personal limit. Team may own zero/many Workspaces. Exactly one owner per Workspace. Personal or shared access is distinct from ownership. Team membership does not grant Workspace access automatically. Team owner controls Team-owned workspace in this slice; no transfer of Team owner yet. Member/admin rows do not confer owner privileges. Explicit workspace roles remain editor/viewer. No changes to authentication lifetime or workspace grant semantics. Only User logs in. No global roles, generic subjects table, polymorphic unvalidated ID or duplicate Personal/Team schema.

### Fresh migration order
1–15 unchanged; 16 teams; 17 team_members; 18 workspaces; 19 workspace_members; 20 workspace_invitations; 21 workspace_session_grants. One CREATE/DROP pair per table. No ALTER history in current development baseline. Historical v19 and old v1–26 are incompatible. Use fresh empty DB only. Startup verifies version, canonical names and owner_team_id; direct CLI not guarded. No data reset authorized, no automatic conversion.

| Table | Column / constraint responsibility |
|---|---|
| teams | id identity, owner_user_id required FK to users; name 1–100, tagline 0–140, logo_color supported set; created_at; index owner_user_id for lookup/deletion guard |
| team_members | PK team_id/user_id, FK both, role admin/member, joined_at; reverse user index; owner lives in teams, not duplicated. No write endpoint yet. Future invite/transfer must lock Team and forbid duplicate owner member. |
| workspaces | existing attributes; owner_user_id nullable FK, owner_team_id nullable FK, CHECK num_nonnulls=1, kind personal/team compatibility; team owner requires kind=team. Index owner_user_id and owner_team_id; no cascade. |
| workspace_members, invitations, grants | retain existing declarations and lifecycle (add reverse user/workspace index to membership for listing), including malformed-fixture handling, pending complete integrity audit; no blanket FK additions in this slice |

## HTTP contract
Same authenticated transport and response conventions as existing account endpoints; all mutations scoped by active session, securityActor rate limit, sessionTx revalidation and transaction, not caller-provided actor ID. Team mutations reuse existing request transaction helper; create child locks owned Team row before insert. Numeric IDs returned as strings. Success 200 consistent with existing app; no automatic retry/idempotency promise.
| Method/path (relative to /api/v1) | Input | Output |
|---|---|---|
| POST /me/teams | {name, tagline?, logoColor?} | {status:team_created,id} |
| GET /me/teams | none | {teams:[{id,name,tagline,logoColor,ownerID,role}]} |
| GET /me/teams/{id} | none | {team:{...},workspaces:[accessible owned workspaces]} |
| POST /me/teams/{id}/workspaces | {name,logoColor?} | {status:workspace_created,id,ownerTeamID} |
| POST /me/teams/{id}/delete | {name,currentPassword} | {status:team_deleted}; only empty Team |
| POST /me/workspaces | {name,kind:personal or team,logoColor?} | {status:workspace_created,id}; personal no longer limited to one; team kind is legacy User-owned shared scope, not canonical Team creation |
| GET /me/workspaces | none | existing list/invitations + ownerTeamID nullable on workspace items |
| POST /me/workspaces/{id}/access | none | existing access grant result |
| GET /me/workspaces/{id} | none | existing detail, ownerID effective owner for compatibility; ownerTeamID nullable |

Bad ID/name/tagline/color -> 400. Invalid session -> 401. Non-owner creation/delete or inaccessible Team -> 404 without disclosing existence. Nonempty/name mismatch -> 409. Team deletion requires password, cannot cascade. Existing workspace access requires explicit membership/ownership and grant for shared kind. Legacy transfer and leave_and_delete cannot change/delete Team identity from child Workspace; ordinary empty workspace deletion available. Account deletion blocks owned Team and Team member references. Account export includes Teams and ownerTeamID. Team profile/edit/invite/leave/transfer endpoints and full canonical frontend integration are not implemented. Existing UI uses legacy team-as-workspace mapping, does not yet call new Team API; ownerTeamID decoded for transition. Multiple personal UI create form adjusted. Future rename of kind/access model requires full frontend and auth review. New Workspace may have duplicate name; no business uniqueness established. No new language/resource/kit/package DDL.

## Code trace
router.go -> team.go / workspace.go -> workspaceRequest / sessionTx -> db/query/teams.sql or workspaces.sql -> SQLC pgx -> migrations. Team owner ID resolved in workspace queries including membership, invitations, grants, export; legacy direct owner transfer scoped to owner_team_id IS NULL. Account deletion query guards both Team ownership and membership. Reuse established session, password and name validation. PostgreSQL [constraints](https://www.postgresql.org/docs/17/ddl-constraints.html) support FK and row CHECK; index rationale is not benchmark evidence. No new third-party dependencies.

## Acceptance / open
Contract fixture team_contract_test.go called from existing disposable gate verifies independent team, two personal workspaces, canonical team ownership, outsider creation/read denial, no team membership workspace inheritance, deletion guard and legacy transfer denial. Need execute on fresh disposable DB, verify FK/XOR denial (including rollback), HTTP tests for active/inactive session, owner vs outsider, two child workspaces, empty Team delete, account export/closure and existing invitation/grant regressions. Concurrency: Team lock serializes create/delete, session revalidation plus account deletion checks/FK; future membership mutation must preserve lock order. Validate actual generated types, compile and migration up/down/up. NOT RUN: sqlc, build, migrations, test, runtime, benchmarks. Environment Go 1.23.2, required project Go 1.27.1; no sqlc or PostgreSQL tools, public GitHub DNS failure in container; GitHub connector source edits only. Do not apply source to production or retained databases. Next: acceptance first, then Team membership and canonical UI. Resource/Kit/Package research [ecosystem](../../research/R02-data-resource/workspace-application-ecosystem.md).
