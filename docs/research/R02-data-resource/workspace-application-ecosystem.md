# Workspace & application library — connected Resource / Kit / Package

**Current 12.17 baseline:** Module is a BESCOM-provided specialized experience/program; reusable capability is accessible directly or in Workspace with compatible system or user content. System/User/Team origin distinct from semantic kind. Curriculum, template, contract and config differ; Package optional reusable setup, not learning purpose; Workspace may operate without a corresponding specialized Module. Four levels are responsibility viewpoints. See current Chapter 12.17 and BR baseline. [BR baseline](../business-specification/business-requirements-baseline.md).


**Historical checkpoint 12.11.3:** UC-62 / 12.11.3: System Module capabilities, semantic contracts, reusable templates and optional packages support both system-provided resources and compatible user-imported resources. Source-bound reading reviews distinguish lookups, saves, highlights and suggested vocabulary/idioms/patterns/grammar; selected material may feed independent Workspace practice. Reusing setup with new content must preserve old records/anchors and start independent source context. Contract defines permitted semantics/configuration; theme/template/participant/access settings vary within contract, with scoped authority and no reusable secrets. UC-51 authoring and UC-54 guest scope remain open. 62 UC, 18 DIRECT/37 PARTIAL/6 GAP/1 CONFLICT; 23 BR, 77 DR; hold 12.11.


**12.11.2 — System Module / Workspace boundary:** UC-61: system Module may provide authoring/preview/catalog/run/assessment according to purpose; reusable artifacts separately scoped. Author once, save, select authorized resource/version for each destination Workspace; actual attempts, presentations and scores stay scoped. Shared semantics/capabilities, no required duplicated engine, microservices or universal schema. Authoring scope vs destination under UC-51 remains open.


**Historical interpretation (12.11):** [BR baseline](../business-specification/business-requirements-baseline.md). Historical catalog/examples are synthetic; references not re-inspected. No mandatory install, no fixed managed Extension or schema authorization.

Date 2026-12-08. Product direction and reference catalog, not a claim that all apps or DDL exist. Complements R02.01–15; does not close all R02.16 review items. See [claims](../claims.md) CL-22–26 and [team/workspace source slice](../../engineering/database/team-workspace-foundation.md).

## 1. Human intent and canonical responsibilities
A User acts inside an eligible Workspace (UC-51). Team is collective governance/membership, not an authentication account. Personal Workspace exclusive to owning User; collaboration through Team and Team Workspace (BC-D31). No independent workspace membership or shared personal workspace. Team Workspace cardinality unresolved UC-43. Resource sharing is separate from working admission.

Resource is identified material or authorized reference; preserve source, rights, version/representation and context. Compatible core reading/lookup (meaning, IPA, pronunciation/audio and save when supported)/highlight/notes/resume is default. Module = prepared specialized app-like experience; Kit = independently useful reusable practice/work; Package = optional reusable setup; Library = authorized discovery; Resource = identified material/reference. Method and plan differ from actual work. Tool/Extension/Application need no separate managed entity. Actual work requires eligible Workspace (UC-51); BC-D31 controls ownership; UC-43 cardinality remains open. Workspace template is reproducible initial configuration, not actual history. Catalog is not marketplace.

```mermaid
flowchart TD
 U[User] -->|owns personal| W[Eligible Workspace]
 U -->|membership| T[Team]
 T -->|owns collective context| W
 L[Library] --> R[Resource]
 L --> M[Prepared Module]
 L --> K[Optional practice Kit]
 L --> P[Optional Package]
 W --> C[Resource working context]
 M --> C
 R --> C
 C --> B[Compatible core capabilities]
 B --> D[Selected material and records]
 D --> A[Authorized practice]
 K --> A
 P --> A
 A --> E[Actual attempts and evidence]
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

Personal/Team ownership is orthogonal to these purposes. A teacher can create a personal research workspace, a team can organize a book club, two friends collaborate through a Team and its Workspace (BC-D31). An app may be enabled in multiple environments without duplicating the definition; no automatic sharing of its records.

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
Workspace home: account and workspace selector, current purpose/language, resume action, enabled applications, authorized resource library, history (not forced analytics). App Library: search/filter by intent and capability, preview a Kit/Package, show inputs, permissions, data created and versions; open compatible core directly; explicitly configure optional practice or reusable setup in the chosen workspace when useful, not all workspaces. No installation execution of arbitrary untrusted code. Book Studio opens its own navigation (Today, Discover, My Library, Highlights, Reading Plans), book/audio controls and focused reader with contextual lookup. Podcast Studio uses transcripts and saved segments; Writing Studio uses drafts and feedback; classroom uses lessons and submissions. Return to workspace retains current context. For illustration only; no UI source or live catalog delivered by this document.

## 5. Connected data and acceptance
Example: save a word occurrence from a book with source version and segment; reuse it in authorized review; later speak/write using that word; record observed result and source. Same underlying word identity does not imply all notes or workspace activity are shared. Individual accumulation requires explicit provenance, eligibility and rights, not duplicate data or automatic cross-team export. Team report and individual evidence have different scope. Language change must not relabel history. Remove a package from a workspace without silently deleting past work; version references remain resolvable. An AI helper receives only authorized context, no automatic grant or replacement of learner effort.

Data layers (candidates): stable definitions (languages/resources/kits/packages, versions/composition); workspace binding/configuration (workspace_languages/resources/kits/packages); execution and observed records (workspace_activities and specialized artifacts/results); rebuildable projections where justified. No universal JSON payload, arbitrary plugin execution, premature modules table or one table per screen. See database/domain.md and primary DR requirements. Physical DDL for these learning families remains deferred until a first actual Book Studio use case establishes identity, versioning, permissions and acceptance. Initial source slice implements only User-Team-Workspace creation and authorization.


## Superseding collaboration direction (2026-12-08)
BC-D31 supersedes the earlier User-owned shared workspace, direct workspace participation and independent workspace membership examples in this document. Personal Workspace is exclusive to its User; two or more people collaborate through Team invitation/membership and Team Workspace. The 12.11 clarification supersedes earlier granular capability/Kit and Application examples; sharing content is distinct from admission to a working environment. See [canonical correction](../../engineering/database/team-collaboration.md).
