# Bescom repository skills — baseline 1.2.0 (2026-12-17)

Portable procedural instructions, not installed plugins or proof of agent execution. Each skill has SKILL.md with name and description. Codex can discover repo-local .agents/skills; another capable agent can explicitly read the same files. A tool without Git access needs the relevant source/docs supplied; no automatic cross-account memory or permissions.

| Skill | Version | Use |
|---|---|---|
| [domain-research](domain-research/SKILL.md) | 1.1.0 | business intent, domains, requirements, R0–R09 |
| [architecture-research](architecture-research/SKILL.md) | 1.1.0 | material technical decisions and source archaeology |
| [developer-practice](developer-practice/SKILL.md) | 1.1.0 | authorized code changes, mentoring, debug, review |
| [session-continuity](session-continuity/SKILL.md) | 1.2.0 | start/close/resume, evidence and handoff |

Use the smallest relevant set; always read root AGENTS.md. Version changes here and Git history together. Version bump: patch wording, minor compatible workflow enhancement, major incompatible responsibility or acceptance change. These are repository conventions, not required Agent Skills spec fields. No parallel copies in user-level skill directories required. See [workflow](../../docs/engineering/agent-workflow.md) and [evaluation cases](../../docs/engineering/agent-evaluation.md).

## Change note
1.2.0: session-continuity follows current dev entries without external project state. Architecture and developer skills preserve equivalent Gitea contracts while reviewing internal alternatives. Prevent stale-task and stack-driven drift. Compatible procedures; [independent checks](../../docs/engineering/agent-evaluation.md) NOT_RUN.

1.1.0: domain-research and session-continuity add evidence/claim trace, context reconstruction and business-first continuation; architecture-research/developer-practice remain 1.0.0. Reason: inspection found distributed requirements, historical handoff and no independent comprehension test. Compatible with prior workflow; live eval NOT_RUN. See docs/engineering/agent-bootstrap.md.
