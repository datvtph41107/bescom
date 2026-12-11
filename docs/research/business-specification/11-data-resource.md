# Chapter 11 — Data & Resource

**Current 12.17 baseline:** BR-05/10/12–14/21/22: definition/content, selected binding/config and actual records separate. Common semantics across System/User/Team origin; same definition can be referenced, copied/derived only explicitly and under rights. Profile evidence selective; compatible upgrades preserve actual prior versions/criteria. No new DR; R02.16 and RV-01–12 remain open. [BR baseline](business-requirements-baseline.md).


**Historical checkpoint 12.11.3:** UC-62 / 12.11.3: System Module capabilities, semantic contracts, reusable templates and optional packages support both system-provided resources and compatible user-imported resources. Source-bound reading reviews distinguish lookups, saves, highlights and suggested vocabulary/idioms/patterns/grammar; selected material may feed independent Workspace practice. Reusing setup with new content must preserve old records/anchors and start independent source context. Contract defines permitted semantics/configuration; theme/template/participant/access settings vary within contract, with scoped authority and no reusable secrets. UC-51 authoring and UC-54 guest scope remain open. 62 UC, 18 DIRECT/37 PARTIAL/6 GAP/1 CONFLICT; 23 BR, 77 DR; hold 12.11.


**12.11.2 — System Module / Workspace boundary:** UC-61: Module-provided capability is distinct from artifact custody. Quiz definition, deck, exam paper, rubric and their versions are reusable material; assignment/presentation/attempt/submission/score separate records. Explicit reference/copy/derive, version binding, protected answer key and scoped access. No silent revision of delivered results.


**Historical 12.11 alignment:** BR-05/10/12/14/21/22: resource identity/representation/reference, book-local saved selections, actual attempts and evidence remain distinct. Reuse selected eligible material in practice, not automatic copies/transfer/history. No new canonical DR or resolution of R02.16/RV-01–12. See [Business Requirements Baseline](business-requirements-baseline.md). Historical section status/counts refer to their own checkpoint, not current global counts.


Status: DRAFT / UNDER REVIEW. 2026-12-11; inspected base afe3ace2e686ecdce5a62ca53e47f4df118bcbe3. Pure continuation, 55 UC unchanged. Chapter 11 is a business-facing synthesis of R02, not another requirement register. No implementation or accepted schema.

## 11.0. Data & Resource — Fundamental Concepts & Purpose

### 11.0.1. Problem and rationale
A learner reads, listens, writes, reviews and works across resources, methods, teachers and environments, including offline. Data must serve the next useful action, continuity, reflection, authorized coordination or another explicit necessary purpose. BESCOM should not require managing data objects for their own sake. Compare ordinary books, bookmarks, documents and error logs (UC-29/45/46/52). R02.01–14 defines 77 PROPOSED DR definitions, R02.15 maps synthetic cases; R02.16 remains open. This chapter does not supersede canonical DR definitions or resolve R02.15 review items. Read [R02 index](../R02-data-resource/README.md), [R02.01](../R02-data-resource/R02.01-resource-vs-data.md), [R02.02](../R02-data-resource/R02.02-resource-identity-classification.md), [R02.03](../R02-data-resource/R02.03-personal-learning-data.md), [R02.08](../R02-data-resource/R02.08-personal-knowledge-evidence.md) and [R01](../R01-language.md). Sources reopened at the base above. No external source or runtime revalidation in this session.

### 11.0.2. Distinguish by business responsibility
| Concept | Meaning / example |
|---|---|
| Language knowledge | Referencable linguistic form, sense, usage or pattern (D01), independent of person/workspace |
| Source | Origin/provider of content, e.g. publisher or teacher |
| Content | Information expressed in a representation |
| Resource | Identified material usable in activity, external or internal |
| Reference | Relation to source/resource/segment and relevant version |
| Artifact | Actual created output, e.g. essay, audio, translation; potentially reusable as resource |
| Annotation / interpretation | Contextual note or explanation; may be wrong or revised |
| Task and attempt | What is requested versus actual execution/output and relevant conditions |
| Learning record | Retained observation of event or outcome, e.g. selection, attempt, feedback |
| Evidence | Eligible observation relevant to a bounded claim under stated conditions |
| Assessment / inference | Judgment or revisable interpretation based on eligible evidence, not raw fact |
| Competence | Actual human capacity (D05), not stored word count or time |
| Working state | Useful resumable context, e.g. reader position, draft |
| Configuration | Choices shaping work context or capability (D03/D04) |
All are data in computing. Resource is a business role; artifact and resource may overlap without changing origin or rights. Evidence is claim-relative; R02.01 describes interpretation grounded in records while R02.08 distinguishes retained observation from inference. Use the more precise distinction for this review, flag existing wording ambiguity for R02.16 rather than silently editing definitions. No table per concept, universal content entity or data lake.

### 11.0.3. Formation, reuse and independent scope
Synthetic example: one article used for reading, contextual vocabulary selection, personal sentence and later unaided recall. Article/source reference, lexical sense, user's annotation, attempt and evidence retain distinct responsibilities. A lookup need not be retained; saved word not proof of recall. Feedback and assisted output distinguished from original attempt. A student's essay can become an authorized teaching resource for another class without overwriting the student's submission or granting access to their private history. Reuse an eligible source reference rather than copy by default; snapshots/copies/derived material have distinct origin, version and rights. UC-05/18/19/21/22/23: existing curricula usable before selective extraction; AI transformation only for bounded purpose, preserve original where permitted, no forced whole-document decomposition. No claim one physical file can always be shared or reused. Source identity, edition, representation and use are independent; Chapter 11.1 expands this.

### 11.0.4. Scope, accountability and data lifecycle
| Dimension | Question to resolve for a particular record |
|---|---|
| Origin / provenance | From which person, activity, resource/version or transformation? |
| Actor and subject | Who performed the action; whose learning or information is represented? |
| Custody / authority | Who may manage the object, and who may read/edit/share/export/delete? |
| Working context | In which Workspace was it used or generated? |
| Purpose / audience | Why retained; who needs the eligible record? |
| Reliability | Observation, self-report, feedback, inference, assessment or AI output? |
| Lifecycle | When useful, revised, restricted, exported, retained or disposed? |
These dimensions need not all be stored as fields on every object. A resource may be reusable across multiple workspaces, but actual activities remain attributable to their origin context. A Team-owned workspace does not make all learner records visible to all members or establish legal ownership. Personal data in privacy terminology may include identifiable class submissions and derived reports; learning data describes purpose, not a legal category. Sharing or leaving Team does not automatically transfer or erase independent records. No permanent retention or universal global aggregation; any cross-workspace synthesis must have purpose, current authority and traceable source. Data lifecycle distinct from session, workspace, resource and configuration lifecycle. Retention/legal details belong to R02.14 and 11.2/13 review.

