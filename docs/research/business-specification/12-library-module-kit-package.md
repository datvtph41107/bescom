# Chapter 12 — Library, Module, Kit & Package

**CURRENT READING RULE:** Current product baseline: Chapter 12 consolidated at 12.17; 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT), 23 BR, 77 DR; all acceptance NOT_RUN. Six core concepts: Module (provided experience/capability), Workspace (owned working context and purpose), Resource (material/reference), Library (authorized discovery), Kit (independently useful practice), Package (optional reusable setup). Four responsibility viewpoints: Platform, System, Composition, Working environment. Common semantics and capabilities; independent scope, content, config, activities and records. No mandatory Package, specialized Module or new entity per noun. UC-43/51/54 and R02.16 remain open; no implementation authorized. See 12.17 and [BR baseline](business-requirements-baseline.md); conflicting earlier proposals and checkpoint instructions are historical.


Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected base 728bfed5d6b7c993e3dfb3ad520960cadca450d7. Pure continuation; 55 UC unchanged. This chapter builds on [Workspace & Application Ecosystem](../R02-data-resource/workspace-application-ecosystem.md), [Chapter 7](07-language-learning.md) 7.14/7.15, [Chapter 10](10-workspace.md) 10.5/10.7, [Chapter 11](11-data-resource.md), and [Requirement Traceability](requirement-traceability.md). The earlier ecosystem text proposing User-owned shared workspace and independent workspace membership is superseded by BC-D31; its zero-to-many Team Workspace wording is not an accepted cardinality decision (UC-43). No new source/runtime capability or canonical requirement.

## 12.0. Library, Module, Kit & Package — Fundamental Concepts & Purpose

### 12.0.1. Human intent and rationale
The user wants an actual working environment, not merely a repository or settings screen (UC-21/39/40). A book reader may need pages, audio, lookup, highlights, review and return-to-work; writing may require drafting, revisions and feedback; a teacher with an established curriculum may need a reusable lesson experience rather than repeated manual assembly. Begin with these tasks. Language, Resource and Kit/Package are distinct responsibilities connected in a Workspace, as recorded in UC-35. The reason for reusable capabilities is to avoid repeated setup and enable coherent work across contexts, not to maximize the catalog or make every function a plugin. UC-52 requires evaluation against ordinary tools. The following vocabulary preserves the earlier ecosystem definitions as provisional.

| Concept | Responsibility | Example / non-equivalence |
|---|---|---|
| Language | Relevant language knowledge and roles in context | lexical sense, grammar pattern; not a tool or learner's mastery |
| Resource | Identified material or eligible reference | printed book, audio, article, curriculum; not a method or permission |
| Library | Discover and select eligible resources, capabilities, compositions and templates | catalog/navigation; not automatic access, marketplace or global private store |
| Core capability | Common default interaction where compatible | read, contextual lookup with phonetics/audio, highlight, save, notes, resume |
| Kit | Independent reusable practice/work experience where distinct configuration is useful | flashcards, writing, speaking, quiz; not every basic operation or method |
| Package | Reusable coherent composition of capabilities and relevant configuration for an intent | Book Studio, exam preparation; not actual workspace, history, or entitlement |
| Module | Prepared specialized app-like experience | Books catalog + prepared reading workflow; no mandatory separate Application entity |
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

## 12.2. Kit & Module — Capability Composition and Contracts

Status: DRAFT / UNDER REVIEW; 2026-12-11; inspected base ce50b11d7e465e879a021ad98ce39d8b39231c31. UC-56 direct user question: "kết hợp và được hiểu thế nào, nếu họ học tất và nhiều hơn các phương án." Interpret as evaluating open-ended combinations of skills, methods, resources and capabilities, including all four skills, rather than fixed catalog alternatives. This is a clarification of UC-21/24/39/41, not approval of unrestricted arbitrary composition or a workflow engine. Reopened [R02 ecosystem](../R02-data-resource/workspace-application-ecosystem.md), [Chapter 7](07-language-learning.md) 7.8/14/15, Chapter 12.0/12.1, UC register and crosswalk. BC-D31 correction retained.

### 12.2.1. Independent dimensions and actual intent
Reading, listening, writing and speaking are human activity/skill dimensions, not mutually exclusive workspace types, modes or exhaustive catalog categories. Language knowledge includes vocabulary, grammar, pronunciation, meaning and usage; translation, interaction, mediation, presentation, research and feedback may be meaningful activities beyond four labels. A task may involve multiple skills with uneven evidence; selecting all does not imply equal proficiency, mandatory daily coverage, or executing every tool. Distinguish intent/goal, target/support/content language, skill, method, resource, capability, configuration, actual activity and evidence. A user may choose one, multiple, all four, or other relevant activities and methods in one eligible Workspace. Personal or Team ownership is independent of that combination; separate contexts only if purpose, authority, configuration or history warrants. No separate Package for every subset or combination, no arbitrary numerical maximum chosen. A filter selection (e.g. Listening in 12.1) is a discovery view, not a constraint on work. "All" in catalog means no selected skill filter, not install all or attempt every skill. Exact navigation/filter behavior remains proposed.

### 12.2.2. Reusable capability contract (candidate)
A Kit is reusable work capability or method; Module/App exposes a usable experience, may expose a Kit or coherent Package. Contract means meaningful business boundary, not a Go interface, table, microservice, plug-in API or universal JSON payload. Define only relevant parts per actual capability: purpose, compatible input and source/version, permitted operations, minimal configuration, necessary prerequisites, actual outputs and their scope/provenance, optional resumable state, relevant authority, unsupported/failure/retry behavior and acceptance. Each may support multiple media/skills; compatibility is based on task and actual inputs, not only labels. No universal input/output conversion. A built-in direct function can satisfy contract without explicit catalog installation.
| Candidate capability | Input and action | Output / scope and limits |
|---|---|---|
| Reader | Eligible text/representation or physical-book reference; read, select, annotate | Optional source anchor, private/shared authorized note, meaningful resume position; no proof of comprehension from opening |
| Player / transcript | Eligible audio/video, transcript only when available; replay, select segment, align when established | Optional position/segment, annotation or listening attempt; no invented transcript or mandatory download |
| Lookup / language knowledge | Word/phrase and relevant context; inspect sense/usage | Reference or explanation, optional saved occurrence; not automatically mastery or new source copy |
| Recorder / speaking practice | Deliberate user recording, optional prompt and reference audio | Audio artifact, optional derived transcript/feedback with provenance; no background recording, no ASR error treated as pronunciation fact |
| Writing editor | Task/prompt, source/reference or draft; write and revise | Actual version, optional feedback and submitted revision; original and assisted work distinct |
| Review | Eligible selected knowledge/previous attempt plus intended method | Practice response, observed result and bounded inference; no required scheduler, no fixed mastery state |
| Exercise / assessment | Actual task, criteria and relevant allowed inputs | Separate attempt, submission, feedback; authority/conditions and version retained where needed; not universal score |
Outputs become resources only when suitable and authorized, not automatic public sharing. A teacher may configure shared method, but learner actual records remain attributable; private drafts distinct. A guest under UC-54 candidate may only use capabilities in bounded published activity, not full Module navigation; authorization model remains GAP. AI optional, authorized transformation and actual output/assistance recorded where needed.

