# Chapter 12 — Library, Module, Kit & Package

Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected base 728bfed5d6b7c993e3dfb3ad520960cadca450d7. Pure continuation; 55 UC unchanged. This chapter builds on [Workspace & Application Ecosystem](../R02-data-resource/workspace-application-ecosystem.md), [Chapter 7](07-language-learning.md) 7.14/7.15, [Chapter 10](10-workspace.md) 10.5/10.7, [Chapter 11](11-data-resource.md), and [Requirement Traceability](requirement-traceability.md). The earlier ecosystem text proposing User-owned shared workspace and independent workspace membership is superseded by BC-D31; its zero-to-many Team Workspace wording is not an accepted cardinality decision (UC-43). No new source/runtime capability or canonical requirement.

## 12.0. Library, Module, Kit & Package — Fundamental Concepts & Purpose

### 12.0.1. Human intent and rationale
The user wants an actual working environment, not merely a repository or settings screen (UC-21/39/40). A book reader may need pages, audio, lookup, highlights, review and return-to-work; writing may require drafting, revisions and feedback; a teacher with an established curriculum may need a reusable lesson experience rather than repeated manual assembly. Begin with these tasks. Language, Resource and Kit/Package are distinct responsibilities connected in a Workspace, as recorded in UC-35. The reason for reusable capabilities is to avoid repeated setup and enable coherent work across contexts, not to maximize the catalog or make every function a plugin. UC-52 requires evaluation against ordinary tools. The following vocabulary preserves the earlier ecosystem definitions as provisional.

| Concept | Responsibility | Example / non-equivalence |
|---|---|---|
| Language | Relevant language knowledge and roles in context | lexical sense, grammar pattern; not a tool or learner's mastery |
| Resource | Identified material or eligible reference | printed book, audio, article, curriculum; not a method or permission |
| Library | Discover and select eligible resources, capabilities, compositions and templates | catalog/navigation; not automatic access, marketplace or global private store |
| Kit | Reusable working capability or method, potentially substantial | reader, annotation, recorder, review, editor, exercise; not necessarily small UI widget |
| Package | Reusable coherent composition of capabilities and relevant configuration for an intent | Book Studio, exam preparation; not actual workspace, history, or entitlement |
| App / Module | User-facing experience for opening and using a capability or composition | a focused reader or multi-page studio; may be powered by one kit or a package; no required separate persisted entity |
| Workspace template | Reproducible starting configuration | not a live workspace, copied records, grants or account |
| Workspace | Actual owned working context with selected configuration, authority and lifecycle | personal reading or Team class, required for actual work (UC-51) |
| Activity and result | Actual use and attributable output/evidence | reading, note, recall attempt, submitted draft; independent of catalog definitions |
Module in UI/business discussion is not automatically the same as a Go module, service boundary or database entity. A Kit need not be a small primitive; a Package need not be larger on screen than a Kit. No mandatory hierarchy by size, number of functions, skill or proficiency. Some direct tools need no explicit add/installation step.

### 12.0.2. Alternatives and the value threshold
| Alternative | When sufficient | Limitation / cost |
|---|---|---|
| Built-in direct capability | open a book and read/annotate, write a draft | simplest starting point; repeated configuration may be costly when contexts differ |
| Reusable Kit | same reader, recorder or review method useful across contexts | needs a meaningful reusable contract, configuration and scoped data; premature wrapping adds effort |
| Package / template | several capabilities or settings repeatedly serve a coherent task | coupling, compatibility/version changes and setup; avoid mandatory bundles or duplicated tools |
| Extension ecosystem / marketplace | independent suppliers or deployment actually required | high security, compatibility, licensing, operation and discovery burden; defer, no such requirement admitted |
Choose the simplest option that supports the actual task. A capability can be built into BESCOM and still be discoverable; no requirement for dynamic code loading, package manager, user-created plugins, paid marketplace or third-party distribution. A Package of English reading and review need not create a new Workspace if existing context is appropriate; a template can provide optional starting configuration only. Do not manufacture new tables or catalog records merely to name the UI. Product experience can be app-like without independent application runtime.

