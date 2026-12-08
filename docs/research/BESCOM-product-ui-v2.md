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
