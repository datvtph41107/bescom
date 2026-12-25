# BUILD-DEV-01 — Minimal executable corebase

Base: [BESCOM dev 93beb790](https://github.com/datvtph41107/bescom/tree/93beb790c9c1452f3a24ca6668ed9f3de6b711e2). Scope: `build-dev` only. The product requirements and historical implementation remain in Git. No merge to dev, no deployment or migration.

## Requirement and reading order

The operator can build and run the binary from the repository root, request `GET /`, and change the port in one file before restarting. Missing/malformed configuration stops startup. Help and version do not load configuration. This is a local development baseline, not the product API or a production-ready HTTP service.

1. [main.go](../../main.go): executable entry, version, exit code.
2. [cmd/main.go](../../cmd/main.go): create the urfave CLI root, register the default `web` command and dispatch it. Return 0 or 1.
3. [cmd/web.go](../../cmd/web.go): load settings, construct address, register an HTTP handler, bind socket, serve requests. The socket is bound before the listening message. `http.Server.Serve` owns and closes the listener.
4. [modules/setting/setting.go](../../modules/setting/setting.go): `ini.Load` reads/parses one file; require section and key, convert to int and validate range; return a typed value. No global state, no file writing, no environment reads. Fixed loopback host; port belongs to [conf/app.ini](../../conf/app.ini).
5. [Makefile](../../Makefile): build, run, scoped tests; no include of .env, generation, migrations or database.

Actual consumer path:

```text
main → cmd.NewMainApp → cmd.RunMainApp → cli.Command.Run
  → runWeb → setting.Load("conf/app.ini") → ini.Load → Config.HTTPPort
  → net.JoinHostPort → net.Listen → http.Server.Serve → GET /
```

The loader uses GetSection/GetKey to reject absent values, instead of silently creating defaults with MustXxx. A missing file fails at ini.Load. The path is relative to the process working directory. No provider/interface, path resolver, init hook, Before callback or context-based storage is needed by one consumer. No CLI port or host flags. No custom signal handler or graceful drain yet; the operating system terminates the local process on Ctrl+C. No TLS; fixed 127.0.0.1; a fixed 5s header-read timeout is a basic HTTP boundary, not a configurable policy. Other paths or methods do not invoke the root GET handler.

## Three references (source evidence, not architecture mandates)

| Responsibility | Gitea | SimpleBank | BESCOM build-dev |
| --- | --- | --- | --- |
| Entry | [main.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/main.go) calls cmd.NewMainApp, RunMainApp; sets global metadata, git proxy, logger cleanup | [main.go](https://github.com/techschool/simplebank/blob/97f000fe58ad01a0774179ffa8884ac7784cf263/main.go) loads config then constructs DB, task worker, gateway, gRPC | Keep root main and CLI dispatch; remove unrelated metadata and cleanup |
| CLI | [cmd/main.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/cmd/main.go) registers web/default and other commands, wraps Before for inputs required by multiple commands | Direct executable; no equivalent CLI composition in main.go | Retain web/default and help/version; invoke load directly inside web action |
| Settings | [path.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/path.go), [config_provider.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/config_provider.go), [setting.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/setting.go): path inputs, shared provider, common loaders, mutable config and saving controls | [util/config.go](https://github.com/techschool/simplebank/blob/97f000fe58ad01a0774179ffa8884ac7784cf263/util/config.go): Viper reads app.env, AutomaticEnv, Unmarshal to Config; main passes values to consumers | One app.ini, direct ini library; explicit typed return as in SimpleBank; no global provider, persistence, or env precedence |
| HTTP | [cmd/web.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/cmd/web.go), [setting/server.go](https://github.com/go-gitea/gitea/blob/fab4e500b9f56b928569a22847f72e62b1bd2c11/modules/setting/server.go): web command, server settings, installation and runtime listeners | [api/server.go](https://github.com/techschool/simplebank/blob/97f000fe58ad01a0774179ffa8884ac7784cf263/api/server.go): server struct, Gin routes, Start(address); current main also uses a gateway | net/http and one route; setting.HTTPPort has a real consumer; defer Chi, middleware, auth and data access |

Sources inspected at Gitea fab4e500 and SimpleBank master 97f000fe. The source supports the comparison of mechanisms, not a claim that these are universally necessary. Gitea has saving/installation and several commands; copying the provider now would add contracts without an equivalent requirement. SimpleBank has multiple consumers and uses env syntax, but its choice of env format and Gin does not create a BESCOM requirement. No upstream code was copied into the new files.

## Scope and preservation

- Active production Go files are main.go, cmd/main.go, cmd/web.go and modules/setting/setting.go. Only the active packages are included in make test.
- Old cmd/api.go, retention.go, server.go and associated tests; the old setting package; API, routing, services and other old backend packages; old DB runtime and SQLC helpers are available in the immutable base revision, not the active build-dev working tree. No old business implementation was rewritten. SQL migrations and query trees remain unchanged; no database operation was executed. SQLC helpers must be recovered/reviewed from dev when reintroducing DB. No claim the entire repository is buildable with go test ./...
- modules/log and modules/util are retained byte-for-byte (util is an existing logger dependency). No import, initialization or call from the active path. Review and rewrite logging later, based on a demonstrated requirement.
- .env.example is omitted from this branch, and no .env is read; existing deployment scripts and frontend are retained reference files, not supported runtime paths on build-dev. Do not execute the old deployment procedures against this baseline.
- go.mod/go.sum remain pinned to the base for later review; their listing does not imply runtime usage. No Gin. Product docs are retained; links to removed implementations refer to the base dev history.

## Verification and learning tasks

In a real Go 1.27.1 environment (repository toolchain pin), from the root:

```sh
make build
./bin/bescom --version
./bin/bescom web
# In another terminal:
curl -i http://127.0.0.1:8080/
make test
```

Expected HTTP 200 with Welcome to BESCOM. Stop the server (Ctrl+C); change HTTP_PORT to 9090, restart, request 9090. Start a second process at the same port: expect a bind error and exit 1, not a misleading listening line. Run binary from an empty temporary working directory: expect file-not-found and exit 1; --version and --help should still work. Change port to 0/abc: expect error and no listener. Restore tracked app.ini afterwards.

Actual checks in agent environment: make dry-run for build/server/test emitted Go commands; Go compiler unavailable (go version returned "Unknown option: version"; make build and make test failed because there is no Go toolchain). No claim of compile, test, runtime, request handling or production acceptance. Source reviewed only. First learner task is to run the checkpoint locally, trace main → CLI action → setting.Load → socket → handler, and rewrite one file at a time. No new layer before a requirement and consumer are identified.
