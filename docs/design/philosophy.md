# Design philosophy — Intent, art and learning

## Purpose
BESCOM is an environment for working with language and knowledge, English first and multilingual later. It supports individual learning, authoring and collaboration without requiring one fixed curriculum, dashboard or session duration. A person may learn for five minutes, read for an hour, build their own resource or teach someone. Do not treat Individual/Creator/Collaborator as fixed roles or account types.

## Design lineage
| Reference | Adopt | Do not copy blindly |
|---|---|---|
| Figma | Spatial precision, canvas, context panels, direct object interaction | Complex editor chrome where not needed |
| Notion | Content-first typography, organic grouping, whitespace | Generic page database everywhere |
| Postman | Operational clarity, compact tools, account and workspace separation | Developer terminology for learners |
| [usrnk1](https://dribbble.com/usrnk1) | Component anatomy, variants, micro-interactions, table states, visual previews, sidebar and overlay composition | Pixel imitation detached from domain |
| GrowMe | Editorial discovery and purposeful learning content | Fixed microlearning path for all users |
| BESCOM | Original four parrots, Mono/Line, editorial illustration, linguistic interactions, knowledge continuity | Gamification pressure or decorative density |

Reference links for review: [App Shell](https://dribbble.com/shots/25039419-App-Shell-Interactions-Sidebar-Top-Nav), [Sidebar](https://dribbble.com/shots/18173265-Sidebar-navigation-components), [Layout preview](https://dribbble.com/shots/21724060-Layout-Type-Control-Popover-Table-Grid-List), [Device table](https://dribbble.com/shots/25628491-Device-Table-Actions-Popover), [Evidence dialog](https://dribbble.com/shots/25697124-Request-Changes-Dialog-with-Evidence-List), [Drawer](https://dribbble.com/shots/25294633-Overlay-Drawer-Assets-Table). These are prior design references, not newly verified or pixel measurements. Do not import third-party artwork without rights.

## P01–07
P01 Intent first: actor, task, context and meaningful outcome before layout. P02 Content first: prioritize the actual text, audio, draft or task. P03 Less visual noise: no repeated nav, competing cards or unnecessary panels. P04 Detail matters: precise geometry, alignment, typography, hover, focus, selection, errors and keyboard. P05 Art with meaning: illustration conveys an idea; not every icon or card needs a mascot. P06 Motion with purpose: clarity, continuity, optional character life. P07 Design follows reality: never invent a working capability or successful server outcome.

## Human perception and psychology (C04)
Visual perception: proximity, similarity, contrast, alignment, whitespace, hierarchy. Make primary action discoverable without demanding every decision upfront. Progressive disclosure: quick definition -> linguistic detail -> optional capture -> optional practice; no forced sequence.
Autonomy: user selects goals, pace, space, methods; focus and overlays under control. Competence: informative feedback, explain errors, allow retry, actual learning evidence. Relatedness: shared goals, safe contributions, attribution, clear audience. These are design hypotheses inspired by self-determination theory (Ryan/Deci), cognitive load/multimedia learning (Sweller/Mayer), usability heuristics (Nielsen), feedback (Hattie/Timperley) and retrieval practice literature. Do not claim measured learning benefit or mood detection. Fresh research review required for empirical claims.
Emotion follows usefulness: curiosity in discovery; clarity in navigation; calm in deep work; confidence through recoverable errors; belonging through explicit collaboration; satisfaction through real accomplishment. No shame, streak coercion, pressure, fake scarcity or proficiency inferred from activity counts. Never infer mood from idle time. Personal notes, attempts and audio are not automatically shared.

## Design process
Actor + intent + observed problem -> alternative (including keep existing) -> object and authority -> composition -> component states -> interactive HTML/Figma -> actual source mapping -> tests -> review. Show evidence: before/after, viewport, task, exact source revision, failure paths, actual data contracts. Preserve existing auth, don't alter shared tokens implicitly. Build the smallest useful interaction, not abstractions for hypothetical features.
## Microcopy
Natural concise EN/VI, specific instructions, accurate errors. Examples: “Welcome back. Pick up where you left off.”; “Couldn't save your changes. Try again.” only when retry is safe; “We couldn't confirm whether your changes were saved.” for unknown outcome. “Make words your own.” for empty vocabulary; explain why an answer is incorrect rather than judging the learner. Destructive actions, session and sharing messages remain explicit and unambiguous.