### 12.0.3. Connection and actual working behavior
Conceptual sequence (not mandatory screens): discover eligible capability/resource or use an available one directly -> resolve intended workspace and authority -> configure only necessary inputs/method -> open appropriate App/Module -> perform actual activity -> retain eligible result and resume context. User chooses intent and applicable configuration; Team governance controls shared configuration where appropriate. Personal Workspace belongs exclusively to its owner; collective working environment through Team (BC-D31); no workspace_members reintroduced. Library visibility, enabled configuration, available runtime capability, source access, actor authority and readiness of inputs are distinct. A kit enabled in two workspaces does not merge private data, confer permissions or share learning progress. An app can reuse the same resource via eligible reference, or several apps may use it in the same workspace. Removing or changing the capability/Package must not silently destroy independent eligible outputs; incompatible historical state needs explicit handling rather than pretending compatibility. Actual version/compatibility/update and removal semantics deferred to later Chapter 12 contract review. AI optional, task-bound, no automatic action or cross-workspace context.

### 12.0.4. Concrete example — Book Studio (candidate)
Reference: earlier ecosystem records GrowMe provider listing observations (summaries/audio/highlights/recommendations/plans) inspected 2026-12-08. This session reopens internal research, not live provider documentation, feature/runtime test or efficacy evidence; do not claim copied functionality or use provider assets.
Learner intends to read an existing book for understanding and capture useful expressions. Minimal route: choose book or authorized reference, read in focused reader, save a note with source/page or location, resume later. No requirement to upload all pages or prepare exercises. If user wants more, candidate composition: reader + contextual lookup + annotations + optional vocabulary review, optionally audio if eligible representation exists. A Studio could have Today, My Library, Reader, Highlights and Reading Plan as meaningful views only where task warrants; it can feel like a complete application inside workspace. One meaningful activity may use several capabilities without leaving context: encounter a phrase, understand in passage, save an example, practice later. Data: original resource/version/reference, actual selected expression, personal note, reading position, practice attempt and feedback remain distinct. Reuse same reader in personal technical English or Team book study; scope actual work independently. Do not treat saved expressions as mastery or make review compulsory. A teacher could use same source for a bounded published practice only if authority, source rights and UC-54 guest actor/retention model are resolved.
Other candidate intents: Media Study (eligible podcast, player, transcript if available, shadowing); Writing Studio (draft, revision, feedback); Classroom (existing curriculum, lesson experience, delivery and submitted evidence). Read/Listen/Write/Speak are capability dimensions, not necessarily distinct modules, packages or workspace types. A single task may span several skills. Existing curriculum may be linked and used before transformation; no repeated assignment by implication (UC-20 remains GAP). No fixed product catalog or MVP chosen.

### 12.0.5. Requirement coverage and acceptance candidates (NOT_RUN)
| Case | Expected behavior | Existing trace / review gap |
|---|---|---|
| Open an existing book and begin reading | eligible workspace, direct capability, no mandatory catalog/setup/import | UC-51/23; DR-09.1; DR-09.4 |
| Use Reader in two environments | same reusable capability where appropriate, independent notes and records | UC-39; DR-04.2; DR-07.1 |
| One podcast supports multiple skills | eligible source reuse, actual work independently attributed, no resource duplication by skill | UC-21/23; DR-01.1; DR-05.3 |
| Use a Package in an existing workspace | explicit selected destination, only necessary configuration and dependencies, no automatic new workspace | UC-39/40; DR-05.3; DR-05.4 |
| Open a Studio with unavailable input/capability | truthful availability and useful permitted fallback; no false work-ready state | DR-09.8; DR-05.5; UC-55 |
| Remove a review capability after learning | eligible independent records remain; authority and compatibility reviewed | DR-07.1; DR-07.5 |
| Teacher uses an existing curriculum | selective reference/use; configuration not repeated daily merely to expose material | UC-19 PARTIAL; UC-20 GAP; DR-09.3; DR-07.3 |
| Guest opens published lesson | only scoped activity and eligible required capabilities; not access to full workspace/catalog | UC-54 GAP; DR-06.2; DR-06.4 |
| AI drafts configuration | suggestions distinct from application; explicit scope, current authority and provenance | DR-04.6; DR-03.5; DR-10.9 |
UC-21/39/40 remain PARTIAL: the existing conceptual model and DR cover resource provenance, scope, reuse and independence, but not exact capability/configuration/input/output contracts, package composition/version/compatibility or useful working experience acceptance. UC-55 PARTIAL, UC-19/24/52 PARTIAL, UC-20/54 GAP and UC-43 CONFLICT unchanged. Do not count chapter prose as a new canonical definition. 
Evaluation (UC-52): compare one actual reading task and return session using ordinary reader/bookmark/notebook, direct BESCOM capability and composed experience if needed. Measure meaningful first-action time, repeated setup, switching, source retrieval, recovery, correct context/authority and usable learning output; assess actual learning separately. Do not equate number of kits, saved records or time spent with value. No thresholds, user study, runtime or source-code audit performed.