### 12.2.3. Ways to combine — no fixed sequence
| Composition | Example | Boundary |
|---|---|---|
| Independent coexistence | Reader, speaking recorder and writing editor in one Workspace | no requirement to chain them |
| Shared resource/context | Podcast and transcript used for listening, reading, lookup and notes | eligible reference reuse, not duplicate per skill |
| Sequential handoff | Read article -> write summary -> speak about it | explicit input/target; only necessary dependency, no obligatory full sequence |
| Iterative work | Record -> listen back -> revise -> record again | retain meaningful revisions, not overwrite earlier evidence |
| Alternative method | Dictation OR shadowing, or both when useful | choice depends on learner purpose; no mandatory stages |
| Parallel / complementary tasks | Read related article while partner prepares audio discussion | only where compatible; no double-count person-time or infer attention |
| Reusable composition | Package combines useful defaults for recurring study | optional, not sole way to configure or execute |
UC-24: tasks may be performed independently, ordered or combined when actual dependencies permit. Same capability may appear in multiple compositions with context-specific settings; distinguish shared definition, chosen configuration, independent actual use. No requirement for generic DAG, automatic workflow execution or plugin marketplace. Combining may mean simple navigation or selected inputs passed explicitly, not automatic background execution. If one capability already provides sufficient experience, use it directly. Do not enumerate combinatorial packages for every skill subset. Adding or changing a method preserves eligible earlier outcomes; dependency/compatibility and configuration lifecycle reviewed in 12.3.

### 12.2.4. Integrated example and alternative paths (synthetic)
Topic technology/AI; eligible podcast, actual transcript and related article. Learner listens first without transcript, checks a segment, reads article, selects useful expression with source, writes own response, records oral opinion, revisits errors later. Vocabulary/grammar/pronunciation may be explored across any stage. This is one possible integrated task, not required curriculum. Another learner can begin with article, skip audio, write only, then later record or review; another may focus on listening and shadowing; another may combine translation, discussion and presentation across separate resources. A teacher can organize a shared task with required outcomes while allowing individual method choice within constraints. Skill labels describe aspects of actual work and evidence, not separate data copies. A response can evidence both writing and vocabulary within conditions; record the actual artifact once and link eligible observations. Do not infer four skills practiced because four tools enabled. Preserve provenance, known assistance and source/version for each relevant outcome; no automatic transfer of private notes or cross-workspace progress. If transcript absent, listening remains possible if audio available; unsupported transcript task must not masquerade as completed. If recording unavailable/denied, writing may be an explicitly chosen alternative, not automatic fulfillment of speaking requirement. 

### 12.2.5. Evaluation and acceptance candidates (NOT_RUN)
| Case | Candidate observable boundary | Trace |
|---|---|---|
| User chooses all four skills in one Workspace | eligible tools coexist; no four mandatory workspaces or forced all-in-one Package | UC-39/41/56; DR-09 |
| User adds grammar, pronunciation or translation | represent relevant purpose/capability without fixed four-label restriction | UC-41/56; DR-01.3 |
| One podcast and transcript used across tasks | source reused with independent actual outputs | DR-01.1/05.3; UC-21 |
| Reading result used in writing and speaking | explicit eligible context handoff, distinct actual evidence, no duplicated artifact by skill | DR-03.2/04.2/08.1 |
| Learner skips/reorders optional activities | preserve actual prerequisites and teacher constraints; no unnecessary completion gates | UC-24/56; DR-09 |
| Transcript missing or recorder unavailable | truthful readiness; valid alternative only by intent, no false skill completion | DR-09.8; UC-55 |
| Two packages reuse reader | one reusable definition where appropriate, distinguish settings/usage and independent records | DR-05.3/07.1; UC-39 |
| User removes capability after task | eligible independent work remains; dependencies and rights reviewed | DR-07.1/07.5 |
| Teacher configures integrated lesson | authorized shared configuration, separate learner attempts; no unrestricted private access | UC-50; DR-04.2/07.2 |
| Guest enters published exercise | only eligible activity projection; no broader library or workspace permission | UC-54 GAP; DR-06.4 |
| Learner uses AI correction | actual original and assisted result distinguished; no mastery from output | DR-03.5/08.1/08.4 |
Compare same meaningful integrated task with ordinary external tools, direct BESCOM tools and a reusable composition. Measure context switching, setup and handoff effort, missing input/incorrect scope, recoverability and useful results; measure learning outcomes separately. More tools/skills does not imply higher effectiveness. No thresholds, empirical study or runtime tests. 
### 12.2.6. Coverage and handoff
UC-56 PARTIAL: explicit user clarification of multi-skill/open-ended composition. UC-21/24/39/40/55 remain PARTIAL, UC-41 DIRECT is classification direction not composition implementation. DR-01.1/01.3, DR-03.2/03.5, DR-04.2/04.4, DR-05.3/05.4, DR-07.1/07.5, DR-08.1/08.4, DR-09/09.8 cover general boundaries; actual composition, compatibility, state and method/teacher constraint semantics remain open. UC-20/54 GAP and UC-43 CONFLICT unchanged. No new canonical DR, accepted architecture or code/schema/Sheets change. R02.16 remains open.
Core VI: Năng lực có thể tồn tại độc lập hoặc phối hợp theo mục đích, đặc tính học liệu, điều kiện và phương pháp thực tế. Người học có thể kết hợp nhiều hoặc toàn bộ kỹ năng mà không bị giới hạn bởi danh mục Package cố định; kết quả luôn phản ánh hoạt động thực tế.
Core EN: Capabilities may coexist or compose around intent, resource properties, conditions and methods. Multi-skill work is not limited to predefined packages; evidence remains grounded in actual activity.
Historical planned next (superseded by 12.3–12.11): Package Composition & Configuration Lifecycle: assess predefined/user-configured combinations, reuse and dependencies, add/update/remove, compatibility, template vs actual workspace, conflict handling and acceptance. Do not require a generic workflow or package manager.

## 12.3. Learning Value & Domain Semantics

Status: DRAFT / UNDER REVIEW — 2026-12-11. Consolidated from the current conversation, sections 12.3–12.11; not an accepted architecture. This continuation replaces the earlier planned 12.3 composition-only agenda. Retain 12.0–12.2 as historical research; the refined interpretation in 12.11 governs this draft.
User explicitly challenges self-defined relationships without demonstrated learning value. Start from human purposes: understand, remember, communicate, apply and improve. Reading/listening, writing/speaking, language knowledge, deliberate practice and feedback are distinct but can overlap. A learner using a paper book and notebook may need no Package. The value hypothesis is continuity: fewer repeated setup steps, preserved context, selective reuse of material and actual learner output, and focused work. Compare with ordinary tools; no empirical superiority claim.
Language knowledge is distinct from Resource, Method, Capability, Activity, Artifact, Evidence and Progress (Chapter 11). A Method such as retrieval practice or shadowing is not software. A saved word is not evidence of mastery. A recording is not inherently evidence of good speaking. Each named abstraction must solve a user problem; no entity/table/API solely to represent terminology.


