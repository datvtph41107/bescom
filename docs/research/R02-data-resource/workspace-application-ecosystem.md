# Workspace & application library — connected Resource / Kit / Package
Date 2026-12-08. Product direction and reference catalog, not a claim that all apps or DDL exist. Complements R02.01–15; does not close all R02.16 review items. See [claims](../claims.md) CL-22–26 and [team/workspace source slice](../../engineering/database/team-workspace-foundation.md).

## 1. Human intent and canonical responsibilities
A person signs in as User and works inside a Workspace. Team is a collective subject, not an authentication account, not a workspace type. Personal ownership and participation are separate. Workspace is a durable working environment, not merely a folder, team, tab, app, task or session. It has a purpose, selected capabilities, access and history; a person can have multiple workspaces, a Team can have zero or many. Shared access can be directly granted without a Team. A Team member is not automatically a Workspace member.

Resource is identified content/material or an authorized reference, including books, recordings, articles, docs, exercises and authored content. Preserve provenance, source rights, representation/version and contextual occurrences; sharing is not transfer or membership. Kit is a reusable work capability or method, potentially a substantial standalone module (reader, player, annotation, recorder, review, editor, exercise). Package is a reusable composition of capabilities and configuration for a coherent goal, potentially a complete application experience. An App/Module is how a user opens a capability or composition; it need not be a separately persisted entity. Workspace template is a reproducible initial configuration, not the workspace or its history. Library is a discovery surface for resources/capabilities/compositions/templates; do not confuse it with automatic access or a new generic database table. App catalog is not a content marketplace requirement.

```mermaid
flowchart TD
 U[User] -->|owns or participates| W[Workspace]
 T[Team] -->|owns zero or many| W
 U -->|collective participation| T
 L[Library] --> R[Resource]
 L --> K[Kit]
 L --> P[Package]
 P -->|composes| K
 W -->|selects and configures| K
 W -->|selects and configures| P
 W -->|authorized use| R
 K --> A[Application experience]
 P --> A
 A --> X[Actual activity in workspace]
 X --> E[Results and evidence]
 E --> G[Authorized individual or collective progress]
```

App UI is not the physical schema. Read/Listen/Write/Speak are capabilities across contexts, not fixed Workspace types. Same reader may support books, papers, docs, subtitles and graded lessons. Same review engine may serve multiple packages while data access, methods and history remain scoped. No forced tracking or proficiency from activity counts.

## 2. Workspace scenarios and app experiences
All examples below are proposed scenarios, not implemented features or claims of efficacy.
| Workspace purpose / actor | Resources | Kits and application capabilities | Package or initial composition |
|---|---|---|---|
| Daily English / beginner | graded text, audio, examples | vocabulary, grammar, pronunciation, spaced review | daily foundational practice |
| IELTS Preparation / candidate | permitted practice tasks, rubric, sample answers | timed tasks, essay revision, oral practice, error log | exam practice |
| Book & Knowledge / reader | books, summaries, audio, notes | library, smart reader, audio, highlights, review, plan | Book Studio / micro-learning |
| English for Developers / engineer | technical docs, API references, interview prompts | document reader, glossary, technical writer, interview practice | professional technical English |
| Media Immersion / learner | authorized video, podcast, subtitle | player, transcript, segment annotation, shadowing | media study |
| Business English / employee or team | email examples, meeting material, scenarios | writing, presentation, conversation, roleplay | professional communication |
| Research & Academic Writing / student | papers, citations, drafts | paper reader, references, annotations, revision | research and academic writing |
| English Classroom / instructor and learners | lesson content, assignments, submissions | lesson builder, task delivery, feedback, assessment | classroom composition |
| Language Exchange / peers | prompts, shared notes, recordings | conversation, peer review, correction | peer practice |

Personal/Team ownership is orthogonal to these purposes. A teacher can create a personal research workspace, a team can organize a book club, two friends can collaborate in a User-owned shared workspace. An app may be enabled in multiple environments without duplicating the definition; no automatic sharing of its records.