### 11.0.5. Apply to recovered user contexts
- UC-34 paper-to-digital: original exercise, handwritten attempt, scan/photo, extracted text if needed, correction and assessment remain distinguishable; no mandatory OCR or automatic scoring. Work done offline is legitimate.
- UC-10–13 time: declared, observed and derived intervals differ; reconcile overlap, preserve corrections, keep operational logs separate from learning evidence. Time spent and absence of evidence do not establish competence or attention.
- UC-37/38: same curriculum used by two classes and personal learner; separate schedules, submissions, feedback and progress with authorized reference reuse.
- UC-54 accountless participation: teacher's eligible Workspace is origin of published activity; actor may be a bounded participant rather than persistent User. Session expiry ends access, not necessarily committed submissions. Name/PIN alone does not prove identity or longitudinal progress. Stable scoped attribution and guardian/data-subject rights need explicit review; no silent permanent profile, child-data deployment or relaxation of BC-D31/TW rules.
- UC-09/14: lexical knowledge/sense independent of saved selection, example and recall; one spelling may have multiple senses.
- UC-50/51/55: basic authorized review, required eligible workspace before in-product work, stable object identity distinct from labels; no blanket capture or management authority.

### 11.0.6. Evaluation and acceptance candidates (NOT_RUN)
| Scenario | Candidate invariant / observation |
|---|---|
| Save 500 vocabulary entries, select 40 for practice | Selection and review evidence separate; no automatic copying others or mastery claim |
| Read same podcast transcript in two workspaces | Authorized reference reuse; independent notes and attempts |
| Teacher reuses curriculum across classes | Correct source/version; separate actual activities and submitted evidence |
| Learner scans handwritten work | Original, scan, optional extraction and feedback traceable; no assumption extraction correct |
| Child submits via temporary activity link | Eligible committed result available to authorized teacher per retention; no access after expiry by that session; no implied permanent account |
| Learner uses AI to correct essay | Original, feedback and revision remain distinguishable; no independent competence claim from assisted result |
| Remove kit or leave Team | Dependent access reevaluated; eligible independent records not silently destroyed |
| Overlapping timer observations and manual entry | No duplicate duration claim; uncertain intervals marked rather than treated as focus |
Evaluate capture burden, retrieval and resume effort, repeat setup, duplication and correct context/authority versus existing simple workflow; measure learning outcomes separately. No benchmarks, experiments or runtime tests. Capture when useful; don't capture every click, keystroke, background audio or unnecessary child data. Security and operational logging has separate purpose and retention.

### 11.0.7. Trace and next
Reuse DR-01–10 as existing proposed parent requirements, especially DR-01.1/01.2/01.4, DR-02.1/02.2/02.3, DR-03.1/03.2/03.4/03.5, DR-04.2/04.4, DR-05.1/05.3, DR-06.2/06.5, DR-07.1/07.5/07.8/07.9, DR-08.1/08.3/08.4, DR-09.2/09.4/09.6/09.8/09.9 and DR-10.2/10.3/10.10–12. Related UC-05/09/10–14/18/19/21–23/34/37/38/45/50–52/54/55. UC-43 CONFLICT, UC-54 GAP, UC-55 PARTIAL unchanged. No new UC, canonical ID or approval; 55 rows preserved. R02.16 unresolved, no claim exhaustive requirement mapping. No source, migrations, Sheets, legal or empirical changes.
Core VI: Dữ liệu trong BESCOM có giá trị khi phục vụ công việc thực tế, duy trì ngữ cảnh và hỗ trợ nhận định có căn cứ. Học liệu tái sử dụng, hoạt động, kết quả và bằng chứng có trách nhiệm, quyền hạn và vòng đời riêng.
Core EN: BESCOM data serves actual work, contextual continuity and evidence-grounded judgment. Reusable resources, activities, outputs and evidence retain distinct responsibilities, authority and lifecycles.
Next 11.1 — Resources & Provenance: resource identity, source/edition/representation/version/segment, internal/external and physical resources, reference versus copy/derive, selective ingestion, classification and source rights. Reuse R02.02/.05/.06/.07/.09/.10/.12; do not create parallel requirements or choose storage schema. Then 11.2 Learning Data.

## 11.1. Resources & Provenance — Identity, source and purposeful use

Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected base 9da3a0e6191baa96b8f1efabeac37fd98055aa60. Pure continuation, 55 UC unchanged. Reuses R02.02/.05/.06/.07/.09/.10/.12 definitions; no new requirement family, storage schema or provider choice. Sources reopened: [R02.02](../R02-data-resource/R02.02-resource-identity-classification.md), [R02.05](../R02-data-resource/R02.05-reference-content-granularity.md), [R02.06](../R02-data-resource/R02.06-organization-discovery.md), [R02.07](../R02-data-resource/R02.07-lifecycle-version-history.md), [R02.09](../R02-data-resource/R02.09-sharing-resource-access.md), [R02.10](../R02-data-resource/R02.10-cross-workspace-portability.md), [R02.12](../R02-data-resource/R02.12-external-resources-integrations.md). This is a synthesis of inspected sections and requirement definitions, not a fresh full audit.

### 11.1.1. Human intent and resource identity
Start from a task, not an ingestion pipeline. A person may already have a printed book, teacher's curriculum, web article, podcast, video or own artifact. Capture only enough to use and return to it; reading for enjoyment needs no mandatory exercise or tracking. Work/content identity, edition/revision, representation (printed book/PDF/EPUB/audio/subtitles), source/locator, segment, resource record and contextual use are independent dimensions. A book's printed page is not its PDF page index; an audiobook timestamp is not guaranteed to align with a printed paragraph. A source URL may change content; identical bytes, title or ISBN do not establish every identity dimension or rights. Distinguish duplicate label, possible equivalent work, same bytes and separate access scopes. Use optional source identifiers when useful, no mandatory global deduplication. Unknown metadata/version allowed; do not silently merge or reveal private matches. UC-55 name vs identity extends to resources.

### 11.1.2. Classification and suitability
Content kind (book, article, lesson, podcast), media/representation (text/audio/video/image/mixed), topic, genre/register, language roles, origin (human/AI/derived), learning suitability and rights/availability are independent optional facets. One podcast with transcript can serve listening, reading, shadowing, vocabulary or writing; no resource clone per skill. A learning-level estimate is contextual and must identify its basis and uncertainty where used; no automatic CEFR claim from format/length. Language knowledge identity remains separate from resource classification. Do not force categorization before first useful work. A folder, collection or tag is organizational association, not content identity, copy, ownership or permission grant; one reference can appear in multiple eligible groups. Search and discovery apply current authority to result, metadata and snippets.

### 11.1.3. Granularity and source references
| Material | Minimum useful reference | Greater precision only when useful |
|---|---|---|
| Physical book | title and page label, edition if known | chapter, passage, edition-specific anchor |
| Web article | permitted URL and title | observed revision, quote/context or text range where permitted |
| Podcast/video | provider locator and time | interval and specific media version, aligned transcript only when established |
| Teacher handout | authorized file/reference | assigned revision, unit/page/section |
| Paper attempt | original task reference and learner's own scan if permitted | image region and optional extracted text with correction provenance |
| Own writing | artifact identity | meaningful revision and target passage |
A transient selection differs from saved reference; anchor identifies location, not permission; excerpt copies material and is not necessary for a reference; annotation is user-created remark. Resume position is not a selected segment or evidence of learning. Avoid automatic source download or forced decomposition. W3C references from R02 are design comparators, not an RDF/graph implementation mandate. Reattachment after source edit must preserve original reference/provenance and flag uncertain matches; a confirmed new anchor does not retroactively rewrite earlier evidence.

