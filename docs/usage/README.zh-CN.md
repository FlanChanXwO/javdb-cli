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

省略 `--manual-captcha` 时默认使用本地 OCR。`~/.javdb-cli/auth.json` 保存账号、密码和令牌，请勿分享。`auto_relogin` 默认关闭，开启后会用保存的密码尝试重新登录一次。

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
