# BUILD-DEV-01 — Local HTTP corebase

Settings checkpoint BUILD-D13 · 2026-12-28 · [decision](#settings-checkpoint)

Original HTTP baseline · reviewed base [d0a079e](https://github.com/datvtph41107/bescom/tree/d0a079e0302514f2808fa9411c172fd58a82a0c8) · 2026-12-25

## Requirement and reading order

The operator starts a local web server from the repository root. The client can read the welcome text and check the running build against the CLI version. Changing the port requires restarting the process.

1. [main.go](../../main.go) supplies the build version (default `development`) and exit status.
2. [cmd/main.go](../../cmd/main.go) registers web as the default urfave command. Help and version work without INI.
3. In [cmd/web.go](../../cmd/web.go), `rejectWebArgs` runs as the web command's ArgValidator. On normal dispatch it rejects extra arguments before root and web Before hooks. The web Before hook `prepareWeb` calls [setting.Load](../../modules/setting/setting.go) once. The working directory determines where `conf/app.ini` is read. A missing or malformed file prevents the action from starting.
4. [server.go](../../modules/setting/server.go) defines the fixed IPv4 loopback constant `setting.HTTPAddr` and loads `setting.HTTPPort`. The INI cannot override the host. After preparation, `runWeb` joins the address and port and passes `c.Root().Version` to [NormalRoutes](../../routers/init.go). Chi registers the home handler and mounts [API v1](../../routers/api/v1/api.go). [misc.Version](../../routers/api/v1/misc/version.go) captures the build string when routes are assembled. No version key or mutable package state is needed.
5. `listen(ctx, handler)` joins the configured host and port and binds before printing the listener address. A bind failure propagates to the CLI with exit code 1. The server owns the listener through Serve and has a 5-second header read timeout. Stop local development with Ctrl+C.

## HTTP shutdown (review draft)

RunMainApp registers signals for one CLI invocation through installSignals in cmd/helper.go. It translates SIGINT (Ctrl+C) and SIGTERM into context cancellation. Both request the same shutdown. Repeated signals during draining do not accelerate it. Other signals keep their default behavior. The CLI passes the context through to web, reports a failure once and returns status 1. The root ExitErrHandler leaves returned command errors to RunMainApp, including cli.Exit errors. Its deferred stop runs before main receives the status. Only main calls os.Exit in BESCOM. A successful command returns normally.

The web command binds, sets ReadHeaderTimeout on a fresh http.Server and hands the configured server and listener to [graceful.Serve](../../modules/graceful/server.go). The server closes admission and waits for active HTTP requests. The request contexts remain independent of the stop signal. Serve returning early on an Accept failure also initiates cleanup. The caller waits for the shutdown result on both paths. Only http.ErrServerClosed from Serve is expected. Other Serve errors and shutdown failures propagate together.

Provisional policy for review: allow five seconds to drain, then call Close and report the deadline error. This is independent of ReadHeaderTimeout. Closing sockets does not guarantee termination of arbitrary handler code. No hijacked connections or additional services are managed.

[Gitea's Unix manager](https://github.com/go-gitea/gitea/blob/79184a52881f0234945855c0b641c824133f63a9/modules/graceful/manager_unix.go) also routes both signals to one shutdown operation. Its [server](https://github.com/go-gitea/gitea/blob/79184a52881f0234945855c0b641c824133f63a9/modules/graceful/server.go#L149-L164) waits for active connections. BESCOM delegates that wait to net/http. Revisit coordination when another independently running resource needs ordered shutdown.

Run `go test -race . ./modules/graceful` on Linux. The subprocess tests send real signals. The package tests hold a handler across listener closure and exercise completion, deadline and Accept failure.

## Settings checkpoint

The default command receives unknown names too. Both `bescom typo` and `bescom web extra` must report the argument error even when the file is missing. Help and version work without configuration. Exercise startup through `NewMainApp` in tests because calling `runWeb` directly bypasses preparation. If a root validator is added, review its interaction with the web validator. urfave/cli selects the nearest validator.

### BUILD-D13 · Server settings

The file is required. The section and key are optional. [Gitea's server loader](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/server.go#L149-L155) uses a package variable and a string default. BESCOM keeps its own default of `8080`. An empty value also selects this default. A misspelled key can therefore silently select 8080. Check the address printed after binding.

Load once during web preparation before starting concurrent readers. Treat package settings as read-only afterwards. Tests changing these values must restore them and run serially. Revisit shared state if concurrent configurations or live reload become necessary.

When adding an option, start with its consumer. Decide what omission means, declare the setting and its loader in the section file, then call that loader from `Load`. Keep the sample, documentation and observable behavior tests in sync. The web command assembles the address in `listen`. Go resolves the TCP port, including service names supported by the host. Port 0 requests an OS-selected port. An unresolvable or busy port fails at listen and exits with status 1.

### Verifying the settings contract

| Test | What it proves |
| --- | --- |
| [TestLoadServerFrom](../../modules/setting/server_test.go) | In-memory INI covers overrides, defaults and values handed to the listener. |
| [TestLoad and TestLoadErrors](../../modules/setting/setting_test.go) | Startup reads the file relative to the working directory, ignores the environment override and propagates file and parsing errors. |
| [TestWebListener](../../cmd/web_test.go) | The web command attempts to bind the exact configured address and returns a listener error for an invalid port. |

The test holds a real socket on 127.0.0.1 and writes its assigned port to a temporary INI. The web command must report that exact address in use. Keeping the socket open avoids a race between selecting and reusing a port. A child process bounds the test if a regression starts a server on a different address. The five-second deadline applies only to this test.

For a successful startup, compare the printed address with the intended port before requesting the version endpoint. An HTTP 200 alone cannot prove which port was configured. Keep the loopback address fixed and add a new setting only when a consumer needs it.

## BUILD-D07 — CLI diagnostics

The root and web commands return usage errors through `OnUsageError`. This suppresses urfave's automatic usage output. [RunMainApp](../../cmd/main.go) reports the returned error once through the root ErrWriter. A successful command returns normally from main. On failure main exits with status 1. Keep the same callback on future commands that parse flags.

Compared with ba64caf, `bescom --wat` and `bescom web --wat` now produce one line on stderr, empty stdout and exit 1. Explicit help and version still work without configuration. Missing INI, an unexpected argument and an occupied port each produce one diagnostic and exit 1. Verified on Linux with the binary, make build, make test, vet and race checks for active packages.

## Routing choices

Keep the startup and router split seen in Gitea [cmd/web.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/cmd/web.go#L230) and [routers/init.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/routers/init.go#L178). Use explicit values as in SimpleBank [main.go](https://github.com/techschool/simplebank/blob/97f000fe58ad01a0774179ffa8884ac7784cf263/main.go). A single configuration consumer needs neither a provider nor a CLI Before hook.

The standard Go handler interface is sufficient here. Chi supports mounting the API group directly. Register HEAD explicitly so Chi includes both GET and HEAD in Allow on a method mismatch. Default 404 and 405 bodies are router-specific. No JSON error format is promised. A custom router wrapper, APIContext and reflection can wait for shared behavior.

## Verification and learning tasks

From the repository root with Go 1.27.1 run

```sh
make build
make test
./bin/bescom --version
./bin/bescom web
```

Use a second terminal for these requests with the sample port.

```sh
url=http://127.0.0.1:8080
curl -i "$url/"
curl -i "$url/api/v1/version"
curl -I "$url/api/v1/version"
curl -i -X POST "$url/"
curl -i "$url/unknown"
```

| Request | Expected |
| --- | --- |
| GET / | 200 and Welcome to BESCOM followed by a newline |
| GET /api/v1/version | 200 application/json with `{"version":"development"}` on the default build |
| HEAD on either path | 200 with no response body |
| POST on either path | 405 with GET and HEAD in Allow |
| Unknown path under / or /api/v1 | 404 |

[Router tests](../../routers/init_test.go) use ResponseRecorder for dispatch and a real httptest server for HEAD. See [HANDOFF](../../HANDOFF.md#current) for binary checks. To repeat the port experiment, start a second instance on the same address and expect exit 1. Stop the first process, set HTTP_PORT to 9090, restart and request port 9090. Restore the original file. From an empty working directory the binary should reject web startup and still serve CLI help and version.

## Scope and preservation

The preserved [dev snapshot](https://github.com/datvtph41107/bescom/tree/93beb790c9c1452f3a24ca6668ed9f3de6b711e2) contains the prior backend. SQL, frontend, deployment files and modules/log and modules/util remain outside the active path. No .env, environment override, database, migrations, deployment or logger integration. Tests target the active packages listed in the Makefile. This checkpoint covers local development only.