### 12.0.6. Review boundary and handoff
Core VI: Library giúp khám phá năng lực và học liệu; Kit cung cấp năng lực tái sử dụng; Package tổ hợp theo mục đích; Module là trải nghiệm làm việc. Workspace kết nối chúng với hoạt động thực tế và dữ liệu thuộc đúng ngữ cảnh. Chỉ bổ sung tổ hợp và cơ chế quản lý khi mang lại giá trị.
Core EN: Library enables discovery; Kits provide reusable capabilities; Packages compose them for intent; Modules expose usable experiences. Workspaces connect these to actual activity and scoped records. Add composition and management only where justified.
Trace UC-19/20/21/23/24/35/39/40/50/51/52/54/55, BC-D03/04/31/32, DR-01.1/04.2/05.3/05.4/05.5/06.2/06.4/07.1/07.5/07.10/09.1/09.3/09.4/09.8/09.9/10.3/10.9; existing crosswalk not reclassified. No new IDs, approved architecture, source/schema/Sheets change or feature implementation. R02.16 remains open.
Next 12.1 — Library & Capability Discovery: distinguish personal/Team authorized resources, system-provided capability definitions, compositions/templates, discoverability vs authority and actual availability, direct opening vs explicit configuration, evaluate catalog necessity. Then 12.2 Kit and Module contracts, 12.3 Package composition and configuration/lifecycle, subject to review.

## 12.1. Library & Capability Discovery — Library & Skills

Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected base ad24f317bbf242b6c53fb2f07207f0b423920431. Pure continuation; no new UC. Reopened [R02 ecosystem](../R02-data-resource/workspace-application-ecosystem.md), [R02.06](../R02-data-resource/R02.06-organization-discovery.md), Chapter 12.0, user-context-register and requirement-traceability. Preserve BC-D31 correction. No new external inspection, source-code audit or implemented feature claim.

### 12.1.1. Human intent and responsibility
Discovery of a new resource, re-finding an existing resource, choosing a useful capability, resuming actual work and organizing a collection are distinct intents. Library is a logical authorized discovery/selection surface, not a physical store, mandatory taxonomy, marketplace or compulsory step before work. A person with an existing textbook may open the reader directly. A teacher can use already configured curriculum without selecting it again daily. A learner seeking a new activity may browse by intent, language, skill, topic or available media. Skills are human capability dimensions (reading/listening/writing/speaking and related knowledge), not four mandatory folders or four account types. The same resource and kit may support multiple skills. Do not equate the catalog of tools with assessed proficiency.

| Library view (candidate) | What can be discovered | Boundary |
|---|---|---|
| Resource Library | Authorized content, references, books, articles, audio, video, curricula, exercises | Existing DR identity/version/source rights; not a capability or universal content store |
| Application Library | Eligible built-in tools, Kits, Packages, templates and optional AI capabilities | Discovery of definition/experience, not entitlement or arbitrary code execution |
| BESCOM-provided offerings | Platform-curated content/capability metadata and usable offerings | Platform label does not imply free access, licensing or actual runtime availability |
| Personal Library | Individual's eligible resources and curated arrangements | Exclusive personal working scope; selective sharing distinct |
| Team Library | Collective eligible materials/configurations for members with current authority | Not all personal records or learner drafts |
| Workspace Library | View of relevant available/bound or explicitly selected eligible objects | No duplicate copy or new ownership merely because listed |
| External sources | Permitted manual references, links or integrations | Provider authorization independent; no required crawler/download or ingestion |
These are logical views/facets, not seven required pages, stores or owner types. Public catalog visibility differs from private resource access. Explicit wider search is optional, origin and current rights remain clear. Guest UC-54 may see only approved activity projection if that model is admitted; not a general library browser.

