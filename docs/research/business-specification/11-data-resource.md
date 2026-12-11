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
