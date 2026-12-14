# DEV — Development Engineering (separate from BESCOM product)

Owner: local developer workflow, network connectivity, MCP and agent observation. Product runtime remains root Go module, modules/, routers/, db/, app/. No import from product code, no production service, no root dependency changes. User-authorized DEV-D01 scope; source policy in [AGENTS](../AGENTS.md) and [DECISIONS](../DECISIONS.md).

## Requirement and milestone

Problem: GitHub records committed source, but developer needs ChatGPT to observe current local changes and untracked new source without pushing every intermediate step. Local observations are not canonical design approval.

DEV-01 — SOURCE_PRESENT: [dev-mcp](dev-mcp/README.md) Go Linux/WSL stdio MCP server; operator-selected repo and exact approved file paths, read-only status/source/diff. Six isolated core tests PASS. Full SDK build/test NOT_RUN (see evidence).
DEV-02 — NEXT: locally build and test, install official tunnel-client, configure private tunnel, connect as custom ChatGPT MCP plugin and verify actual calls including denial. User owns credentials, platform/workspace settings, start/stop and file allowlist. No public endpoint.
DEV-03 — later, evidence-driven: expand to additional approved source files or Git reference checkout if needed. Build/test observation or write capabilities require separate design/authorization.

## Mechanism map and learning path

| Component | Problem addressed | Concrete reference |
|---|---|---|
| Process, file descriptors, OS boundary | subprocess communication and file access | dev-mcp/main.go and workspace_linux.go |
| TCP/IP, DNS, TLS, outbound HTTPS | reach OpenAI without accepting inbound connections | official Secure MCP Tunnel guide |
| MCP transport and JSON-RPC | tool discovery and invocation independent of product HTTP | SDK StdioTransport |
| Router and tool binding | tool name/schema -> handler -> operation | newServer and mcp.AddTool |
| Workspace access | root and operator-approved paths, Linux dirfd no-follow and Git path filtering | workspace_linux.go, six tests |
| Lifecycle and verification | launch/disconnect, bounded calls, read-only, actual local/remote evidence | dev-mcp/README.md |

Research each mechanism when the actual connection or failure gives a reason. Do not implement a bespoke TCP relay, reverse proxy or MCP protocol when official tunnel-client and SDK meet this requirement. These are development tools, not product features. No unrelated product refactor.

Canonical docs and code are GitHub; Master Plan only for task/schedule. No legacy WSL MCP, Notion or Docs. This new connector only works when the user explicitly configures and runs it and approves relevant paths. Do not claim tool access from source presence.