### 11.1.4. Modes of acquisition and reuse
| Action | Actual effect | Boundary |
|---|---|---|
| Reference / open | Point to permitted source, use existing representation | Does not copy payload, transfer rights or guarantee future availability |
| Import | Bring selected eligible content into local working context | Format/compatibility, source rights and provenance; truthful outcome |
| Snapshot | Retain permitted fixed revision/excerpt | No implicit future updates or redistribution entitlement |
| Copy / fork | New independently managed artifact with lineage | No automatic sync, history copy or source deletion |
| Extract / derive | Produce selected text, vocabulary, transcript, summary, translation | Preserve relevant source/revision and transformation; mark uncertainty |
| Share / publish | Disclose selected eligible material/action to explicit audience | Not membership, ownership transfer, private history or onward share by default |
| Connect provider | Delegated external access for actual capability | Separate from account login and local authority; no secret exposure |
UC-05/18/19/21/22/23: existing curriculum remains useful as-is. Teacher may link/import selected authorized unit, choose capability, and derive exercises or vocabulary only for a defined task. No indiscriminate AI splitting; batch operation may be justified when purpose and verification explicit. User-authored note or summary can have independent lifecycle but may contain restricted source or third-party data. Copy rights and source access must be assessed separately. An artifact may become a resource without losing authorship or rewriting original attempt. A failed import must not overwrite original or report success; selected, skipped and failed items distinguishable.

### 11.1.5. Provenance and lifecycle
Retain proportionate origin, actual representation/version, anchor where needed, creator/derivation and relevant uncertainty for reuse/assessment; no permanent full capture of every source or interaction. Source evolves: current-reference may resolve to latest permitted content, version-bound assignment/feedback refers to actual revision; do not silently substitute newer version if old unavailable. Link broken, provider outage, revoked access, local association removal, archive and deletion are distinct events. Preserve eligible independent notes and evidence where rights/retention allow; inaccessible source flagged without exposing restricted snippets/caches; lawful independent copies not automatically recalled. Removing collection association does not delete resource. Provider disconnect stops dependent access, not necessarily user's independent eligible work; reconnect does not restore other account grants. No global synchronization by implication.

### 11.1.6. External capability depth and purpose evaluation
R02.12 alternatives: manual link/title/page/time with own notes; supported metadata or embedded viewer; selected authorized import/export; write-back/sync only if a demonstrated task needs it; bulk ingestion deferred absent need. No compulsory connection, crawler, universal downloader or bypass of provider restrictions. Provider entitlement and local authority both required; visibility not license; credentials isolated from exports, notes, logs and AI context. Consider privacy impact of embeds and provider access before real use. UC-54 bounded published activity: teacher selects only eligible material/representation and actual version for intended audience, no exposure of full library, answer key, other submissions or secret-bearing URLs. Child data and accountless actor/authorization model remain unapproved.
UC-52 evaluation: compare real task with ordinary external viewer, book, bookmark/document and minimal integrated reference. Measure time to first useful action, re-finding correct passage, setup/extraction burden, source fidelity, wrong revision/permission outcomes and useful learning output separately. No empirical result or thresholds; select least sufficient integration, not provider count.

### 11.1.7. Synthetic review cases (NOT_RUN)
| Case | Expected boundary |
|---|---|
| Learner uses printed textbook only | Title/page reference and own note sufficient; no mandatory scanning |
| Same title, revised edition | Preserve old anchor and flag ambiguity; no automatic remap |
| Same podcast used for reading and listening | Eligible reference reuse, distinct actual activity and notes |
| Article changed or inaccessible | Truthful source/version status, no unauthorized cache/snippet disclosure |
| Teacher imports entire existing curriculum | Can use source as-is or selectively import where permitted; no required AI decomposition |
| Learner selects one phrase | Optional saved reference/annotation; no mandatory new resource per word |
| Two classes use different handout revisions | Submission/feedback stays tied to assigned revision |
| Copy selected material to Team | Only authorized dependencies, no unrelated private history or membership grant |
| Provider connection revoked | Stop dependent access; retain eligible independent work under policy |
| Child accesses published exercise | Bounded eligible material and version, no full library access |
No runtime tests, provider integration audit, legal determination or efficacy experiment.

### 11.1.8. Trace and next
Reuse DR-01.1–01.5, DR-02.1/02.3, DR-03.1/03.3/03.4/03.5, DR-04.3/04.5, DR-05.3–05.6, DR-06.2–06.5, DR-07.3/07.5/07.6/07.10, DR-09.1/09.4/09.5/09.7/09.8, DR-10.1/10.4/10.6/10.8, related UC-05/09/18/19/21–23/34/37/38/52/54/55. No changes to canonical definitions, source, schema or Sheets; UC-43 CONFLICT, UC-54 GAP, UC-55 PARTIAL, R02.16 remain open. All 55 UC/crosswalk retained.
Core VI: Học liệu được khai thác theo mục đích và đặc tính, với nguồn gốc, phiên bản và quyền sử dụng phù hợp. Tham chiếu, trích xuất, sao chép và dữ liệu phát sinh có trách nhiệm riêng; không ép chuyển đổi nội dung trước khi học.
Core EN: Resources are used according to human intent and characteristics, preserving relevant provenance, version and rights. Reference, derivation, copying and generated records retain distinct responsibilities; ingestion is not a prerequisite for learning.
Next 11.2 — Learning Data: actual activity/attempt, personal knowledge records, draft/feedback/evidence, assistance and assessment conditions, time and longitudinal progress, including paper-to-digital and bounded participant records. Reuse R02.03/.08/.14 and Chapter 7; no parallel requirements.

## 11.2. Learning Data — Accumulation, evidence and progress

Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected base 2abaeba811545811604be43b4a70fb31eaeeafcb. Pure continuation; 55 UC unchanged. Sources reopened: [R02.03](../R02-data-resource/R02.03-personal-learning-data.md), [R02.08](../R02-data-resource/R02.08-personal-knowledge-evidence.md), [R02.14](../R02-data-resource/R02.14-privacy-retention-deletion.md), [Chapter 7](07-language-learning.md) sections 7.6/7.7/7.9/7.10. Synthesis of inspected sections and requirement definitions, not new research validation or parallel requirements.

### 11.2.1. Purpose and capture boundaries
Over six months or a year, a person may accumulate useful explanations, examples, artifacts, practice history, feedback and evidence; they may also learn offline, forget, change goals or methods. Records serve resumption, selective reuse, reflection, teaching and justified assessment, not surveillance or storage for its own sake. Compare notebook, ordinary document history, error-log spreadsheet and cards (UC-45/52). Do not equate data with human knowledge. Personal data is a privacy dimension, not synonymous with account profile or private ownership. Learning data describes origin/purpose. Operational/security telemetry has different purpose and access; do not turn it into learning scores. No mandatory learner profile service, event bus or table per category.

| Group | Example and value | Boundary |
|---|---|---|
| Personal knowledge record | selected sense, own explanation, contextual examples | may be inaccurate; not proof of knowing; separate linguistic knowledge identity |
| Working state | current draft, reader position | resume same eligible task; not attention or durable assessment |
| Actual activity / attempt | response, task, relevant conditions | meaningful work rather than every click |
| Artifact | writing, recording, translation, scan | version/author/source; possible reusable resource under rights |
| Feedback / error reflection | teacher, self, peer or AI advice; observed error and hypothesized cause | may be wrong; preserve target revision and distinguish hypothesis |
| Assessment | judgment against stated criteria | assessor, scope, limitations; not global score |
| Evidence / derived progress | observations supporting bounded claims, revisable interpretation | separate facts, self-report, assessment and inference |
| Collaborative record | shared contribution, class submission | scoped disclosure, not all private work |
| Preferences / goals | declared target, time budget, preferred method | changeable; not assessed proficiency |
Minimal capture is task-relative: a plain note may need no assessment metadata; a formal evaluation requires appropriate evidence and criteria.

