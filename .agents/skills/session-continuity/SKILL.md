---
name: session-continuity
description: Resume, transfer, close or audit Bescom work across agents, IDEs, chat accounts and branches using versioned repository context and verified evidence. Use for continuation, handoff, progress reports and skill upgrades.
---
# Session continuity
1. Verify repository URL, authorization, branch, SHA and local dirty state if available. Without checkout, inspect remote branch and disclose local state unknown. Never assume main is latest.
2. Read root AGENTS.md, HANDOFF.md, TODO.md, DECISIONS.md at the same revision. Load product-context.md, relevant claims and primary chapters plus necessary skills. On a new account/agent or context loss, apply docs/engineering/agent-bootstrap.md read-only reconstruction gate; do not self-certify comprehension. If status contradicts source or newer evidence, reconcile explicitly; stop destructive or conflicting changes.
3. State resumed task, current evidence, remaining gap and scope. Declare actor/role, access limits, evidence revision and authorized scope; no persistent task lock implied. No re-asking resolved facts; no advancing unrelated tasks just to fill time.
4. Maintain one canonical queue (TODO), current pointer (HANDOFF), decision register (DECISIONS) and domain/engineering documents. Store sanitized observations and exact source references. No transcript dumps or secrets in public repo.
5. Finish with actual results, changed files, checks/NOT RUN, blockers and one next action. Update TODO and HANDOFF atomically with coherent doc/source changes. A handoff records evidence/base SHA; remote head is resolved at next start. Verify push and report resulting SHA.
6. Skill changes: record observed failure, minimal change, version, compatibility and evaluation cases; distinguish static review from executed agent evals. Record independent observed eval results or NOT_RUN; static file audit is not cross-account success. Never use a skill to grant permissions or silently change product requirements. See docs/engineering/agent-workflow.md.
