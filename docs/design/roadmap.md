# C0 continuation, milestones and acceptance

C0 = consolidation of the C-series (not a reset or new character redesign). Keep already used C00–C11 IDs and historical C09.01–17 subtask labels. Do not mark research/HTML as production. Current authorized scope: design documentation consolidation. This C0.1 checkpoint prepares subsequent implementation.

| ID | Scope | Current evidence / next gate |
|---|---|---|
| C00 | Canonical asset registry | Partial v1/v3 metadata, v2 incomplete; export blocked |
| C01 | Character standard | Preserve exact Figma characters; measured master/model sheet unverified |
| C02 | Mono/Line and functional illustration | Design specification, reference crops |
| C03 | Editorial and conceptual composition | Design specification and HTML examples |
| C04 | Psychology and contextual learning | Design hypotheses, no user study |
| C05 | Personal/social/creator experience | Design specification, local prototype, actual rights pending |
| C06 | Component craftsmanship | UI studies; Figma editable library and full state review pending |
| C07 | Application composition | HTML and existing partial source; compare rendered real UI |
| C08 | Essential motion | Minimal functional CSS reference; character motion not implemented |
| C09 | Language-native applications | Extended HTML local prototype; not full actual product |
| C10 | Product integration | Source mapping documented; implement in bounded slices |
| C11 | Experience acceptance | NOT_RUN on product |

Historical C09.01 interactive baseline; .02 Home/Library; .03 Reader/Word/Phrase; .04 Vocabulary/Flashcard; .05 Grammar; .06 Listening; .07 Writing; .08 Speaking; .09 Assessment; .10 Component Lab; .11 Figma art. Extended HTML contains samples of several; no full acceptance. Latest continuation labels: .12 complete export all Figma pages; .13 official logo/icons/characters; .14 settings/notifications/account/Team; .15 improve studios; .16 component lab; .17 review HTML/responsive. Retain labels even if a blocked task forces parallel work.

## Next bounded action
C09.12–13 BLOCKED until Figma master export access or owner-provided exact exports. Do not spend time generating substitute art. Advance C09.14 design/source gap audit: enumerate actual SettingsLayout routes, current account/profile/notifications/sessions/security/Team/workspace forms and permitted actions; preserve auth; compare Extended HTML, identify missing states and build one bounded visual reference for CreateTeam + existing logo picker, then Team Workspaces separately. Existing dev flow create Team -> Team Profile, not prototype atomic pair. No automatic backend change. C09.15–17 and C10 proceed after review, prioritizing existing working Personal Reader and actual capability. If owner requests direct source work, re-read actual HEAD and scope.

## Requirement families (historical IDs retained)
CA/CH/IL: canonical character, source integrity and art placement. ED: editorial/composition. PSY: hierarchy, autonomy, focus, feedback, privacy, no inferred mood. EX: individual/authoring/team, knowledge continuity, explicit audience. CC: component geometry, states, keyboard, selection, overlays, data, feedback, reuse. AP: stable header, direct switch, scoped sidebar, working tabs, canvas, panel/focus, responsive, no draft loss/network waste. MO: essential motion, reduced motion, no replacement character, no new runtime without need. DC-01: auth unchanged. Detailed contracts in linked chapters. Legacy M/R milestones remain separate; no renumbering.

## Acceptance matrix
| Gate | Evidence required |
|---|---|
| Identity | Compare approved Figma masters and logo at actual size; source manifest, no substitute |
| Visual | Actual 1440x900, 1280x720, mobile 390x844, keyboard/zoom; hierarchy and alignment, theme/locale |
| Component | default/hover/pressed/focus/selected/disabled/pending/error as relevant, keyboard/Escape, screen reader, contrast |
| Navigation | Direct workspace switch, no duplicate nav; correct route/team/account; panel change preserves object/scroll/draft |
| Network | DevTools trace, no layout-only requests, stale reads canceled, writes not duplicated |
| Data/security | actual authorization, Team ownership, explicit sharing, grants expiry, no cross-scope leaks, reconcile unknown mutation outcome |
| Learning | read/lookup/save/resume, authored practice/feedback, evidence not fake mastery; optional participation |
| Motion | reduced-motion, hidden tab pause, focus hides decoration, no blocked inputs, performance trace |
| Auth | before/after existing layouts and login/onboarding/session regression |
| Human | task-based observation, first action, predictability, recovery, continuation, perceived control; no claims from click count alone |

Proposed design review rubric: aesthetics 15, component 15, usability 15, learning 15, identity/art 10, motion 10, continuity 10, technical 10; candidate threshold 85/100 and every criterion >=4/5. Not measured, not user-approved numeric gate. Hard blockers: data loss, wrong permissions, auth regression, fabricated capabilities, inaccessible keyboard core action, unlicensed asset, unavoidable disruptive motion or unjustified performance regression.

## Evidence
Local C09 Extended archive prior report: node --check app.js; Chromium/Playwright representative team creation, local invitation, rename, second workspace, five studios, transcript toggle, draft retention, assessment, artwork and registry, desktop/mobile Home. Storage shim used; real browser persistence restart, full accessibility, real API, auth, performance, voice availability, collaboration NOT_RUN. This session re-read local docs and source files, no fresh browser execution or Figma export, no runtime code changes.
For each session record ID, intent, exclusions, inspected SHA, affected paths, design evidence, changed behavior, actual tests, blockers, next action. Keep root TODO/HANDOFF current. Do not claim a future commit SHA in its own content; verify actual remote HEAD after write.

## C0.2 checkpoint
[C09.14-A audit](settings-audit.md) complete as static review. Next C09.14-B HTML settings reference aligned with source fields/actions; actual rendered comparison and acceptance remain open.

## C0.3 — Visual quality gate
Previous C09 Extended appearance not approved by user. [Correction and evidence](visual-quality-review.md). Partial C09.14-B Team design candidate created as external HTML, visual approval pending. Next C0.4 review/refinement before expansion; do not advance C10 on aesthetic assumption.

## C0.4 checkpoint
[Editorial refinement](editorial-refinement.md): external Home/Library candidate, local interaction tests PASS, user visual approval OPEN. Next C0.5 Component Library study subject to visual review; C0.3 Team candidate and C09.14-B remain partial. Figma retry blocked. No production source change.

## C0.5 checkpoint
[Figma reference and behavioral frame builder](figma-behavioral-frames.md) prepared externally; actual Figma execution BLOCKED/NOT_RUN. Component library and visual approval OPEN; review actual frames before expansion.
