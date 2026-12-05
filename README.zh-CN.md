<div align="center">

# javdb-cli

**JavDB CLI · Public Go SDK · Agent skill**

[English](README.md) · [简体中文](README.zh-CN.md)

<p><a href="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml"><img alt="Quality gate" src="https://github.com/FlanChanXwO/javdb-cli/actions/workflows/ci.yml/badge.svg?event=push"></a> <a href="https://github.com/FlanChanXwO/javdb-cli/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/FlanChanXwO/javdb-cli?style=flat-square"></a> <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/FlanChanXwO/javdb-cli?style=flat-square"></a> <img alt="Views" src="https://hits.sh/github.com/FlanChanXwO/javdb-cli.svg?style=flat-square&amp;label=views"></p>

[安装](#安装) · [快速开始](#60-秒快速开始) · [使用入口](#选择使用入口) · [文档](#文档) · [参与贡献](CONTRIBUTING.zh-CN.md)

</div>

`javdb-cli` 是独立开发的非官方命令行客户端与 Go SDK，用于访问
[JavDB](https://javdb.com) App JSON API。它为用户、AI Agent 和 Go 应用提供统一的
搜索、目录导航、影片详情、单页评论、选定缩略图/预览资源写入、磁力、排行与已认证用户列表能力；它不是网页爬虫、不包含 MCP，
也不与 JavDB 或其运营方存在隶属、认可或其他关联。请仅在遵守 JavDB 条款和所在地适用法律的
前提下使用。

## 为什么选择 javdb-cli？

- **CLI 与公开 Go SDK**——CLI 与可导入的 `javdb` 包都覆盖搜索、详情、标签、浏览、实体片单、磁力、
  单页评论、选定缩略图/预览资源写入、排行、TOP250、合集、已认证的想看/看过数据，以及以图搜番
  与严格番号联动（`javdb search IMAGE`、`javdb cache reverse-search`）。
- **一体化磁力搜索**——`javdb search KEYWORD --magnets N` 一次完成影片搜索、筛选、排序和磁力获取；
  文本模式输出磁力 URI，`--ndjson` 输出管道信封。
- **可组合管道**——多数命令接受非 TTY stdin 批处理；TTY stdout 默认输出人类文本，
  非 TTY stdout 默认输出稳定记录流；显式 `--ndjson` 输出
  `javdb.pipeline/v1` NDJSON 信封，可把上一条命令的结果直接喂给下一条
  （`javdb search --ndjson | javdb detail`）；适用时 `--json` 保留既有聚合 shape，
  列表与合集的 fan-out 结果使用稳定的 `id`/`ref`，原始值分别位于
  `data.list`/`data.entity`。
  每个 fan-out 信封都必须有非空稳定 ID；缺少 ID 时显式失败，显示名称缺失时 `ref` 回退到 ID。
  列表与合集的 fan-out NDJSON 是有意的 v1 machine-contract 迁移。
  legacy 人类输出和显式聚合 `--json` 保持既有输出 shape；
  list/entity 缺少稳定 ID 时显式失败。
- **API 客户端而非爬虫**——命令通过 App JSON API 请求，并显式选择主机与代理；失败会原样
  显示，不会伪装成空结果。
- **适合 Agent 导航**——`detail` 提供稳定图 ID，命令支持 JSON 输出，并随仓库提供
  [操作 skill](skills/javdb-cli/SKILL.md)，可安全完成多步自动化。
- **本地多账号凭据**——用户名、密码和 token 保存在 `~/.javdb-cli/auth.json`（支持 POSIX
  权限的平台使用 `0600`）；常规命令输出绝不会打印 JWT。
- **有意识的状态变更**——看过/想看标记、默认账号变更、配置写入和标签缓存刷新都是显式操作。
- **原生发布证据**——CI 会在 macOS、Linux、Windows 的 amd64/arm64 平台构建、打包、解包并
  冒烟运行二进制。

## 安装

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

发布契约覆盖 macOS、Linux、Windows 的 amd64 与 arm64。可复现目标构建及归档内容见
[开发指南](docs/maintainers/development.md#构建打包与平台)。

### Docker（GHCR 与 Docker Hub）

每个 stable release 还会向 GitHub Container Registry 与 Docker Hub 发布相同的多架构镜像
（`linux/amd64` 与 `linux/arm64`）。镜像以非 root 用户运行，本地状态保存在
`/home/javdb/.javdb-cli`（按私有 `0700` 权限创建）；把命名卷挂载到该目录即可持久化登录状态与缓存。
默认 `/work` 由 `javdb` 用户可写，因此相对下载输出路径无需额外挂载即可使用。

```bash
docker run --rm ghcr.io/flanchanxwo/javdb-cli:v0.2.0 --version

# 挂载命名卷持久化登录状态与缓存；容器内默认工作目录是 /work。
docker run --rm -v javdb-cli-state:/home/javdb/.javdb-cli \
  ghcr.io/flanchanxwo/javdb-cli:latest auth login
docker run --rm -v javdb-cli-state:/home/javdb/.javdb-cli \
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

## 60 秒快速开始

```bash
# 交互式登录；CLI 不会打印 JWT。
javdb auth login
javdb auth check --json

# 搜索影片，再读取详情中的图 ID 以便后续导航。
javdb search ABC-123 --limit 5 --json
javdb detail ABC-123 --json
javdb comments ABC-123 --page 1 --limit 20 --json

# 按标签浏览，并获取经过筛选的磁力列表（无需登录）。
javdb browse --tag 巨乳 --main m --limit 20 --json
javdb magnets ABC-123 --cnsub --hd --json

# 先发现影片媒体资产，再精确下载所需内容。
javdb assets list ABC-123 --type image 1-4 | javdb assets download -d ./images
javdb assets list ABC-123 --type video | javdb assets download -o ./preview.mp4
```

运行 `javdb --help`，或阅读[完整命令参考](docs/zh-CN/cli-reference.md)，查看所有命令、flag、
配置键与认证要求。

影片番号定位采用安全且兼容格式差异的规则：会去除首尾空白，大小写不敏感；唯一且无歧义的格式等价番号也可以
接受。存在歧义或只有模糊候选时直接失败，不会选择搜索结果的首项。只有在确认引用是内部影片 ID 时才使用 `--id`。

## 选择使用入口

### Web UI（本地）

CLI 内置了一个免安装的本地 Web 应用，在浏览器里即可使用完整能力，无需记忆命令。它与 CLI 共享会话、凭据、配置和设备标识。

```bash
# 构建（Go 1.22+）并启动本地服务 127.0.0.1:8766
go build -o javdb-web ./cmd/javdb
./javdb-web web --addr 127.0.0.1:8766
# 打开 http://127.0.0.1:8766
```

![Web UI 海报墙](docs/screenshots/web-poster-wall.png)

Web UI 在 CLI 之上新增的能力：

- **搜索 → 详情 → 清单 → 影片，全链路打通。** 搜索结果打开详情抽屉；相关清单、关联实体、相关影片、磁力、资源和评论均可带返回栈逐级导航，而不是把每个命令做成一个孤立入口。
- **海报墙 / 列表双视图。** 响应式海报网格展示封面，可切换为紧凑表格；`?q=关键词` 可直接分享搜索链接。
- **封面稳定显示。** JavDB 图片 CDN 对响应做了混淆（首字节为 XOR 密钥），内置 `/api/image` 代理在服务端解码，返回有效图片，因此封面和详情预览图都能正常显示。
- **浏览器内账号管理。** 可在页面里登录、切换、移除账号并开关自动重登录，凭据仍保存在 CLI 的本地认证存储中。
- **发现与我的库。** 标签浏览、排行榜、TOP250、已看 / 想看 / 最近、个人清单均可访问。
- **异步导出任务。** 长导出在后台运行，带实时进度条、取消和 Excel 下载：
  - 递归「导出全部」，按 ID 去重并合并到 Excel；
  - 单个清单的全部影片导出；
  - 单个清单的磁力导出，按「最大 / 中字 / LTX」规则筛选。
- **可调但有硬下限的请求限速。** 请求间隔可在「任务」页设置为下限/上限之间的随机值，服务端强制钳制到最低 4 秒；交互式请求同样按固定间隔节流，批量任务严格串行执行，使自动行为贴近正常人工浏览。

### CLI

交互时使用表格输出；命令支持时，Agent 或脚本可使用 `--json` 获取稳定字段：

```bash
javdb rankings movies --type fc2 --period week
javdb rankings movies --period week --json
javdb actor 山手梨愛 --main m --has-magnets --json
javdb lists search 巨乳 --zone all --json
```

影片榜与播放榜的分区参数可用 `censored`、`uncensored`、`western` 或 `fc2`；
排行周期使用 `day`、`week` 或 `month`。

`search --zone` 与 `lists search --zone` 使用同一组五个分区值，非法值会在网络请求前被拒绝。
一体化磁力搜索的 `--min-size` 必须为非负数；零合法，带单位后缀时也一样。

全局 `--proxy URL` 与 `--host auto|mirror|main|URL` 仅影响本次命令。默认 `auto` 主机验证缓存
成功后会立即复用；只有缓存失效时才从 startup 配置发现候选、重选最快 App API 主机并改写
`~/.javdb-cli/route.json`。固定主机完全跳过线路发现。
依赖持久化设置前先执行 `javdb config get` 查看有效配置。

### Go SDK

```go
package main

import (
	"context"
	"fmt"

	"github.com/FlanChanXwO/javdb-cli/sdk"
)

func main() {
	c, err := javdb.New(javdb.WithHost(javdb.HostMirror))
	if err != nil {
		panic(err)
	}

	res, err := c.Search(context.Background(), "ABC-123", javdb.SearchOptions{Limit: 5})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(res.Movies()))
}
```

导入 `github.com/FlanChanXwO/javdb-cli/sdk`；它声明为 `package javdb`，因此示例仍使用
`javdb`。[SDK 指南](docs/zh-CN/sdk.md)说明公开模型、client options 与调用方职责。

### Agent skill

仓库提供 [skills/javdb-cli](skills/javdb-cli/SKILL.md)，为 AI Agent 定义专用操作 skill。
它规定了凭据处理、确认边界、命令级参数、JSON/错误处理与搜索到详情的导航。仅在明确的 JavDB
任务中加载，并在执行前用 `javdb <command> --help` 核对参数。

### 从 ClawHub 安装 javdb-cli Skill

使用 ClawHub 的 Agent 可以通过 `clawhub install javdb-cli` 安装已发布的
[`javdb-cli` Skill](https://clawhub.ai/flanchanxwo/skills/javdb-cli)；请将已安装的 skill 固定到对应的
published release 版本（当前为 `0.8.5`），不要跟随无版本的 `latest` tag。

## 认证与凭据安全

推荐用 `javdb auth login` 配置账号。用户名、密码与 session token 会保存于本地多账号存储
`~/.javdb-cli/auth.json`（支持 POSIX 权限的平台使用 `0600`）。不得提交、打印、粘贴或上传
该文件、密码或 JWT。

```bash
javdb auth list
javdb auth use USER_ID
javdb auth check --json
```

`javdb auth check` 会验证默认 token 而不会打印它。默认会明确报告 token 过期。`auto_relogin`
是 opt-in，且会用已保存密码重登一次；仅在接受这一行为后开启：

```bash
javdb config set auto_relogin true
```

所有业务命令统一复用默认账号。公开查询在上游线路允许时支持匿名访问，认证失败会提示运行
`javdb auth login`。显式开启的 `auto_relogin` 对普通调用和管道调用统一生效；
`auth check` 通过服务端检查当前 token。详见[认证契约](docs/zh-CN/cli-reference.md#登录与本机状态)。

诊断日志写 stderr，可用 `--log-format json` 选择 JSON，或用
`--log-level debug|info|warning|error` 调整级别。帮助与提示按系统语言使用英文或简体中文，
API 的 `lang` 配置保持原有含义。TOP250 与个人列表需要默认账号登录。
`mark`/`unmark`、账号变更以及 `config set`/`unset` 会修改服务端或本地状态，应审慎使用。
`javdb assets download` 会将选定的媒体资源写入明确指定的新本地路径，stdout 每行只输出最终路径。MP4 支持单 H.264 视频轨和至多一条 mono/stereo AAC-LC 音轨；校验边界见[媒体契约](docs/zh-CN/cli-reference.md#本地影片资源)。
`javdb assets list` 会在过滤与 selector 后执行有界并发的流式元数据 probe。JSON/NDJSON 始终输出
`type` 与 `url`，并在可用时增加图片 `width`/`height` 与预览视频 `duration`（整数秒）；TTY 增加
紧凑的 `SIZE`/`DURATION` 列。管道输出仍严格为 `TYPE<TAB>URL`，可直接交给 `assets download`。
probe 默认启用，可用 `javdb config get/set assets.probe.enabled` 与
`assets.probe.concurrency`（默认 `4`）查看或调整。单项 probe 失败只省略元数据，单个媒体请求自身
超时同样如此；只有父 context 被取消或到期才会让命令失败。
它们不会下载完整影片或磁力目标，也绝不会替换已有文件。

## 文档

| 文档 | 用途 |
| --- | --- |
| [命令参考](docs/zh-CN/cli-reference.md) | 命令、flag、认证、配置与常见流程 |
| [Agent 操作 skill](skills/javdb-cli/SKILL.md) | Agent 路由、密钥、写操作、检索与错误 |
| [Go SDK](docs/zh-CN/sdk.md) | 公开 client、模型和 options |
| [架构说明](docs/maintainers/architecture.md) | 包边界与运行流程 |
| [开发指南](docs/maintainers/development.md) | 工具链、测试、平台构建、打包与发版 |
| [文档导航](docs/index.md) | 多语言公开契约与维护者指南 |
| [贡献指南](CONTRIBUTING.zh-CN.md) | 本地质量门与贡献规范 |
| [更新日志](changelog/README.zh-CN.md) | 按版本归档的双语发布说明 |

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

## JavDB 官方 App

- **官方网站：** [javdb.com](https://javdb.com)
- **App 下载：** [GitHub Releases](https://github.com/bdvajstudio/javdb/releases)
