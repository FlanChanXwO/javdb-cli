<div align="center">

# javdb-cli

**JavDB CLI · Public Go SDK · Agent skill**

[English](README.md) · [简体中文](README.zh-CN.md)

<p><a href="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml"><img alt="Quality gate" src="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml/badge.svg?event=push"></a> <a href="https://github.com/FlanChanXwO/javdb-cli/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/FlanChanXwO/javdb-cli?style=flat-square"></a> <img alt="Views" src="https://hits.sh/github.com/FlanChanXwO/javdb-cli.svg?style=flat-square&amp;label=views"></p>

[Usage](docs/usage/README.md) · [Go SDK](docs/usage/README.md#go-sdk) · [Changelog](changelog/README.md) · [Contributing](CONTRIBUTING.md)

</div>

`javdb-cli` is an unofficial command-line client and Go SDK for [JavDB](https://javdb.com). Search by movie number or image, inspect details and rankings, save previews, or sign in to manage your library. Follow the JavDB terms and local laws.

## Install

Linux builds require glibc to start. The project Docker image uses Debian.

### Homebrew (recommended on macOS and Linux)

```bash
brew install FlanChanXwO/tap/javdb-cli
```

Upgrade later with:

```bash
brew update
brew upgrade javdb-cli
```

The Formula is updated after a verified release when tap deployment is enabled.

### Go

Go `1.27.3` is the supported toolchain version for source builds and `go install`.

Use an exact published tag:

```bash
go install github.com/FlanChanXwO/javdb-cli/cmd/javdb@v0.2.0
```

### Release archive or source build

Download the archive for your platform from
[GitHub Releases](https://github.com/FlanChanXwO/javdb-cli/releases), verify it
against the accompanying `checksums.txt`, and place `javdb` (`javdb.exe` on
Windows) in a directory on your `PATH`.

To build the checkout, install Go `1.27.3` as declared in `go.mod` and run:

```bash
sh scripts/build.sh
./build/javdb --version
```

Releases support amd64 and arm64 on macOS, Linux, and Windows.

### Docker (GHCR and Docker Hub)

Every stable release also publishes the same multi-architecture image
(`linux/amd64` and `linux/arm64`) to the GitHub Container Registry and Docker
Hub. The image runs as a non-root user and keeps local state under
`/home/javdb/.javdb-cli` (created with private `0700` permissions); mount a named
volume there to persist login and cache between runs. The default `/work`
directory is writable by `javdb`, so relative download output paths work without
additional bind mounts.

```bash
docker run --rm ghcr.io/flanchanxwo/javdb-cli:v0.2.0 --version

# Persist credentials and cache in a named volume. The working directory is /work.
docker run --rm -it -v javdb-cli-state:/home/javdb/.javdb-cli \
  ghcr.io/flanchanxwo/javdb-cli:latest auth login
docker run --rm -it -v javdb-cli-state:/home/javdb/.javdb-cli \
  ghcr.io/flanchanxwo/javdb-cli:latest search ABC-123 --limit 5
```

Docker Hub images are published for stable releases created after that channel
is enabled. For those releases, use `flanchanxwo/javdb-cli` with the same tag.

Both registries publish `latest` for the newest stable release, exact version
tags (`vX.Y.Z`), and per-architecture tags (`vX.Y.Z-linux-amd64`,
`vX.Y.Z-linux-arm64`).

### Update

Published installations can check for a newer release and install it with:

```bash
javdb update --check
javdb update
```

`update` detects whether `javdb` is managed by Homebrew, `go install`, or a
Release archive, then uses that matching channel. Archive updates fetch only the
current OS/architecture asset, verify its SHA-256 against the same Release's
`checksums.txt`, validate the downloaded binary's version, and then replace the
executable. `--check --json` is the machine-readable, no-write form;
`--prerelease` includes prerelease tags. A Homebrew installation supports stable
releases only. The existing `--proxy URL` setting also applies to Release checks;
`update` resolves that proxy independently and ignores JavDB host settings.

### Install with a coding agent

Copy this prompt into Codex, Claude Code, Cursor, or another local coding agent
with terminal access:

```text
Install the latest stable javdb-cli from https://github.com/FlanChanXwO/javdb-cli for this machine. Detect the operating system and architecture, download only official GitHub Release assets, require the matching published SHA-256 from checksums.txt before installing, ask before creating or changing any PATH directory, never read or output ~/.javdb-cli/auth.json or credentials, verify with javdb --version, and report the installed version plus every changed file.

Also install the complete skills/javdb-cli/ directory from the same stable release tag into the agent skills directory that I confirm. Do not guess that skills path, do not use the main branch for the skill, and preserve all reference files.
```

## Quick start

```sh
javdb search ABC-123 --limit 5
javdb detail ABC-123 --json
javdb --help
```

## Agent skill

The repository ships [skills/javdb-cli](skills/javdb-cli/SKILL.md), a dedicated
operator skill for coding agents. It defines credential handling, confirmation
boundaries, command-scoped flags, JSON/error handling, and search-to-detail
navigation. Load it only for explicit JavDB work, and verify each command's
flags with `javdb <command> --help`.

### Install the javdb-cli Skill from ClawHub

Agents using ClawHub can install the published [`javdb-cli` Skill](https://clawhub.ai/flanchanxwo/skills/javdb-cli)
with `clawhub install javdb-cli`; pin the installed skill to the matching
published release version, currently `0.8.6`, rather than following an
unversioned `latest` tag.

## Contributing

Bug reports, documentation fixes, tests, and focused features are welcome.
Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request; discuss
large or compatibility-sensitive changes first.

Thank you to everyone who helps improve javdb-cli.

<a href="https://github.com/FlanChanXwO"><img src="https://avatars.githubusercontent.com/u/104259619?s=96" width="48" height="48" alt="@FlanChanXwO"></a>
<a href="https://github.com/kanoshiou"><img src="https://avatars.githubusercontent.com/u/73424326?s=96" width="48" height="48" alt="@kanoshiou"></a>
<a href="https://github.com/LightYear512"><img src="https://avatars.githubusercontent.com/u/24778221?s=96" width="48" height="48" alt="@LightYear512"></a>

[View all contributors](https://github.com/FlanChanXwO/javdb-cli/graphs/contributors)

## License

[MIT](LICENSE) © FlanChanXwO

The optional model and charset come from [sml2h3/ddddocr](https://github.com/sml2h3/ddddocr/tree/c40f56f95412e10bcb9bd0bd24411e92f896d238), licensed under MIT. The upstream notice is included here.

<details>
<summary>ddddocr MIT notice</summary>

```text
The MIT License (MIT)
Copyright © 2022 <copyright holders>

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the “Software”), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

</details>

## Official JavDB App

- **Website:** [javdb.com](https://javdb.com)
- **App Download:** [GitHub Releases](https://github.com/bdvajstudio/javdb/releases)
