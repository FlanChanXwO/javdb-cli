# Development guide

[Documentation](index.md) · [简体中文](../zh-CN/development.md)

To build a local CLI from a checkout, use the Go version declared in `go.mod`
(currently `1.27.3`) and run these commands from the repository root:

```sh
sh scripts/build.sh
./build/javdb --version
```

The output is `build/javdb`, or `build/javdb.exe` on Windows. The version output
includes the source commit and build time. The build script uses `CGO_ENABLED=0`.

Linux binaries require glibc to start. The project container uses Debian.

## Check a change

Run the tests for the package you changed first, then the relevant regression
checks. The following commands provide the repository-wide checks:

```sh
go test ./...
go test -race ./...
go vet ./...
```

Ordinary checks use synthetic data and local test servers. Real API checks use
explicitly authorized accounts and targets. `auth.json` contains passwords and
JWTs; keep its contents out of logs, fixtures, and PRs.

If `pre-commit` is already installed, run the existing hooks:

```sh
pre-commit run --all-files
```

New committed tests cover main-path integration workflows and public SDK Examples.
Keep local unit and regression checks in ignored `*_local_test.go` files, and
temporary tools under `tmp/test/`. See the [test policy](../agent/standards/tests.md)
for the full rule.

## Find the implementation

| Location | Responsibility |
| --- | --- |
| `cmd/javdb/` | Binary entry point |
| `internal/cli/` | Commands, input, and presentation |
| `sdk/` | Public Go SDK used by the CLI and external applications |
| `internal/session/` | Configuration, client composition, and authentication lifecycle |
| `internal/i18n/` | English and Simplified Chinese CLI messages |

Read the [architecture reference](../maintainers/architecture.md) for detailed
ownership before changing package boundaries.

## Prepare a contribution

Follow [Contributing](../../CONTRIBUTING.md) for branch names, approved dependencies,
commit messages, PR metadata, and applicable checks. Keep the English and
Simplified Chinese public guides aligned when changing behavior.

For target builds, archive contents, containers, CI, or release work, use the
[maintenance and release guide](../maintainers/development.md). Agent collaboration
and coding rules live separately under [`docs/agent/`](../agent/README.md).