### 11.2.2. Knowledge accumulation is multidimensional
Synthetic example: encounter 'consistent with' in an article and save a reference; recall meaning on another day without opening dictionary; independently produce 'The results are consistent with the evidence'; fail to recognize it in fast speech. Exposure, comprehension, recall, application and transfer are illustrative observations, not a fixed maturity ladder or validated score. The learner can develop receptive/productive and spoken/written capabilities unevenly. Saved entry, sense, contextual example, practice attempt, evidence and estimated state distinct. Same spelling may have multiple senses. One correct answer, repeated reading or saved word is not durable mastery. No evidence is not evidence of no competence; later contrary evidence can refine interpretation without deleting prior valid observations. A synonym may meet communication goal even when target expression is absent; exact lexical target matters only for a specified exercise. No required per-word state machine or SRS choice.

### 11.2.3. Artifact improvement versus learner improvement
Synthetic writing: A original unaided (if only self-declared, label as such); B self-revision; C after teacher/AI feedback; D later independent response to comparable task. Retain meaningful checkpoints/actual submitted version when needed, not permanent keystroke history. Feedback applies to actual target and criteria; distinguish original, suggestion, accepted change and new attempt. Better C establishes improved artifact under those conditions, not independent improvement of author. D provides bounded evidence of independent performance if conditions support it. Unknown assistance stays unknown; no AI-detector accusation or proctoring requirement. Assistance can be appropriate to real work; judge intended purpose, not punish tools. For audio, deliberate recording, ASR transcript, corrected transcript and assessor feedback distinct; recognition error alone is not evidence of pronunciation error. No background recording.
Error log candidate: actual response, expected/acceptable alternatives and source, relevant task/revision, observed error, optional learner explanation or reviewer feedback, later attempt. Distinguish 'wrong preposition observed' from 'learner confused prepositions' (hypothesis). Correct inaccurate feedback or inference without silently rewriting valid original performance. No mandatory error log for every activity.

### 11.2.4. Evidence and longitudinal interpretation
Evidence is claim-relative. For a deliberate assessment retain necessary actor/subject, target language/capability, task/context, actual output or permitted reference, relevant version and time, criteria/assessor if evaluated, known or reported assistance and limitations. Missing/unknown valid. Observation (answer recorded), declaration (learner reports studying), assessment (reviewer judges against criteria), inference (system estimates need to review) distinct. A correct recognition question does not establish productive speaking; a polished assisted text does not certify independent writing or CEFR/IELTS level. Comparisons across weeks require comparable tasks, conditions and meaningful denominator; changed difficulty, methods, aid, missing data and uncertainty visible. Do not average unrelated scores into unsupported proficiency. Progress may be personal, contextual or collective aggregate with current authority; cross-context synthesis optional and traceable, not global mixing. Positive recognition (UC-13) acknowledges actual effort/output/development, not invented gains, mandatory streaks or public rankings. No compulsory dashboard, score, assessment or tracking mode.

### 11.2.5. Time, offline activity and actual records
Reuse 7.9/UC-10–13: distinguish planned duration, elapsed interval, user-declared learning/work/break, observed system activity, idle/unknown and estimated time. Natural recording, explicit timer and manual/offline logs may coexist; reconcile overlaps for same person. Synthetic example: observed 09:00–09:30 and explicit timer 09:10–09:40 cover at most 40 minutes of union if both eligible for same measure, not 60; does not establish 40 minutes attentive study. Overlap of different activities may be represented without summing as person-time. Corrections and source retained as necessary; unresolved conflict or uncertainty reported, not silently discarded. Timezone, device/source precedence, automatic capture limits and exact reconciliation remain open. No inference that idle equals rest, that longer duration equals learning, or that missing telemetry equals absence of work. Weekly/monthly recap should distinguish time, activity, method and evidence. No mandatory session entity or timer UI.
UC-34 paper-to-digital: original problem/source revision -> actual handwritten work -> optional scan/photo -> optional OCR/ASR/extraction with uncertainty and correction -> self/teacher/AI review -> eligible evidence. No forced digitization or automated scoring; manual entry and source reference valid. A manually logged offline hour is declaration, not verified system observation. Retain only what serves the intended work and rights.

### 11.2.6. Scope, access and lifecycle
One authorized teacher can distribute a fixed activity in Team Workspace; each learner's actual attempt is separate. Private draft, submitted revision, teacher feedback and eligible report have different audience and disposition. Review authority UC-50 not blanket access. UC-54 accountless pupil may submit via bounded participant session under proposal; session expiry ends access, not necessarily eligible committed result. Stable scoped attribution needed for longitudinal progress; self-entered name alone insufficient, individual code possession not verified identity. No hidden permanent account or automatic name-based merge. Guardian account holder differs from learner/data subject; child-data authorization, age/jurisdiction, retention, rights and security review pending before implementation. No automatic group publication of names/scores. Guest actor assumptions in Chapter 8/TW remain open. No access to other learners' results merely by shared link. 
Purpose-limited retention per R02.14: current draft/resume, selected artifact, submission/evaluation, audio, inference, security logs and backups may have different triggers, limits and disposal. No numeric retention schedule chosen. Correct inaccurate data, restrict, export or delete under actual applicable authority; no guarantee of deleting all multi-subject records on demand or universal retention. Method change/kit removal/session expiry does not automatically erase eligible history; equally, no indefinite storage by default. Assess optional analytics/AI/research separately; no default use of private learning records for unrelated training or monitoring.

### 11.2.7. Evaluation and synthetic review cases (NOT_RUN)
| Case | Observable expected boundary |
|---|---|
| Saved 500 words | Report saved count accurately; do not label 500 mastered |
| Recognizes phrase in writing but not speech | Preserve task-specific observation; no universal mastery label |
| AI-assisted essay improves | Original, feedback and revised artifact distinguishable; independent ability not inferred |
| Reviewer gives incorrect feedback | Correct or supersede judgment with provenance; preserve valid observation |
| Scan handwritten answer with OCR errors | Original scan and extraction/correction distinct; no false accuracy |
| Timer and observed intervals overlap | Union/reconciliation for same measure; no duplicate time, no focus claim |
| Weekly comparison uses different tasks | Show conditions and limits, no unsupported improvement claim |
| Two pupils share same name | Separate authorized attribution; ambiguous results require reconciliation |
| Temporary participant submits then expires | Access ends, eligible committed result retained per policy; no permanent profile inferred |
| User removes review capability or leaves Team | Eligible independent records governed separately from access |
| Audio deleted or subject asks correction | Apply rights/retention and derived copy disposition; no unsupported completed erasure |
Compare actual retrieval, resume effort, correction/review burden, correct attribution, and task-specific learning outcomes with simple existing tools; no benchmarks or validation. Use synthetic fixtures first; actual learner study and child-data review needed before real data. 
Core VI: Dữ liệu học tập hỗ trợ tiếp tục công việc, tích lũy kiến thức và nhìn nhận tiến trình dựa trên bằng chứng phù hợp. Kết quả, sự hỗ trợ, nhận định và năng lực thật phải được phân biệt.
Core EN: Learning data supports continuity, knowledge accumulation and evidence-grounded reflection. Outcomes, assistance, judgments and actual competence remain distinct.

