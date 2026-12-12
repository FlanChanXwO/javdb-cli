# javdb-cli

[简体中文](README.zh-CN.md) · [Usage](docs/usage/README.md) · [Agent skill](skills/javdb-cli/SKILL.md) · [Changelog](changelog/README.md) · [Contributing](CONTRIBUTING.md)

[![Release](https://img.shields.io/github/v/release/FlanChanXwO/javdb-cli)](https://github.com/FlanChanXwO/javdb-cli/releases/latest) [![Go](https://img.shields.io/github/go-mod/go-version/FlanChanXwO/javdb-cli)](go.mod) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

An unofficial CLI and Go SDK for [JavDB](https://javdb.com). Search by movie number or image, inspect previews and manage your library. Pipe matches to another command, a script or an AI agent without parsing terminal text.

![Search for NCYF, inspect NCYF-035 by ID and download its preview.](docs/assets/javdb-pipeline.gif)

The demo uses real CLI output filtered with `jq`. The train sequence is an original animation standing in for the downloaded video.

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

The package name is `javdb`. For the `SearchMovies` API shown here, use `main` in your Go module:

```sh
go get github.com/FlanChanXwO/javdb-cli/sdk@main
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
