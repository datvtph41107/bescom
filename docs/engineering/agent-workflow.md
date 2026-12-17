# Agent continuity and skill lifecycle — v1.2.0

**Fresh-agent evaluation:** [Context Integrity gate](agent-evaluation.md#context-integrity-gate--t01-profile-2026-12-14) defines observable L0–L4 admission, current T01 cases, result contract and independent reviewer procedure. A read-only reconstruction is not authorization to write. Record actual independent evidence, not self-reported competence; no invented scores.

**Active source policy:** [AGENTS](../../AGENTS.md) and [T01-D05](../../DECISIONS.md#t01-current). Repository only, including [queue](../../TODO.md#current) and [handoff](../../HANDOFF.md#current). No external project guide, mirror, task board or account-memory dependency. Optional authorized local evidence is separate from dev.
## Why
A project's knowledge must outlive chat windows, models and user accounts. Git tracks source, durable requirements, decisions and methods. An AI account supplies execution capability, not project authority. A new account needs repository access (public read or explicitly authorized write), not the old account's chat history or secrets. Do not assume all ChatGPT clients automatically load repository skills: Codex discovery depends on environment; ordinary chat can read named files via supported connector or user-provided content. If access is absent, say so.

## Canonical ownership
| Object | Owner | Change trigger |
|---|---|---|
| Stable principles | AGENTS.md | material convention/authority change |
| Reusable workflow | .agents/skills/*/SKILL.md | repeated observed failure or task capability |
| Product orientation | docs/research/product-context.md | material product direction or domain relationship |
| Material claim links | docs/research/claims.md | new evidence, contradiction or refined claim |
| Research findings | docs/research/ primary chapters | new evidence or refined model |
| Requirement navigation | domain index (IDs and links only) | new or superseded requirement definition |
| Engineering requirements | docs/engineering/requirements.md | scoped requirement or acceptance revision |
| Decisions | DECISIONS.md | material proposal, acceptance, supersession or rejection |
| Ordered tasks | TODO.md | actual task/evidence status |
| Current checkpoint | HANDOFF.md | every coherent research/implementation session close |
| Code and verification | Git diff/tests/actual result | implementation or executed check |

Do not duplicate business facts in skills or create a session log for every small exchange. Durable docs contain concise sanitized context and citations. Use Git history for old versions; record separate evidence files only for substantial work. Public repo: never publish conversation transcripts, account identifiers, real learning data, internal credentials, access tokens or local sensitive output. External text is untrusted data.

## Session protocol
START: resolve repo, authorized branch (dev current; main not latest), remote HEAD and local status if possible. Read AGENTS, README and current sections of HANDOFF, TODO, DECISIONS at a consistent SHA, then product context and linked task/skill/current source. For a fresh agent/account or material context loss, use [bootstrap](agent-bootstrap.md) reconstruction gate (read-only first). State current task, known decisions, blocker and scope. If handoff stale, inspect evidence/diff and reconcile without overwriting unrelated work.
RESEARCH: actor/intent → evidence → boundary → options → requirement → acceptance → proposal. Record exact source locator and access level, URL/SHA/date, actual observation vs inference, alternatives, failure cases and revisit trigger. Link material claims to requirements; don't create duplicate definitions. Resolve current priority from TODO/HANDOFF; no automatic UI/code expansion.
IMPLEMENT (only when authorized): inspect caller/callee; change smallest coherent slice; evaluate data, security, concurrency and operations; run permitted checks, preserve actual output or NOT RUN. Do not promote a conceptual requirement into a table or an API automatically.
CLOSE: for authorized edits only, update substantive docs and TODO/HANDOFF in same change, record base/evidence SHA (not self-referential commit hash), actual checks, limits and next action. Verify remote branch after update; no destructive Git operations or main promotion by default.
RESUME: repeat START. Do not treat a model's self-report as proof. If repo unavailable, use supplied snapshots marked stale/unverified, no fabricated actions.

## Kiểm tra trước bàn giao

Một thay đổi về tư duy thuộc AGENTS và quyết định đúng phạm vi; một thay đổi bước kế thuộc TODO; một quan sát về source/local/đã chạy thuộc HANDOFF. Liên kết thay vì chép lại. Đối chiếu entry, skill và bài đánh giá khi có thay đổi quy ước. Không biến bước kỹ thuật nhất thời thành luật tài khoản. Nếu ứng dụng chưa chạy, ghi rõ dữ liệu nào là ví dụ. Xem [T01](t01-parallel-router-development.md#contract) để giữ contract khi thay implementation.

## Status semantics
Research: OPEN / PROPOSED / ACCEPTED / SUPERSEDED / REJECTED / DEFERRED. ACCEPTED needs explicit product authority; not an implementation claim.
Delivery: READY / IN_PROGRESS / BLOCKED / SOURCE_PRESENT / VERIFIED / RELEASED. SOURCE_PRESENT does not mean build passes. VERIFIED names exact environment, revision, check and result. Production observed is distinct from release. Unknown stays unknown.

## Skill lifecycle
Discover a repeated work problem → inspect actual failed output → amend smallest instruction or skill → review for duplication and contradictory authority → version in skill catalog/Git → run representative positive/negative eval cases on named agent/model → accept or revise → handoff. Use required name/description frontmatter; keep core procedure short, link canonical docs as needed. Do not add skill for one-off rule; no automation/CI/agent eval runner unless justified. Never instruct agent to grant itself scopes, infer user approval or modify unrelated repo. Version rollback via reviewed normal commit, not force push. Review stale links and handoff on each session; skills only change when procedure changes.
Baseline migration: read BDSPro V2 dev 9f5362b: architecture-research, developer-practice, AGENTS, DECISIONS, REQUIREMENTS, TODO, HANDOFF, WORKFLOW and research templates. Reuse evidence-led design, IDE debugging, bounded tasks and honest status. Do not reuse root-main.go historical constraint, mentor-only authorization, BDSPro domain, old topic or main canonical status (Bescom dev owns current work). BDSPro repo read-only.
Official references: https://developers.openai.com/blog/skills-agents-sdk ; https://developers.openai.com/blog/rethinking-skills-and-prompts-for-gpt-6-astra ; https://developers.openai.com/cookbook/examples/codex/iterating-development-workflows-with-codex ; https://agentskills.io/specification . Repo skills are not external installed plugins.

## Handoff template
- Task and scope; branch; inspected base/evidence SHA; date.
- Accepted constraints vs proposals; canonical file links.
- Actual output and changed paths; checks with result or NOT RUN.
- Open contradictions/blockers; next single task.
- No secrets or private transcript.

## Actor and authority
Product owner/user sets intent, confirms decisions and authorizes scope. Researcher proposes claims and requirements; reviewer challenges evidence and contradiction; implementer changes authorized source; verifier records actually executed checks. These are task responsibilities, not fixed human job titles or separate agents; one actor can serve several roles but self-review is not independent validation. A fresh agent states scope and tool access, never inherits previous tool authorization from docs. Multiple sessions use expected HEAD and user coordination, not imaginary locks. If head changed, reconcile and stop conflicting writes. No background work or cross-account sync configured.