### 12.1.2. Candidate discovery contract
Show enough information to distinguish title/identity, purpose, provider/source, supported input or applicable language/skill, available experience, and meaningful prerequisites/limitations. Version only when relevant. Resource metadata, language level estimate, user interpretation and operational readiness distinct. Never infer proficiency from content type or usage. Provide complementary browse/search and optional filters rather than requiring all metadata first. Search by intent (read an article, practice listening, prepare lesson, revise text) and by resource characteristics; exact taxonomy/ranking remains open. Keep unclassified items discoverable. No forced feed, auto-classification or AI recommender. An optional saved collection is not a resource copy, permission grant or mandatory organizing ritual. Distinguish current context matches from explicit broader authorized scope; filter lists, counts, snippets, suggestions, previews and cached results at current authority. Delayed response remains bound to originating actor/context/query. No inaccessible name/existence leak; no private query history capture by default.

### 12.1.3. From discovery to actual work
| Action | Meaning | Not implied |
|---|---|---|
| Browse / Preview | Inspect eligible offering or sample | Actual practice, full source disclosure, workspace access or permanent record |
| Open / Use now | Resolve eligible workspace and invoke available direct capability | Mandatory separate installation, new workspace or global change |
| Add / Configure | Establish chosen capability/composition or eligible resource reference in explicit workspace if needed for recurring use | Copy all data, execute arbitrary code, automatic grant or enable in all workspaces |
| Pin / Favorite (optional) | Shortcut or preference | Availability, authorization, configured capability or lifecycle |
| Continue | Recover eligible unfinished work under intended context | Most recently viewed catalog item, or new activity by implication |
| Remove / Unconfigure | End association or configured use under authority | Automatic deletion of eligible outputs or source; exact dependency handling Chapter 12.3 |
Do not force add/configure before every use: built-in capability may be ready as-is. The destination must be explicit or unambiguous from existing context; if none eligible, establish/select before actual work (UC-51). An explicit unavailable destination never silently writes elsewhere. Team shared configuration requires appropriate governance (UC-50); a member using a tool need not be entitled to modify Team configuration. Repeated request must not duplicate the same intended binding/effect; separate deliberate configuration is distinct. Show missing inputs or unavailable runtime truthfully; offer eligible alternative without claiming success. Catalog preview/visibility, actor authority, configured state, input readiness and runtime availability are independent. No mandatory persisted state enum, install API, new roles or permission engine.

### 12.1.4. Task-specific selection examples
A learner wants to practice listening with a podcast. Find an eligible episode or enter an existing reference; discover player, transcript navigation (only if transcript available), shadowing or vocabulary review as applicable. A learner wants to read a physical book: title/page reference and note tool may suffice; don't force upload or audio. A teacher wants to use an existing curriculum: discover/reuse selected eligible lesson or module, configure only necessary resources, then distribute under the later Chapter 13 contract. Package preview can show included capabilities, relevant prerequisites and data implications; not copy a whole workspace. A user can directly open their configured Book Studio and resume instead of browsing the library again. Same names are disambiguated by eligible context/source/provider and stable identity (UC-55); do not silently merge or force unique display titles.