### 11.2.8. Trace and next
Reuse DR-02.2, DR-03.2/03.4, DR-04.1/04.2/04.4, DR-05.1/05.2, DR-07.1/07.4/07.5/07.8/07.9, DR-08.1–08.4, DR-09.2/09.6, DR-10.2/10.3/10.10/10.11/10.12; UC-09–14/24/34/37/38/45/50/52/54/55 and Chapter 7 LT/LP candidates. No new UC or canonical definitions; UC-11 reconciliation and UC-13 recap remain GAP until precise behavior reviewed; UC-43 CONFLICT, UC-54 GAP, UC-55 PARTIAL unchanged. R02.16 remains open. No code/schema/Sheets change, runtime, legal or empirical validation.
Next 11.3 — Data Scope, Ownership & Authority: clarify custody, authorship, data subject, personal and collective records, action-specific access, transfer/sharing and rights in real learning scenarios; reuse R02.04/.09/.10/.14. 

## 11.3. Data Scope, Ownership & Authority

Status: DRAFT / UNDER REVIEW; 2026-12-11; base 630b4f4595d0f14fb317fe400dfa39551b65a089. Coverage checkpoint requested by user; see [Requirement Traceability](requirement-traceability.md). No new UC or accepted decision. Reopened [R02.04](../R02-data-resource/R02.04-ownership-authority-scope.md), [R02.09](../R02-data-resource/R02.09-sharing-resource-access.md), [R02.10](../R02-data-resource/R02.10-cross-workspace-portability.md), [R02.11](../R02-data-resource/R02.11-concurrent-operations.md), [R02.14](../R02-data-resource/R02.14-privacy-retention-deletion.md), BC-D31/32, TW-01–05 and engineering requirements. Prior Chapter 8/9/10 boundaries apply.

### 11.3.1. Problem and purpose
A teacher wants to review a submitted exercise, a learner wants to keep private notes and a Team wants reusable material. A single owner_id or admin role cannot express all their responsibilities. Distinguish business custody, authorship, person represented by data, source rights holder and action-specific authority. Data generated in a Team Workspace is not automatically readable, editable, exportable or deletable by all Team members. Legal ownership, controller/processor duties and subject rights are not determined by application role; no legal determination in this research. Personal Workspace exclusive under BC-D31; collaboration via Team. Selective disclosure of an object is not independent Workspace membership. No generic permission engine selected.

| Responsibility | Meaning |
|---|---|
| Creator / author | Who produced the object or contribution |
| Subject / learner | Whose activity or information is represented |
| Custodian | Accountable management of the object in its context |
| Source rights holder | Rights over underlying material or permitted transformations |
| Actor / recipient | Who requests or receives an action, with current authorized scope |
A guardian account holder and a child learner may differ. A teacher may be author of material and reviewer of submissions, not author of pupil work. A Team can be custodian of shared material without owning all contributors' rights. These are semantic distinctions, not required fields for every object.

### 11.3.2. Candidate action boundaries
| Object | Allowed candidate under current authority | Denied by default / boundary |
|---|---|---|
| Personal note / private class draft | creator reads/edits and selectively discloses eligible content | teacher/admin reads solely by title or membership |
| Shared curriculum | authorized steward edits/publishes eligible version | learner edits or redistributes merely because can read |
| Assignment | authorized teacher configures audience and task | disclosure of hidden answer keys or unrelated resources |
| Submitted revision | learner submits; assigned reviewer reads/assesses within purpose | silent overwrite by later draft or reviewer correction |
| Feedback | authorized reviewer provides/corrects judgment against actual version | accessing unrelated private history or deleting original attempt |
| Shared artifact | authorized contributors act within collaboration rules | unilateral destructive removal or custody transfer without authority |
| Selected reference / copy | authorized sharer selects object/audience/allowed use and rights | sharing private notes, other dependencies, onward sharing by implication |
| Report / derived evidence | authorized recipient sees necessary scoped data | cross-class identity merge, public child scores, unrestricted export or AI retrieval |
| External source | access/use within local and provider rights | copying merely because source viewable |
The table is proposed, not a complete role matrix. Read, edit, review, submit, publish, delegate, export, delete are different operations; a manager need not be reviewer and reviewer need not be editor. Private draft default is candidate, not assertion of universal institution policy.

### 11.3.3. Mechanism and boundaries
Protected action should resolve actual actor, context, target, requested operation, current relationship/grant, source rights and relevant lifecycle. Workspace owner/member or visible UI control alone does not establish authority. Server-side checks for list/search/counts, direct IDs, media, derived records, AI context and export; avoid existence leakage. Mutations coordinate authorization with actual commit; if revocation takes effect before protected operation commits, deny as applicable, not rely on stale client role; valid prior commit not retroactively undone. Recheck access before protected retry delivery. Reuse DR-04.2/04.4, DR-07.7/07.8/07.9 and DR-10.7; no mandated lock implementation or ABAC/ReBAC. Explicit resource grant may coexist with membership-dependent access; revoke only intended path, evaluate remaining eligible grants. An independently authorized copy is not automatically recalled. Resource sharing, copying, transferring custody and moving a reference are distinct; no automatic cross-workspace history sync.

### 11.3.4. Classroom example and UC-54
Teacher creates curriculum, publishes activity from Team Workspace, pupil completes own attempt, submits fixed revision, teacher reviews and gives feedback. If a pupil has no account, the candidate limited activity session is not Team membership or a general working grant. Teacher retains eligible submission per purpose/retention, not a perpetual right to all child's records. A private draft does not become shared just because it originated in a class context; draft retention/reconnect for a guest remains open. Separate participant identification from verified performer; name/PIN not reliable longitudinal identity. Guardian access requires explicit authority and scope, not password sharing or automatic access to all class records. UC-54 remains GAP: prior TW-02/03/05 and account-bound actor assumptions require explicit refinement; no guest membership relation or public workspace accepted. Child-data legal/security review before deployment; no universal retention policy.

### 11.3.5. Coverage and acceptance candidates (NOT_RUN)
| Scenario | Expected behavior | Existing trace / gap |
|---|---|---|
| Teacher attempts to read unrelated personal note | denied absent valid explicit scope | DR-04.2/10.3 |
| Student submits revision A then edits B privately | review refers to A; B not disclosed by submission | DR-07.2/03.4 |
| Reader tries to forward restricted resource | deny absent onward-sharing right | DR-06.4/10.3 |
| Teacher sends selected eligible curriculum to another Team | only permitted version/dependencies, no pupil history | DR-05.3/05.4/06.2 |
| Member removed during save | coordinate current authority and actual commit; truthful result | DR-07.9/10.7 |
| Revoked reference plus valid separate grant | evaluate paths within scope; no blanket restoration | DR-06.5 |
| Reviewer corrects mistaken score | distinguish correction from original observed response | DR-08.1/08.2/10.11 |
| Pupil without account submits, then expires | scoped access ends, eligible result remains; actor/retention policy needed | UC-54 GAP; DR-07.8/10.10 |
| Parent requests child report | verify relevant authority and intended records; do not expose other pupils | UC-54 GAP; DR-10.11 |
| Teacher exports class report or deletes shared artifact | explicit rights, purpose, multi-subject disposition, no blanket authority | DR-10.3/10.10–12 |
No cases executed. UC-50 authority remains PARTIAL until operation/role/review matrix specified. UC-38 DIRECT in existing crosswalk describes selective sharing intent, not implementation. UC-54 GAP and UC-43 CONFLICT unchanged. Evaluate task cost and clarity versus simple document sharing; wrong-scope disclosure is correctness issue, not convenience tradeoff. No real learner data used. No runtime, legal, empirical or complete security validation. R02.16 remains open.
Core VI: Quyền đối với dữ liệu phải xuất phát từ hành vi, đối tượng, ngữ cảnh và trách nhiệm cụ thể. Người tạo, chủ thể dữ liệu, người quản lý và người có quyền khai thác không mặc nhiên là một.
Core EN: Data authority derives from specific actions, objects, contexts and responsibilities; authors, subjects, custodians and authorized recipients need not coincide.
Next 11.4 — Data Lifecycle, Retention & Portability: version, recovery, closure, deletion and selective reuse, with requirement/acceptance trace; reuse R02.07/.10/.14. No schema or implementation authorization.

