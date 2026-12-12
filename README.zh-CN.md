<div align="center">

# javdb-cli

**JavDB CLI · Public Go SDK · Agent skill**

[English](README.md) · [简体中文](README.zh-CN.md)

<p><a href="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml"><img alt="Quality gate" src="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml/badge.svg?event=push"></a> <a href="https://github.com/FlanChanXwO/javdb-cli/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/FlanChanXwO/javdb-cli?style=flat-square"></a> <img alt="Views" src="https://hits.sh/github.com/FlanChanXwO/javdb-cli.svg?style=flat-square&amp;label=views"></p>

[使用指南](docs/usage/README.zh-CN.md) · [Agent 技能](#agent-skill) · [Go SDK](docs/usage/README.zh-CN.md#go-sdk) · [更新日志](changelog/README.zh-CN.md) · [参与贡献](CONTRIBUTING.zh-CN.md)

</div>

[JavDB](https://javdb.com) 的非官方 CLI 和 Go SDK。按番号或图片搜索影片、查看预览、管理个人片库。搜索结果可以直接交给下一条命令、脚本或 AI Agent，无需解析终端文本。

![搜索 NCYF，按 ID 查看 NCYF-035 的详情并下载预览。](docs/assets/javdb-pipeline.gif)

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

直接导入 `github.com/FlanChanXwO/javdb-cli/sdk`，使用包名 `javdb`。运行 `go mod tidy` 补齐依赖，或用以下命令更新到最新发行版：

```sh
go get github.com/FlanChanXwO/javdb-cli/sdk@latest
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

## Agent skill

仓库提供 [skills/javdb-cli](skills/javdb-cli/SKILL.md)，为 AI Agent 定义专用操作 skill。
它规定了凭据处理、确认边界、命令级参数、JSON/错误处理与搜索到详情的导航。仅在明确的 JavDB
任务中加载，并在执行前用 `javdb <command> --help` 核对参数。

### 从 ClawHub 安装 javdb-cli Skill

安装与当前发行版对应的 [`javdb-cli` Skill](https://clawhub.ai/flanchanxwo/skills/javdb-cli)：

```sh
clawhub install javdb-cli --version 0.8.6
```

## 参与贡献

欢迎提交 bug、文档修复、测试和聚焦功能。发起 pull request 前请阅读
[CONTRIBUTING.zh-CN.md](CONTRIBUTING.zh-CN.md)；较大或影响兼容性的变更请先讨论。

感谢每一位帮助 javdb-cli 变得更好的贡献者。

[![贡献者](https://contrib.rocks/image?repo=FlanChanXwO/javdb-cli)](https://github.com/FlanChanXwO/javdb-cli/graphs/contributors)

[查看全部贡献者](https://github.com/FlanChanXwO/javdb-cli/graphs/contributors)

## 许可证

[MIT](LICENSE) © FlanChanXwO