## 12.4. Domain Relationships & Learning Lifecycle

Conceptual relationship (not storage schema):
Actor + intent → eligible Workspace → actual working context (resource, method, compatible capabilities) → activity → learning records / artifacts → eligible evidence and reflection → next activity.
Library assists discovery; Package assists repeatable setup; Module provides prepared experience; Kits support independent practice. They do not themselves produce learning results.
Example: read an article → save “make a reservation” with source → encounter the phrase in audio → write an original sentence → practice speaking → recall later. Same linguistic sense can be linked to multiple contexts and independent attempts; do not clone knowledge by skill or infer competence from encounters. Grammar, vocabulary, pronunciation, translation and interaction are not restricted to four fixed skill categories. Learner chooses order, subset, alternatives and repetition. Source, selected material, actual output and judgment remain distinct.
Personal and Team use authorized shared materials while keeping contextual activity attributable and appropriately scoped. BC-D31, UC-43 and UC-51 remain unchanged: Personal Workspace exclusively owned by individual; collective work via Team; no workspace_members or unapproved Team cardinality.


## 12.5. User Intent & Workspace Formation

Intent has different timescales: long-term goal (workplace English), approach (books/podcasts), daily goal (30 minutes), activity intent (understand a dialogue), immediate action (lookup). A change in intent does not automatically create a new Workspace.
Daily scenarios: find new content, resume book, look up unfamiliar expression, save for later, listen during a break, write a diary, record a response, revisit mistakes, review progress, learn with a friend, change method, practice for five minutes. Each action should require only necessary preparation.
Workspace formation: (1) minimal start with purpose/language and eligible resource; (2) prepared Module or optional Package; (3) hybrid/adaptive setup. Example: day 1 book and notes; day 3 saved vocabulary; day 7 retrieval; day 14 podcast/recording; day 30 regular study routines; later reuse a suitable setup for another language without copying history. Illustrative, not prescribed schedule.
A complete Workspace is sufficient for its owner's intent, not a mandatory inventory: purpose/settings, eligible resources, available core and selected practice capabilities, optional compositions and plans, actual work/history. Resume work without repeated catalog navigation. Team configuration is governed separately; do not grant authority by adding a tool. User requests clear behavior, lifecycle and formation rather than merely a visual layout.


## 12.6. Workspace, Library & Resource Relationships

Three primary user concepts: Workspace = where I work; Library = where I discover and select; Resource = what I study or use as material. Library is a logical catalog/view, not universal owner or mandatory screen. Library may expose eligible resources, Modules, independent Kits and optional Packages, including BESCOM-provided, personal, Team and permitted external offerings. No universal private store or marketplace.
Relationship types must not be conflated: User/Team → Workspace (ownership); book → chapter (content composition when present); Package → kit/configuration references (composition, not ownership); Workspace → Resource (authorized use/reference); Library → eligible offering (discovery); Module → specialized catalog and prepared capabilities (experience); Activity → output (production).
Example: Book Study and Podcast Study share compatible dictionary/review capability definitions; different settings or working contexts remain distinct where needed. Do not copy underlying tools or all learning records simply because two offerings reference them. No rigid Workspace → Package → Module → Kit → Resource chain. Navigation tree is not storage or permissions.


## 12.7. Resource Composition & Ownership

Apply Chapter 11.1, not a competing Resource model. A book may have chapters/units/pages; podcast series episodes/time segments/transcript; course lessons/tasks; user-created articles/exercises/collections. Structures vary; no mandatory decomposition. Identity, edition/version, representation (paper/PDF/EPUB/audio), source/locator, segment and actual use are distinct. A paper book can be referenced by title/page; a PDF can be used as eligible file. Same title or bytes do not establish all identity/rights dimensions.
Personal, Team and platform scope are distinct from source rights. One authorized source may be used in multiple Workspaces while actual notes/attempts remain independently attributable. A selected highlight or authored artifact may serve as practice input without automatically becoming public or copying entire original.
Actions: reference/open; import permitted content; add to collection (organization); select/attach for a specific Workspace; copy/fork (new independently managed artifact with lineage); derive (new content with provenance); share/publish (bounded authority); remove association; archive/delete under authority/retention. No blanket cascade or automatic transfer. Preserve eligible outputs and source provenance when access/availability changes.
Collection = organization of materials (e.g. ten books); Package = repeatable arrangement for work. A collection of 100 readings alone does not justify Package.


## 12.8. BESCOM-provided Modules & Learning Ecosystem

User example: a GrowMe-like complete experience for learning English through a system-provided book treasury. Treat it as a large Module (app-like product experience), rather than require both Application and Module entities. Earlier 12.8 assistant proposal to separate Application was exploratory and superseded by user preference and 12.11 consolidation. No current provider feature verification, asset reuse, licensing claim or copied product.
Books Module: curated eligible book catalog, discovery, book detail, open/resume, prepared reading experience, per-book saved words/sentences/notes/highlights and useful optional plans. May include legitimate summaries or audio when available. Other potential modules: podcasts, movies, writing studio, exam preparation; illustrative not committed catalog. BESCOM Content Library is the shared discovery of eligible platform content, whereas Books Module offers specialized selection and work; both may reference the same material, without duplicate storage or implying access rights.
A Module may compose preconfigured capabilities and resemble a Package in composition; its differentiating purpose is a ready-to-use product experience around a domain, often including curated resources, content discovery and working navigation. Package is repeatable setup, not necessarily independent product or catalog. No required separate Application tier.


## 12.9. Personalized Learning Composition & Handoff

User scenario: choose a book in Books Module, read and capture words, sentences, passages; do not have to follow BESCOM's prescribed learning system. After or during reading, select saved material for a chosen Workspace and organize flashcard review, rewriting sentences, speaking, rereading, and an intentional grammar progression with multiple-choice practice. Book-specific records retain original source/context; further practice has its own intent, attempts and results.
Flow: Book resource → book context (read/lookup/highlight/save) → selected eligible learning material → chosen destination Workspace → practice using flashcard/writing/speaking/quiz or direct rereading → independent attempts, feedback and future review. Within same Workspace selection/reference can suffice; different Workspace requires explicit eligible destination, authority and transfer/reference semantics. UC-51 applies to Module work too: resolve eligible Workspace before actual work; Module/book context is not a new owner or mandatory Workspace type. No invisible cross-workspace aggregation, forced export, or transfer of private history.
Grammar is knowledge domain; grammar lesson/question is Resource; multiple-choice is question format; Quiz is reusable practice capability; learning plan establishes order/time/objectives; actual attempt is evidence candidate. Flashcard definitions/decks and answers/recall attempts distinct. Writing a copied sentence is not same as independent composition; read-aloud listening vs recorded speaking distinct. A Package can combine methods, compatible practice capabilities, selected input rules/defaults and optional plan template for repeat use; a live plan and actual records have independent lifecycles. No requirement to save a Package for every one-off combination or four-skill subset.


