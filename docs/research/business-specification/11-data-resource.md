# Chapter 11 — Data & Resource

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
