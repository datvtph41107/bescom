# Bescom — Product context / Bối cảnh nghiệp vụ
Baseline 2026-12-07. This is the stable orientation and reading map, not a new requirements register or an approved MVP. Read root AGENTS.md, DECISIONS.md and HANDOFF.md at the same revision first. Current task is in TODO.md. Do not infer user acceptance of proposals from this summary.

## 1. Product purpose / Mục đích
Bescom is an independent environment for learning and working with language. English first, multilingual-ready. A person may learn the language, learn through it, work through it or connect through it. Their actual task is to read, listen, understand, express, practice, create, reflect or collaborate; not to administer modes, tools or datasets. The product must earn its value against a simple notebook, Google Docs, browser bookmarks and specialized tools. Reduce operational friction while preserving the cognitive effort that develops human ability. No default attention scores, surveillance, mandatory focus mode, automatic AI replacement or proof of proficiency from app usage.
Founder direction is recorded in BC-D01–04 in DECISIONS.md. Product effectiveness and detailed model remain unvalidated.

## 2. Why the model exists / Vì sao
The user-described Google Docs IELTS video illustrates fragmented tools, self-correction, version history and error reflection. It is an individual account, not causal proof of score improvement. Read [human reality](human-reality.md) for testimony, research and limits. More features, AI convenience and activity counts are not automatically better learning. Multiple browser tabs can support one task; the number of tabs does not reveal attention. Distinguish authenticated account session, per-tab working context, task/attempt and durable work. No compulsory session UI.

## 3. Five domains, three core concerns / Ranh giới
| Domain | Responsibility | Not equivalent to |
|---|---|---|
| D01 Language | language system, knowledge, communication, linguistic context | files, software tools or measured human proficiency |
| D02 Data & Resource | identified material, records, references, outputs, provenance, reuse and lifecycle | knowledge in a human or unrestricted ownership |
| D03 Kit & Package | reusable composition of methods, activities, tools, curriculum, configuration, extensions/AI | a workspace or owner of all learning history |
| D04 Workspace | independent working purpose, composition/configuration, resources, access and continuity | an account, a tab or a predetermined class/team product |
| D05 Human & Collaboration | human intent, competence, relationships, participation and governance | a workspace type or a stored learner score |

D01–03 are the three core concerns articulated by the user. D04–05 connect them to actual actors and environments. This is conceptual, not five Go packages/tables. Individual and shared workspaces are candidate scopes; partner, group, team, class, community and organization express different purposes and relationships. A shared workspace can have one participant temporarily. No automatic mapping to fixed product variants. Distinguish organization governance from access to personal data. A resource share is not membership.

## 4. Durable mental model / Tư duy xuyên suốt
Common capabilities (reader, media player, editor, annotation, dictionary, review, recorder, sharing) can be reused; specialization comes from human intent, language, selected resource, method/kit configuration, data and authority. These examples are candidates, not a mandatory feature catalog. Kit definition/version differs from installed configuration. A method change should not silently erase eligible records. An ordinary lookup does not require installing a kit. Resource and learning record can be reused without equating their provenance, rights, activity histories or visibility. An artifact can serve as a resource in another context with permission. Do not assume global aggregation or universal ownership.
Data about ability is not ability. Distinguish original attempt, self-revision, feedback, assisted output, and new independent performance. Unknown remains unknown. Ordinary reading can be valuable without tracking.
Authentication is not workspace authority; membership, object grant, actor, action, target and lifecycle must be distinguished. A teacher's review of a submitted revision does not inherently permit reading drafts. Source rights, other subjects and retention can limit portability.

## 5. Working cases / Tình huống xuyên suốt
These are synthetic review fixtures, not observed users.
- C01: person reads an English article about psychology, selects an expression, optionally looks it up and saves a note. No forced setup or mastery claim. Later source revision may break the anchor.
- C02: person has 500 saved entries, selects 40 for a partner. Original 500 and private notes/history remain distinct; rights checked, no implicit disclosure of other 460.
- C03: same account opens personal writing and shared podcast tabs. Context explicit; late response must not corrupt another scope. No claim of attention from tab count.
- C04: learner drafts in class, submits a fixed revision, receives feedback, edits private draft and eventually leaves. Teacher sees authorized submission, not private draft by membership alone; exit/export/retention remain open.
- C05: person changes method/teacher/kit; eligible work survives, unavailable source or revoked access is not deletion by implication. Cross-workspace reuse remains selective.
- C06: learner writes independently, reviews, gets AI/teacher feedback and attempts a new task. Preserve distinction between observations and inferences. No default full AI transcript or telemetry retention.
- C07: same book in different editions, or podcast with transcript and clip. Resource identity vs locator, version, representation and segment; no silent reattachment or deduplication across access scopes.

## 6. Reading map (load in layers)
Read this orientation and [research index](README.md) at start; then only relevant primary chapters, their evidence and related decisions. For business work use domain-research; for architecture/development select other existing skills. Don't read all source files for a research-only session.
| Question | Primary source |
|---|---|
| What is language, what is learned? | [R01](R01-language.md) |
| Why attention and effort matter? | [Human reality](human-reality.md) |
| What is reused vs generated? | [R02 index and requirement map](R02-data-resource/README.md) |
| What claims have support? | [Claim/evidence map](claims.md) |
| What is next / not done? | [roadmap](roadmap.md), ../../TODO.md, ../../HANDOFF.md |
| What has been decided? | ../../DECISIONS.md |
| What does prototype actually demonstrate? | [UX-04](../engineering/workspace-preview.md) |
| How to work or switch agent? | [agent workflow](../engineering/agent-workflow.md), [bootstrap](../engineering/agent-bootstrap.md) |

R01 is a consolidated conceptual draft, not the complete original chat or a verified curriculum. R02.01–14 are proposals; [R02.15 review](R02-data-resource/R02.15-business-scenarios-invariants.md) maps 77 definition IDs to 10 synthetic cases and flags overlaps/ambiguities, not executed acceptance; R03–R05 not consolidated, do not infer a final kit/workspace/relationship model. No physical schema, production authorization or actual learning effectiveness established. Existing frontend and backend are inherited IAM/workspace candidate source; MFA retirement source present, runtime unverified. Figma/static screens and dev-only fixture are design evidence, not security or runtime acceptance. Product research paused at R02.16 on 2026-12-08 by user direction. Active database-first refactor: [engineering database index](../engineering/database/README.md). Independent Team ownership and connected data model are proposals, not settled product requirements.

## Current refinement — application ecosystem
Workspace is a purpose-specific working environment in which a user opens substantial application experiences (e.g. Book Studio), not just a collection of isolated widgets. Resource is material; Kit is reusable work capability; Package is reusable composition; app is the presentation/experience; Library is discovery. Personal or Team ownership is independent of workspace participation. See [workspace application ecosystem](R02-data-resource/workspace-application-ecosystem.md) and BC-D30. Initial creation source is separate from unvalidated learning-domain candidates.
