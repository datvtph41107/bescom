# BUILD-DEV-01 — Local HTTP corebase

Settings checkpoint BUILD-D06 · 2026-12-26 · [decision](#settings-checkpoint)

Original HTTP baseline · reviewed base [d0a079e](https://github.com/datvtph41107/bescom/tree/d0a079e0302514f2808fa9411c172fd58a82a0c8) · 2026-12-25

## Requirement and reading order

The operator starts a local web server from the repository root. The client can read the welcome text and check the running build against the CLI version. Changing the port requires restarting the process.

1. [main.go](../../main.go) supplies the build version (default `development`) and exit status.
2. [cmd/main.go](../../cmd/main.go) registers web as the default urfave command. Help and version work without INI.
3. [cmd/web.go](../../cmd/web.go) checks arguments and calls [setting.Load](../../modules/setting/setting.go) once. The working directory determines where `conf/app.ini` is read. The required [server] HTTP_PORT is an integer from 1 to 65535. Missing file, parse errors and invalid settings stop startup.
4. [server.go](../../modules/setting/server.go) maps the server section. `cfg.Server.ListenAddr()` combines the fixed IPv4 loopback address with the configured port. `runWeb` passes this address to `listen`. It passes `c.Root().Version` to [NormalRoutes](../../routers/init.go). Chi registers the home handler and mounts [API v1](../../routers/api/v1/api.go). [misc.Version](../../routers/api/v1/misc/version.go) captures the build string when routes are assembled. No version key or mutable package state is needed.
5. `listen(addr, handler)` binds before printing the listener address. A bind failure propagates to the CLI with exit code 1. The server owns the listener through Serve and has a 5-second header read timeout. Stop local development with Ctrl+C.

## Settings checkpoint

The web action rejects unexpected arguments before reading the file. With no INI, `bescom web extra` reports the argument error. Moving loading into a web Before hook while leaving validation in the action would hide that error. The version and help commands never require configuration.

Follow [Gitea's section loader](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/server.go) for the server-specific rules. Keep the result local to each command. Only `listen` opens the socket, so a valid port can still produce a bind error.

BUILD-D06 closes the single-file settings scope. Keep port 1–65535 because port zero requests a system-selected port. Reopen only for a regression or a changed requirement such as another configuration source, write-back or a new consumer with a different initialization order.

Verified on Linux with Go 1.27.1 against c88241f. Both builds passed make test and make build. The updated active packages passed vet and race checks. Both binaries agreed on missing and invalid configuration, argument precedence, help, version, default and explicit web, version JSON on ports 8080 and 9090 and duplicate bind failure.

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
