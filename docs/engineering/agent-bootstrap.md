# Portable Bescom bootstrap — read-only first

**CURRENT — T01:** [T01 checkpoint](t01-parallel-router-development.md). New account/agent first reads AGENTS, README, HANDOFF, TODO, DECISIONS and T01 at same dev SHA. Follow reconstruction gate below but active scope is parallel Router/Workspace settings, not DB redesign. Read exact current source and Gitea v1.24.7/local revision; distinguish user-reported local state vs verified remote. First report scope and accepted/proposed/NOT_RUN, next T01.01.02 NewRouter. No automatic code changes. Previous DB-first prompt below remains historical guidance for that scope.

**ACTIVE — DB-01 / R02.16-B:** Full database design review is priority 01; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR. Next exact requirement admission; no physical DDL/reset or acceptance. Older task labels are historical. [Canonical design handoff](database/design-handoff.md). [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).

For ChatGPT new conversation/account, Codex, IDE agent or other tool. No automatic account-memory transfer, installation, Git or Figma permissions promised. Read-only reconstruction is default for a new agent until the current user authorizes a task/write. If repository tools unavailable, ask for a checkout or pinned files; report what is missing. A ZIP/snapshot is stale until revision reconciled. Do not request credentials in chat.

## Prompt to copy
Repository https://github.com/datvtph41107/bescom ; active branch dev. Reconstruct Bescom solely from current repository context and my current instructions. Do not rely on a previous chat, agent identity or account memory.
1. Resolve actual remote dev SHA and local state if available. Read README.md, AGENTS.md, HANDOFF.md, TODO.md and DECISIONS.md at the same SHA.
2. Read docs/engineering/database/design-handoff.md, docs/research/R02-data-resource/R02.16-domain-consolidation.md, docs/research/product-context.md, docs/research/README.md, docs/research/claims.md and the relevant primary research chapters. Resolve active task from TODO/HANDOFF, not an older chapter's historical Next section. Load relevant SKILL.md files (session-continuity and domain-research for research).
3. Check the linked Google Docs, Master Plan and ERD workspace if authorized; report access gaps, never infer permissions. Produce the reconstruction below with exact path/section or revision evidence, distinguish user direction from proposed requirements and executed checks. Correct contradictions openly. Do not claim product/technical/agent acceptance without observed evidence.
4. Unless I explicitly authorize implementation, remain in research scope. No code/schema/API/UI expansion, no other repository writes, no branch promotion or deployment. When I authorize continuation, perform the next bounded task and update canonical docs, TODO and HANDOFF together; verify remote HEAD after authorized commit.
5. If access is missing, explain which exact files are needed; don't pretend to know current state.

## Reconstruction gate / Khôi phục ngữ cảnh
For new agent/account or material context loss, answer in the user's language:
- Repository, branch, inspected revision, access capabilities/limits, current task, skills loaded.
- Product purpose in human terms; why simple tools are the comparator; six core concepts and four responsibility viewpoints; independence/composition of workspaces; what is NOT a decided feature.
- Separate user direction, proposal, unresolved question and source/execution fact with IDs and file/section anchors.
- Apply principles to an unfamiliar case: a learner annotates an edition-specific passage in personal workspace, shares a reference with a class, submits a private draft for review, switches tabs and later loses access. Explain object identity, audience/authority, original vs submission, preservation vs deletion and what remains open. Avoid inventing policy/schema.
- Challenge a claim: identify source, evidence kind and limitation of the Google Docs score testimony; name a plausible competing explanation or simpler tool; specify what evidence would change the decision.
- Describe current prototype capabilities AND limitations; identify exact next research action, non-goals and acceptance cases (positive/deny/failure). Do not recite the full context; demonstrate reasoning.

A handoff is not a permission token. If two sessions want the same work, re-read remote head, coordinate through current user/queue, avoid overwriting concurrent work. Task ownership is a declared role/scope for the session, not persistent lock or automatic lease. Use actual Git expected-head protection on write. No fake claim of atomic distributed assignment. Read-only review needs no write. For routine continuation within an already grounded context, state only relevant changes and missing evidence; do not repeat this full gate every message.

## Reviewer checklist (not self-certification)
Use agent-evaluation.md AE-01–14. Have a genuinely fresh chat/agent read only the bootstrap and repository, with no prior transcript. Record model/tool if available, pinned SHA, input, observed response excerpt sanitized, expected/actual differences, verdict and reason. PASS only when observed criteria match; FAIL/NOT_RUN/BLOCKED otherwise. A same-session static audit of docs cannot pass the cross-account gate. Human reviewer accepts or requests correction. Re-run after material skill/context revisions. No external evaluator or automatic orchestration installed.
