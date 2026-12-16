# Configuration reference

[简体中文](../zh-CN/config.md) · [All guides](../README.md) · [Getting started](README.md)

Run `javdb config path` to print the location and create `~/.javdb-cli/config.toml` if missing. Chinese locales initialize `lang` to `"zh-CN"`. Other locales produce this file:

```toml
# javdb-cli configuration
# Use "javdb config set KEY VALUE" to change a setting.

host = "auto"
https_proxy = ""
auto_relogin = false
lang = "en"
```

Changes take effect on the next invocation. Use `javdb config get host` to inspect a setting, `javdb config set host mirror` to change it and `javdb config unset host` to restore its default. The tables show effective defaults, including keys omitted from the file. Use short keys inside TOML sections and dotted paths on the command line.

## Overrides

Precedence: flags → environment → file → defaults. Proxy variables are checked left to right. Help and prompts follow the system locale (`LC_ALL`, `LC_MESSAGES`, `LANG`).

| Key | Environment | Flag | Scope |
| --- | --- | --- | --- |
| `host` | `JAVDB_HOST` | `--host` | API route |
| `https_proxy` | `HTTPS_PROXY` `https_proxy` `ALL_PROXY` `all_proxy` | `--proxy` | Proxy |
| `auto_relogin` | `JAVDB_AUTO_RELOGIN` | — | Saved account |
| `lang` | `JAVDB_LANG` | — | API language |
| `log_level` | — | `--log-level` | Diagnostics |
| `log_format` | — | `--log-format` | Diagnostics |
| `reverse_search.default_source` | — | `--source` | Image search only |

## General

| Key | Default | Example | Notes |
| --- | --- | --- | --- |
| `host` | `"auto"` | `"mirror"` | auto reuses a verified route; mirror, main or an absolute URL fixes it. |
| `https_proxy` | `""` | `"http://127.0.0.1:8080"` | HTTP(S) or SOCKS4/4a/5/5h. Read with `config get proxy`; write with `config set https_proxy URL`. |
| `auto_relogin` | `false` | `true` | Share one sign-in across concurrent requests using saved credentials. |
| `lang` | `"zh-CN"` for Chinese locales, otherwise `"en"` | `"zh-CN"` | API response language. Existing files retain their setting; a missing key falls back to `"en"`. |
| `device_uuid` | — | `"01234567-89ab-4cde-8012-3456789abcde"` | File only. Otherwise use the local device identifier. |
| `log_level` | `"info"` | `"warning"` | debug, info, warning, error |
| `log_format` | `"text"` | `"json"` | Text or JSON diagnostics on stderr. |

On first use the CLI registers a device for App API request signing and saves the issued credentials in `~/.javdb-cli/device.json` (0600). No manual device secret setup is required.

## Media and models

| Key | Default | Example | Notes |
| --- | --- | --- | --- |
| `assets.probe.enabled` | `true` | `false` | Probe media metadata. |
| `assets.probe.concurrency` | `4` | `2` | Positive integer; concurrent probes. |
| `models.use.captcha` | `"ddddocr/common-old@r1"` | `"ddddocr/common-old@r1"` | Trusted revision from `javdb model list`. |

## Image search

| Key | Default | Example | Notes |
| --- | --- | --- | --- |
| `reverse_search.default_source` | `"builtin"` | `"lab"` | Use builtin or a configured source. Images are uploaded to it. |
| `reverse_search.cache` | `true` | `false` | Cache responses; `--no-cache` bypasses one query. |
| `reverse_search.cache_ttl` | `"720h"` | `"24h"` | Positive cache lifetime. |
| `reverse_search.retries` | `3` | `2` | Total attempts, including the first. Zero selects the default. |
| `reverse_search.retry_wait` | `"30s"` | `"10s"` | Positive retry delay. |
| `reverse_search.request_timeout` | `"60s"` | `"45s"` | Positive request timeout. |

## Custom sources (file only)

| Key | Default | Example | Notes |
| --- | --- | --- | --- |
| `reverse_search.sources[].name` | — | `"lab"` | Unique; ASCII letters, digits, - and _. builtin is reserved. |
| `reverse_search.sources[].url` | — | `"https://example.org/search"` | Absolute HTTP(S) endpoint. |
| `reverse_search.sources[].headers` | — | `{ Accept = "application/json" }` | For secrets use `${ENV:NAME}`. |

```toml
[[reverse_search.sources]]
name = "lab"
url = "https://example.org/search"
headers = { Accept = "application/json" }
```

## Captcha retries

| Key | Default | Example | Notes |
| --- | --- | --- | --- |
| `captcha.retry.max_retries` | `5` | `0` | Retries after the initial attempt. |
| `captcha.retry.strategy` | `"random"` | `"fixed"` | See the four strategies below. |
| `captcha.retry.interval` | `"500ms"` | `"750ms"` | Base delay. |
| `captcha.retry.random_max` | `"1s"` | `"2s"` | Random delay ceiling. |
| `captcha.retry.max_interval` | `"30s"` | `"15s"` | Linear and exponential ceiling. |

Sign-in uses local OCR by default. If recognition fails, the captcha expires, or the server explicitly rejects the answer, the CLI fetches a fresh challenge. The first attempt is separate, so the default allows six attempts in total. For one attempt, run `javdb config set captcha.retry.max_retries 0`. Configure the retry policy in `~/.javdb-cli/config.toml`:

```toml
[captcha.retry]
max_retries = 5
strategy = "random"
interval = "500ms"
random_max = "1s"
max_interval = "30s"
```

By default each retry waits a random 500ms to 1s. The CLI reports the delay and retry number on stderr. The first request and manual recovery start immediately. Press Ctrl+C to cancel a wait.

| `strategy` | Delay before each retry |
| --- | --- |
| `random` | Draw independently and uniformly between `interval` and `random_max`. |
| `fixed` | Wait for `interval`. Set it to `"0s"` for immediate retries. |
| `linear` | Start at `interval` and add that amount each time, up to `max_interval`. |
| `exponential` | Start at `interval` and double each time, up to `max_interval`. |

Use a nonnegative integer for `max_retries`. Durations must be positive except for a zero fixed interval. The active upper bound must be at least `interval`. For a random delay of 2–4 seconds, run `javdb config set captcha.retry.random_max 4s` before `javdb config set captcha.retry.interval 2s`.