## 11.4. Data Lifecycle, Retention & Portability

Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected base 977064251cf275fa89e4766c0de425be2a31c371. Pure continuation; 55 UC unchanged. Reopened [R02.07](../R02-data-resource/R02.07-lifecycle-version-history.md), [R02.10](../R02-data-resource/R02.10-cross-workspace-portability.md), [R02.14](../R02-data-resource/R02.14-privacy-retention-deletion.md), Chapter 11 and crosswalk. Existing DR definitions remain PROPOSED. No new requirement IDs, legal determination or implementation approval.

### 11.4.1. Purpose and independent lifecycles
A person changes method, teacher, tools, Team and Workspace, resumes an interrupted draft, or chooses to remove unwanted work. Preserve eligible useful records rather than entire past. Distinguish stable identity, content revision, activity state, organizational association, authority, availability and retention. These independent dimensions are not one mandatory status enum or universal lifecycle engine. A private draft may remain editable after a fixed submission; a revoked resource can still exist; a provider outage is not deletion. Workspace or account changes have explicit dependent effects, not automatic blanket destruction or perpetual retention. UC-51 requires a working context; UC-52 requires purpose evaluation; UC-37/38 concern independent context and selective reuse.

### 11.4.2. Meaningful versions and recovery
Example: V1 initial essay; V2 self-revision; V3 submitted revision; reviewer feedback tied to V3; V4 private subsequent draft; restoring retained V1 content creates V5 current revision rather than rewriting V3 or its feedback. Historical evidence and actual assistance remain distinguishable; resubmission, correction and withdrawal policies belong to Chapter 13. Correct an inaccurate assessment without treating it as permanently true; historical integrity does not override applicable erasure or correction obligations. Distinguish transient editing/undo, acknowledged durable save, useful checkpoint, submitted/published revision, recovery and operational backup. Simple note may need only current value; essay or assessment may need version-bound evidence. No permanent per-keystroke history, mandatory named versions or event sourcing. A failed or unknown save must not be reported as successful; reconcile intended outcome per DR-07.8/07.9. Restore only retained eligible content under current authority, not expired grants or previous public visibility. Source references may follow latest authorized version or bind actual version used; do not silently replace unavailable assigned version. DR-03.4, DR-07.2/07.4/07.6, DR-10.6.

### 11.4.3. Explicit actions and consequences
| Operation | Intended business effect | Boundary |
|---|---|---|
| Remove association | Remove item from collection or configuration | Underlying resource and other references remain independently governed |
| Archive | End ordinary active use as defined by policy | Not erasure or permanent read entitlement |
| Revoke / expire | End specified access path | Not erasure; evaluate independently valid grants |
| Correct | Correct inaccurate data or supersede assessment | Not silently rewrite valid original observation |
| Restore | Recover eligible retained content | No revoked authority restoration or guaranteed recovery of purged data |
| Trash (if justified) | Recoverable removal within defined limits | Not completed erasure |
| Delete / erase | Dispose of applicable content under actual authority and retention obligations | Not promise of recall of independent external copies |
| Leave Team | End membership-dependent access | Not deletion of account, all contributions or personal workspace |
| Close account | End service relationship, sessions/connections and applicable processing; resolve eligible data and outstanding custody | Not blanket shared-record cascade or auto revival on re-registration |
Separate remove from delete in UI and outcomes. Identify actor, object, exact scope, affected dependencies, rights and lifecycle before consequential action. Report actual outcome, including partial/pending failure; no forced export as barrier to closure. Last-workspace and Team cardinality UC-43 remain open. No trash, archive period or hard/soft-delete schema selected.

### 11.4.4. Retention by purpose
| Data category | Purpose / trigger for review | Unresolved obligation |
|---|---|---|
| Draft / resume state | Continue task; superseded or no longer needed | expiry, user control and recovery |
| Personal artifact / note | Deliberately retained work | source rights, deletion/correction |
| Submission / feedback | Stated teaching and assessment purpose | institution/learner rights, class closure, justified limits |
| Audio / video / transcript | Deliberate practice or evaluation | consent/other lawful basis where applicable, raw vs derived media disposition |
| Guest participant access | Bounded activity authorization | expiry/revoke/reconnect, minimal data and separate submitted result |
| AI context / output | Requested work or deliberately saved result | provider processing, secondary use, derived retention |
| Security/audit records | Necessary accountability or incident investigation | restricted access, minimal payload and bounded retention |
| Cache/index/export staging/backup | Performance, delivery or recovery | expiry and reconciliation with required deletion/revocation |
Before admission, identify purpose, subjects, necessary data, origin, intended audience, actual lawful authority/basis, retention trigger and limit, exceptions, accountable party and disposal across copies. No numeric periods chosen; not keep forever until user deletes. No assumption consent is only basis, or pseudonymization equals anonymization. No default training on private records, attention monitoring or unrelated secondary use. Legal/jurisdictional requirements and child/guardian/institutional authority must be verified before production. This is business design, not legal advice or compliance evidence. DR-10.10/10.11/10.12 and DR-07.12.

### 11.4.5. Selective portability, not whole-workspace movement
| Operation | Result | Not implied |
|---|---|---|
| Reference/reuse | Use existing eligible object in specified destination | permission grant or new copy |
| Copy/fork | Independent editable object with lineage | automatic sync, all history or source deletion |
| Snapshot | Permitted fixed version | future source access |
| Export | Authorized useful external representation | full backup or access to all subjects |
| Import | Validate/map supported eligible data into destination | trusted foreign IDs, restored grants, automatic overwrite |
| Transfer custody | Explicit change of accountable scope where allowed | transfer authorship or copyright |
| Backup/restore | Operational recovery within retention and rights | user portability or implicit permission restoration |
Example: learner has 500 saved expressions and wants 40 for professional work. Select eligible expressions, senses and examples with necessary provenance, preserve remaining 460 in source scope; no automatic review history, class feedback, licensed excerpt, credentials or other learner data. Choose reference or independent copy by intended task and rights. Dependencies may be required, optional, restricted/unavailable; show meaningful omissions and stop item if unusable or misleading. Do not recursively copy hidden dependencies, auto-merge by name/spelling or execute imported content. Import compatibility, repeat import, conflicts and partial outcomes explicit; no universal interchange or sync engine. A readable document/text/tabular export may suffice; exact formats and contracts open. Same account does not bypass scope rights. DR-05.1–05.6, DR-06.2–06.5.