## 3. Reference app library (inspection 2026-12-08)
Provider documentation/listings observed, not source-code audits, independent efficacy evidence, interoperability promises or a license grant.
| Reference | Bounded observation and source | Bescom candidate |
|---|---|---|
| GrowMe | [Google Play developer description](https://play.google.com/store/apps/details?id=com.book.summaries.reading), What GrowMe offers: summaries, audio, saved highlights, recommendations, plans | Book Studio composition |
| Readwise Reader | [Adding content](https://docs.readwise.io/reader/docs/faqs/adding-new-content), Library vs Feed; saved articles, EPUB, RSS, highlighting | universal reader, collection and annotation |
| LingQ | [Import guide](https://www.lingq.com/blog/complete-guide-importing-lingq/), Step 2 and import tips: user content/links/media, interactive reader | language reader, provenance/context vocabulary |
| Language Reactor | [Website](https://www.languagereactor.com/) requires JavaScript; subtitle-study idea remains candidate, full features NOT VERIFIED in this inspection | video/subtitle study |
| ELSA | [Pronunciation FAQ](https://elsaspeak.com/en/faqs/how-does-elsas-pronunciation-feedback-work), provider claims feedback on sounds/stress/intonation | pronunciation lab, not validated score |
| YouGlish | [Search interface](https://youglish.com/), language/accent search controls; pronunciation example idea | contextual pronunciation |
| Cambridge Write & Improve | [Provider page](https://www.cambridgeenglish.org/vn/learning-english/write-and-improve/), writing feedback examples and learner testimonials | draft/revision feedback; testimonials not efficacy |
| Overleaf | [Features](https://www.overleaf.com/about/features-overview), editor modes, templates, sharing and collaboration | academic document editing |
| Anki | [Getting started manual](https://docs.ankiweb.net/manual/getting-started), notes/cards/decks/review terminology | review capability; scheduling choice separate |
| H5P | [Interactive Book](https://h5p.com/content-types/interactive-book), authoring pages and content blocks, interactive tasks; [content types](https://h5p.com/content-types) | composable interactive lesson, exercise builder |

Reference library is an engineering/design research artifact, not import of provider content, APIs, assets or proprietary implementation. Respect licensing, privacy and service access terms.

## 4. App experience / mockup specification
Workspace home: account and workspace selector, current purpose/language, resume action, enabled applications, authorized resource library, history (not forced analytics). App Library: search/filter by intent and capability, preview a Kit/Package, show inputs, permissions, data created and versions; explicitly add to the chosen workspace, not all workspaces. No installation execution of arbitrary untrusted code. Book Studio opens its own navigation (Today, Discover, My Library, Highlights, Reading Plans), book/audio controls and focused reader with contextual lookup. Podcast Studio uses transcripts and saved segments; Writing Studio uses drafts and feedback; classroom uses lessons and submissions. Return to workspace retains current context. For illustration only; no UI source or live catalog delivered by this document.

## 5. Connected data and acceptance
Example: save a word occurrence from a book with source version and segment; reuse it in authorized review; later speak/write using that word; record observed result and source. Same underlying word identity does not imply all notes or workspace activity are shared. Individual accumulation requires explicit provenance, eligibility and rights, not duplicate data or automatic cross-team export. Team report and individual evidence have different scope. Language change must not relabel history. Remove a package from a workspace without silently deleting past work; version references remain resolvable. An AI helper receives only authorized context, no automatic grant or replacement of learner effort.

Data layers (candidates): stable definitions (languages/resources/kits/packages, versions/composition); workspace binding/configuration (workspace_languages/resources/kits/packages); execution and observed records (workspace_activities and specialized artifacts/results); rebuildable projections where justified. No universal JSON payload, arbitrary plugin execution, premature modules table or one table per screen. See database/domain.md and primary DR requirements. Physical DDL for these learning families remains deferred until a first actual Book Studio use case establishes identity, versioning, permissions and acceptance. Initial source slice implements only User-Team-Workspace creation and authorization.


## Superseding collaboration direction (2026-12-08)
BC-D31 supersedes the earlier User-owned shared workspace, direct workspace participation and independent workspace membership examples in this document. Personal Workspace is exclusive to its User; two or more people collaborate through Team invitation/membership and Team Workspace. Resource/Kit/Package composition remains unchanged; sharing content is distinct from admission to a working environment. See [canonical correction](../../engineering/database/team-collaboration.md).
