# v0.9.0 — 2026-12-13

## 破坏性变更

- Linux 版 `javdb` 启动时需要 glibc，即使所用命令不加载模型。Alpine 等 musl 环境的用户请迁移到 glibc 环境，或使用项目提供的 Debian 容器。 ([#121](https://github.com/FlanChanXwO/javdb-cli/pull/121))
- Go SDK 移除了 `Client.API()`，业务方法直接由 `*javdb.Client` 提供。将 `Search(ctx, keyword, options)` 改为 `SearchMovies(ctx, movie.SearchRequest{Keyword: keyword})`，从 `page.Items` 读取影片。需要筛选条件或其他搜索维度时，向 `Search` 传入 `sdk/javdb` 包的 `SearchQuery`，读取 `result.Data`。 ([#123](https://github.com/FlanChanXwO/javdb-cli/pull/123))
- 将 `WithLang`、`WithReverseSearch`、`FetchLoginCaptcha` 分别替换为 `WithLanguage`、`WithImageSearch`、`FetchCaptcha`。将 `MovieDetail` 改为传入内部 ID 的 `GetMovie`，或用 `GetMovieResponse` 一次获取影片、数据和原始响应。各领域类型见 [SDK 参考](https://pkg.go.dev/github.com/FlanChanXwO/javdb-cli@v0.9.0/sdk)。 ([#123](https://github.com/FlanChanXwO/javdb-cli/pull/123))

## 新增

- 用 `javdb lists simple NUMBER` 查询影片所在的个人片单。用 `javdb lists add NUMBER --list LIST_ID` 加入片单，或用 `javdb lists remove NUMBER --list LIST_ID` 移出。SDK 提供 `ListMovieMemberships`、`AddMovieToList` 和 `RemoveMovieFromList`。 ([#120](https://github.com/FlanChanXwO/javdb-cli/pull/120))
- 交互式登录默认在本地识别验证码，首次使用时按需下载模型和运行库。用 `javdb auth login --manual-captcha` 直接手动输入，或用 `javdb model list` 查看资源状态。脚本可用 `--ocr --json` 开启自动识别，单独使用 `--json` 仍按两阶段登录。 ([#121](https://github.com/FlanChanXwO/javdb-cli/pull/121))
- 在 `[captcha.retry]` 中配置重试次数，并选择随机、固定、线性或指数间隔。设置 `max_retries = 0` 只尝试一次。自动尝试用尽后，终端用户可转为手动输入。取消、凭据错误或服务端限流会立即结束登录。 ([#125](https://github.com/FlanChanXwO/javdb-cli/pull/125))

## 变更

- 验证码预处理改用 Lanczos 重采样。默认首次尝试后最多重试 5 次，每次重试前随机等待 500 毫秒至 1 秒。 ([#126](https://github.com/FlanChanXwO/javdb-cli/pull/126))
- SDK 会把调用方的上下文取消和截止时间传递到底层 API 请求。 ([#119](https://github.com/FlanChanXwO/javdb-cli/pull/119))
- [双语使用指南](https://github.com/FlanChanXwO/javdb-cli/tree/v0.9.0/docs/usage) 新增独立安装页、命令索引、配置表以及 Bash 和 Python 脚本示例。 ([#124](https://github.com/FlanChanXwO/javdb-cli/pull/124))
- javdb-cli Skill 随包提供管道、部分失败处理和排障指南，Agent 可配合本地命令帮助使用，无需检出源码。 ([#127](https://github.com/FlanChanXwO/javdb-cli/pull/127))

## 修复

- 首次请求和新建配置会按系统语言选择 API 语言：中文环境使用 `zh-CN`，其他环境使用 `en`。已有配置保持原样。已有安装可执行 `javdb config set lang zh-CN` 切换为中文。 ([#128](https://github.com/FlanChanXwO/javdb-cli/pull/128))

## 新贡献者

- 感谢 [@monkeyagent-x](https://github.com/monkeyagent-x) 的首次贡献。 ([#119](https://github.com/FlanChanXwO/javdb-cli/pull/119))

**完整变更**：[v0.8.6...v0.9.0](https://github.com/FlanChanXwO/javdb-cli/compare/v0.8.6...v0.9.0)

<!-- internal: https://github.com/FlanChanXwO/javdb-cli/pull/122 https://github.com/FlanChanXwO/javdb-cli/pull/129 https://github.com/FlanChanXwO/javdb-cli/pull/130 -->