## 12.10. Prepared Experience, Import & Reading Context

User describes two entry paths: Books Module offers many books and prepared local reading/capture; imported PDF or documents become eligible Workspace resources and user can extend working experience as needed. Earlier hypothesis that the import is empty of all tools and users must manually add basic tool/extension/package is superseded by final 12.11 clarification. Preview/open supported material directly; no mandatory install/setup to read.
Book context: source/version and local reading position, selected word/sentence/passage, lookup, highlight, notes and saved selections; continue later. PDF context: supported representation, same reusable reading capabilities when compatible. User can choose dictionary lookup with meaning, IPA/pronunciation playback, contextual usage and explicit save without leaving current passage; do not retain every transient lookup.
Optional advanced reading experience requested: read aloud with sentence/word tracking, start/pause/stop, seek/skip and progress, synchronized highlighting indicating current spoken location, possible speed selection. Distinguish pronunciation of a selected word from full-text read-aloud and from actual learner speaking. Support depends on extractable text, language/voice availability, actual alignment and rights; scanned PDF may require optional recognition, mismatched edition/transcript or unavailable audio must be truthful; no fabricated synchronization. Controls/settings should be discoverable in reading context; no mandatory independent Extension entity. Suggest compatible extra capabilities only when useful, not repeated setup or automatic enabling. Do not force whole-document AI extraction.
After reading ends, user can organize selected material, choose methods, schedule activities and optionally retain reusable composition. Read completion is not mastery and not a prerequisite for further practice. Direct rereading is core; dedicated recall, composition, speaking and assessment produce separate outputs. Reopen book and use earlier references where authorized. Remove/replace a capability without silently deleting independent eligible records; review compatibility and dependencies before changing setup.


## 12.11. Capability Consolidation — Latest working interpretation

User's final correction: whenever reading anything, lookup and highlighting should already exist; dictionary lookup naturally includes pronunciation/phonetic transcription, audio and ability to save. Previous tool/kit/extension hierarchy overloads the user. Treat common language-learning interactions as coherent default capabilities, not installable products. This supersedes proposed manual setup of basic reader/lookup/highlight in 12.10 and refines earlier Kit examples in 12.0–12.2. Distinguish the following by responsibility, not size.
Workspace — actual owned working context, scope, settings and lifecycle.
Library — discover and select eligible offerings; no ownership/entitlement implication.
Resource — identified learning material or eligible reference; independent from method and tool.
Module — prepared specialized learning experience, e.g. Books with curated catalog and default workflow.
Core Capability — shared default interaction used wherever compatible: open/view, navigation, lookup (contextual meaning, pronunciation/IPA and audio if available, explicit save), highlight, bookmark, notes, search, resume. No separate catalog item/configuration prerequisite for each basic function. Availability must reflect resource, language, rights and actual support.
Kit — reusable independent practice/work experience where separate selection/configuration provides value: e.g. Flashcards (recall), Writing (draft/revise), Speaking (record/practice), Quiz (questions/attempts). Could still be built in and directly accessible; not mandatory install or database entity.
Package — optional reusable configuration of compatible materials, capabilities and methods; can include plan template. Only introduce if it reduces repeated setup or makes a coherent learning arrangement reusable. Not a mandatory container for Kit, Module or Resource.
Tool — descriptive term for specific operation. Extension — optional expansion behavior, not currently independent managed domain object; read-aloud/word tracking can be advanced settings of reader. Application — describes app-like Module, no separate mandatory abstraction. Method — how one learns; Learning Plan — organized intended activities over time, not actual history; Working Context — resource and current work settings, conceptual not necessarily persisted entity.
Core rule VI: Không biến khả năng tùy biến thành nghĩa vụ cấu hình. Đọc và tra cứu mặc định khi tương thích; luyện tập độc lập và tổ hợp có giá trị được tổ chức theo intent; dữ liệu giữ ngữ cảnh và nguồn.
Core EN: Ready-to-use compatible core capabilities, optional independent practice, reusable composition only when useful, provenance-preserving continuity.
Concept map:
BESCOM → Library (discover eligible Module/Resource/Kit/optional Package)
Module (prepared specialized experience) + imported Resource → eligible Workspace / resource working context → shared Core Capabilities → captured selections / records → authorized chosen Workspace practice → optional Kits + plan / reusable Package → actual results → further learning.
No rigid ownership tree or mandatory install path. Source licensing, rights, failure states, cross-context transfer, identity, Team governance, compatibility and configuration changes require further contract review. No plugin runtime, generic DAG, marketplace, auto-processing, approved schema or source change.
Evaluation candidates (NOT_RUN):
C01 Open system-provided book: begin reading with compatible core defaults; no installation.
C02 Import readable PDF: open/lookup/highlight directly; distinguish successful import from operational readiness.
C03 Scanned PDF: clear limitation and permitted recognition option; no fake selectable text or synchronized audio.
C04 Lookup word: coherent context/meaning/IPA/audio/save interaction where supported, no separate basic kits; unsupported pronunciation honest.
C05 Enable continuous read-aloud: correct start/pause/stop/seek/position and actual tracking only if compatible; listening not recorded speaking.
C06 Finish book or stop midway: preserve position and eligible selected words/sentences/notes; no forced completion.
C07 Select saved words for flashcards in same Workspace: reuse eligible references and record independent recall.
C08 Select sentences for writing and speaking in chosen different Workspace: explicit target and rights, provenance, separate attempts; no implicit private-history transfer.
C09 Add grammar topics and multiple-choice questions: independent domain/content/format/practice/plan; no fixed skill bundle.
C10 Combine multiple methods/kits with optional plan; can work without saving Package.
C11 Save/reuse useful setup with another book or language: config only by default, no automatic transfer of prior personal data, verify compatibility.
C12 Shared dictionary in Books and Podcast: reuse common implementation/definition where compatible; not duplicate records or grant access.
C13 Remove Package/tool or resource association: preserve eligible independent outcomes; resolve actual dependencies/rights.
C14 Team uses approved resource: individual/private/Team records appropriately scoped; no workspace_members.
C15 Compare against book/notebook/external apps: measure first meaningful action, context switching, repeat setup, correct attribution, recoverability and usable outputs; assess learning independently.
Coverage: UC-57–60 PARTIAL; previous 56 assessments preserved. Existing DR families remain unchanged; no new canonical requirement ID, no executed acceptance. R02.16 open; UC-43 CONFLICT, UC-20/54 GAP unchanged. Paused by user at 12.11; review baseline governs future work. 12.12 remains a possible future topic, not authorized now.

### 12.11.2. System Module, authoring and Workspace reuse — UC-61

Status: USER_DIRECTION on separation and reuse; detailed operating contract PROPOSED. 2026-12-11. No 12.12 continuation or architecture implementation.

