# javdb-cli

[English](README.md) · [使用指南](docs/usage/README.zh-CN.md) · [Agent 技能](skills/javdb-cli/SKILL.md) · [更新日志](changelog/README.zh-CN.md) · [参与贡献](CONTRIBUTING.zh-CN.md)

[![Release](https://img.shields.io/github/v/release/FlanChanXwO/javdb-cli)](https://github.com/FlanChanXwO/javdb-cli/releases/latest) [![Go](https://img.shields.io/github/go-mod/go-version/FlanChanXwO/javdb-cli)](go.mod) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[JavDB](https://javdb.com) 的非官方 CLI 和 Go SDK。按番号或图片搜索影片、查看预览、管理个人片库。搜索结果可以直接交给下一条命令、脚本或 AI Agent，无需解析终端文本。

![搜索 NCYF，按 ID 查看 NCYF-035 的详情并下载预览。](docs/assets/javdb-pipeline.gif)

演示用 `jq` 筛选真实 CLI 输出。播放画面以原创夜车动画代替下载的预览视频。

## 安装

**Homebrew**（macOS 或 Linux）：

```sh
brew install FlanChanXwO/tap/javdb-cli
```

**Go**（使用[项目工具链](go.mod)）：

```sh
go install github.com/FlanChanXwO/javdb-cli/cmd/javdb@latest
```

也可以用 [Docker](docs/usage/README.zh-CN.md#docker) 或下载[发行包](https://github.com/FlanChanXwO/javdb-cli/releases/latest)。用 `checksums.txt` 校验压缩包后，将 `javdb`（Windows 为 `javdb.exe`）放入 `PATH`。Linux 二进制需要 glibc。

## 从搜索到磁力查询

公开搜索无需登录。把 `ABC-123` 换成要查的番号：

```sh
javdb search ABC-123 --limit 5
```

要逐部查询详情和磁力，用 `--ndjson` 每行传递一条 `javdb.pipeline/v1` 记录。即使同一番号匹配多部影片，后续命令也会沿用各自的影片 ID。

```sh
javdb search ABC-123 --ndjson | javdb detail --ndjson | javdb magnets --ndjson
```

只查一部影片的 JSON 详情用 `javdb detail ABC-123 --json`。运行 `javdb search --help` 查看筛选条件。

## Go SDK

导入后的包名为 `javdb`。要使用下方示例中的 `SearchMovies`，请在 Go 模块中安装 `main` 分支的 SDK：

```sh
go get github.com/FlanChanXwO/javdb-cli/sdk@main
```

<details>
<summary>打印匹配影片的番号和标题</summary>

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