### 11.4.6. Classroom closure, multi-subject data and disposal
When a course ends, private draft, submitted version, teacher feedback, common materials and coauthored dialogue have distinct rights and purposes. Teacher custody does not grant blanket control of private data; pupil exit does not necessarily erase all submissions or confer access after exit. Eligible personal export may be offered without obstructing closure. Data subject's applicable correction, restriction, access or erasure request must be resolved proportionately, with multi-subject/institutional rights and actual legal obligations, not blanket cascade or blanket refusal. Where lawful/necessary, outcomes can include correction, partial redaction, restriction, limited retention or erasure; no generic priority of historical integrity over rights. UC-54: temporary access expiry distinct from submitted result retention; draft/reconnect, guardian authority, stable attribution and child-data disposition remain gaps. UC-34: original paper/scan/extraction/feedback distinct; source rights and deletion of derived copies require review.
Deletion completion must reflect applicable scope across live payload, derivatives, search index, cache, export staging, provider copies and permitted backups. Track pending obligations/failures; restore reconciliation must not re-expose erased data or revive stale grants. No guaranteed remote erasure of legitimately delivered independent copies. Backup is not version history or trash; do not retain full sensitive payload solely for audit. DR-07.5/07.6/07.12, DR-10.6/10.10–12.

### 11.4.7. Requirement coverage and acceptance candidates (NOT_RUN)
| Scenario | Candidate observable result | Trace |
|---|---|---|
| Edit V4 after submitting V3 | Reviewer sees eligible V3 and associated feedback, not private V4 | DR-07.2; DR-03.4 |
| Restore V1 | New current revision from retained eligible content; no submitted evidence overwrite or revoked grant restoration | DR-07.6; DR-10.6 |
| Autosave fails | No durable success claim; recover acknowledged work and reconcile unknown outcome | DR-07.4; DR-07.9 |
| Remove Collection / capability | Association removed, eligible independent notes/artifacts unaffected | DR-07.1; DR-07.3; DR-07.5 |
| Reuse 40 of 500 expressions | Correct destination and provenance, no automatic unrelated history | DR-05.1; DR-05.3; DR-05.4 |
| Import conflicts or unsupported dependency | No silent overwrite; truthful skipped/failed/committed results | DR-05.5; DR-07.8 |
| Leave Team after class | Dependent access ends, eligible data handled per independent rights | DR-06.5; DR-05.6; DR-07.5 |
| Pupil session expires after submission | Access ends, eligible result governed by stated retention; identity/retention rules still open | UC-54 GAP; DR-10.10 |
| Guardian/learner requests correction or erasure | Resolve authority, subject and multi-subject scope; no automatic cascade | DR-10.11; UC-54 GAP |
| Close account with shared responsibilities | Resolve custody and data obligations, disable applicable access, no silent revival | DR-07.12 |
| Required deletion with failed index/provider cleanup or restored backup | Report pending rather than complete; reconcile before serving restored data | DR-10.12; DR-10.6 |
Existing DR coverage is direct at conceptual level for version/checkpoint, selective reuse and lifecycle separation. Concrete category retention schedules, archive/restore permissions, export formats, import compatibility, shared custody and erasure completion conditions remain PARTIAL behavior. UC-54 GAP remains; UC-43 CONFLICT unresolved. No status promoted in crosswalk: 18 DIRECT/30 PARTIAL/6 GAP/1 CONFLICT, 55 UC. No legal/runtime/empirical tests. Evaluate version recovery and selective reuse against simple save/manual copy/document export; extra history or sync needs demonstrated value (UC-52). 

Core VI: Vòng đời dữ liệu phải phục vụ giá trị tiếp tục công việc, bảo toàn nguồn gốc và quyền hạn. Lưu giữ, khôi phục, tái sử dụng và xóa là những hành vi độc lập, có mục đích và hệ quả rõ ràng.
Core EN: Data lifecycle supports meaningful continuity, provenance and authority. Retention, recovery, portability and disposal are distinct purpose-bound operations with explicit effects.

Next 11.5 — Data & Resource Domain Consolidation and Requirement Review: consolidate 11.0–11.4 against existing R02, identify coverage deltas, overlapping rules and unresolved acceptance decisions, carry R02.16 review items forward without claiming closure. Then Chapter 12 Library, Module, Kit & Package. No source/schema/Sheets or canonical decisions changed.

## 11.5. Data & Resource — Domain Consolidation & Requirement Review

Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected base ee96e9813c5a74375c1f2632f36d9036f3f6d242. Pure continuation. Reopened all 77 canonical definition lines in 14 R02 files via [R02 index](../R02-data-resource/README.md), [R02.15](../R02-data-resource/R02.15-business-scenarios-invariants.md), Chapter 11.0–11.4 and [crosswalk](requirement-traceability.md). Static check: 77 unique definitions (10 parents, 67 refinements), ten C01–10 rows, exact DR reference set equals definition set; zero missing/unknown. This is designed-scenario mapping, not semantic completeness or passed acceptance. No new UC or canonical ID.

### 11.5.1. Consolidated responsibilities
| Family | Core responsibility | Chapter 11 locator / handoff |
|---|---|---|
| DR-01 | Resource identity, edition, classification, segments and organization independent of use | 11.0/11.1 |
| DR-02 | Distinguish original, generated content and personal records | 11.0–11.2 |
| DR-03 | Source, anchors, version, evidence and AI contribution provenance | 11.1/11.2/11.4; AI detail Chapter 14 |
| DR-04 | Explicit context, scoped access/retrieval, response, provider and AI isolation | 11.3; 10.6; Chapter 14 |
| DR-05 | Selective continuity, evidence reuse, destination, dependencies and transition | 11.3/11.4 |
| DR-06 | Object/audience/action grants, sharing semantics, onward authority and revocation | 11.3/11.4 |
| DR-07 | Independent lifecycle, version/recovery, consistency, provider/AI and account closure | 11.2–11.4; Chapter 14 |
| DR-08 | Observations, judgments, errors and bounded competence evidence | 11.2 |
| DR-09 | Proportionate capture, discovery, access, sharing, integration and assistance | 11.0–11.4; Chapters 12/14 |
| DR-10 | Rights-safe discovery, action, disclosure, history, concurrency, providers and disposal | 11.1–11.4; Chapter 14 |
These are responsibility families, not service boundaries or a feature count. Chapter 11 does not fully specify AI/provider or concurrency execution contracts. Reuse R02.11–13 and relevant later chapters; no claim every refinement has a new Chapter 11 acceptance case.