**User intent:** BESCOM develops substantial system Modules independently of individual Workspaces: Books, Quiz/Quizlet-like authoring, Slides/Presentation, exam authoring, assessment/scoring, IELTS materials and curated supplementary thematic offerings. A User can create a reusable quiz inside a system Module, save it, then use it in selected Workspaces. Shared concepts and capability infrastructure should be consistent between Module and Workspace, not rebuilt separately. Examples are desired product directions, not feature claims about named external products or committed catalog.

**Responsibility boundaries**
- System Module: BESCOM-provided specialized product experience and domain capabilities; can provide discovery, authoring, preview, validation, resource management, execution or assessment depending on its purpose. A Module need not have a curated catalog (e.g. authoring studio), and is not inherently a Package, Workspace, owner, or separate deployed service.
- Resource: authored or provided reusable artifact (Quiz Set, Question Bank, Slide Deck, Exam Paper, Rubric, Book, permitted excerpt). Separate definition from version, representation, source rights and actual use. BESCOM owns/provides the capability; authorship, custody, rights holder, and authorized scope of each artifact may differ. User/Team/platform resources not automatically public.
- Library: logical authorized discovery and selection, including artifacts produced through Modules. Personal/Team collections and platform catalog can reference same eligible artifact; no grant from listing.
- Workspace: actual purpose-specific work scope, role/authority, local arrangement, references or permitted independent copies, assigned activity, schedule, attempts, presentation session, submissions, grading outcomes and progress. It can invoke Module capabilities in context (embedded or linked UX not decided), without recreating editor, player, quiz runtime, scoring mechanism or cloning entire Module. User may open same Module from different Workspace contexts; actual records and authorization remain separate.
- Shared capabilities/infrastructure: common content identity, versioning/provenance, authorization, catalog/search, supported format/rendering, save/resume, evaluation contracts and actual activity attribution. Specialized authoring/running/assessment belongs to corresponding domain capability; shared semantic contracts do not require one universal resource schema, one engine, plugin framework, microservices or separate UI app. Language lookup/highlight remain compatible defaults. Tool/Extension descriptive; Kit independently useful practice capability; Package optional reusable composition, may reference Module capabilities, artifacts, settings and plan templates. Topic Collection = set of material; not automatically Package; a supplied thematic package adds purposeful reusable organization. A Module may supply several Packages or use none. No mandatory Module→Package→Kit→Resource ownership tree.

**Authoring scope and UC-51:** user explicitly wants Module separated from destination Workspace and save-before-use. Need not create/choose target learning Workspace before creating a reusable resource. Distinguish authorized authoring context (creator and User/Team/platform custody) from later destination Workspace; do not make Module an owner or allow unscoped mutations. Existing UC-51 says actual work needs an eligible Workspace. Whether authoring in Module resolves an existing authoring Workspace or is permitted as explicit User/Team resource-management context outside Workspace is an open boundary decision, not silently overridden. Until decided, actual learning/teaching work must resolve eligible Workspace; current research does not impose a new authoring Workspace or blanket permission to work outside one. Navigation access and persistence authority are separate.

**Example lifecycle:** teacher opens Quiz Studio → creates ten questions/quiz definition → validates and saves authorized reusable Resource (draft/usable release distinction when meaningful) → Library or direct selection → selects eligible class Workspace, chooses reference to a specified version or permitted independent copy → configures activity (audience, time, mode, settings) → learners execute Quiz → independent attempts/answers → assessment tied to actual attempt, resource version and criteria → feedback and follow-up. Another Workspace may use same quiz with different settings and learners. Source updates must not silently rewrite delivered attempts or scoring. Reuse does not imply transferring answers or private history. A teacher can edit an eligible quiz after opening it from Workspace if authorized, using same capability; edit shared definition vs local copy must be explicit. Do not require going to Library or leaving Workspace for every edit.
 
| Module (illustrative) | Reusable Resource | Workspace use | Actual output |
|---|---|---|---|
| Books | Book, authorized excerpt | Reading, review and selected practice | Reading state, saved words, notes |
| Quiz Studio | Quiz Set, Question Bank | Self-study/assignment/practice | Attempt, answers, feedback |
| Slides Studio | Slide Deck, permitted media | Present, explain or speaking practice | Presentation/session, recording if selected |
| Exam Studio / IELTS | Exam Paper, passage, audio, question set, answer key | Mock exam or targeted practice | Submission/attempt under actual conditions |
| Assessment | Rubric, criteria, evaluation template | Evaluate eligible submission/revision | Score/feedback with criteria/version/evaluator |
| Thematic offering | Topic Collection or optional Package (e.g. Travel English) | Combine selected material and learning approach | Independent practice results |

Quiz definition ≠ assignment/activity ≠ attempt ≠ score. Slide deck ≠ presentation event. Exam paper ≠ exam attempt ≠ assessment result. Rubric is reusable criteria; grading capability is not the score. Protected answer keys and assessment data are not ordinary learner-visible resource content. Teacher authority to score does not confer blanket access to private drafts. Personal and Team records and shared content grants remain distinct under BC-D31. Teaching/assessment detail deferred, no Chapter 13 continuation.

**Business acceptance candidates (NOT_RUN):**
- M01: Create and save quiz before choosing a destination; confirm origin/custody; authoring context policy must be resolved before approving write behavior.
- M02: Select one quiz for two eligible Workspaces; independent activity settings/attempts, no duplicate definition unless explicit copy, no private answers crossing scopes.
- M03: Author revises quiz after assignment or completed attempt; preserve delivered version and score criteria; distinguish new use from existing use; no silent update.
- M04: From Workspace, edit eligible shared definition or copy explicitly with appropriate authority; deny unauthorized write, do not expose unrelated resources.
- M05: Create slide deck once; use in two presentations or speaking exercises; presentation records independent from deck.
- M06: Choose exam material/IELTS practice; retain source and version, restricted answer key stays inaccessible to learner where required; no automatic license to reproduce third-party material.
- M07: Score a submitted revision with appropriate rubric; retain evaluator, criteria version, actual submission and assistance distinctions; regrading does not rewrite original evidence.
- M08: Topic collection can be used directly or optional purposeful Package applied; no required installation, fixed skill combination, or recreation of Module infrastructure.
- M09: Remove association, revoke access or archive source; preserve permitted independent records; apply source rights and retention rather than blanket deletion or continued access.
- M10: Direct use of Module-provided capability or resource from Workspace and Module UI uses consistent business semantics; no mandatory duplicate authoring flow or automatic ownership transfer.

Trace: UC-61 (new PARTIAL), UC-15/16/19/20/21/35/38/39/40/51/56/58/59/60; BR-05/06/07/11/12/13/14/17/18/21/22; DR-01.1, DR-01.2, DR-02.2, DR-03.4, DR-04.2, DR-05.3, DR-05.4, DR-06.2, DR-06.3, DR-07.2, DR-07.5, DR-08.1, DR-09, DR-10.3, DR-10.8. No new canonical DR, no approval of specific architecture, storage, UI or release policy. Hold at 12.11.

