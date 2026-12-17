---
name: architecture-research
description: Compare Go, database, web and deployment design options for a concrete Bescom requirement using pinned source, official contracts, lifecycle, security and measured evidence. Use for material technical changes and source archaeology.
---
# Architecture research
Adapted from the BDSPro V2 skill at source commit 9f5362b, not its historical product constraints. Read root AGENTS.md, current HANDOFF/TODO/DECISIONS and relevant docs/engineering files.
1. Identify requirement, actor, scope, acceptance/deny/failure, invariant and uncertainty.
2. Inspect actual SHA, callers, tests and current configuration. For historic source, inspect relevant diff and rationale only. Separate implementation fact from intent; never infer successful execution.
For corresponding backend behavior apply DECISIONS.md T01-D06 and docs/engineering/t01-parallel-router-development.md#contract: compare actual caller, signature, ownership and output before replacing internals. Document compatibility and costs; do not prescribe a stack from its age.
3. Read official upstream contracts; compare keep/no change, simplest adequate option and viable alternative on the same scenario. Address dependency, code ownership, data, security, concurrency, cancellation, operational/debug, deploy and rollback effects. Use real measures or label unknown/estimate.
4. Record material choice in DECISIONS.md with evidence, rejected alternatives and revisit trigger. No arbitrary framework or folder extraction; no schema before business invariants. User approval or explicit implementation scope required before material change.
5. Give a bounded implementation/review task; follow developer-practice if authorized. Record checks and one next action.
