# Portable Bescom bootstrap — read-only first

**Active source policy:** see [AGENTS](../../AGENTS.md). GitHub + Master Plan only; external guides and mirrors are not required.
**CURRENT — T01:** [T01 checkpoint](t01-parallel-router-development.md). New account/agent first reads AGENTS, README, HANDOFF, TODO, DECISIONS and T01 at same dev SHA. Follow reconstruction gate below but active scope is parallel Router/Workspace settings, not DB redesign. Read exact current source and Gitea v1.24.7/local revision; distinguish user-reported local state vs verified remote. First report scope and accepted/proposed/NOT_RUN, next T01.01.02 NewRouter. No automatic code changes. The prompt below is the active cold-start entry.

**Historical — DB-01 / R02.16-B:** Full database design review is priority 01; 12.17 vocabulary baseline, 65 UC / 23 BR / 77 proposed DR. Next exact requirement admission; no physical DDL/reset or acceptance. Older task labels are historical. [Canonical design handoff](database/design-handoff.md). [Master Plan](https://docs.google.com/spreadsheets/d/1Lrl4DuV3q4EXklerJ7wZ-pOlKDxrHvcsn0pz8y1xY5M/edit) · [ERD workspace](https://dbdiagram.io/d/6b17b78e7fe2b5c71241854f).

For ChatGPT new conversation/account, Codex, IDE agent or other tool. No automatic account-memory transfer, installation, Git or Figma permissions promised. Read-only reconstruction is default for a new agent until the current user authorizes a task/write. If repository tools unavailable, ask for a checkout or pinned files; report what is missing. A ZIP/snapshot is stale until revision reconciled. Do not request credentials in chat.

## Prompt to copy

Repository: https://github.com/datvtph41107/bescom — branch dev.
I am continuing BESCOM. Start without assuming any prior conversation/account memory. Resolve current dev HEAD; read AGENTS.md, README.md, HANDOFF.md, TODO.md, DECISIONS.md and docs/engineering/agent-bootstrap.md at that same SHA; load relevant source, requirements, skills and current checkpoint as directed by those files. Use GitHub as sole documentation source, BESCOM Master Plan only when relevant to task/schedule. Do not use WSL MCP, Notion, Google Docs, dbdiagram or other project connectors. Apply the reconstruction gate below and report evidence, current scope, accepted vs proposed vs unknown, access limits, and next single task in Vietnamese. Stay read-only; do not implement, modify any file or self-certify acceptance. If a required source is inaccessible, identify the exact gap. Wait for my review and explicit next-task direction.

## Reconstruction gate / Khôi phục ngữ cảnh
For new agent/account or material context loss, answer in the user's language:
- Repository, branch, inspected revision, access capabilities/limits, current task, skills loaded.
- Product purpose in human terms; why simple tools are the comparator; six core concepts and four responsibility viewpoints; independence/composition of workspaces; what is NOT a decided feature.
- Separate user direction, proposal, unresolved question and source/execution fact with IDs and file/section anchors.
- Apply principles to an unfamiliar case: a learner annotates an edition-specific passage in personal workspace, shares a reference with a class, submits a private draft for review, switches tabs and later loses access. Explain object identity, audience/authority, original vs submission, preservation vs deletion and what remains open. Avoid inventing policy/schema.
- Challenge a claim: identify repository-recorded source, evidence kind and limitation of the historical score testimony (no external document access); name a plausible competing explanation or simpler tool; specify what evidence would change the decision.
- Describe current prototype capabilities AND limitations; identify exact next bounded action, non-goals and acceptance cases (positive/deny/failure). For T01 trace the actual target handler and Gitea component from source, not just handoff. Do not recite the full context; demonstrate reasoning.

A handoff is not a permission token. If two sessions want the same work, re-read remote head, coordinate through current user/queue, avoid overwriting concurrent work. Task ownership is a declared role/scope for the session, not persistent lock or automatic lease. Use actual Git expected-head protection on write. No fake claim of atomic distributed assignment. Read-only review needs no write. For routine continuation within an already grounded context, state only relevant changes and missing evidence; do not repeat this full gate every message.

## Reviewer checklist (not self-certification)
Use [Context Integrity gate](agent-evaluation.md#context-integrity-gate--t01-profile-2026-12-14) and the applicable AE cases. The cold prompt intentionally omits expected technical answers; reviewer supplies separate follow-up prompts. Have a genuinely fresh chat/agent read only the bootstrap and repository, with no prior transcript. Record model/tool if available, pinned SHA, input, observed response excerpt sanitized, expected/actual differences, verdict and reason. PASS only when observed criteria match; FAIL/NOT_RUN/BLOCKED otherwise. A same-session static audit of docs cannot pass the cross-account gate. Human reviewer accepts or requests correction. Re-run after material skill/context revisions. No external evaluator or automatic orchestration installed.
