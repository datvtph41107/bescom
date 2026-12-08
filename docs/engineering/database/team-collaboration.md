# Team collaboration and workspace scope — RDB.03.05-B
2026-12-08. Evidence base: 76329a79f5b1937214d426b0e96bec621e32b666. User direction supersedes the shared User-owned workspace and independent workspace membership assumptions in BC-D30. Source is unchanged in this checkpoint.

## Canonical business requirements (user direction)
- TW-01: Personal Workspace is exclusively for its owning User. No participant invitation or workspace membership.
- TW-02: Collaboration between two or more people requires a Team. User creates Team, invites another User, and works in the Team's Workspace.
- TW-03: Team is the canonical membership and invitation boundary. Team Workspace access derives from current Team authority; no separate workspace member or invitation relation.
- TW-04: Personal and Team Workspace have distinct ownership, access and data contexts. Sharing a resource does not convert a personal workspace or grant access to it.
- TW-05: Actual activity remains attributable to the acting User and Workspace; no automatic mixing of personal and collective records.
## Proposed, not yet accepted
One Team Workspace per Team for the initial slice, created atomically with Team. Multiple personal workspaces retained. Physical storage may retain workspaces with strict owner XOR and kind consistency, plus unique non-null owner_team_id if cardinality approved. Team owner remains on teams; team_members contains non-owner participants. Initial roles admin/member require operation-level authorization review. Do not introduce resource-level ACL or workspace membership by implication.
## Source discrepancy and implementation queue
1. Inspect all SQL, Go, UI and tests referencing workspace_members, workspace_invitations, workspace_session_grants, legacy kind=team, transfer, leave, account closure/export. Current workspaceService still maps team creation to /me/workspaces.
2. Design team_invitations (team, inviter, recipient identity, status/expiry, timestamps, constraints); acceptance bound to authenticated intended recipient; transaction locks Team, validates pending invitation, inserts membership once and consumes invitation.
3. Replace workspace member/invite queries and endpoints with team equivalents; derive workspace read/write access from owner or current team membership. Review grants separately: session reauthentication is not membership; preserve security semantics until replacement is verified.
4. Team creation + workspace insertion atomic if single-workspace candidate approved. Personal create rejects team/shared intent. Team removal/leave revokes derived access, including already issued session grants; revalidate on each protected request.
5. Update account deletion/export, team deletion/transfer, role changes, FE services/schema/cache/routes/views and tests coherently. No partial migration-only change.
6. Fresh baseline change requires explicit retained-data disposition; never reset or relabel a database. Regenerate SQLC; build and exercise disposable migration up/down/up, auth and collaboration regressions.
## Acceptance
Owner alone can access personal workspace; second user denied even with guessed ID. Two users collaborate only after team invitation acceptance. Wrong recipient, expired/replayed invite rejected or safely idempotent. Removed member cannot access team workspace even with prior grant. Non-owner cannot escalate roles. Team creation rollback leaves no orphan workspace. Personal and team data remain separated. No workspace membership/invitation references remain in active runtime when migration completed. Verify concurrency (invite acceptance vs removal, owner transfer vs deletion) with actual tests.
## Status
USER-DIRECTION recorded; cardinality and physical design PROPOSED. Existing v21 source still implements legacy behavior; no schema/API/FE edits, SQLC, build, database or runtime verification in this checkpoint.
