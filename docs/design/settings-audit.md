# C0.2 / C09.14-A — Settings & Team design/source gap audit
2026-12-09 · inspected 2e69838279f43b17b2c74f594473679b6158e708. Static source review + existing C09 Extended documentation; no application change, no fresh browser test. This is the first bounded continuation of C0; it is not C09.14 implementation acceptance.

## Findings and design decisions
| ID | Existing source evidence | Design target / gap |
|---|---|---|
| ST-D01 | SettingsLayout.jsx owns route identity, separate account and scope menus, catalog refresh on scope menu open, outside dismissal/Escape, settings search | Preserve one SettingsLayout and scoped navigation; improve alignment, iconography, menu preview, focus and responsive after rendered review. Don't replace with the mockup global shell or create a separate Team admin app. |
| ST-D02 | CreateTeam.jsx: name, LogoPicker (logoColor), readonly assigned URL, Zod, localized errors; TeamPage.jsx create -> teamProfile | C09 HTML local Team + first Workspace differs. Design actual Team identity preview, name field, color palette, read-only URL explanation, primary Create and secondary Cancel; show pending and error. After success Team Profile offers existing TeamWorkspaces route. No new required description/initial workspace fields. |
| ST-D03 | TeamWorkspaces.jsx: scoped workspace list; owner-only creation with name; TeamPage createWorkspace navigates to teamWorkspaceDetail | Separate creation interaction; clear Team owner context, useful empty state, explicit permissions; no duplicate create in Team creation. |
| ST-D04 | TeamMembers.jsx: owner invite registered identifier (username/email), role member/admin, actual pending invites, role change/remove/transfer, owner excluded from removal, reauth for transfer | Design grouped members and invitations, member row, explicit role, contextual actions, no draft = sent claim, show safe consequences and confirmation. Preserve actual role gates and server contracts. |
| ST-D05 | Notifications.jsx: server preference catalog, email/inApp columns, grouped topics, deliveryAvailable, refresh, confirmed single preference update, reconciliation on unknown outcome | Use compact grouped table, checkbox, loading/saving/delivery status, no bulk Save or fake notification inbox. A disabled delivery channel must not imply preferences are not saved. Read actual channel semantics before visual disable. |
| ST-D06 | ActiveSessions.jsx: current sorted first, browser/OS parsed from user agent, last seen, revoke one other / revoke all OTHER sessions, stale snapshot confirmation | Label “Revoke all other sessions” accurately, current not included. Do not relabel to “Revoke all” or change logout semantics in design work. Show available metadata only; never invent geolocation/device trust. |
| ST-D07 | WorkspaceSettings.jsx: Personal or Team via route; validate kind/owner, read metadata; snapshot-bound rename draft, sensitive password and confirmed deletion for personal owner | Distinguish general/access, owner/read-only, sensitive action; preserve draft and snapshot safety, no working grant in settings, no Team deletion affordance inferred from Personal. |
| ST-D08 | private.routes.ts includes Profile, AccountSettings, change email/password, Google connection, DeleteAccount, TeamAccess and LeaveTeam | Inventory present; detailed behavior not fully reviewed here. Next audit before changing. Existing auth and security policy excluded. |

## Create Team visual reference contract
Use existing SettingsLayout, not a fullscreen wizard. Title “Set up your team” (localized existing key), breadcrumb Teams / Create team. Layout a compact identity row: team name field + existing LogoPicker, visual preview derived from name/color, assigned URL readonly below, explanation. 32px default controls; keep existing theme and small UI typography, clear whitespace. Brand logo belongs to Header, TeamAvatar belongs to Team identity, no mascot as arbitrary team logo. Optional editorial art only outside form, only from verified Figma, not required. Do not add a template or category without domain value. Error attaches to field, validation per existing schema; pending prevents duplicates; cancel returns existing team list; success only confirmed by server; unknown outcome reconcile. Next action on Team Profile links to Team Workspaces. No API/schema change.

## State matrix for implementation
| Scenario | Expected evidence |
|---|---|
| Empty/invalid name | Existing localized validation; no request |
| Change LogoPicker | Preview updates, no request |
| Submit pending | Disabled submit/duplicate guard; form value retained |
| Confirmed create | TeamProfile of returned ID, catalog invalidated |
| Unknown outcome | Actual read/reconciliation, no automatic duplicate create |
| Create team workspace | Correct Team ID, owner permission, separate operation |
| Invite | Identifier and role, response confirms pending invite, not member |
| Transfer ownership | Explicit confirmation/reauth, correct fresh snapshot |
| Notification preference | Actual confirmed value, reconcile unknown outcome, show availability truthfully |
| Revoke all other sessions | Current preserved by existing behavior; label and confirmation match |
| Direct workspace settings URL | Owner/team validated, forbidden state, no working grant |
| Account/route change mid-operation | Old response cannot mutate current scope |

## Next
C09.14-B: create actual standalone HTML Settings / CreateTeam / TeamWorkspaces / Members / Notifications / Sessions design reference with existing source field/action constraints, compare real rendered source, and record screenshots. No production implementation accepted. Figma export remains blocked from prior attempt; master art optional in this scope, no replacement.
