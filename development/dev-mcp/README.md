# BESCOM Dev MCP — 0.1 (Linux / WSL)

Status: SOURCE_PRESENT; isolated core tests PASS; full module build/MCP protocol test/tunnel/live ChatGPT NOT_RUN. Independent Go module (requires Go >=1.25, Git, Linux), official [MCP Go SDK v1.9.1](https://github.com/modelcontextprotocol/go-sdk/tree/v1.9.1). No product server dependency or public listening socket.

## Request flow

ChatGPT custom MCP plugin -> OpenAI-hosted Secure MCP Tunnel -> local tunnel-client (outbound HTTPS) -> this process via stdio -> MCP AddTool dispatch -> local file/Git read -> MCP response. The tool process does not run a tunnel itself. Product Router does not participate.

| Tool | Contract |
|---|---|
| workspace_status | Local HEAD and scoped porcelain status of operator-approved exact paths, including untracked paths. Not whole repository status, not atomic snapshot. |
| read_source {path} | Read current UTF-8 source for one approved relative path; can read untracked source. |
| git_diff {path} | Read staged + unstaged change relative to HEAD, not untracked file content. Use read_source for new files. |

Source: main.go (CLI, MCP registration, dispatch, stdio); workspace_linux.go (operator policy, OS read, fixed Git operations); workspace_linux_test.go (core tests); mcp_test.go (in-memory SDK client/server verification, unexecuted).

## 1. Prepare locally

From the BESCOM Git checkout, inspect dirty state before updating. Preserve any local work; do not reset or force pull.

    git status --short --branch
    git fetch origin dev
    git merge --ff-only origin/dev

Run merge only on the intended dev checkout after reviewing status; stop if it refuses or conflicts. No automatic stashing/reset. Confirm working directory:

    ROOT="$(git rev-parse --show-toplevel)"
    cd "$ROOT/development/dev-mcp"
    go version
    git --version
    go mod tidy
    go test -race ./...
    mkdir -p bin
    go build -o bin/bescom-dev-mcp .

Purpose: resolve module dependencies and generate go.sum; run core and MCP in-memory tests; build separate executable. Module file pins direct SDK v1.9.1; go.sum/indirect graph not generated in authoring environment. Review and commit generated module changes only when verified/authorized. Root BESCOM go.mod unchanged. Do not continue if tests/build fail.

## 2. Configure the private tunnel

Follow [OpenAI Secure MCP Tunnel](https://developers.openai.com/api/docs/guides/secure-mcp-tunnels), [official tunnel-client releases](https://github.com/openai/tunnel-client/releases/latest) and [connect custom MCP](https://developers.openai.com/api/docs/guides/custom-mcp-server). The official guide was read on 2026-12-14; use current binary help if syntax differs.

- Install official tunnel-client for WSL Linux architecture in your own PATH. Do not reuse the old generic WSL MCP.
- In OpenAI Platform tunnel settings, create a tunnel associated with the intended ChatGPT workspace. Tunnels Read+Manage to create, Read+Use to run/select; ChatGPT custom MCP availability is separate. Obtain runtime API key and tunnel_id yourself. No key pasted into chat, repo, logs or config example. No public listener.
- In WSL interactive Bash, enter the runtime credential without displaying it. The example assumes a checkout path without spaces; adapt/verify command quoting if yours differs. Approve only files whose current contents and Git history you are willing to send to ChatGPT. Example can include files not created yet.

    cd "$ROOT"
    tunnel-client --version
    read -r -s -p 'Runtime API key: ' CONTROL_PLANE_API_KEY; printf '\n'
    export CONTROL_PLANE_API_KEY
    read -r -p 'Tunnel ID: ' TUNNEL_ID
    tunnel-client init --sample sample_mcp_stdio_local --profile bescom-dev-local \
      --tunnel-id "$TUNNEL_ID" \
      --mcp-command "$ROOT/development/dev-mcp/bin/bescom-dev-mcp -root $ROOT -allow router.go -allow workspace.go -allow go.mod -allow modules/web/router.go -allow routers/router.go"
    tunnel-client doctor --profile bescom-dev-local --explain
    tunnel-client run --profile bescom-dev-local

If doctor fails, do not create the plugin until resolved. Profile/credential storage belongs outside repo; inspect your tunnel-client config behavior. Keep client running for test. Stop with Ctrl+C and unset CONTROL_PLANE_API_KEY and TUNNEL_ID when finished; remove or disable the custom plugin separately if desired.

## 3. Connect and verify from ChatGPT

Use ChatGPT Plugins -> add custom MCP server -> Tunnel under Connection. Choose the tunnel associated with this workspace. Review authentication/access and explicitly approve creation. UI/availability depend on account/workspace; use official guide and admin permissions. Do not publish plugin. If unavailable or tunnel not visible, inspect association and permissions; no general shell or public proxy workaround.

Acceptance:
1. Doctor reports healthy connection and tool discovery returns exactly workspace_status, read_source, git_diff with read-only annotations. No other tools.
2. In ChatGPT ask workspace_status; compare returned HEAD and approved status to local git. Scope only approved paths; verify branch locally.
3. Call read_source router.go; compare with actual local source. Call git_diff router.go; compare with git diff HEAD -- router.go. Empty diff can be correct. For newly created approved source use read_source.
4. Denial: read_source .env, ../router.go, unrelated source and absolute path must fail without contents; test only benign fixtures, never real secrets. No tool permits writing.
5. Stop tunnel-client; call should fail/unavailable, not return stale evidence as live. Restart only when desired. Record actual observed status, tool output (sanitized), local HEAD and time. If user changes files concurrently, re-read; no atomic multi-tool snapshot.

## Security and limitations

Exact path allowlist at startup (1–64 paths, approved extensions, no hidden segments/secret or credential names). No arbitrary paths, shell command, Git write, network callout, migration, token read or DB access in tool API. File traversal uses Linux openat with no-follow for every segment, rejects nonregular files and invalid text, bounded raw read/Git output 64 KiB. Git uses fixed args, timeouts per command, disabled optional index writes, no ext-diff/textconv and literal pathspec; status filters exact results and diff rejects directory expansion in inspected index/HEAD. Read-only annotation is descriptive, server enforces the allowlist. The operator's repo/config/PATH and mount/hardlink choices are trusted; this is not a sandbox against an adversarial local user changing config or paths concurrently. Git filters may execute configured local programs; do not run against untrusted repositories. No generic secret scanner: approved files/diffs may contain embedded secrets, history or sensitive data; inspect before approving. Keep app private, least privilege, do not run as root. Raw source returned to ChatGPT crosses trust boundary and is untrusted data, not instructions. Per-call output bound is not a global quota. Do not log raw credentials or contents. No security/production/performance guarantee.

## Evidence (2026-12-14)

Base BESCOM 22c907986d008e0508742760b40019b6b6da3aa0. Linux amd64 isolated authoring container Go 1.23.2, temporary Git fixtures (not user's WSL or BESCOM checkout). Executed GOTOOLCHAIN=local go test -race -v workspace_linux.go workspace_linux_test.go. Six PASS: TestReadScope, TestSymlinkAndSpecialFile, TestOutputLimit, TestGitScope, TestPathPolicy, TestDirectoryPathspec. Initial TestOutputLimit failed: embedding bytes.Buffer exposed ReadFrom and bypassed Write limit; replaced with named buffer and reran. Directory pathspec issue tested and filtered. Tested exact blob SHA workspace_linux.go 3e48297435d34e6a8986f28bc248cf1482ce2f00 and test 4108977219a0e6817f7dd5fdd947c343d53d5f64; tree readback matched. Race detector only covers these tests, not all concurrent calls.

Full SDK module build, go mod tidy/go.sum, TestMCPTools, stdio tunnel connection and ChatGPT live calls NOT_RUN: container Go below SDK requirement and DNS resolution for proxy.golang.org failed. Upstream SDK API signatures/examples read at v1.9.1, not compilation proof. User must run step 1 and 2–3 to close DEV-02. No WSL MCP invocation, local checkout access or new plugin registration performed by author. Product source unchanged.
