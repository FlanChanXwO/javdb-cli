# Using javdb

[简体中文](README.zh-CN.md)

## Search and inspect a movie

```sh
javdb search ABC-123 --zone all --limit 5
javdb detail ABC-123
javdb comments ABC-123 --page 1 --limit 20 --json
javdb rankings movies --period week
```

Search defaults to the `censored` zone. `detail` looks up a movie by number and reports ambiguous matches. For an internal movie ID, use `javdb detail --id ID`. Run `javdb search --help` for filters.

## Process a batch

```sh
javdb search ABC-123 --type movie --limit 5 --ndjson | javdb detail --ndjson
```

Use `--json` for an aggregate result or `--ndjson` to pipe one `javdb.pipeline/v1` record per line to the next command. Diagnostics go to stderr. A batch can return successful records alongside errors, so check the exit status too.

## Save thumbnails and previews

```sh
javdb assets list ABC-123 --type image 1-4 | javdb assets download -d ./images
javdb assets list ABC-123 --type video | javdb assets download -o ./preview.mp4
```

The asset pipe emits a type and URL separated by a tab on each line. Downloads print the saved paths and leave existing files intact.

## Sign in and check settings

Try public queries anonymously first. Your library and TOP250 require sign-in.

```sh
javdb auth login --manual-captcha
javdb auth check
javdb config get
```

Sign-in uses local OCR by default. If recognition fails, the captcha expires, or the server explicitly rejects the answer, the CLI fetches a fresh challenge. The first attempt is separate, so the default allows four attempts in total. For one attempt, run `javdb config set captcha.retry.max_retries 0`. Configure the retry policy in `~/.javdb-cli/config.toml`:

```toml
[captcha.retry]
max_retries = 3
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

On a terminal, the CLI offers manual entry after all automatic attempts fail. Use `--manual-captcha` to start with manual entry. Cancellation, invalid credentials, and rate limiting stop sign-in immediately.

For automation, use `javdb auth login --ocr --json`. Retry diagnostics go to stderr. On failure the command returns the original error. If stdout contains `captcha_required`, you can still answer the unused challenge. Plain `javdb auth login --json` keeps the two-step flow: fetch a challenge, then submit the answer.

Keep `~/.javdb-cli/auth.json` private: it stores account names, passwords, and tokens. With `auto_relogin` enabled (off by default), concurrent requests share one sign-in using the same captcha retry settings.

`--host` and `--proxy` apply to one invocation. `config set` changes local settings; `mark` and `unmark` change your remote library.

## Docker

```sh
docker run --rm ghcr.io/flanchanxwo/javdb-cli:latest search ABC-123 --limit 5
```

To keep your login and cache, add `-v javdb-cli-state:/home/javdb/.javdb-cli` before the image name on every run. Add `-it` for interactive login.

## Go SDK

Install the latest release in your Go module. The package name is `javdb`. The [search example](../../README.md#go-sdk) uses `@main`.

```sh
go get github.com/FlanChanXwO/javdb-cli/sdk@latest
```

```go
import "github.com/FlanChanXwO/javdb-cli/sdk"
```

[ddddocr notice](../ddddocr.md)