### 11.5.2. Semantic review of RV-01–12
Preserve every ID and existing definition; the following are candidate resolutions of overlaps already recorded in R02.15, not canonical edits or approvals.
| Review | Distinction / consolidation candidate | Remaining verification |
|---|---|---|
| RV-01 DR-09.1/.4 | One minimal capture behavior; progressive precision adds anchors and recovery when needed | physical book and web reference vs rich capture cost |
| RV-02 DR-02.2/.3 | One record distinction principle; .3 specifies transient selection/reference/annotation and derived output | lookup without persistence, same phrase from separate sources |
| RV-03 DR-04.1/.2/.3/.4; DR-10.3/.5/.7 | Common current authority/context principle; distinct retrieval, response and commit-order conditions | list/snippet/cache, tab switching, revocation race; no generic engine mandate |
| RV-04 DR-06.1/.2; DR-05.1/.3; DR-06.3 | Audience/grant vs destination/use vs reference/copy/shared edit; not membership | clarify prototype wording in canonical review; real revocation not proven by preview |
| RV-05 DR-03.1/.3/.4 | Provenance principle, different source-anchor and artifact-revision behaviors | ambiguous changed anchor vs fixed submitted version |
| RV-06 DR-07.1/.5/.10/.11/.12; DR-10.10–12 | Continuity conditional on actual retention/rights; eligible history, no blanket cascade or immutable personal data | category schedules, rights, provider and shared custody |
| RV-07 DR-06.5; DR-05.3/.6 | Revoke intended path; independent eligible copy/export distinct | current remaining grant and actual disposal obligations; no promise to recall bytes |
| RV-08 DR-07.7/.8; DR-05.5 | Expected revision, intended operation and business uniqueness independent | concurrent edit conflict, retry, separate resubmission, import outcome |
| RV-09 DR-04.4; DR-10.7; DR-07.9 | Origin context, protected ordering and truthful commit outcome separate | exact transaction/authorization contract, late response, unknown outcome; cancellation not rollback |
| RV-10 DR-08.1–4; DR-03.2/.5; DR-09.6/.9 | Evidence vs inference vs assisted artifact and intended learning/work | meaningful task conditions and feedback correction, no mastery from usage |
| RV-11 DR-10.2/.10; DR-04.6/10.9 | General purpose/retention governs AI context and actions | provider disclosure, child data, training/secondary use, current authority |
| RV-12 DR-07.6/10.6/10.12 | Restore reconciliation shared; disposal extends to derived/provider stores and truthful completion | test recovery and pending deletion against actual data inventory |
No new irreconcilable conflict found within these inspected definitions beyond previously recorded wording tensions and unresolved downstream assumptions; not exhaustive proof of consistency. All 12 remain review items pending R02.16 canonical decision; do not remove or alias IDs yet.

### 11.5.3. Two wording issues requiring explicit canonical review
R02.01 describes evidence as interpretation grounded in records; R02.08 distinguishes observation/evidence from inference. Proposed precise reading: evidence is an eligible retained observation relevant to a bounded claim; assessment/inference is a revisable judgment based on it. Retain historical text until reviewed; do not present the interpretation as canonical replacement. DR-06.1 contains 'simulated reference access'; this describes prototype behavior, not a production access contract. Proposed production reading: revocation ends the specified authorization path, with effective access and ordering governed by DR-06.5/10.7. Existing preview is not proof of authorization. Reuse both definitions with their recorded limits. R02.16 remains open.

### 11.5.4. Requirement gaps and review gate
| UC / issue | Existing coverage | Remaining decision or specification |
|---|---|---|
| UC-01/02 GAP | DR-09.2/.6 and DR-08.3 constrain useful daily content/assessment | Daily Signature, selection and deliberate review vs novelty windows; Chapter 12/learning review |
| UC-11 GAP | DR-08.1/07.7/10.2 plus 11.2 overlap example | measure eligibility, source precedence, interval overlap, correction, multi-device/timezone; no exact policy |
| UC-13 GAP | DR-09.6, ENG-11 | period, data inputs, missing/corrected data, meaningful recognition and privacy; no forced streaks |
| UC-20 GAP | DR-09.3/07.3 distinguish dynamic query and fixed assignment | reusable curriculum availability, self-paced/scheduled/guided/assigned distribution and actual recipient obligations; Chapter 13 |
| UC-54 GAP | related DR-04.2/06.4/07.8/10.10–12 | bounded participant identity/grant, learner vs account, guest expiry/submission, guardian rights; review BC-D31/TW actor assumptions and legal/security before real child data |
| UC-43 CONFLICT | BC-D31/TW-02 and source combined creation vs historical independent direction | decide Team/Workspace creation/cardinality and last environment |
| UC-34 PARTIAL | DR-01.4/02.2/03.2/05.5 plus 11.2 paper example | print, handwritten response, scan, feedback workflow; Chapter 13; no mandatory OCR |
| UC-50/51/53/55 PARTIAL | governance/context/identity principles in 9/10/11 | operation matrix, provisioning/eligibility, scoped naming and capability contracts |
These are existing coverage classifications, not a new exhaustive list of all functional gaps. Current crosswalk 55 UC, 18 DIRECT/30 PARTIAL/6 GAP/1 CONFLICT, unchanged. No status promotion based on additional prose. Retention schedules, actual export/import contract, review scope and recovery/deletion completion also unresolved. Chapter 11 improves semantic detail, not implementation status. Before implementing each admitted slice: define intent and purpose, link exact DR/UC, specify actor/context/conditions, positive/negative/failure/ordering outcomes, resolve or explicitly defer relevant gaps, obtain PO decision, implement, execute acceptance with pinned source/environment. Do not block useful independent slices merely because distant scope unresolved; applicable security/privacy obligations cannot be deferred.

### 11.5.5. Composite scenario walkthrough (synthetic, NOT_RUN)
Teacher uses authorized edition-specific curriculum in Team Workspace; publishes a bounded exercise for a pupil using a temporary session (UC-54 proposal only). Pupil submits V3, loses response, retries, then session expires. Correct interpretation: eligible source reference and fixed submission revision independent; retry reconciles the intended effect under current authority, no duplicate or unauthorized disclosure; expired session cannot access workspace or other results. Teacher reviews eligible V3; erroneous assessment can be corrected without treating valid prior observation as false. Later class ends: private work, submission, feedback, material and derived reports have distinct disposition. A request for export or deletion must respect actual subject/guardian authority, retention and source rights; no blanket copy or cascade. Trace DR-01.2, DR-03.4, DR-04.2, DR-06.4, DR-06.5, DR-07.2, DR-07.8, DR-07.9, DR-08.1, DR-10.7, DR-10.10, DR-10.11, DR-10.12. Unresolved actor identity, retention, retry, publication/assessment policy remain explicit. This extends C10 conceptually; does not modify R02.15 or assert guest support.

### 11.5.6. Handoff and status
Core VI: Học liệu, dữ liệu học tập, bằng chứng và quyền hạn có trách nhiệm riêng, được kết nối theo công việc thực tế. Sự tích lũy, tái sử dụng và vòng đời phải có mục đích, có nguồn gốc và hệ quả kiểm chứng được.
Core EN: Resources, learning records, evidence and authority retain distinct responsibilities connected through actual work. Accumulation, reuse and lifecycle require purpose, provenance and verifiable effects.
Chapter 11 consolidated as review draft. Canonical R02 remains source for DR; R02.16 and RV-01–12 open with candidate review dispositions above. All 77 DR remain PROPOSED; no runtime, user-study, legal, security or independent agent evaluation executed. No new UC, source, schema, Sheets or decision changes. Next 12.0 — Library, Module, Kit & Package: why reusable capability/composition differs from resource and workspace; minimum purpose/value and actual interaction examples, compare simple direct tool use. Read R02 ecosystem and existing Chapter 7/10/11; no automatic marketplace/plugin system or new entity per term. Carry UC-19/20/21/24/39/40/52/54/55 and unresolved compatibility, authority and data independence into review.