### 12.11.3. Bidirectional Module reuse, common contracts and configuration — UC-62

Status: USER_DIRECTION for reuse of reading experience and independent follow-up learning; detailed contracts PROPOSED. 2026-12-11. Review hold at 12.11.

User intent: open a system book, read, highlight, look up and save vocabulary. At page/section completion or on demand see useful vocabulary, idioms, sentence patterns and grammar, review personal lookups/saves, resume until book completion. Select material for a destination Workspace to practice independently (flashcards, grammar, writing, speaking etc.). Later import own document into Workspace and apply the same compatible Books Module reading experience, replacing source content rather than rebuilding tools. System Modules offer reusable capabilities, templates, contracts and optional packages; actual content, presentation and permitted configuration can vary. User examples include colors, templates, participation count and access codes. The previous discussion of module-provided authoring templates/contracts/packages is consolidated here, not a new technical architecture.

**Two directions of reuse:** (1) Resource/data continuity: select eligible book-context material for independent learning in chosen Workspace; (2) capability continuity: open imported compatible Resource using the same Module capabilities and reusable configuration/template, without requiring a system catalog book or duplicating implementation. A Module can be opened directly or invoked in Workspace. Books catalog and reading experience are distinguishable responsibilities within the Module, not mandatory separate entities.

**Stable versus variable:**
| Layer | Responsibility | Examples |
|---|---|---|
| Platform | Shared infrastructure/semantics | identity, rights, persistence, retrieval, provenance, activity attribution |
| Module | Specialized product capabilities, potentially authored templates/resources/packages | Books reading, Quiz authoring/runtime, Slides, Exam, Assessment |
| Contract | Semantic input/output, validation, permitted behavior and invariants, compatibility/version rules | readable text/anchor, quiz answer semantics, participant authorization, result attribution |
| Template | Reusable initial content structure or presentation/layout | reading layout, quiz format, slide layout, exam structure |
| Configuration | Permitted values for a particular context or reusable setup | color/theme, font, template choice, playback speed, review options, allowed participant limit, access mechanism |
| Resource | Actual content and source identity/version | book A, imported PDF B, quiz question set, slides |
| Package | Optional reusable composition of compatible capabilities, template/config and eligible resource references or input selection | book-review setup, grammar practice setup, thematic learning arrangement |
| Activity/record | Actual work and attributable output | page position, saved occurrence, quiz attempt, score, presentation |
Contract defines which configuration is legal and what it means; configuration does not itself change the contract. A contract may evolve with explicit compatibility/version handling, never silently reinterpret historic work. Theme changes do not change content identity; participant cap and access codes are policy-sensitive activity/access configuration, not generic cosmetic preferences. A code is a bounded credential/grant mechanism, not permission merely by possession without applicable validation; no raw secret in reusable template/package. Guest/guardian UC-54 unresolved. No requirement for universal configuration schema, template engine, plugin runtime or specific deployment.

**Reading lifecycle:** select/open book in eligible context (UC-51); read page/segment; task-native lookup/highlight/explicit save; on demand or page/section/book completion view source-bound summary of saved/lookup history (if retained under disclosed purpose/settings) and optional system-suggested useful language items. Distinguish looked-up, explicitly saved, highlighted, suggested and verified items; no automatic mastery or automatic bulk persistence. Suggested idioms, patterns and grammar are source/context-linked candidates, not necessarily user-selected facts; AI if used is optional and provenance-labelled, not required. Page/section boundaries may vary by format; source anchors remain meaningful. Resume position and local book records retained independently. Completion of reading is not mastery. No forced review page before continuing. Select eligible material for further practice (can occur before completion); explicit same/different destination, reference/copy/derive as permitted, preserve origin. Flashcard deck/questions are reusable material; recall/quiz/writing/speaking attempts separate from reading. No automatic transfer of all lookups/private history.

**Imported content:** import PDF/doc/reference into eligible Workspace; validate actual compatibility/rights; directly open with Books reading experience or choose it if alternatives meaningful; reuse default common capabilities and optional saved setup, change source binding only. New source has separate identity, anchors, highlights, progress and history; do not relabel or copy prior book records as if they belong to new content. Existing user vocabulary knowledge may be selectively linked where authorized, not assumed mastered or copied. Scanned PDF, inaccessible text or unsupported audio/alignment report limitations and offer eligible fallback. No compulsory installation or package creation.

**Illustrative operational contract (not API/schema):** compatible content + actor/authority + resource identity/version/segment + work context + validated configuration → reading/lookup/annotation/review actions → source-bound records and honest outcomes. Same semantic contract may be implemented with different UI, content formats and versions. Quiz template permits different questions/answers; runtime/score semantics stable for chosen contract; slide template accepts changed knowledge; presentation activity separate from deck. Template, module and resource versions are independent where relevant. Reuse compatible capability, not clone entire Module or force a new workspace. System-provided and user-defined Package follow same semantic responsibility; no mandatory separate entity.

**Acceptance candidates (NOT_RUN):**
- R01: Read system book; save word, idiom, sentence and highlight; page/section/book review distinguishes selected material and suggestions with source.
- R02: Resume reading without required recap or setup; review earlier lookup history only when legitimately retained; transient lookups may remain unsaved.
- R03: Select words and grammar examples for explicit eligible Workspace; flashcards/quiz produce separate records with provenance, no whole-history transfer.
- R04: Import compatible PDF and open same reading capabilities as system book; change source, retain compatible setup, no duplicate implementation/mandatory Kit installation.
- R05: New file starts independent source-specific position/annotations; old book records unchanged; no silent reanchor on source revision.
- R06: Same template with distinct content; validate input/output and correct execution; reject incompatible input or explain fallback.
- R07: Change reading colors/layout/speed without rewriting source, previous activity or shared contract.
- R08: Configure participant limit and access code only where relevant/authorized; enforce actual scope/expiry/revocation; no credential copying in template, no guest policy approval.
- R09: Reuse optional package with new resource; compatible config only by default, not earlier answers/highlights/history; preserve actual versions.
- R10: Suggested language analysis distinguishes system suggestion, learner selection and verified meaning; unavailable analysis does not prevent ordinary reading.
- R11: Quiz/Slides/Exam use same pattern of stable compatible capabilities and varying material/validated settings; historical attempts remain tied to actual versions/criteria.
- R12: Module/Workspace entry paths maintain same semantic authority and provenance; authoring scope under UC-51 still open, no implicit unscoped work.

Trace: UC-62 PARTIAL; UC-51/58/59/60/61; BR-02/03/05/06/07/08/09/10/11/12/13/14/17/18/19/20/21/22. Existing DR-01.1/01.2/01.4, DR-02.2, DR-03.1/03.2/03.4, DR-04.2, DR-05.3/05.4, DR-07.1/07.5, DR-08.1, DR-09/09.2/09.8/09.9, DR-10.3. No new canonical DR, technical contract, schema, implementation or executed acceptance. Hold at 12.11.


## 12.12. Core Capabilities & Independent Learning Contracts

