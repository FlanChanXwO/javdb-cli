<div align="center">

# javdb-cli

**JavDB CLI · Public Go SDK · Agent skill**

[English](README.md) · [简体中文](README.zh-CN.md)

<p><a href="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml"><img alt="Quality gate" src="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml/badge.svg?event=push"></a> <a href="https://github.com/FlanChanXwO/javdb-cli/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/FlanChanXwO/javdb-cli?style=flat-square"></a> <img alt="Views" src="https://hits.sh/github.com/FlanChanXwO/javdb-cli.svg?style=flat-square&amp;label=views"></p>

[使用指南](docs/usage/README.zh-CN.md) · [Go SDK](docs/usage/README.zh-CN.md#go-sdk) · [更新日志](changelog/README.zh-CN.md) · [参与贡献](CONTRIBUTING.zh-CN.md)

</div>

`javdb-cli` 是非官方的 [JavDB](https://javdb.com) 命令行客户端与 Go SDK。你可以按番号或图片搜索影片、查看详情与排行、保存预览，或登录后管理个人片库。请遵守 JavDB 条款与当地法律。

## 安装

Linux 二进制启动需要 glibc，项目 Docker 镜像使用 Debian。

### Homebrew（macOS 与 Linux 推荐）

```bash
brew install FlanChanXwO/tap/javdb-cli
```

后续更新：

```bash
brew update
brew upgrade javdb-cli
```

启用 tap 部署后，Formula 会在验证完成的发版后更新。

### Go

源码构建与 `go install` 支持的工具链版本为 Go `1.27.3`。

请使用精确的已发布 tag：

```bash
go install github.com/FlanChanXwO/javdb-cli/cmd/javdb@v0.2.0
```

### Release 压缩包或源码构建

从 [GitHub Releases](https://github.com/FlanChanXwO/javdb-cli/releases) 下载与平台对应的
压缩包，先用同附的 `checksums.txt` 校验；再将 `javdb`（Windows 为 `javdb.exe`）放入 PATH 中的
目录。

构建当前 checkout 时，先安装 `go.mod` 声明的 Go `1.27.3`，再运行：

```bash
sh scripts/build.sh
./build/javdb --version
```

支持 macOS、Linux 和 Windows 的 amd64 与 arm64 平台。

### Docker（GHCR 与 Docker Hub）

每个 stable release 还会向 GitHub Container Registry 与 Docker Hub 发布相同的多架构镜像
（`linux/amd64` 与 `linux/arm64`）。镜像以非 root 用户运行，本地状态保存在
`/home/javdb/.javdb-cli`（按私有 `0700` 权限创建）；把命名卷挂载到该目录即可持久化登录状态与缓存。
默认 `/work` 由 `javdb` 用户可写，因此相对下载输出路径无需额外挂载即可使用。

```bash
docker run --rm ghcr.io/flanchanxwo/javdb-cli:v0.2.0 --version

# 挂载命名卷持久化登录状态与缓存；容器内默认工作目录是 /work。
docker run --rm -it -v javdb-cli-state:/home/javdb/.javdb-cli \
  ghcr.io/flanchanxwo/javdb-cli:latest auth login
docker run --rm -it -v javdb-cli-state:/home/javdb/.javdb-cli \
  ghcr.io/flanchanxwo/javdb-cli:latest search ABC-123 --limit 5
```

Docker Hub 镜像从启用该发布渠道后的 stable release 开始提供；这些版本可使用相同 tag，
镜像名为 `flanchanxwo/javdb-cli`。

两个 registry 都为最新 stable release 发布 `latest`，并发布精确版本 tag（`vX.Y.Z`）与
分架构 tag（`vX.Y.Z-linux-amd64`、`vX.Y.Z-linux-arm64`）。

### 更新

已发布的安装可先检查，再安装新版：

```bash
javdb update --check
javdb update
```

`update` 会识别 `javdb` 由 Homebrew、`go install` 还是 Release 压缩包管理，并选择对应渠道。
压缩包更新只下载当前 OS/架构的资产，用同一 Release 的 `checksums.txt` 校验 SHA-256，再验证下载
二进制报告的版本，最后替换可执行文件。`--check --json` 是机器可读且不写入的检查形式；
`--prerelease` 会纳入预发布 tag。Homebrew 安装只支持 stable release。现有的 `--proxy URL` 同样
适用于 Release 检查；`update` 会独立解析该代理并忽略 JavDB host 设置。

### 让 AI Agent 安装

把以下 prompt 复制给能访问本机终端的 Codex、Claude Code、Cursor 或其他 AI Agent：

```text
请为这台机器安装 https://github.com/FlanChanXwO/javdb-cli 的最新 stable 版本。检测操作系统和架构，只下载官方 GitHub Release 资产，必须先用 checksums.txt 中对应的 SHA-256 校验通过才安装；创建或修改任何 PATH 目录前先询问；绝不读取或输出 ~/.javdb-cli/auth.json 或凭据；最后运行 javdb --version 验证，并报告安装版本和所有变更文件。

同时从相同 stable release tag 安装完整的 skills/javdb-cli/ 目录到我确认的 Agent skills 目录。不要猜测 skills 路径，不要使用 main 分支的 skill 内容，并保留全部 references 文件。
```

## 快速开始

```sh
javdb search ABC-123 --limit 5
javdb detail ABC-123 --json
javdb --help
```

## Agent skill

仓库提供 [skills/javdb-cli](skills/javdb-cli/SKILL.md)，为 AI Agent 定义专用操作 skill。
它规定了凭据处理、确认边界、命令级参数、JSON/错误处理与搜索到详情的导航。仅在明确的 JavDB
任务中加载，并在执行前用 `javdb <command> --help` 核对参数。

### 从 ClawHub 安装 javdb-cli Skill

使用 ClawHub 的 Agent 可以通过 `clawhub install javdb-cli` 安装已发布的
[`javdb-cli` Skill](https://clawhub.ai/flanchanxwo/skills/javdb-cli)；请将已安装的 skill 固定到对应的
published release 版本（当前为 `0.8.6`），不要跟随无版本的 `latest` tag。

## 参与贡献

欢迎提交 bug、文档修复、测试和聚焦功能。发起 pull request 前请阅读
[CONTRIBUTING.zh-CN.md](CONTRIBUTING.zh-CN.md)；较大或影响兼容性的变更请先讨论。

感谢每一位帮助 javdb-cli 变得更好的贡献者。

<a href="https://github.com/FlanChanXwO"><img src="https://avatars.githubusercontent.com/u/104259619?s=96" width="48" height="48" alt="@FlanChanXwO"></a>
<a href="https://github.com/kanoshiou"><img src="https://avatars.githubusercontent.com/u/73424326?s=96" width="48" height="48" alt="@kanoshiou"></a>
<a href="https://github.com/LightYear512"><img src="https://avatars.githubusercontent.com/u/24778221?s=96" width="48" height="48" alt="@LightYear512"></a>

[查看全部贡献者](https://github.com/FlanChanXwO/javdb-cli/graphs/contributors)

## 许可证

[MIT](LICENSE) © FlanChanXwO

可选模型及字符表来自 [sml2h3/ddddocr](https://github.com/sml2h3/ddddocr/tree/c40f56f95412e10bcb9bd0bd24411e92f896d238)，采用 MIT 许可；上游许可原文统一收录于 [README.md](README.md#license)。

## JavDB 官方 App

- **官方网站：** [javdb.com](https://javdb.com)
- **App 下载：** [GitHub Releases](https://github.com/bdvajstudio/javdb/releases)
