# javdb 使用指南

[English](README.md)

## 搜索与详情

```sh
javdb search ABC-123 --zone all --limit 5
javdb detail ABC-123
javdb comments ABC-123 --page 1 --limit 20 --json
javdb rankings movies --period week
```

搜索默认只查 `censored` 分区。`detail` 按番号定位，匹配有歧义时会报错。已知内部影片 ID 时用 `javdb detail --id ID`。运行 `javdb search --help` 查看筛选条件。

## 批量查询

```sh
javdb search ABC-123 --type movie --limit 5 --ndjson | javdb detail --ndjson
```

`--json` 输出聚合结果；`--ndjson` 每行输出一条 `javdb.pipeline/v1` 记录，适合传给下一条命令。诊断写入 stderr。批量处理可能同时返回成功记录和错误，脚本还要检查退出码。

## 保存缩略图和预览

```sh
javdb assets list ABC-123 --type image 1-4 | javdb assets download -d ./images
javdb assets list ABC-123 --type video | javdb assets download -o ./preview.mp4
```

资源管道默认每行输出类型和 URL，以制表符分隔。下载成功后输出本地路径，已有文件会保留。

## 登录与配置

公开查询可先匿名尝试。个人片库和 TOP250 需要登录。

```sh
javdb auth login --manual-captcha
javdb auth check
javdb config get
```

默认登录使用本地 OCR。识别失败、验证码过期或服务端明确拒绝验证码时，CLI 换题重试。首次尝试单独计算，默认最多尝试 4 次。要只尝试一次，运行 `javdb config set captcha.retry.max_retries 0`。也可在 `~/.javdb-cli/config.toml` 中设置重试策略：

```toml
[captcha.retry]
max_retries = 3
strategy = "random"
interval = "500ms"
random_max = "1s"
max_interval = "30s"
```

默认每次重试前随机等待 500ms～1s，stderr 显示本次等待时长和重试序号。首次取题和转人工立即进行。按 Ctrl+C 可取消等待。

| `strategy` | 每次重试前的等待时间 |
| --- | --- |
| `random` | 在 `interval` 和 `random_max` 之间独立均匀取值 |
| `fixed` | 固定为 `interval`，设为 `"0s"` 可立即重试 |
| `linear` | 从 `interval` 开始，每轮增加一个 `interval`，上限为 `max_interval` |
| `exponential` | 从 `interval` 开始，每轮翻倍，上限为 `max_interval` |

`max_retries` 为非负整数。除固定间隔可为零外，时长须为正，当前策略的上限须至少等于 `interval`。例如要将随机范围改为 2～4 秒，先运行 `javdb config set captcha.retry.random_max 4s`，再运行 `javdb config set captcha.retry.interval 2s`。

交互终端在自动尝试用尽后询问是否改为人工输入；`--manual-captcha` 直接进入人工验证。取消、账号密码错误或限流会立即结束登录。

自动化使用 `javdb auth login --ocr --json`，重试诊断写入 stderr。失败时返回原始错误；如 stdout 包含 `captcha_required`，可继续提交未使用的挑战。`javdb auth login --json` 保留先取题、再提交答案的两阶段流程。

`~/.javdb-cli/auth.json` 保存账号、密码和令牌，请勿分享。`auto_relogin` 默认关闭，开启后并发请求共享一次补登，验证码沿用上述重试设置。

`--host` 和 `--proxy` 只影响本次调用。`config set` 修改本地配置，`mark` 和 `unmark` 修改远端片库。

## Docker

```sh
docker run --rm ghcr.io/flanchanxwo/javdb-cli:latest search ABC-123 --limit 5
```

要保留登录状态和缓存，每次运行时在镜像名前加 `-v javdb-cli-state:/home/javdb/.javdb-cli`。交互登录时再加 `-it`。

## Go SDK

在 Go 模块中安装最新发行版，导入后的包名为 `javdb`。首页的[搜索示例](../../README.zh-CN.md#go-sdk)使用 `@main`。

```sh
go get github.com/FlanChanXwO/javdb-cli/sdk@latest
```

```go
import "github.com/FlanChanXwO/javdb-cli/sdk"
```

[ddddocr 许可声明](../ddddocr.md)
