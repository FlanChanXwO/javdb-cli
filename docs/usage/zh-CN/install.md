# 安装指南

[English](../en/install.md) · [文档索引](../README.md) · [快速上手](README.md)

任选一种方式安装。已安装的用户先用 `javdb --version` 查看当前版本。

## CLI

**Homebrew**（macOS 或 Linux）：

```sh
brew install FlanChanXwO/tap/javdb-cli
```

**Go**（使用[项目工具链](../../../go.mod)）：

```sh
go install github.com/FlanChanXwO/javdb-cli/cmd/javdb@latest
```

也可以用 [Docker](#docker) 或下载[发行包](https://github.com/FlanChanXwO/javdb-cli/releases/latest)。用 `checksums.txt` 校验压缩包后，将 `javdb`（Windows 为 `javdb.exe`）放入 `PATH`。Linux 二进制需要 glibc。

## 验证、更新与卸载

```sh
javdb --version
javdb --help
javdb update --check
```

运行 `javdb update` 升级。Homebrew 用户也可运行 `brew upgrade javdb-cli`。卸载时，Homebrew 用户运行 `brew uninstall javdb-cli`，Go 和发行包用户移除安装的可执行文件。要保留配置和账号，请保留 `~/.javdb-cli`。

## Docker

```sh
docker run --rm ghcr.io/flanchanxwo/javdb-cli:latest search ABC-123 --limit 5
```

要保留登录状态和缓存，每次运行时在镜像名前加 `-v javdb-cli-state:/home/javdb/.javdb-cli`。交互登录时再加 `-it`。

## Agent Skill

[操作技能](../../../skills/javdb-cli/SKILL.md) 调用已安装的 `javdb`。

### 从 ClawHub 安装 javdb-cli Skill

安装与当前发行版对应的 [`javdb-cli` Skill](https://clawhub.ai/flanchanxwo/skills/javdb-cli)：

```sh
clawhub install javdb-cli --version 0.9.0
```

## Go SDK

导入 SDK 后使用包名 `javdb`。

```go
import "github.com/FlanChanXwO/javdb-cli/sdk"
```

在模块目录运行 `go mod tidy` 补齐依赖。要升级到最新发行版，运行：

```sh
go get github.com/FlanChanXwO/javdb-cli/sdk@latest
```

[Go Doc](https://pkg.go.dev/github.com/FlanChanXwO/javdb-cli/sdk)
