# 快速上手

[English](../en/README.md) · [文档索引](../README.md)

搜索、查看详情和获取磁力链接前，请先登录。将示例中的 `ABC-123` 换成实际番号。

[安装指南](install.md) · [命令参考](command.md) · [配置参考](config.md) · [脚本与自动化](script.md)

```sh
javdb auth login --manual-captcha
javdb auth check
```

如果未登录时遇到 `JWTVerificationError: Invalid Signature`，请先登录再重试。参见[匿名访问范围](command.md#匿名访问范围)。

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
javdb assets list ABC-123 --type video 1 | javdb assets download -o ./preview.mp4
```

资源管道默认每行输出类型和 URL，以制表符分隔。下载成功后输出本地路径，已有文件会保留。

## 登录与配置

首次创建配置时，中文系统写入 `lang = "zh-CN"`，其他系统写入 `lang = "en"`。以后切换系统语言会保留已有配置。要改变 API 响应语言，运行 `javdb config set lang zh-CN`，或用 `JAVDB_LANG` 临时覆盖。

```sh
javdb config get
```

自动重试次数和等待策略见[配置参考](config.md)。

交互终端在自动尝试用尽后询问是否改为人工输入；`--manual-captcha` 直接进入人工验证。取消、账号密码错误或限流会立即结束登录。

自动化使用 `javdb auth login --ocr --json`，重试诊断写入 stderr。失败时返回原始错误；如 stdout 包含 `captcha_required`，可继续提交未使用的挑战。`javdb auth login --json` 保留先取题、再提交答案的两阶段流程。

`~/.javdb-cli/auth.json` 保存账号、密码和令牌，请勿分享。`auto_relogin` 默认关闭，开启后并发请求共享一次补登，验证码沿用上述重试设置。

`--host` 和 `--proxy` 只影响本次调用。`config set` 修改本地配置，`mark` 和 `unmark` 修改远端片库。


## 通过管道逐条查询磁力链接

```sh
javdb search ABC-123 --ndjson | javdb detail --ndjson | javdb magnets --ndjson
```

每一步都传递影片 ID。部分失败的处理方式见[脚本与自动化](script.md)。
