# C0.3 — Visual quality correction (C09.14-B, partial)

2026-12-09. User feedback: previous mockups do not meet aesthetic direction. C09 Extended is a functional coverage reference only; visual approval withheld. Do not use its appearance as a production design target. Preserve existing source and Figma; no design approval inferred from code coverage or pass of interaction checks.

## Evidence inspected
- Actual prior HTML screenshots full-home.png and full-create-team.png: weak hierarchy, repeated horizontal cards and inconsistent emphasis between artwork and content; generic modal over Home, form contains extra description/initial workspace unlike CreateTeam source.
- usrnk1 original reference pages reopened: https://dribbble.com/shots/18173265-Sidebar-navigation-components ; https://dribbble.com/shots/25628491-Device-Table-Actions-Popover ; https://dribbble.com/shots/21724060-Layout-Type-Control-Popover-Table-Grid-List . Profile image previews for Device Table, Employee Profile and Requirements Details inspected: compact neutral surfaces, stable columns, contextual action menu adjacent to row, selected sidebar has clear edge/contrast. Transfer principles, not exact geometry or third-party assets.
- Source TeamAvatar.jsx inspected at c9dee8f863ee1e5b95571f66a95974ad02da6c2e: five color keys pink/orange/blue/purple/green, single initial, palette. Preserve those supported keys; preview geometry and colors proposals, not actual source token changes.
- Existing C0.2 audit remains authoritative on CreateTeam/TeamPage separate Workspace creation. No new fields or API for the mockup.

## Corrective method
1. Freeze low-quality mockup visual baseline; retain it only as an inventory of interactions.
2. Review one connected flow at high fidelity before scaling. Compare exact rendered screenshots side by side with reference, not prose or SVG wireframe.
3. Review composition first (reading order, content width, alignment, rhythm), then component geometry, then states and art placement. Do not add decoration to solve structural weakness.
4. Keep art meaningful and use exact approved Figma assets; until export, existing supplied logo and team-study crop are review-only. Do not invent or redraw parrots. Authentication unchanged. Minimal character motion.
5. Separate subjective user visual acceptance from runtime test results. Do not claim approved, high fidelity to usrnk1 or production-ready until actual review.

## C0.3 candidate reference
External standalone BESCOM-C0-Design-Review.html and source ZIP; not uploaded to repo. Local prototype for Teams directory, Create Team, Team Profile, Team Workspaces, Members and invitations. Scoped sidebar, actual single-letter avatar and 5 supported color keys, live identity preview, readonly URL placeholder, separate Team and Workspace creation, member table and contextual menu, native dialog, mobile single column. Proposal: 48px top bar, 224px rail, 13px type, 34px fields, 32px buttons, 5px radius; no changes to live tokens (44/240/12/32 baseline). Supplied brand-logo.webp and team-study.webp unchanged, reference crops, not verified Figma masters. No additional character motion.
Visual study intentionally limited to Team flow; Notifications, Active Sessions, other Settings, transfer ownership/reauth, real role gates, actual create/invite API not implemented. In-memory sample only, no persistence. Existing C09 Extended not overwritten.

## Evidence and limits
node --check app.js PASS; Chromium Playwright set_content of standalone HTML PASS: live identity preview and color, create team, separate workspace create, local invite, Escape closes member menu, mobile document width at 390px; no pageerror observed. file:// and custom HTTPS navigation blocked by environment, set_content used instead. Rendered desktop 1440x900 screenshots reviewed, mobile screenshot captured. No full accessibility, API, auth, source runtime, production security, Figma edits/exports or empirical user testing. New reference remains pending user visual review. Browser interaction checks do not prove art quality.

## Next gate
C0.4 / C09.14-B continuation: review actual candidate with user; refine if rejected, then extend same visual language to Notifications, Sessions and other settings, compare against actual source. Do not expand all pages or commit production UI based on unapproved design. Figma master export still pending. C09.15–17 and C10 remain open. 
