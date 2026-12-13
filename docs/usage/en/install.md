# Installation

[简体中文](../zh-CN/install.md) · [All guides](../README.md) · [Getting started](README.md)

Choose one method. If you already have `javdb`, check `javdb --version` first.

## CLI

**Homebrew** on macOS or Linux:

```sh
brew install FlanChanXwO/tap/javdb-cli
```

**Go** with the [project toolchain](../../../go.mod):

```sh
go install github.com/FlanChanXwO/javdb-cli/cmd/javdb@latest
```

Or use [Docker](#docker) or a [release archive](https://github.com/FlanChanXwO/javdb-cli/releases/latest). Verify the archive against `checksums.txt`, then put `javdb` (`javdb.exe` on Windows) on your `PATH`. Linux binaries require glibc.

## Verify, update and uninstall

```sh
javdb --version
javdb --help
javdb update --check
```

Run `javdb update` to upgrade. For Homebrew, you can also use `brew upgrade javdb-cli`. To uninstall, use `brew uninstall javdb-cli` or remove the installed executable for Go and archive installs. Keep `~/.javdb-cli` if you want to reuse settings and accounts.

## Docker

```sh
docker run --rm ghcr.io/flanchanxwo/javdb-cli:latest search ABC-123 --limit 5
```

To keep your login and cache, add `-v javdb-cli-state:/home/javdb/.javdb-cli` before the image name on every run. Add `-it` for interactive login.

## Agent Skill

The [operator skill](../../../skills/javdb-cli/SKILL.md) uses the installed `javdb` executable.

### Install the javdb-cli Skill from ClawHub

Install the [`javdb-cli` Skill](https://clawhub.ai/flanchanxwo/skills/javdb-cli) for the current release:

```sh
clawhub install javdb-cli --version 0.8.6
```

## Go SDK

The imported package name is `javdb`.

```go
import "github.com/FlanChanXwO/javdb-cli/sdk"
```

Run `go mod tidy` in your module to resolve dependencies. To upgrade to the latest release:

```sh
go get github.com/FlanChanXwO/javdb-cli/sdk@latest
```

[Go Doc](https://pkg.go.dev/github.com/FlanChanXwO/javdb-cli/sdk)