### 12.1.5. Daily discovery, recommendation and deliberate review
UC-01/02/03 require daily signature, new daily material distinct from deliberate review, and contextual skill/workspace recommendations. Library discovery does not itself fulfill them. Candidate distinction: Discovery finds material upon intent; Daily Signature is a short daily expression with linguistic value; Daily New Content provides relevant fresh content; Review intentionally reuses eligible prior items to support learning. Label reason for deliberate repeat where useful; do not count review as novelty or prevent purposeful repetition. Candidate scope inputs: target language, selected workspace purpose, requested skill, desired difficulty/time, permitted sources and actual history where authorized. Avoid unrelated private context, forced feed or AI generation. No approved timezone/date boundary, identity scope, content equivalence rule, repeat window, insufficient-content fallback, recommendation ranking or automatic scheduling; dedicated behavior review needed before implementation. Preserve UC-01/02 GAP and UC-03 PARTIAL. Optional suggestions must not crowd out the main intended task (UC-04). No learning efficacy claim.

### 12.1.6. Evaluation and acceptance candidates (NOT_RUN)
| Case | Candidate observable behavior | Trace |
|---|---|---|
| Existing book and reader ready | open directly within eligible workspace, no compulsory catalog/setup | UC-51/23; DR-09.1/09.4 |
| Podcast supports reading and listening | discover through both relevant facets, no duplicate content by skill | DR-01.3/01.5; UC-21 |
| Search term matches personal and Team titles | separate scope and IDs, no inaccessible results or metadata | DR-04.3/10.5; UC-55 |
| User finds unclassified article | complementary search/browse without mandatory taxonomy | DR-09.5 |
| Member sees kit but lacks shared configuration authority | use only if eligible; cannot modify Team settings by visibility | UC-50; DR-04.2/10.3 |
| Tool requires unavailable transcript | show missing input and permitted alternative; do not claim tool fully ready | DR-09.8; UC-39/40 PARTIAL |
| Add same intended package retries | explicit destination, no duplicate intended effect; no global enable | DR-05.3/07.8 |
| Switch workspace during search | stale response not shown in new context | DR-04.4 |
| Revoked resource or grant | exclude unauthorized snippets/counts/preview/retry disclosure | DR-06.5/10.5/10.7 |
| Return to unfinished essay after unrelated discovery | resume correct eligible draft, not last catalog preview | DR-07.3/07.4 |
| Daily new item matches prior item | distinguish deliberate review from unintended repeat; exact selection policy pending | UC-01/02 GAP; UC-03 PARTIAL |
| Guest opens published exercise | bounded material/capability only, no full library or hidden records | UC-54 GAP; DR-06.4/10.3 |
Compare direct opening, minimal browse/search and richer catalog using the same actual task. Observe time to first meaningful action, retrieval success, repeated setup, wrong-context selection, unnecessary configuration and source fidelity. Learning outcomes separate; no measured threshold or study. Security and rights correctness not optional tradeoffs. R02.06 already provides discovery rules; no new requirement ID.

### 12.1.7. Coverage and handoff
UC-18 DIRECT remains recorded for connected repositories, not completed implementation. UC-03/21/39/40/52/55 PARTIAL, UC-01/02/20/54 GAP, UC-43 CONFLICT unchanged. DR-01.3/01.5, DR-04.2/04.3/04.4, DR-05.3/05.4, DR-06.4/06.5, DR-07.1/07.3/07.4/07.8, DR-09.1/09.4/09.5/09.8, DR-10.3/10.5/10.7 support general boundaries. Catalog metadata, exact action semantics, capability readiness, daily novelty and recommendation require further specification. 55 UC / 77 DR unchanged; 18 DIRECT/30 PARTIAL/6 GAP/1 CONFLICT. No source/schema/Sheets changes, runtime, external-source revalidation or approval; R02.16 open.
Core VI: Library giúp người dùng khám phá, tìm lại và lựa chọn học liệu, năng lực phù hợp với mục đích; việc nhìn thấy, cấu hình và sử dụng là các hành vi khác nhau. Không bắt buộc quản trị thư viện trước khi làm việc.
Core EN: Library supports purposeful discovery, retrieval and selection of resources and capabilities; visibility, configuration and use are distinct. Catalog management is not a prerequisite for work.
Next 12.2 — Kit & Module: Capability Contracts. Clarify inputs, supported operation, output, configuration, actual activity, state, permissions and reusable behavior with concrete Reader/Review/Recorder examples. Do not equate UI modules with technical services. Keep daily discovery gaps open for a bounded behavior review later in Chapter 12.
