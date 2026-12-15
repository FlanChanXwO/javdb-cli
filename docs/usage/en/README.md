# Getting started

[简体中文](../zh-CN/README.md) · [All guides](../README.md)

Sign in before searching, viewing movie details or fetching magnets. Replace `ABC-123` with a movie number.

[Installation](install.md) · [Command reference](command.md) · [Configuration reference](config.md) · [Scripting & automation](script.md)

```sh
javdb auth login --manual-captcha
javdb auth check
```

If you see `JWTVerificationError: Invalid Signature` while signed out, sign in and retry. See [anonymous access](command.md#anonymous-access).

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
javdb assets list ABC-123 --type video 1 | javdb assets download -o ./preview.mp4
```

The asset pipe emits a type and URL separated by a tab on each line. Downloads print the saved paths and leave existing files intact.

## Sign in and check settings

On first use, `javdb` sets the API language (`lang`) to `"zh-CN"` for Chinese locales and `"en"` otherwise. Changing the system language later leaves the file intact. Use `javdb config set lang zh-CN` to change it or `JAVDB_LANG` for a runtime override.

```sh
javdb config get
```

See [configuration](config.md) for the automatic retry policy.

On a terminal, the CLI offers manual entry after all automatic attempts fail. Use `--manual-captcha` to start with manual entry. Cancellation, invalid credentials, and rate limiting stop sign-in immediately.

For automation, use `javdb auth login --ocr --json`. Retry diagnostics go to stderr. On failure the command returns the original error. If stdout contains `captcha_required`, you can still answer the unused challenge. Plain `javdb auth login --json` keeps the two-step flow: fetch a challenge, then submit the answer.

Keep `~/.javdb-cli/auth.json` private: it stores account names, passwords, and tokens. With `auto_relogin` enabled (off by default), concurrent requests share one sign-in using the same captcha retry settings.

`--host` and `--proxy` apply to one invocation. `config set` changes local settings; `mark` and `unmark` change your remote library.


## Follow matches through a pipeline

```sh
javdb search ABC-123 --ndjson | javdb detail --ndjson | javdb magnets --ndjson
```

Each stage passes the movie ID along. See [scripting](script.md) for partial failures.