Consolidate earlier CC-01–08 as behavioral review points within BR-07–14, not new canonical DR/BR IDs. One source sentence (e.g. “She has been working on this project for three years.”) may yield source-linked lexical, expression, sentence-pattern and grammar candidates, then independent activities. Skill is human ability, knowledge is linguistic content, method is approach (e.g. retrieval practice), activity is actual work, capability is system support. No fixed skill→Module mapping or automatic compatibility. Vocabulary recall requires a usable prompt/answer; grammar quiz needs valid questions and criteria; listening needs supported audio; speaking practice requires actual learner output, not TTS playback. Reader/lookup/highlight/save are compatible defaults, not installed kits. Writing Studio or Quiz Module may supply the same practice capability used in Workspace. Do not duplicate capability for new topic.
| Capability | Meaningful input | Behavior | Output / boundary |
|---|---|---|---|
| Read / lookup | Eligible readable text or segment | Navigate, select, understand, save explicitly | Source-bound position, selected annotation, lookup result; transient lookup need not persist |
| Flashcard | Valid prompt and answer | Recall/reveal/assess recall | Recall attempt, not demonstrated general mastery |
| Quiz | Valid question/answer/criteria | Respond and evaluate | Attempt, score/feedback tied to actual criteria |
| Writing | Prompt/source or own draft | Compose/revise | Versioned artifact; assisted vs independent distinct |
| Speaking / pronunciation | Prompt/model if available | Produce speech, optionally record/replay | Actual recording/feedback where authorized; no unsupported pronunciation judgment |
| Presentation / assessment | Eligible deck / submitted work and criteria | Present / evaluate | Independent event / evaluation, not modification of source |
System and imported resources may use identical compatible capabilities; output/history remains attributable. Contract is semantic input/behavior/output/invariant, not API/schema. Existing UC-59–62 and BR anchors cover this clarification; no separate UC for pure continuation.


## 12.13. System Learning Programs, Workspace & Learning Profile

UC-63: System Module may provide ready-to-use learning programs (English Levels, IELTS, Conversation), structured curriculum, topic/level, materials, method suggestions, practice templates and assessment criteria. These examples are not a committed product catalog or validated CEFR mapping. Separate a level label in a curriculum from measured learner ability, placement judgment or self-report. Curriculum is reusable organized content/objectives, Plan is intended work for a specific context/time, actual progress is recorded work/evidence. A user can choose full curriculum, a unit, a permitted resource or none. Three formation paths (not workspace types): independent from own resources; adopt a system program; use compatible templates/capabilities with own content. Hybrid allowed. No specialized module prerequisite; a template alone does not implement a capability.
Learning Profile is a conceptual view of learner goals, target languages, preferences, self-reported needs and suitably authorized evidence/interpretations. User-level preference, workspace-specific target and actual assessed ability distinct; no forced global aggregation of private/Team records, implicit assessment/level promotion or profile entity requirement. User can choose IELTS goal in one Workspace and professional communication in another. Module may recommend appropriate level/resources from eligible selected preferences; learner can decline; Workspace config/plan governs actual work. Assessment details Chapter 13 remain open.


## 12.14. System-defined & User/Team-defined Learning Composition

UC-64: origin/provider, custody/authority and semantic kind are independent dimensions. BESCOM provides System Modules and supported execution contracts; BESCOM, User or Team may author eligible resources, curricula, templates or packages using same supported semantics. This does not grant arbitrary runtime/plugin/contract authoring. A Topic (airport, meals, greetings, developers) is content classification, not a module/kit/package by itself. Pronunciation, vocabulary, dialogue and sentence building are knowledge/intent/activity combinations, not automatically entities. Example system Conversation Module supplies dialogues, optional audio, lookup, roleplay, recall and sentence prompts. A user creates workplace or developer dialogue instead; same supported dialogue/flashcard/writing/speaking capabilities, different language content, authority and actual attempts. A curated content-only set is collection; a reusable purposeful arrangement with compatible capability/template/config may be Package. A purpose-specific environment is Workspace (corrects prior “Package by purpose” shorthand). System/user ownership does not imply identical permissions or public visibility.


## 12.15. Definition, Configuration & Execution Lifecycle

Three analytical responsibilities (not software layers): reusable definition/content; chosen binding and validated settings; actual execution/records. One system curriculum “Basic Daily Conversation” (greetings, introducing, food, shopping, travel) serves learner A following all units 20 min/day, learner B selecting travel 45 min/day, Team class adapting materials for three meetings/week. Same permitted source versions, different context, schedule, audiences and outcomes. Select/Reference means no new object by default; Configure changes local settings; Extend adds local material/activity; Copy creates explicitly permitted independent artifact with lineage; Derive creates a new artifact/content from eligible source; Compose combines; Update changes authorized definition/version; Remove detaches without blanket deletion. Do not force all these verbs in UI.
Configuration ownership matrix: system defines supported values and mandatory safety/rights; user preference (theme/font/audio) may be locally overridden where allowed; Team policy controls collective authority; Workspace config organizes resources/goal/method; activity config sets duration, attempts, audience and criteria within authority. No universal last-write-wins hierarchy; cosmetic defaults and mandated access/assessment settings differ. Preview/apply only compatible values; preserve explicit user choices unless deliberate replacement; incompatible values or missing dependencies report/skip/deny with truthful effect; no silent overwrite. Same definition can be used directly without creating Package. Resource, template and module release versions independent when material. Quiz v2 adds ordering questions without recreating Workspaces or silently changing scores under v1; support old version, explicit migration or truthful unavailable state as justified. Old results retain actual criteria/version; historical provenance not erased. No mandatory full version system for every field, generic workflow runtime or configuration graph. LC-01–09 retained as review candidates mapped into existing BR-04/05/07/11–14/17/18/21/22.


## 12.16. Workspace Responsibility & Package Boundary

UC-65: Workspace, not Package, establishes the human purpose, owned working context, chosen content, configuration, actual activities and results. IELTS, daily English, books and developer English are purposes/configurations, not new ownership types. Personal exclusive User; collective via Team/Team Workspace per BC-D31. Package only when reusable arrangement provides value: system-provided or user-saved setup, possible resource references/input selection rules, compatible capabilities, method/template/config and optional plan template; no actual activity/history/private records or credentials by default. Saving setup from book workspace and applying to business English or Japanese workspace must validate language/source compatibility and start appropriate independent context. Package may be prepared before Workspace or derived from a subset of existing settings; neither is mandatory. A Workspace need not create Package or adopt full Module.
| Example Workspace | Purpose and sources | Actual work | Package necessary? |
|---|---|---|---|
| Daily English | System dialogue + own audio | pronunciation, sentence practice, recall | No |
| IELTS Preparation | permitted curriculum/exam materials + own files | targeted practice and mock attempts | No |
| Learning Through Books | system books + imported PDF | read, save, independent review | No |
| Developer English | own technical docs/interview prompts; no specialized Module | read, write, speak, present using supported capabilities | No |
| English Class | Team-approved quiz/deck/curriculum | assignments, presentation, submissions, grading | No |
Module may provide capability and resources; Library discovers; Resource supplies content; Kit supports independently useful practice; Package saves reusable arrangement; Workspace organizes real work. No strict parent-child nesting. Actual work in eligible Workspace (UC-51); authoring context before destination still explicit open question, not blanket authorization outside Workspace.


