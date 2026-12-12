<div align="center">

# javdb-cli

**JavDB CLI · Public Go SDK · Agent skill**

[English](README.md) · [简体中文](README.zh-CN.md)

<p><a href="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml"><img alt="Quality gate" src="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml/badge.svg?event=push"></a> <a href="https://github.com/FlanChanXwO/javdb-cli/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/FlanChanXwO/javdb-cli?style=flat-square"></a> <img alt="Views" src="https://hits.sh/github.com/FlanChanXwO/javdb-cli.svg?style=flat-square&amp;label=views"></p>

[Usage](docs/usage/README.md) · [Agent skill](#agent-skill) · [Go SDK](docs/usage/README.md#go-sdk) · [Changelog](changelog/README.md) · [Contributing](CONTRIBUTING.md)

</div>

An unofficial CLI and Go SDK for [JavDB](https://javdb.com). Search by movie number or image, inspect previews and manage your library. Pipe matches to another command, a script or an AI agent without parsing terminal text.

![Search for NCYF, inspect NCYF-035 by ID and download its preview.](docs/assets/javdb-pipeline.gif)

## Install

**Homebrew** on macOS or Linux:

```sh
brew install FlanChanXwO/tap/javdb-cli
```

**Go** with the [project toolchain](go.mod):

```sh
go install github.com/FlanChanXwO/javdb-cli/cmd/javdb@latest
```

Or use [Docker](docs/usage/README.md#docker) or a [release archive](https://github.com/FlanChanXwO/javdb-cli/releases/latest). Verify the archive against `checksums.txt`, then put `javdb` (`javdb.exe` on Windows) on your `PATH`. Linux binaries require glibc.

## From search to magnets

Try a public search without signing in. Replace `ABC-123` with a movie number.

```sh
javdb search ABC-123 --limit 5
```

To fetch details and magnets for each match, pass one `javdb.pipeline/v1` record per line. Each command reuses the movie ID, even when the number matches multiple movies.

```sh
javdb search ABC-123 --ndjson | javdb detail --ndjson | javdb magnets --ndjson
```

For a single JSON result, run `javdb detail ABC-123 --json`. For filters, run `javdb search --help`.

## Go SDK

Import `github.com/FlanChanXwO/javdb-cli/sdk` as package `javdb`. Run `go mod tidy` to resolve dependencies, or upgrade to the latest release:

```sh
go get github.com/FlanChanXwO/javdb-cli/sdk@latest
```

<details>
<summary>Print matching movie numbers and titles</summary>

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/FlanChanXwO/javdb-cli/sdk"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

func main() {
	client, err := javdb.New()
	if err != nil {
		log.Fatal(err)
	}
	page, err := client.SearchMovies(context.Background(), movie.SearchRequest{Keyword: "ABC-123"})
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range page.Items {
		fmt.Println(item.Number, item.Title)
	}
}
```

</details>

## Agent skill

The repository ships [skills/javdb-cli](skills/javdb-cli/SKILL.md), a dedicated
operator skill for coding agents. It defines credential handling, confirmation
boundaries, command-scoped flags, JSON/error handling, and search-to-detail
navigation. Load it only for explicit JavDB work, and verify each command's
flags with `javdb <command> --help`.

### Install the javdb-cli Skill from ClawHub

Install the [`javdb-cli` Skill](https://clawhub.ai/flanchanxwo/skills/javdb-cli) for the current release:

```sh
clawhub install javdb-cli --version 0.8.6
```

## Contributing

Bug reports, documentation fixes, tests, and focused features are welcome.
Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request; discuss
large or compatibility-sensitive changes first.

Thank you to everyone who helps improve javdb-cli.

[![Contributors](https://contrib.rocks/image?repo=FlanChanXwO/javdb-cli)](https://github.com/FlanChanXwO/javdb-cli/graphs/contributors)

[View all contributors](https://github.com/FlanChanXwO/javdb-cli/graphs/contributors)

## License

[MIT](LICENSE) © FlanChanXwO
