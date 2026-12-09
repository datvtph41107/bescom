# Experience architecture and screen contracts (C03–C07, C09)

## Domain
Personal Workspace exclusive to user. Team owns Team Workspace; membership/invitation at Team, no workspace_members. Do not assume number of workspaces per Team fixed; follow domain and live contract. Resource reusable content; Kit capability; Package composed experience; workspace working context and learning records independent. Resource share/attach does not share notes, attempts, history or drafts. Separate public/private audience, ownership, access and actual contribution. English first; no hardcoded English-only database assumption.

## Four spaces
Discovery (Home/Library): editorial hierarchy, curated content, recent actual work, one meaningful visual. Workbench (Reader/Editor): canvas, scoped tools, tabs and inspector. Focus (practice/listening/speaking): one activity, optional panels hidden, exit restores previous layout. Management (settings, data lists): dense readable rows, form, search/filter, permissions. Global Header Home / direct Workspace switcher / Library, account and New when real capability. Sidebar scoped to current environment, no repeated global routes. Tabs represent opened objects, not route list. Status area optional, no fake empty footer. Desktop source baseline from Product UI V2: 44px header, 240px sidebar (208–320 resize), 310px inspector, 26px status; prototype differs 48/224/300. Treat source as starting point, choose geometry by rendered review. Tablet overlays, mobile single canvas with context drawer, keyboard and touch. Focus/resize does not remount working object, lose draft or fetch data.

## Page and action inventory
| Page / entry | Intent and visual target | Source/implementation boundary |
|---|---|---|
| Home | Actual recent work, editorial greeting, start/resume, personal/team entries, one art focus | Home.jsx; no fictitious learning progress |
| Workspace directory / personal / team | Search, filter, sort, grid/list; explicit owner and working entry | Directory.jsx; catalog authoritative |
| Library Discover / Resources / Kits / Packages | Different resource thumbnail, tool icon, editorial package cover; inspect, attach explicitly | Library.jsx, PersonalResources.jsx; actual personal resources only, no fabricated package install |
| Workbench Personal | Resource tree, working tabs, document, exact passage, notes inspector | ReaderWorkspace.jsx; source exists, runtime unverified |
| Workbench Team | Common shell, context, role and grant status | Workbench.jsx; team learning unavailable until actual contract |
| Create Personal Workspace | Name, purpose, optional identity preview, clear destination | inspect actual catalog/create handler before UI |
| Create Team | Team name, logo picker, URL preview, validation, next step | CreateTeam.jsx / TeamPage.jsx; actual create -> TeamProfile, NOT atomic initial workspace as mockup |
| Team Workspaces | List/create scoped workspaces; clear team identity | TeamWorkspaces.jsx; separate operation |
| Team Profile | Name, identity, description if contract supports, rename | TeamProfile.jsx |
| Team Members | Members and invitations separate, status, invite, revoke/role only if authorized | TeamMembers.jsx; invitation is not membership |
| Team Access / Leave Team | Scope, consequences, reauthentication if required | TeamAccess.jsx, LeaveTeam.jsx |
| Personal / Team Workspace Settings / Access | One SettingsLayout, route-owned scope, explicit owner, no working grant just for settings | WorkspaceSettings.jsx; preserve current contracts |
| Account / Profile | Personal identity, existing edit forms | AccountSettings.jsx, Profile.jsx |
| Notifications | Existing preferences, truthful delivery status; center only if available | Notifications.jsx; don't invent inbox |
| Active Sessions | Current/device identity, revoke/revoke all with truthful result, session invalidation | ActiveSessions.jsx; existing security contract |
| Change email/password, Google connect/disconnect, Delete account | Accurate consequences, existing reauth, errors, confirmation | existing security/account views |
| Sign-in/up, Continue, OTP/recovery, onboarding | Existing layout, navigation and auth policy unchanged | AuthLayout and auth views excluded from redesign |
| Design Library | Developer review of actual reference crops/master registry | HTML tool only, not learner production navigation |

## Learning studios (proposed unless confirmed source)
| Experience | Content and interaction | Meaningful evidence |
|---|---|---|
| Reading | Publication typography, exact selection, quick lookup, optional capture, source-aware notes | passage, resource/version, reading position |
| Vocabulary | Word/phrase, meaning, examples, source, sort/filter, selection, review | explicit saved entries; no proficiency claim |
| Flashcard | Recall before reveal, optional self-rating, skip/exit | attempt and rating, not mastery |
| Grammar | Sentence structure, examples, explain errors, optional exercise | response with explanation |
| Listening | Real audio, transcript, seek, repeat, speed when supported | played segment and optional response; TTS labeled |
| Writing | Draft, revision, word count, optional context, explicit feedback | authored text and version; no automatic scoring |
| Speaking | Prompt, private recording only with consent, playback, explicit submission | recording and feedback if supported |
| Practice / Assessment | Author-defined question, response, hint/retry, result and explanation | actual scored attempt; distinguish self-check vs formal assessment |
| Authoring | Question type visual preview, editable draft, learner preview, publish permission | version and audience |
| Learning journal | Real saved objects, completed tasks, review attempts; source links | no XP/streak pressure or inferred CEFR |
| Team / Class / Community | Shared goal, resource and contribution, explicit submission/review | attribution and rights; no forced ranking |

Continuity: read -> understand -> optional capture -> recall -> apply -> reflect. Not compulsory; each operation is independently useful. User can keep reading without saving. Team is governance boundary, Class and Community are purpose/experience not automatic new database membership types. Private drafts stay private until explicit authorized share. No live presence or collaborative editor claimed.

## State and UX scenarios
First visit, empty, loading, ready, editing, unsaved, saving, saved, error, offline, unauthorized, expired grant, conflict, completed. Provide exact copy/action for each relevant state. Restore authorized scope after refresh only if safe, never stale cross-account content. Preserve work when toggling panels; on route exit protect unsaved drafts. Unknown outcome refresh before retry. Sharing preview shows selected resource, destination, audience and what remains private. Create Team failure must not report workspace created; if multi-step operation is approved later, support retry of missing step without duplicate Team.

## C09 HTML boundary
The Extended HTML has local creation, invitations drafts, grammar examples, TTS, writing notes, speaking prompts, assessment examples and design library. These are interaction references, not API coverage. Use visual snapshots from the provided archive and compare against real source. Any unsupported capability remains clearly unavailable in production.