## 12.17. Domain Levels, Core Objects & Final Consolidation

User requests compact terminology, common levels and lifecycle. The six core product concepts below are the agreed direction for business vocabulary, not six database tables, services or mandatory screens. Platform, User/Team and Language are indispensable foundations/actors, not additional catalog items. Four levels are overlapping responsibility viewpoints, not hierarchy of ownership or deployment.
| Level | Responsibility | Examples |
|---|---|---|
| L0 Platform | Common semantic/runtime foundations and authority | Language, identity, rights, persistence, provenance, supported capabilities/contracts |
| L1 System | BESCOM-provided specialized experience/program | Books, Quiz, Slides, IELTS, English Levels, Conversation (illustrative) |
| L2 Composition | Reusable material/definitions and authorized discovery; may originate from System, User or Team | Resource, Kit, Package, template, curriculum, Library; contract governs supported use, not a catalog item |
| L3 Working environment | Owned context, purpose, selected resources/config and actual activities/records | Personal or Team Workspace |
| Core object | Purpose | Lifecycle / responsibility boundary |
|---|---|---|
| Module | Prepared specialized product capability/experience, optionally catalog/authoring/program | Develop→release→provide→improve/retire; no artifact custody, workspace dependency or duplicate engine implied |
| Workspace | Actual owned working environment | Establish→organize→work→accumulate→adapt→archive/disposition; independently scoped; no purpose-based types |
| Resource | Identified material/authorized reference | Create/import→save/version→use/reuse→archive/dispose under rights; source/version/representation/anchor distinguished |
| Library | Authorized discovery and selection | Discover→select→find again; interaction not mandatory persisted entity or owner/grant |
| Kit | Independently useful reusable practice/work capability | Define/provide→select/configure when useful→practice; execution records separate, no required installation |
| Package | Optional reusable arrangement | Compose/save→apply compatible setup→adapt/version/retire; not Workspace or actual plan/history |
Common terms: Topic (subject), Level (classification or justified assessment—separate), Knowledge (linguistic content), Skill (human ability), Method (approach), Capability (supported action), Contract (semantic invariants and permitted config), Template (initial structure/layout), Configuration (actual values), Curriculum (organized goals/content), Plan (intended activity/time), Activity (actual action), Record (retained observation/artifact), Evidence (claim-relative support), Profile (learner goal/preferences/authorized evidence view). Tool/Extension/Application descriptive. No obligatory independent entity for each.
```mermaid
flowchart TD
 B[Platform foundations] --> M[System Modules]
 B --> C[Shared capabilities and contracts]
 M --> R[Eligible reusable resources and definitions]
 U[User or Team] --> R
 U -->|ownership / Team boundary| W[Eligible Workspace]
 R --> L[Authorized discovery]
 L -->|select or direct use| W
 C --> W
 M -->|invoke compatible experience| W
 W --> A[Actual activity with scoped config]
 A --> E[Records and evidence]
 E -->|explicit eligible selection| R
 W -->|optional reusable setup| P[Package]
 P -->|compatible apply| W
```
Relationships: ownership User/Team→Workspace; provision BESCOM→Module/capability; composition Package→eligible setup; discovery Library→eligible offering; resource reference Workspace→Resource; execution Activity→record; selected derivation record→new reusable material. Not one containment chain.
**Final behavioral review matrix (F01–F16, NOT_RUN):**
| Case | Preconditions / action | Expected and negative boundary | BR |
|---|---|---|---|
| F01 | Create own Workspace with no specialized Module | Begin supported direct work; no compulsory Package, skill type or catalog | 03/04/07/13 |
| F02 | System book vs compatible imported PDF | Same default read/lookup/highlight/save; new source state, old records intact; scan limitation explicit | 05/07/08/09/10 |
| F03 | Review page/book | Distinguish looked-up/saved/highlight/suggested items, source anchors; no forced recap or mastery | 02/10/14 |
| F04 | Select vocabulary/sentence/pattern to eligible destination | Independent recall/quiz/writing/speaking, selected lineage; no bulk history transfer | 11/12/22 |
| F05 | Author quiz/deck and select two Workspaces | Shared definition/capability, different attempts/settings; authoring scope must be resolved before actual writes outside Workspace | 03/05/07/12/17 |
| F06 | Adopt part of system curriculum or own curriculum | Use chosen units/method; no forced sequence, no source mutation | 07/11/13/17 |
| F07 | Same topic template, new content | Valid compatible inputs/outputs; invalid/unsupported reported; no fake capability | 02/07/11/13 |
| F08 | Save optional setup then apply in another language | Compatible settings/reference selection only, no automatic private data, secrets or results | 12/13/22 |
| F09 | Change local font/appearance | Source, contract and other contexts unchanged; mandated Team rule cannot be overwritten | 13/18/21 |
| F10 | Quiz release or content revision | Preserve delivered version/criteria; explicit migration or truthful limitation; no score rewrite | 05/14/21 |
| F11 | Same curriculum for self-study and class | Distinct actor, audience, schedule, submission, feedback; no access grant from shared content | 17/18/19 |
| F12 | Profile recommends level | Disclosed relevant inputs; learner can decline; self-report vs evidence separate; no private Team aggregation | 02/14/16/22 |
| F13 | Remove package/resource association or revoke | Preserve eligible records; current rights govern retrieval, no blanket deletion or restored grant | 12/18/21/22 |
| F14 | Switch Workspace during save/assessment, retry | Origin-bound result; no duplicate effect, overwrite or disclosure | 03/21/22 |
| F15 | Attempt unsupported participant/code/config | Deny/explain scope; no credential copying, no approved guest policy | 18/19/22 |
| F16 | Compare same task with paper/Docs/basic tool | Observe setup, resume, retrieval, errors and independent learning evidence; no empirical benefit assumed | 01/23 |
**Decision status:** user requested close/consolidate Chapter 12 vocabulary and behavioral direction. Treat this as the current product baseline; retain detailed BR/DR status and unresolved policies, no blanket acceptance of proposed implementations. Previous 12.11 HOLD superseded for documentation only by this requested consolidation. 65 UC (18 DIRECT/40 PARTIAL/6 GAP/1 CONFLICT); 23 BR, 77 DR unchanged. UC-43 Team creation/cardinality conflict; UC-51 authoring scope, UC-54 guest/privacy, UC-53/55 provisioning/identity, UC-01/02/11/13/20/54 gaps and R02.16/RV-01–12 remain open. Profile/level, concrete compatibility, configuration authority, release/retention and curriculum/assessment details pending. No code/schema/deployment change, empirical study or executed tests. Chapter 12 consolidated at 12.17; next work requires explicit scope; recommended review R02.16 and unresolved decisions before physical design, Chapter 13/14 separately.
