# Visual foundation & component craftsmanship (C02, C06)

## Foundation
Source at inspected dev: app/src/styles/themes/light.css and tokens.css. Live source: surface #FFFFFF, subtle #F9F9F9, text #212121, muted #6B6B6B, border #EDEDED, brand #FF6C37, hover #FF8559, soft #FFF4ED, focus/link #0265D2, control border #A6A6A6. Auth gradient #F9F9F9 -> #FCF3E0 -> #FAE8BF unchanged. Existing dark theme retained, audit independently. UI body 12px, small 11px, control 32px, radius 4px controls/5px generic, spacing 4/8/12/16/20/24. Inter/system fallback. Prototype uses 13px, #D5D5D5 stroke and dark text on orange; proposed accessible application-only variation, not a global token change. Existing auth on-primary white is not to be modified in this scope. Verify contrast, readable size, focus and high zoom in actual themes. Proposed reading typography 17–19px, line height 1.6–1.8, measure by readability; Georgia editorial optional, not UI font replacement.
Use one semantic token owner, no local repeated hex codes unless artwork or intentional exceptions. Distinguish border, control boundary, focus, active, warning, success, danger. Do not convey state with color alone. Artwork palette separate from theme.

## Geometry and anatomy
Desktop chrome compact, not tiny hit targets: 16px icon, 28–32px navigation item, 32px control, 36–44px row, 4–6px radius, 6–8px overlays. 24–32px section gap, 8px icon-label spacing. Proposed target minimum 24x24 CSS px (WCAG 2.2 AA exceptions exist), larger on touch. Typography and truncation preserve full accessible names. Labels and metadata aligned. Reserve space for contextual actions: no reflow on hover. Distinguish hover, pressed, focus-visible, selected, current route and disabled; not synonyms. Disabled explains reason when needed.

## Component contract
| Family | Anatomy, behavior and acceptance |
|---|---|
| Button/IconButton | Label/icon, primary/neutral/secondary/ghost/danger; one principal action; pending prevents duplicate submit; accessible name and focus; no layout shift |
| Input/Textarea | Visible label, optional help, per-field validation, readonly/disabled distinct, preserve value on error; keyboard, IME and paste |
| Checkbox/Radio/Select | Actual selected state, mixed selection where needed, keyboard; never substitute icon-only ambiguous state |
| Sidebar/Navigation | Scoped group, item, optional icon/metadata/more; current route and selection distinct; collapse preserves content state |
| Workspace Switcher | Personal and Team groups, exact workspace identity, search if needed; account switch separate; no duplicate global nav |
| Tabs | Working object identity and dirty indicator, close and restore, no decorative fake tabs; preserve selected document |
| Tooltip | Brief supplementary label; no essential action hidden in tooltip |
| Menu/Popover | Anchor to trigger/object, viewport collision, Escape/light dismiss, keyboard and restore focus; use for short choices/quick word lookup |
| Inspector | Context for selected object, independent dock/close, optional resize; no forced route change |
| Drawer | Extended details, resource preview; preserve underlying context; modal vs nonmodal explicit |
| Dialog | Bounded task, clear consequences, focus containment for modal, Escape when safe, return focus; pending/unknown outcomes handled |
| Table/List/Grid | Choose by task; stable column geometry, group collapse, metadata, actions, sort; no forced cards |
| Search/Filter/Sort | Visible active constraints, clear/reset, result count; query cancellation; distinguish empty collection vs no matching results |
| Selection/Bulk actions | Stable IDs, mixed selection, count incl hidden items, explicit scope, capability/permission check; no silent destructive action |
| Functional preview | Miniature layout/interaction before choice: table/grid/list, question type, workspace configuration; not decoration or fake installed capability |
| Loading/Skeleton | Match real content geometry, only when waiting; no artificial delay, aria-busy, static reduced-motion alternative |
| Empty/Error/Offline | Explain condition and next safe action; preserve existing data/drafts; no fake retry of unknown writes |
| Toast/Save status | Pending -> confirmed/failed/unknown; announce meaningful outcome, no fabricated success, no noisy toast per keystroke |
| Language object | Word/phrase/sentence, meaning, source, pronunciation only if available, capture explicit; fast lookup then expanded detail |
| Learning object | Flashcard, prompt, options, transcript, feedback; current task primary, learner preview for authoring; real progress only |

Component states include default, hover, pressed, keyboard focus, selected, disabled, pending, ready, error, empty, forbidden, offline, unsaved, saving, saved, conflict and completed as applicable. Do not add irrelevant variants. Visual states plus keyboard, screen reader, touch, zoom and contrast review. See https://www.w3.org/TR/WCAG22/ and https://www.w3.org/WAI/ARIA/apg/ as normative/implementation references to verify during integration.

## Figma deliverable
Add a component library without overwriting existing v1/v2/v3 artwork: Foundation, Controls, Navigation, Overlays, Data Display, Feedback, Workbench, Language and Learning, Interaction Studies, Product Compositions. Auto layout, named layers, meaningful variants, real states and editable text. Each component record: intent, anatomy, geometry, state matrix, triggers/keyboard, visual preview, source owner and acceptance. No new Figma edits claimed.
