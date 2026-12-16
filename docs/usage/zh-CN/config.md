# 配置参考

[English](../en/config.md) · [文档索引](../README.md) · [快速上手](README.md)

运行 `javdb config path` 查看配置文件路径。若 `~/.javdb-cli/config.toml` 尚未创建，命令会按系统语言初始化 `lang`。中文环境生成的配置如下，其他环境写入 `lang = "en"`：

```toml
# javdb-cli configuration
# Use "javdb config set KEY VALUE" to change a setting.

host = "auto"
https_proxy = ""
auto_relogin = false
lang = "zh-CN"
```

修改在下次调用时生效。用 `javdb config get host` 查看设置，`javdb config set host mirror` 修改，`javdb config unset host` 恢复默认值。下表也列出初始文件省略的默认项。在 TOML 节内使用短键，命令行使用完整点路径。

## 覆盖关系

优先级：命令行参数 → 环境变量 → 配置文件 → 内置默认值。代理环境变量按表内顺序取首个非空值。帮助和提示跟随系统语言（`LC_ALL`、`LC_MESSAGES`、`LANG`）。

| 配置键 | 环境变量 | 参数 | 作用 |
| --- | --- | --- | --- |
| `host` | `JAVDB_HOST` | `--host` | API 线路 |
| `https_proxy` | `HTTPS_PROXY` `https_proxy` `ALL_PROXY` `all_proxy` | `--proxy` | 代理 |
| `auto_relogin` | `JAVDB_AUTO_RELOGIN` | — | 已保存账号 |
| `lang` | `JAVDB_LANG` | — | API 响应语言 |
| `log_level` | — | `--log-level` | 诊断级别 |
| `log_format` | — | `--log-format` | 诊断格式 |
| `reverse_search.default_source` | — | `--source` | 仅以图搜索 |

## 通用

| 配置键 | 默认值 | 示例 | 备注 |
| --- | --- | --- | --- |
| `host` | `"auto"` | `"mirror"` | auto 复用已验证线路；mirror、main 或绝对 URL 固定线路。 |
| `https_proxy` | `""` | `"http://127.0.0.1:8080"` | 支持 HTTP(S)、SOCKS4/4a/5/5h。读取可用 `config get proxy`；写入用 `config set https_proxy URL`。 |
| `auto_relogin` | `false` | `true` | 并发请求共享一次使用已保存凭据的补登。 |
| `lang` | 中文环境 `"zh-CN"`，其他 `"en"` | `"zh-CN"` | API 响应语言。已有文件保留原值；文件中缺少此键时使用 `"en"`。 |
| `device_uuid` | — | `"01234567-89ab-4cde-8012-3456789abcde"` | 仅文件配置。未指定时使用本地设备标识。 |
| `log_level` | `"info"` | `"warning"` | debug、info、warning、error |
| `log_format` | `"text"` | `"json"` | stderr 输出文本或 JSON 诊断。 |

首次使用时，CLI 会为 App API 请求签名自动登记设备，并把服务端签发的凭据保存到 `~/.javdb-cli/device.json`（权限 0600），无需手动填写设备密钥。

## 资源与模型

| 配置键 | 默认值 | 示例 | 备注 |
| --- | --- | --- | --- |
| `assets.probe.enabled` | `true` | `false` | 探测媒体元数据。 |
| `assets.probe.concurrency` | `4` | `2` | 并发探测数，正整数。 |
| `models.use.captcha` | `"ddddocr/common-old@r1"` | `"ddddocr/common-old@r1"` | 使用 `javdb model list` 列出的受信任修订。 |

## 以图搜索

| 配置键 | 默认值 | 示例 | 备注 |
| --- | --- | --- | --- |
| `reverse_search.default_source` | `"builtin"` | `"lab"` | 使用 builtin 或自定义来源，图片会上传至该服务。 |
| `reverse_search.cache` | `true` | `false` | 缓存响应；单次跳过用 `--no-cache`。 |
| `reverse_search.cache_ttl` | `"720h"` | `"24h"` | 缓存有效期，正时长。 |
| `reverse_search.retries` | `3` | `2` | 含首次的总尝试次数，0 使用默认值。 |
| `reverse_search.retry_wait` | `"30s"` | `"10s"` | 正数重试间隔。 |
| `reverse_search.request_timeout` | `"60s"` | `"45s"` | 单次请求超时，正时长。 |

## 自定义来源（仅文件）

| 配置键 | 默认值 | 示例 | 备注 |
| --- | --- | --- | --- |
| `reverse_search.sources[].name` | — | `"lab"` | 名称唯一，仅英文字母、数字、- 和 _，保留名 builtin。 |
| `reverse_search.sources[].url` | — | `"https://example.org/search"` | HTTP(S) 绝对地址。 |
| `reverse_search.sources[].headers` | — | `{ Accept = "application/json" }` | 敏感值引用 `${ENV:NAME}`。 |

```toml
[[reverse_search.sources]]
name = "lab"
url = "https://example.org/search"
headers = { Accept = "application/json" }
```

## 验证码重试

| 配置键 | 默认值 | 示例 | 备注 |
| --- | --- | --- | --- |
| `captcha.retry.max_retries` | `5` | `0` | 首次尝试之外的重试次数。 |
| `captcha.retry.strategy` | `"random"` | `"fixed"` | 下方列出四种策略。 |
| `captcha.retry.interval` | `"500ms"` | `"750ms"` | 基础间隔。 |
| `captcha.retry.random_max` | `"1s"` | `"2s"` | 随机上限。 |
| `captcha.retry.max_interval` | `"30s"` | `"15s"` | 线性与指数策略上限。 |

默认登录使用本地 OCR。识别失败、验证码过期或服务端明确拒绝验证码时，CLI 换题重试。首次尝试单独计算，默认最多尝试 6 次。要只尝试一次，运行 `javdb config set captcha.retry.max_retries 0`。也可在 `~/.javdb-cli/config.toml` 中设置重试策略：

```toml
[captcha.retry]
max_retries = 5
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
