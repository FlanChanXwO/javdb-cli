<div align="center">

# javdb-cli

**JavDB CLI · Public Go SDK · Agent skill**

[English](README.md) · [简体中文](README.zh-CN.md)

<p><a href="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml"><img alt="Quality gate" src="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml/badge.svg?event=push"></a> <a href="https://github.com/FlanChanXwO/javdb-cli/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/FlanChanXwO/javdb-cli?style=flat-square"></a> <img alt="Views" src="https://hits.sh/github.com/FlanChanXwO/javdb-cli.svg?style=flat-square&amp;label=views"></p>

[Install](#install) · [Quick start](#60-second-quick-start) · [Interfaces](#choose-your-interface) · [Documentation](#documentation) · [Contributing](CONTRIBUTING.md)

</div>

`javdb-cli` is an independent, unofficial command-line client and Go SDK for the
[JavDB](https://javdb.com) App JSON API. It gives people, coding agents, and Go
applications one consistent capability surface for search, catalog navigation,
movie details, review pages, selected thumbnail/preview asset writes, magnets, rankings, and
authenticated user lists. It is not a
website scraper, does not include MCP, and is not affiliated with, endorsed by,
or related to JavDB or its operators. Use it only in accordance with JavDB's
terms and the laws that apply to you.

## Why javdb-cli?

- **CLI and public Go SDK** — the CLI and importable `javdb` package cover search, detail,
  review pages, selected thumbnail/preview asset writes, tags, browsing, entity
  filmographies, magnets, rankings, TOP250, collections, authenticated
  watch/want data, and reverse image search with strict number linking
  (`javdb search IMAGE`, `javdb cache reverse-search`).
- **Integrated magnet search** — `javdb search KEYWORD --magnets N` combines movie search,
  filtering, ranking, and magnet retrieval; text output emits magnet URIs and `--ndjson`
  emits pipeline envelopes.
- **Composable pipelines** — most commands accept non-TTY stdin batches;
  TTY stdout defaults to human-readable text, non-TTY to stable record streams;
  explicit `--ndjson` emits `javdb.pipeline/v1` envelopes so command output can
  feed the next command (`javdb search --ndjson | javdb detail`); `--json` keeps
  legacy aggregate shapes where applicable, while fan-out list and collection
  results use stable `id`/`ref` fields and raw `data.list`/`data.entity` values.
  Every fan-out record requires a non-empty stable ID; missing IDs fail explicitly,
  while a missing display name falls back to the ID in `ref`.
  The lists/collections fan-out NDJSON shape is an intentional v1 machine-contract
  migration. Legacy human output and explicit aggregate `--json` retain their
  existing output shapes; list/entity records without a stable ID fail explicitly.
- **API client, not a scraper** — commands use the App JSON API with explicit
  host and proxy selection; failures remain visible rather than becoming
  fabricated empty results.
- **Useful agent navigation** — JSON output, stable graph IDs from `detail`,
  and an included [operator skill](skills/javdb-cli/SKILL.md) support safe,
  multi-step automation.
- **Local multi-account credentials** — username/password/token data stays in
  `~/.javdb-cli/auth.json` with mode `0600` on POSIX platforms; normal command
  output never prints the JWT.
- **Deliberate state changes** — watch/want marks, default-account changes,
  configuration writes, and tag-cache refreshes are explicit CLI operations.
- **Native release evidence** — macOS, Linux, and Windows on amd64 and arm64
  are built, packaged, extracted, and smoke-tested by CI.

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

The release contract covers macOS, Linux, and Windows on amd64 and arm64. See
the [development guide](docs/maintainers/development.md#构建打包与平台)
for reproducible target builds and archive contents.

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

# 挂载命名卷持久化登录状态与缓存；容器内默认工作目录是 /work。
docker run --rm -v javdb-cli-state:/home/javdb/.javdb-cli \
  ghcr.io/flanchanxwo/javdb-cli:latest auth login
docker run --rm -v javdb-cli-state:/home/javdb/.javdb-cli \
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

## 60-second quick start

```bash
# Sign in interactively; the CLI never prints the JWT.
javdb auth login
javdb auth check --json

# Find a movie and inspect graph IDs for the next navigation step.
javdb search ABC-123 --limit 5 --json
javdb detail ABC-123 --json
javdb comments ABC-123 --page 1 --limit 20 --json

# Browse a tag and request a filtered magnet list (works without login).
javdb browse --tag 巨乳 --main m --limit 20 --json
javdb magnets ABC-123 --cnsub --hd --json

# Discover movie media assets, then download exactly what you need.
javdb assets list ABC-123 --type image 1-4 | javdb assets download -d ./images
javdb assets list ABC-123 --type video | javdb assets download -o ./preview.mp4
```

Run `javdb --help` or read the [complete command reference](docs/en/cli-reference.md) for
all commands, flags, configuration keys, and authentication requirements.

Movie-number targeting is safe and format-tolerant: surrounding whitespace is
trimmed, matching is case-insensitive, and one unique formatting-equivalent
number may be accepted. Ambiguous or fuzzy-only results fail instead of
selecting the first fuzzy result. Use `--id` only for a confirmed internal movie
ID.

## Choose your interface

### CLI

Use tabular output interactively and `--json` when a command exposes it and an
agent or script needs stable fields:

```bash
javdb rankings movies --type fc2 --period week
javdb rankings movies --period week --json
javdb actor 山手梨愛 --main m --has-magnets --json
javdb lists search 巨乳 --zone all --json
javdb lists simple ABC-123 --json
javdb lists add -l Default ABC-123
```

Movie and playback rankings accept `censored`, `uncensored`, `western`, or
`fc2` as their zone selector; ranking periods use `day`, `week`, or `month`.

`search --zone` and `lists search --zone` accept the same five zone names and
reject invalid values before making a network request. For integrated magnet
search, `--min-size` is non-negative; zero is valid, including when a unit
suffix is used.

The global `--proxy URL` and `--host auto|mirror|main|URL` flags affect only that command.
The default `auto` host reuses the cached route immediately when validation succeeds.
Only a failed cache validation discovers the startup candidates, selects the fastest
App API host, and rewrites `~/.javdb-cli/route.json`; a fixed host skips route discovery entirely.
Use `javdb config get` before relying on persisted settings.

### Go SDK

```go
package main

import (
	"context"
	"fmt"

	"github.com/FlanChanXwO/javdb-cli/sdk"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

func main() {
	c, err := javdb.New(javdb.WithHost(javdb.HostMirror))
	if err != nil {
		panic(err)
	}

	res, err := c.Movies().Search(context.Background(), movie.SearchRequest{Keyword: "ABC-123", Page: 1})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(res.Items))
}
```

Import `github.com/FlanChanXwO/javdb-cli/sdk`; it declares `package javdb`, so
examples continue to use `javdb`. The [SDK guide](docs/en/sdk.md) documents public
models, client options, and caller responsibilities.

### Agent skill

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

## Authentication and credential safety

`javdb auth login` is the recommended setup. It keeps the username, password,
and session token in the local multi-account store
`~/.javdb-cli/auth.json` (mode `0600` where POSIX permissions exist). Do not
commit, print, paste, or upload that file, passwords, or JWTs.

Normal `auth login` recognizes captchas locally using ONNX. Production needs the Go
CLI and an on-demand ONNX Runtime installation. Use `--manual-captcha` for manual
entry and [`javdb model`](docs/en/cli-reference.md#local-models) to manage resources
and purpose selection.

AI callers can use `javdb auth login --ocr --json` for one-step automatic login
with the saved account or an authorized `--credentials-file PATH`. Existing
`javdb auth login --json` keeps its [two-stage sign-in](docs/en/cli-reference.md#two-stage-sign-in-for-ai-callers):
retrieve an image and challenge ID, then submit the user's answer.

```bash
javdb auth list
javdb auth use USER_ID
javdb auth check --json
```

`javdb auth check` verifies the default token without printing it. Token expiry
is surfaced clearly by default. `auto_relogin` is opt-in and uses the saved
password for one re-login attempt; enable it only when you accept that behavior:

```bash
javdb config set auto_relogin true
```

All business commands reuse the saved default account. Public queries support
anonymous access when the upstream route allows it; authentication failures tell
you to run `javdb auth login`. The opt-in `auto_relogin` setting applies consistently
to normal and piped commands. A server captcha requirement uses the same local OCR,
with one recognition attempt. Interactive failures offer manual recovery;
automation failures exit nonzero with recovery guidance. Schedule commands using your own cronjob or external program.
`auth check` checks the current token with the server.
See the [authentication contract](docs/en/cli-reference.md#authentication-and-local-state).

Diagnostics use stderr; select JSON with `--log-format json` or adjust verbosity
with `--log-level debug|info|warning|error`. Help and prompts follow the system
language (English or Simplified Chinese), separately from the API's `lang` setting.
TOP250 and personal-list commands require a signed-in default account.
`mark`/`unmark`, account changes, and `config set`/`unset` modify server or
local state and should be used deliberately. `javdb assets download` writes
selected media assets to explicit new local paths and outputs only the final
path per line. MP4 supports one H.264 track and at most one mono/stereo AAC-LC track;
see the [media contract](docs/en/cli-reference.md#local-movie-assets) for validation boundaries.
`javdb assets list` performs best-effort streaming metadata probes after
filtering and selectors. JSON/NDJSON always expose `type` and `url`, adding
available image `width`/`height` and preview-video `duration` (integer
seconds); TTY adds compact `SIZE`/`DURATION` columns. Pipe output remains
strictly `TYPE<TAB>URL` for `assets download`. Probing is enabled by default
and uses a bounded worker pool; inspect or disable it with
`javdb config get/set assets.probe.enabled` and
`assets.probe.concurrency` (default `4`). A failed individual probe only
omits metadata, including a media request that times out on its own; cancelling
or expiring the parent context still fails the call.
They never download a full movie or magnet target and never replace an existing
file.

## Documentation

| Guide | Use it for |
| --- | --- |
| [CLI reference](docs/en/cli-reference.md) | Commands, flags, authentication, configuration, and common workflows |
| [Agent operator skill](skills/javdb-cli/SKILL.md) | Safe agent routing, secrets, writes, discovery, and errors |
| [Go SDK](docs/en/sdk.md) | Public client, models, and options |
| [Architecture (Simplified Chinese)](docs/maintainers/architecture.md) | Package boundaries and runtime flow |
| [Development](docs/en/development.md) | Local builds, checks, and contribution entry points |
| [Documentation map](docs/en/index.md) | Public guides and detailed maintenance references |
| [Contributing](CONTRIBUTING.md) | Local quality gates and contribution rules |
| [Changelog](changelog/README.md) | Versioned bilingual release notes |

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
