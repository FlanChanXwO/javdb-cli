# javdb CLI reference

The Go SDK now uses typed domain accessors; CLI commands, JSON, pipeline records and saved account/configuration data keep their existing formats. See the [SDK migration guide](sdk.md#breaking-migration).

[Documentation](index.md) · [简体中文](../zh-CN/cli-reference.md)

This is the public command contract for the `javdb` binary. Run
`javdb <command> --help` before automating a command; the help text is the
source of truth for the exact flags accepted by the installed version.

## Global options and configuration

Every remote command accepts these persistent options:

| Option | Meaning |
| --- | --- |
| `--proxy URL` | HTTP(S) proxy for this invocation. |
| `--host auto\|mirror\|main\|URL` | Select the App API host for this invocation; `auto` (the default) immediately reuses a valid cached route and only re-selects the fastest startup candidate when validation fails. |

Configuration precedence is command-line options, then environment, then
`~/.javdb-cli/config.toml`, then built-in defaults. The configuration commands
are intentionally local state changes:

```bash
javdb config path
javdb config get [KEY]
javdb config set KEY VALUE
javdb config unset KEY
```

Supported keys are `host`, `https_proxy` (or `proxy`), `auto_relogin`,
`lang`, `log_level`, `log_format`, `assets.probe.enabled`, `assets.probe.concurrency`,
`models.use.captcha`, and the
`reverse_search` scalars (`reverse_search.default_source`,
`reverse_search.cache`, `reverse_search.cache_ttl`,
`reverse_search.retries`, `reverse_search.retry_wait`,
`reverse_search.request_timeout`). `auto_relogin` is disabled by default. When
explicitly enabled, an expired JWT can trigger one re-login using the password
already stored for the default account.

With no key, `config get` prints the common keys on a TTY and reads a batch of
keys from stdin otherwise. On a TTY, an explicit `--json` takes precedence
over the human shortcut and emits a JSON array of `config_key` envelopes;
`--ndjson` emits one envelope per displayed key. Each envelope uses the key as
`ref` and stores its value in `data.value`, with proxy credentials redacted by
the same rules as keyed output. `config get`/`config unset` also accept piped
`config_key` envelopes or plain key lines. `config set` always takes two
explicit arguments and never reads stdin. Reverse-search sources are
hand-edited TOML under `[[reverse_search.sources]]`; see
[Reverse image search](#reverse-image-search).

Commands that create a JavDB client provision a missing `~/.javdb-cli/config.toml`
with common keys. Local `model list/install/remove` read configuration, while
`model use` saves the explicit purpose selection. Help, bare/parent commands, `--version`,
completion, argument-validation failures, and `config unset` on a missing file
never create or overwrite it. The default `host` is `auto`: when creating a JavDB
client, the CLI verifies the cached route with one signed `/startup` request
and only re-runs full discovery when that fails, persisting the new host to
`~/.javdb-cli/route.json` (mode `0600`, storing only the verified host URL).
A corrupt cache, a failed re-selection, or a failed write is an explicit error,
never a silent fallback. Fix the host to `mirror`, `main`, or an absolute URL
to bypass route discovery.

## Local models

Prepare resources ahead of automatic login:

```fish
javdb model list --json
javdb model install ddddocr/common-old@r1
javdb model use captcha ddddocr/common-old@r1
```

All four subcommands support `--json`. `list` shows available models, purposes,
separate model/runtime installation states, selection, and resource paths.
`install` prepares a revision and its shared runtime. `use` independently saves a
purpose selection, including a trusted revision not yet installed. `remove` retains
the selection and shared runtime; the model is prepared again on its next use.

To remove a model revision:

```fish
javdb model remove ddddocr/common-old@r1
```

The default captcha model is `ddddocr/common-old@r1`. An explicit selection writes:

```toml
[models.use]
captcha = "ddddocr/common-old@r1"
```

Use `config get/set/unset models.use.captcha` to inspect, select, or restore the
default. Resources live under:

| Path | Contents |
| --- | --- |
| `~/.javdb-cli/models/ddddocr/common-old/r1/` | `model.onnx`, `charset.json`, and installation receipt. |
| `~/.javdb-cli/runtimes/onnxruntime/1.23.2/<os>-<arch>/` | Shared native runtime; platform names use Go OS and architecture names. |
| `~/.javdb-cli/cache/model-downloads/` | Temporary downloads and extraction; this operation's files are cleaned on completion. |

The trusted catalog ships with the CLI and pins resource revisions, sources, and
integrity digests. Upgrade the CLI to obtain new model entries. Downloads are
verified before extraction or loading; a failed verification preserves installed
resources. Downloads honor the effective proxy configuration, supporting HTTP(S)
and SOCKS5. Production inference loads ONNX Runtime directly and requires no Python.
Proxy transport validation runs only when downloading. Each download has a ten-minute
deadline covering the response body and must match the catalog's byte size. Error response
bodies are limited to 1 MiB; an oversized diagnostic is explicitly reported as incomplete.
Installed model, charset, and native-library contents are checked against trusted file digests.
OCR supports Linux, macOS, and Windows on amd64 and arm64. Other build targets
retain manual captcha login; loading the ddddocr adapter reports the unsupported target.
Linux CLI startup requires glibc, including basic commands; the project container uses Debian.

## Authentication and local state

```bash
javdb auth login [-u USER] [-p PASS] [--use] [--manual-captcha]
javdb auth login --ocr --json [--credentials-file PATH]
javdb auth list
javdb auth use USER_ID
javdb auth remove USER_ID
javdb auth check [--json]
```

- Omit `-u` or `-p` for interactive input; a TTY password prompt does not echo
  the password.
- Normal login uses local OCR constrained to five lowercase letters. Resources
  are prepared before fetching the captcha: missing resources prompt for installation
  on a TTY and install automatically otherwise. Declining installation selects manual entry
  in text mode; `--ocr --json` exits with manual-login guidance.
- `--manual-captcha` displays a private image path on stderr and reads the answer,
  skipping model preparation. Successful login removes the challenge; failure preserves
  the existing account.
- `--ocr --json` performs one-step login with the saved account or authorized credentials
  file, returning `signed_in` on success. Each invocation recognizes and submits at most
  once; failure exits nonzero. An unsubmitted, unexpired challenge also returns the existing
  `captcha_required` recovery fields. After upstream rejection, automation obtains a fresh
  challenge with `auth login --json`; TTY callers must choose manual recovery before refetching.
- Interactive recognition or submission failures show their cause and offer manual recovery;
  `--ocr --json` uses machine-result mode. `--ocr`, `--manual-captcha`, and
  `--challenge/--captcha` are mutually exclusive; `--manual-captcha` uses text mode.
- GIF preprocessing accepts at most 2 MiB of encoded data and 1,048,576 pixels in both
  the source image and resized result. Oversized images return an error through the same
  manual-recovery flow. Invalid host/proxy options fail before model preparation.
- `auth login` and `auth check` never print the JWT.
- Account data lives in `~/.javdb-cli/auth.json`; supported POSIX platforms use
  mode `0600`. Windows does not expose POSIX mode bits in the same way.
- `auth use` changes the default account, and `auth remove` deletes an account.
  Treat both as deliberate state changes.

### Two-stage sign-in for AI callers

```bash
javdb auth login --json
javdb auth login --challenge CHALLENGE_ID --captcha USER_CODE --json
```

The first call exits 0 with `status: "captcha_required"`, `challenge_id`,
`image_path` and `expires_at`. Show the local image to the user and wait for their
answer. The second call exits 0 with `status: "signed_in"`, `user_id` and
`username` after saving the account. Neither call waits for terminal input or
prints a password or JWT.

Completion uses the saved default account and password. For a first login,
append `--credentials-file PATH` to the second call: the private JSON file must
contain `username` and `password`; `account` is also accepted for `username`.
Pass the authorized file path directly to the CLI instead of reading its contents
into an agent transcript. Existing username/password options remain available.
When resuming a failed OCR attempt, repeat the original `--credentials-file PATH` option.

Host/proxy options apply when preparing the challenge. Completion continues the
recorded host, proxy and device, even across separate processes. Private state and
the image live under `~/.javdb-cli/login-challenges/` with `0700` directories and
`0600` files on POSIX systems; they contain no account password or bearer token.
Successful completion removes the challenge. An expired challenge is removed when
submitted; obtain a new challenge after expiry or upstream captcha rejection.
Consumed challenges are also removed after submission rejection or persistence failure.
Failed completion preserves the existing account store. `--use=false` retains the
existing default-account selection behavior.

All JavDB business commands use the saved default account token. Public queries
remain anonymous when no token exists; personal lists, TOP250 and write commands
check local credentials before proceeding. A rejected anonymous request explains
how to sign in with `javdb auth login`. Rejected saved credentials prompt a fresh
sign-in, or perform one re-login when `auto_relogin=true`. Successful token
persistence precedes replay; concurrent operations share that re-login. Successful
items and reverse-search uploads are not repeated.

If password re-login returns the server's `UpgradeRequired` captcha requirement,
concurrent operations share one local OCR login with the same resource preparation
and manual recovery rules as normal login. Non-terminal failures exit nonzero with
recovery guidance, including an unsubmitted valid challenge when available. The fresh
token is published only after persistence succeeds. Disabling `auto_relogin` keeps
explicit sign-in guidance. Captcha prompts use stderr, preserving stdout results.
If challenge cleanup fails after authentication, the fresh token is still saved and
published, and the command reports the cleanup error.
Recurring execution belongs to the user's cronjob or external automation.

`auth check` verifies the current token with the server, without refreshing it.
A failed check exits 1, including `--json` with `ok=false`; network and upstream
errors remain visible. Image downloads and reverse-search providers receive no
JavDB token. Keep passwords and JWTs out of transcripts and diagnostics.

### Diagnostics and interface language

`--log-format text|json` selects stderr diagnostics (default `text`), and
`--log-level debug|info|warning|error` selects their level (default `info`).
Flags override `log_format` / `log_level` in configuration. Levels display as
DEBUG, INFO, WARNING and ERROR. Text includes local time, command and source
location; JSON emits one object per line. `NO_COLOR` disables terminal color.
Each failed item is reported once; multi-item failures also produce a count-only
summary. Command results and existing JSON/NDJSON schemas remain on stdout.

Help, flag descriptions, prompts and status/error messages come from embedded
English and Simplified Chinese JSON catalogs. `LC_ALL`, `LC_MESSAGES`, then `LANG`
select the interface language; `C`/`POSIX` select English. Otherwise macOS/Windows
use the user's preferred UI language. Chinese selects Simplified Chinese; other
unsupported or unavailable languages use English. API `lang` / `JAVDB_LANG`
keep their existing meaning. Command syntax, field names and upstream diagnostics
retain their original spelling.

## Read-only discovery

```bash
javdb search KEYWORD|IMAGE [--zone ZONE] [--sort SORT] [--filter-by FILTER] \
  [--type TYPE] [--page N] [--limit N] [--has-magnets] \
  [--magnets N] [--cnsub] [--hd] [--min-size SIZE] \
  [--image] [--source NAME] [--no-cache] [--json|--ndjson]
javdb detail NUMBER [--id] [--magnets] [--json|--ndjson]
javdb comments NUMBER [--id] [--page N] [--limit N] [--json|--ndjson]
javdb tags [--zone ZONE] [--refresh] [--json|--ndjson]
javdb browse [--zone ZONE] [--tag REF]... [--main FLAG]... [--year YYYY] \
  [--month MONTH] [--sort SORT] [--order asc|desc] [--page N] [--limit N] [--json|--ndjson]
```

`search --zone` and `lists search --zone` accept `censored`, `uncensored`,
`western`, `fc2`, or `all`; invalid values are rejected before a network
request. `search --filter-by` documents `can_play`, `magnets`, `subtitle`, and
`single`; `--type` can select `movie`, `code`, `series`, `actor`, `maker`,
`director`, or `list`. `detail --json` includes graph IDs that can be passed to
entity commands. `tags --refresh` downloads and rewrites the local public tag
cache, so it is not read-only local behavior.

See [Pipeline protocol](#pipeline-protocol) for the `--ndjson` output contract
shared by the commands above and below.

`browse --tag` accepts a tag ID, English name, or Chinese name. Repeat
`--main` for server-side category masks. Use `--json` for programs; human output
uses tab-separated rows and is not a stable machine schema.

`search --magnets N` fetches magnets for each result movie: `--cnsub`,
`--hd`, and `--min-size` filter before ranking; `--min-size` accepts a
non-negative number with an optional `M`, `MB`, `G`, or `GB` suffix. Zero is
valid; negative values, including negative fractions, are rejected. `N`
controls how many magnets to keep per movie (`0` = all, `N` = top N by best
rule). Text output emits magnet URIs; `--ndjson` emits `kind=magnet` envelopes.
`--magnets` is only supported for movie search and is mutually exclusive
with non-movie `--type`.

`comments` calls the movie reviews endpoint exactly once for the selected page;
it never prefetches or follows another page. Its default is page `1` with a
page size of `20`; pass any positive `--page` and `--limit` when a different
single page is needed. `--json` preserves the complete review objects returned
for that page.

Human-readable `search` rows append a movie duration such as `130m` when the
source provides a positive duration in minutes; JSON/NDJSON preserve the
upstream `duration` field. Human-readable `detail` output prints that value with
the fixed label `时长 130 分钟`; the label is not localized. This feature-film
duration is distinct from preview-asset `duration`, which `assets list` reports
in integer seconds.

## Local movie assets

```bash
javdb assets list NUMBER [SELECTOR...] [--type image|video] [--json|--ndjson]
javdb assets download [-d DIR] [-o PATH]
```

`assets list` discovers the media assets attached to a movie — thumbnail,
cover, preview images and the preview video — in a fixed order. Processing is
strictly: fetch all assets → filter by `--type` (`image` or `video`) → number
the remaining assets `1..N` → apply selectors. Selectors are 1-based positions
in that filtered list (`1`, `1-4`, `1,3-5`, or several tokens such as
`1 3 5`); overlapping numbers deduplicate and keep list order; `0`, `4-1`,
`1-` and non-numeric tokens fail, and out-of-range numbers fail with the valid
range. Without a selector every asset of the requested type is listed.

Asset metadata probing is enabled by default. It makes additional streaming
requests only for assets remaining after filtering and selectors. Inspect or
change the effective settings with `config get/set`:

```bash
javdb config get assets.probe.enabled       # true by default
javdb config get assets.probe.concurrency   # 4 by default
javdb config set assets.probe.enabled false
javdb config set assets.probe.concurrency 8
```

`assets.probe.concurrency` must be positive. The probe uses a bounded worker
pool and best-effort metadata: an individual failure leaves fields absent and
does not add a `probe_error` field. A media request that times out on its own
only drops that asset's fields; cancelling or expiring the parent context still
fails the whole command. Image metadata reports `width`/`height`; preview video
metadata reports those fields plus `duration` in integer seconds. Values are
never inferred from URLs, file names, content length, bitrate, or movie duration.

On a TTY the output is a numbered table with human-only descriptions plus
best-effort `SIZE` and `DURATION` columns; unknown values are shown as `-`.
Piped output is exactly one `TYPE<TAB>URL` record per line even though probing
still runs. `--json` prints one JSON array and `--ndjson` prints one JSON object
per line; machine objects always contain `type` and `url`, and add available
`width`, `height`, and video `duration` fields. When probing is disabled,
optional fields are omitted and TTY shows `-`. The numbers are positional,
not persistent asset IDs.

`assets download` consumes `TYPE<TAB>URL` records from `assets list` on stdin
and streams them one by one without buffering the whole input. `-d DIR`
(default `.`) places auto-named files (`image-001.jpg` — the extension
comes from the detected image magic — and `video-001.mp4`); `-o PATH` writes
exactly one asset to an exact path and fails with more than one input. Existing
files are never overwritten; failed downloads leave no output behind. Output is
the final written path per line — no decoration. `.mp4`
output is a fast-start MP4 (ftyp → moov → mdat) remuxed in pure Go from the
H.264/AAC preview stream — no ffmpeg, no transcoding; `.ts` keeps the decrypted
MPEG-TS. Unsupported codecs (HEVC, AC-3, ...) fail explicitly. Completed
single-media HLS playlists only; master, byte-range, fragmented-MP4, and
unfinished/live playlists fail explicitly. Neither command downloads a full
movie or a magnet target.

MP4 requires exactly one H.264 PID and at most one AAC-LC PID per segment,
with one raw data block per ADTS frame. Only channel configurations 1 (mono)
and 2 (stereo) are remuxed; extra tracks or unsupported AAC profiles, block
counts, or channel configurations fail explicitly. Timed ID3 is ignored in MP4.
TS publication validates the media structure and video timeline
while preserving ADTS bytes without the MP4
profile/block/channel-configuration restrictions.

## Reverse image search

```bash
javdb search IMAGE|URL|--image [--source NAME] [--no-cache] [--json|--ndjson]
javdb cache reverse-search [--source NAME] [--clear]
```

`javdb search` accepts a local JPEG/PNG/WEBP file (up to 8 MiB), an HTTP(S)
image URL, or binary image bytes on stdin; `--image` forces image mode, and an
existing file or HTTP(S) URL argument is auto-detected. The image is uploaded
as-is to the configured source: the built-in AVScan provider
(`https://avscan.cc/search`) or a declared external source, with at most three
total requests and 30s/60s backoff for HTTP 429, per-request timeouts, and
transient transport errors. Every candidate is linked to JavDB with strict
case-insensitive exact number matching (no first-hit fallback) and full detail
is returned; partial candidate failures finish the output and exit non-zero.

Configuration lives in `config.toml`:

```toml
[reverse_search]
default_source = "builtin"
cache = true
cache_ttl = "720h"
retries = 3
retry_wait = "30s"
request_timeout = "60s"

[[reverse_search.sources]]
name = "custom"
url = "https://example.test/search"

[reverse_search.sources.headers]
Authorization = "Bearer ${ENV:REVERSE_SEARCH_TOKEN}"
```

Header values only support static text plus `${ENV:NAME}` references; missing
variables are reported by name only, never with their value. Source names are
unique and limited to letters, digits, `-`, and `_`; `builtin` is reserved.
Responses are cached under `~/.javdb-cli/reverse-search-cache` (mode `0600`,
keyed by source + image SHA-256, 30-day TTL); the cache never stores the
original image, auth headers, or JavDB details. `javdb cache reverse-search
--clear [--source NAME]` removes only reverse-search cache entries.

Privacy: reverse search uploads your image to the configured provider (built-in
AVScan by default). Image URLs may point to private networks; embedded SDK users
must enforce their own network boundary.

## Pipeline protocol

Commands that take a single positional ref also accept a non-TTY stdin batch.
Input is classified in fixed order: image magic, `javdb.pipeline/v1` NDJSON
envelopes, then plain text lines. Providing both a positional argument and
non-empty stdin is an ambiguity error.

```json
{"schema":"javdb.pipeline/v1","kind":"movie","ref":"ABC-123","id":"MOVIE_ID","data":{},"meta":{}}
```

Stable kinds: `movie`, `actor`, `series`, `maker`, `director`, `code`, `list`,
`account`, `comment`, `magnet`, `download`, `config_key`, `tag`, `error`.
Consumers check the kind strictly and prefer a valid `id`; incompatible input
becomes an in-place `error` envelope. Batch processing preserves input order,
continues after item failures, and exits non-zero with a summary on stderr.

TTY stdout defaults to human-readable text; non-TTY stdout defaults to a
stable, newline-delimited record stream. `--ndjson` and `--json` are mutually
exclusive; JSON or NDJSON is emitted only when its flag is explicit.
For consumer commands, `--json` keeps the legacy command-specific shape for a
raw positional input and emits a JSON array of envelopes for batch input.
Producers (e.g. `browse`, `tags`, `lists`, `rankings`, `top250`, `watched`,
`want`, `recent`) never read stdin: `--json` keeps their aggregate JSON shape,
while `--ndjson` emits one envelope per result. Fan-out commands emit one
envelope per result: list records use the stable list ID in `id`, the display
name with ID fallback in `ref`, and keep the raw object under `data.list`;
collection records use the corresponding singular entity kind and keep the
raw object under `data.entity`. Both list and collection records require a
non-empty stable ID; missing IDs fail explicitly instead of producing a
name-only envelope.

The lists/collections fan-out NDJSON shape is an intentional
`javdb.pipeline/v1` machine-contract migration. Consumers of the former
aggregate `data.lists`/`data.items` shape must migrate to one `data.list` or
`data.entity` per envelope. Legacy human output and explicit aggregate
`--json` retain their existing output shapes; list/entity records without a
stable ID fail explicitly. There is no legacy aggregate NDJSON mode.

## Entity and list navigation

```bash
javdb actor REF [ENTITY OPTIONS]
javdb series REF [ENTITY OPTIONS]
javdb maker REF [ENTITY OPTIONS]
javdb director REF [ENTITY OPTIONS]
javdb code REF [ENTITY OPTIONS]
javdb list REF [ENTITY OPTIONS]

javdb lists [--page N] [--limit N] [--sort-by ORDER] [--json|--ndjson]
javdb lists show REF [--json|--ndjson]
javdb lists search KEYWORD [--zone ZONE] [--page N] [--limit N] [--json|--ndjson]
javdb lists related NUMBER [--id] [--page N] [--limit N] [--json|--ndjson]
javdb lists simple NUMBER [--id] [--json|--ndjson]
javdb lists add -l LIST_REF NUMBER [--id] [--json|--ndjson]
javdb lists remove -l LIST_REF NUMBER [--id] [--json|--ndjson]
```

Entity options include zone, repeated tag/main filters, sorting, page/limit,
`--has-magnets`, and JSON/pipeline output (`--json` or `--ndjson`). `lists`
without a subcommand reads the authenticated user's lists; `list REF` is the
entity-filmography command for a public or user list.

`lists --json` preserves the legacy `{"lists":[...],"current_page":"..."}`
shape and reuses the same fetched page. `lists --ndjson`, `lists search
--ndjson`, and `lists related --ndjson` emit one `kind=list` envelope per list,
with a required stable list ID, the display name as `ref` (falling back to the
ID when absent), and the raw list object in `data.list`. For `lists related`, a movie envelope's
non-empty `id` is used as the authoritative movie ID; it is not reparsed as a
printed number. Legacy human output and aggregate JSON for raw positional input
remain unchanged.

`lists simple` requires an authenticated account and returns each user playlist
with `has_movie` for the target movie. Positional `NUMBER` with `--json` keeps
`{"movie_id":...,"lists":[...]}`; piped `kind=movie` envelopes emit `kind=list`
envelopes following the cardinality rules above, and non-TTY text emits one list
ID per line. `lists add` and `lists remove` require `-l`/`--list` (playlist ID
or unique name) and support positional `NUMBER` (or `-i`/`--id`) as well as
piped `kind=movie` NDJSON envelopes.

## Magnets, rankings, and personal state

```bash
javdb magnets NUMBER [--id] [--cnsub] [--hd] [--min-size SIZE] [--best] [--json]
javdb rankings movies [--type TYPE] [--period day|week|month] [--has-magnets] [--json]
javdb rankings actors [--period day|week|month] [--json]
javdb rankings playback [--filter-by TYPE] [--period day|week|month] [--has-magnets] [--json]
javdb top250 [--zone ZONE] [--year YYYY] [--from RANK] [--page N] [--limit N] \
  [--ignore-watched] [--has-magnets] [--json]

javdb watched [--has-magnets]
javdb want [--has-magnets]
javdb recent [--has-magnets]
javdb collections actors|series|codes|makers|directors [--json|--ndjson]
javdb mark NUMBER --watched|--want [--score N] [--content TEXT] [--id]
javdb unmark NUMBER [--id]
```

`rankings movies --type` and `rankings playback --filter-by` accept
`censored`, `uncensored`, `western`, or `fc2`. The CLI sends these names through
the SDK, which maps them to the App API's numeric ranking-zone values. All three
ranking commands accept `day`, `week`, or `month`; period normalization is
handled internally.

`collections --ndjson` fans out the five selectors to the singular kinds
`actor`, `series`, `code`, `maker`, and `director`. Each envelope uses the
projected `name_zht`/`name` as `ref` with ID fallback, the projected ID as
`id`, and stores the raw entity in `data.entity`; an entity without a stable ID
fails explicitly. Selector-based `--json`
retains the legacy aggregate `{"items":[...]}` shape.

`rankings movies`, `rankings playback`, and `top250` emit `{"movies":[...]}` with `--json`;
`rankings actors` emits `{"actors":[...]}`. These result-only objects are emitted
after any `--has-magnets` filtering. `magnets` permits anonymous queries where the upstream allows them; rejected saved credentials follow `auto_relogin`. `top250` needs authentication. `--best` chooses from the returned
magnet set; it does not download anything. `mark` and `unmark` change remote
watch/want state. `mark` requires exactly one of `--watched` or `--want`; obtain
confirmation before running either command for another person or account.

Commands that accept a movie `NUMBER` trim surrounding whitespace and first try
a case-insensitive full-number match. If no exact match exists, one
unambiguous formatting-equivalent number (such as a separator difference) is
accepted. Multiple distinct movie IDs or fuzzy-only results are errors; commands
never select the first fuzzy search result. For a state-changing command, use
`--id` only when the raw movie reference is a confirmed internal ID. When
consuming a `kind=movie` pipeline envelope, a non-empty `id` is authoritative;
`--id` applies only to raw references or an envelope without its own ID.

## Version and update

```bash
javdb --version
javdb update [--check] [--prerelease] [--json]
```

`update` is explicit: it never runs in the background. `update --check` only
queries GitHub Releases and reports `source`, `current_version`,
`latest_version`, `latest_prerelease`, and `update_available`. Add `--json` only
with `--check` for that machine-readable result. Without `--check`, it installs
only when a newer selected release exists.

`javdb --version` prints a release build as two lines
(`javdb version 0.7.0 (2026-08-12)` plus the Release URL, without the leading
`v`) and a development build as one line; development builds never show a
Release URL.

The command preserves the installation channel: Homebrew uses its Formula,
`go install` re-runs the exact release tag, and a Release archive downloads only
the matching platform asset. Archive installation verifies the Release's
`release-manifest.json` Ed25519 signature, binds repository/tag/platform, and
checks both the archive and the extracted binary SHA-256 against the manifest;
the downloaded binary is never executed. `--prerelease` includes prerelease
tags; Homebrew installations cannot install those tags. `update` resolves
`--proxy` and proxy configuration independently for GitHub requests. It ignores
`--host`, `JAVDB_HOST`, and the configured JavDB host because it never contacts
the App API.

Development builds (`version=dev`) deliberately refuse self-update. Install a
published release first. On Windows, a successful replacement leaves the prior
binary as a temporary `.old` file, which javdb removes on its next startup.

Commands that support `--json` reserve stdout for a JSON result. A failed
request returns a non-zero exit status and a diagnostic on stderr; an upstream
failure is not represented as a fabricated empty result.

## Safe automation flow

1. Use `search --json` or `detail --json` to obtain a movie or graph ID.
2. Pass only the returned ID or explicit human-selected text to the next
   command; verify flags with `--help`.
3. Use `magnets --best --json` only after confirming that a magnet URI is in
   scope for the user.
4. Treat `javdb assets download` as a local asset file consumer
   write: obtain an explicit output path and do not replace an existing file.
5. Treat login, tag refresh, configuration edits, account selection, and
   mark/unmark operations as state changes and ask before performing them.

For coding-agent confirmation, credential, and error-handling rules, use the
[javdb-cli operator skill](../../skills/javdb-cli/SKILL.md).
