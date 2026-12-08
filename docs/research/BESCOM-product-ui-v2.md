# Product UI V2 — accepted direction

Baseline: dev ab40d648162df93a80436ece653aa8a2befd77f0. Existing AuthLayout, ProductShowcase, Settings, semantic light/dark colors and UI primitives retained. Figma file browser / Library, Postman workbench and independent panels, Notion content tree and typography, Oneleet / usrnk1 detail/table states. References: https://dribbble.com/usrnk1 ; https://help.figma.com/hc/en-us/articles/14381406380183-Guide-to-the-file-browser ; https://learning.postman.com/docs/getting-started/basics/navigating-postman/ ; https://www.notion.com/help/navigate-with-the-sidebar .

## First implementation
- Real catalog from useWorkspaceList, no duplicate Redux cache.
- Distinct Home, Personal, Team, Workspace directory, Workspace overview, Library routes; existing settings URLs kept.
- Header 44px, panels 240/310px, status strip 26px, independent collapse/resize/focus. Theme tokens remain unchanged.
- Workspace working access is checked server-side. Team grant issuance is explicit and no automatic retry of writes.
- Library is a capability boundary, not mock content. Separate Discover/Resources/Kits/Packages routes display unavailable state until real contracts exist.

## Outstanding acceptance gates
- Build, lint, route/session/onboarding regression, live API and visual verification at 1440x900, 1280x720 and mobile.
- Compare against approved HTML V2: recent content, editorial feature, contextual menus, full library search/filter/sort/preview, active document tabs, notes, vocabulary, progress and collaboration. Implement only after real contracts and permission model are validated; no invented data.
- Audit login/onboarding completion routes, email templates, notification preferences/center, keyboard and screen reader paths, theme and locale.
- Verify existing settings screens are unchanged except navigation to application Home. Do not introduce workspace_members.

## D06/D05 checkpoint — Home and directory depth
- Home now follows the approved two-zone layout with editorial artwork, quick actions, actual recent workspaces, invitations and a context rail. Library cards link to category routes; not live learning content.
- Recent and favorite IDs live in a dedicated Redux presentation slice, cleared on session selection/restore changes; deliberately not synchronized or persisted. Render only intersection with the authoritative workspace catalog; only successful working reads record visits.
- Directory has name/owner/favorite filtering, sort, list/grid, per-row actions and a native detail dialog. Existing settings remain mutation owners.
- Header has New, a contextual sidebar picker and local toolbar with focus/inspector controls. No theme token changes.
- Still required: live content contracts and migrations, rich resource thumbnails and details, working document tabs, reading/notes, durable favorites/recents if approved, notification/email audit, full typecheck/build/runtime visual verification.

- Workbench overview now separates local tab strip, metadata, server-confirmed working access and next steps. Access deadline is re-evaluated on focus/visibility and timer expiry. No fake document tabs.
- Library Discover presents navigable category artwork; each category has a distinct heading and explicit unavailable state. Artwork is category illustration, not a catalog record.

## W01 — first actual working environment
See [personal reader vertical slice](../engineering/database/personal-reader.md). Resource identity and workspace binding are independent; note is authored within a binding. No mandatory installation for basic reader. Team content and package composition remain separate gates; no workspace membership reintroduced.

- W01 source implementation: personal text reader, resource tree, multi-document tab strip, exact passage capture, separate persistent notes inspector, create/reuse/detach, private Library list and preview with explicit destination, built-in reader capability. No cross-team copying, fake activity or package installation. Requires v26 schema and generated SQLC; runtime acceptance not run.

## V3.04 — Contextual sidebar
- Extracted Sidebar, ContextSwitcher and NavigationSection from ApplicationLayout. Global Home/Workspaces/Library remain header destinations; Library sidebar contains category navigation, owner sidebar only lists current owner's workspaces, and Workbench sidebar uses current workspace identity and its real content slot.
- Context selection navigates to the existing Personal/Team home routes. Floating native popover with viewport bounds, Escape/light dismiss, no layout shift. Favorites use existing session-only IDs intersected with scoped catalog; no duplicate pinned rows. Team creation entry goes to existing team management view, only owner/admin shown. No new permissions or API.
- Reader section supports collapse, scoped search, create text, attach and dirty indicators. Section collapse and shell hide preserve mounted Reader state; no new fake Kits or Collections. Width remains 240px, 208–320px range, existing tokens (body 12px) retained. No persistent layout preferences or new compact rail.
- Acceptance pending: browser runtime, native popover focus/dismiss, mobile overlay, resize/scroll, verified team role routes, draft continuity and compile/build. Route changes can still discard unsaved drafts as previously documented.
