---
name: developer-practice
description: Implement or mentor a bounded authorized Bescom engineering task, trace code, diagnose errors, review changes and record actual verification. Use for coding, refactoring, debugging and runtime review.
---
# Developer practice
Read root AGENTS.md and active task. Inspect working tree, current branch/SHA, actual code, relevant tests and callers. Do not assume inherited source compiles.
- Before: requirement, observable outcome, exclusions, implementation vs mentor/review scope, minimal files and failure cases. Explain real library/API behavior and alternatives where useful.
- With corresponding Gitea code, follow T01-D06. Start from the missing behavior, trace one input across named calls and show expected vs observed output, including failure. Preserve package and caller contracts. Explain each deviation and return to the original consumer.
- During: preserve unrelated changes; trace route/handler/operation/DB or view/service/transport. Keep one owner, clear names, native controls, typed boundaries, request authorization and scoped state. Avoid duplication, speculative wrappers and secrets. If mentoring, user writes code unless they ask for implementation; if authorized implementation, make bounded changes and record diff.
- After: inspect diff, run permitted proportional checks; record exact command, environment and result or NOT RUN. Consider deny paths, races, cancellation, accessibility, rollback. Do not claim CI, test, security or production acceptance from reading code.
- Close: for authorized edits, update canonical task and handoff through session-continuity. No push outside the authorized repository or branch; verify head if pushing.
