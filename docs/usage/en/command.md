# Command reference

[简体中文](../zh-CN/command.md) · [All guides](../README.md) · [Getting started](README.md)

Find a command below. Replace uppercase placeholders with your values. For help, run `javdb COMMAND --help`. See [configuration](config.md) and [pipelines](script.md).

`NUMBER` is a movie number. With `--id` supply a verified internal ID instead. `REF` accepts a name or ID; prefer IDs. Commands with batch input can take their target from stdin instead of a positional argument.

`KEYWORD` is search text; `IMAGE` is an image path or URL. Find `USER_ID` with `javdb auth list`, `LIST_ID` with `javdb lists` and `MODEL@REVISION` with `javdb model list`. Use `captcha` for `PURPOSE`. See [configuration](config.md) for `KEY` and `VALUE`. Brackets indicate optional arguments.

## Anonymous access

On December 14, 2026, SDK requests sent without a token produced the same results on `main` and `mirror`:

| Anonymous response | Endpoints |
| --- | --- |
| Success | Movie comments (empty list), related playlists, playlist details and movies in a playlist |
| `JWTVerificationError: Invalid Signature` | Movie and playlist search, movie browsing, movie details, magnets, movie, actor and playback rankings, TOP250, tag taxonomy, my playlists, simple playlists, watched, want to watch, collections and recent history |

Movie lists for actors, makers, directors and series returned data, but filtering still needs verification with valid IDs. Entity details returned `404`, leaving anonymous access inconclusive.

When you supply a movie number, the CLI first looks up the movie ID. That step may require sign-in. If you know the internal ID, use `javdb comments --id ID` or `javdb lists related --id ID` to skip the lookup. The CLI uses the default account’s saved token when available.

## Command index

| Command | Purpose | Example | Notes |
| --- | --- | --- | --- |
| [`search`](#javdb-search) | Search movies (or other dimensions with --type) | `javdb search ABC-123 --limit 5` | Image queries upload the image |
| [`detail`](#javdb-detail) | Show movie details and related entity IDs | `javdb detail ABC-123 --json` | — |
| [`comments`](#javdb-comments) | List one page of movie reviews | `javdb comments ABC-123 --page 1` | — |
| [`magnets`](#javdb-magnets) | List magnet links for a movie | `javdb magnets ABC-123 --best` | — |
| [`browse`](#javdb-browse) | Browse movies by content tags / year / month | `javdb browse --year 2024` | — |
| [`tags`](#javdb-tags) | List content-tag taxonomy (id + English + Chinese) | `javdb tags --zone censored` | `--refresh` rebuilds cache |
| [`rankings`](#javdb-rankings) | Movie, actor and playback rankings | `javdb rankings --help` | — |
| [`rankings movies`](#javdb-rankings-movies) | Movie rankings | `javdb rankings movies --period week` | — |
| [`rankings actors`](#javdb-rankings-actors) | Actor rankings | `javdb rankings actors --period month` | — |
| [`rankings playback`](#javdb-rankings-playback) | Playback rankings | `javdb rankings playback --period day` | — |
| [`top250`](#javdb-top250) | TOP250 list (requires sign-in) | `javdb top250 --from 1` | Sign-in |
| [`actor`](#javdb-actor) | List movies for an actor (id or name) | `javdb actor ACTOR_ID --limit 5` | — |
| [`director`](#javdb-director) | List movies for a director (id or name) | `javdb director DIRECTOR_ID --limit 5` | — |
| [`maker`](#javdb-maker) | List movies for a maker/studio (id or name) | `javdb maker MAKER_ID --limit 5` | — |
| [`series`](#javdb-series) | List movies for a series (id or name) | `javdb series SERIES_ID --limit 5` | — |
| [`code`](#javdb-code) | List movies for a code/prefix e.g. SSIS | `javdb code ABC` | — |
| [`list`](#javdb-list) | List movies inside a user playlist | `javdb list LIST_ID --limit 5` | Movies in a list |
| [`collections`](#javdb-collections) | List a collection: actors\|series\|codes\|makers\|directors | `javdb collections actors` | Sign-in |
| [`recent`](#javdb-recent) | List recently viewed movies | `javdb recent` | Sign-in |
| [`want`](#javdb-want) | List want-to-watch movies | `javdb want` | Sign-in |
| [`watched`](#javdb-watched) | List watched movies | `javdb watched` | Sign-in |
| [`mark`](#javdb-mark) | Mark a movie as watched (--watched) or want-to-watch (--want) | `javdb mark ABC-123 --want` | Sign-in · remote write |
| [`unmark`](#javdb-unmark) | Remove watched/want mark for a movie | `javdb unmark ABC-123` | Sign-in · remote write |
| [`lists`](#javdb-lists) | My playlists; subcommands: show/search/related/simple/add/remove | `javdb lists --page 1` | Sign-in |
| [`lists show`](#javdb-lists-show) | Show playlist metadata (movies: use `javdb list LIST_ID`) | `javdb lists show LIST_ID` | — |
| [`lists search`](#javdb-lists-search) | Search public playlists | `javdb lists search ABC --zone all` | — |
| [`lists related`](#javdb-lists-related) | Public playlists related to a movie | `javdb lists related ABC-123` | — |
| [`lists simple`](#javdb-lists-simple) | Show your playlists and whether a movie is in each | `javdb lists simple ABC-123` | Sign-in |
| [`lists add`](#javdb-lists-add) | Add a movie to one of your playlists | `javdb lists add ABC-123 --list LIST_ID` | Sign-in · remote write |
| [`lists remove`](#javdb-lists-remove) | Remove a movie from one of your playlists | `javdb lists remove ABC-123 --list LIST_ID` | Sign-in · remote write |
| [`assets`](#javdb-assets) | Discover and download movie media assets | `javdb assets --help` | — |
| [`assets list`](#javdb-assets-list) | List media assets attached to a movie | `javdb assets list ABC-123 --type image 1-4` | Pipes type and URL |
| [`assets download`](#javdb-assets-download) | Download assets from `assets list` pipe input | `javdb assets download -d ./images` | Requires stdin; writes files |
| [`cache`](#javdb-cache) | Inspect or clear the local reverse-search cache | `javdb cache --help` | — |
| [`cache reverse-search`](#javdb-cache-reverse-search) | Show or clear the reverse-search response cache | `javdb cache reverse-search --source builtin` | `--clear` deletes entries |
| [`auth`](#javdb-auth) | Account sign-in and multi-account management | `javdb auth --help` | — |
| [`auth list`](#javdb-auth-list) | List saved accounts | `javdb auth list` | — |
| [`auth check`](#javdb-auth-check) | Check default account token (does not print token) | `javdb auth check --json` | — |
| [`auth login`](#javdb-auth-login) | Sign in with username/password and an App captcha | `javdb auth login --manual-captcha` | Changes local state |
| [`auth use`](#javdb-auth-use) | Set the default account | `javdb auth use USER_ID` | Changes local state |
| [`auth remove`](#javdb-auth-remove) | Remove a saved account | `javdb auth remove USER_ID` | Changes local state |
| [`config`](#javdb-config) | Show or edit config.toml | `javdb config --help` | — |
| [`config path`](#javdb-config-path) | Print config file path | `javdb config path` | Creates a missing file |
| [`config get`](#javdb-config-get) | Print config (or one key) | `javdb config get host` | — |
| [`config set`](#javdb-config-set) | Set a config key | `javdb config set host auto` | Changes local state |
| [`config unset`](#javdb-config-unset) | Clear a config key to default | `javdb config unset host` | Changes local state |
| [`model`](#javdb-model) | Manage trusted local models | `javdb model --help` | — |
| [`model list`](#javdb-model-list) | List available models, selection, and installed resources | `javdb model list --json` | — |
| [`model install`](#javdb-model-install) | Install a model revision and its runtime | `javdb model install ddddocr/common-old@r1` | Writes files |
| [`model use`](#javdb-model-use) | Select a model revision for a purpose | `javdb model use captcha ddddocr/common-old@r1` | Changes local state |
| [`model remove`](#javdb-model-remove) | Remove model files and retain the selection and shared runtime | `javdb model remove ddddocr/common-old@r1` | Changes local state |
| [`update`](#javdb-update) | Check for or install updates | `javdb update --check --json` | Omit `--check` to install |
| [`help`](#javdb-help) | Help about any command | `javdb help search` | — |
| [`completion`](#javdb-completion) | Generate the autocompletion script for the specified shell | `javdb completion --help` | — |
| [`completion bash`](#javdb-completion-bash) | Generate the autocompletion script for bash | `javdb completion bash` | — |
| [`completion fish`](#javdb-completion-fish) | Generate the autocompletion script for fish | `javdb completion fish` | — |
| [`completion powershell`](#javdb-completion-powershell) | Generate the autocompletion script for powershell | `javdb completion powershell` | — |
| [`completion zsh`](#javdb-completion-zsh) | Generate the autocompletion script for zsh | `javdb completion zsh` | — |

## Global options

`--help` is available on every command. A dash means unset. Host, proxy and log settings fall back to [configuration](config.md).

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--help` / `-h` | `bool` | No | `false` | Show help for the current command |
| `--host` | `string` | No | — | auto\|mirror\|main\|URL (default: config or auto) |
| `--log-format` | `string` | No | — | Diagnostic format: text\|json (default: text) |
| `--log-level` | `string` | No | — | Diagnostic level: debug\|info\|warning\|error (default: info) |
| `--proxy` | `string` | No | — | Proxy URL (else HTTPS_PROXY/ALL_PROXY/config) |
| `--version` / `-v` | `bool` | No | `false` | version for javdb (root only) |

## Search and discovery

### javdb search

Search movies (or other dimensions with --type)

```text
javdb search KEYWORD|IMAGE
```

Example: `javdb search ABC-123 --limit 5` · Image queries upload the image

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--cnsub` | `bool` | No | `false` | Only magnets with Chinese subtitles (requires --magnets) |
| `--filter-by` | `string` | No | — | can_play\|magnets\|subtitle\|single |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--hd` | `bool` | No | `false` | Only HD magnets (requires --magnets) |
| `--image` | `bool` | No | `false` | Treat the argument as an image path or HTTP(S) URL |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `0` | Page size (0 = server default) |
| `--magnets` | `int` | No | — | Fetch magnets for each result: 0=all, N=top N by best rule; only active when specified |
| `--min-size` | `string` | No | — | Min magnet size e.g. 2000, 4GB, 500MB (requires --magnets) |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--no-cache` | `bool` | No | `false` | Bypass the reverse-search response cache |
| `--page` | `int` | No | `1` | Page number |
| `--sort` | `string` | No | — | relevance\|release\|score\|update\|hit |
| `--source` | `string` | No | — | Reverse-search source (default: reverse_search.default_source) |
| `--type` | `string` | No | `movie` | movie\|code\|series\|actor\|maker\|director\|list |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2\|all |

### javdb detail

Show movie details and related entity IDs

```text
javdb detail NUMBER
```

Example: `javdb detail ABC-123 --json`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--magnets` | `bool` | No | `false` | Also list magnet links |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb comments

List one page of movie reviews

```text
javdb comments NUMBER
```

Example: `javdb comments ABC-123 --page 1`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--page` | `int` | No | `1` | Page number |

### javdb magnets

List magnet links for a movie

```text
javdb magnets NUMBER
```

Example: `javdb magnets ABC-123 --best`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--best` | `bool` | No | `false` | Pick single best magnet (cnsub > hd > size) |
| `--cnsub` | `bool` | No | `false` | Only magnets with Chinese subtitles |
| `--hd` | `bool` | No | `false` | Only HD magnets |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--min-size` | `string` | No | — | Min size e.g. 2000, 4GB, 500MB |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb browse

Browse movies by content tags / year / month

```text
javdb browse
```

Example: `javdb browse --year 2024`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--main` | `stringArray` | No | `[]` | Main category filter: p\|m\|c\|s\|i\|v (repeatable) |
| `--month` | `string` | No | — | Month 1..12 |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--order` | `string` | No | `desc` | asc\|desc |
| `--page` | `int` | No | `1` | Page number |
| `--sort` | `string` | No | `hit` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | No | `[]` | Content tag id/English/Chinese name (repeatable) |
| `--year` | `string` | No | — | Four-digit year |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

### javdb tags

List content-tag taxonomy (id + English + Chinese)

```text
javdb tags
```

Example: `javdb tags --zone censored` · `--refresh` rebuilds cache

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--refresh` | `bool` | No | `false` | Re-fetch from API and rewrite local JSON |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

### javdb rankings

Movie, actor and playback rankings

```text
javdb rankings COMMAND
```

Example: `javdb rankings --help`

### javdb rankings movies

Movie rankings

```text
javdb rankings movies
```

Example: `javdb rankings movies --period week`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--period` | `string` | No | `day` | day\|week\|month |
| `--type` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

### javdb rankings actors

Actor rankings

```text
javdb rankings actors
```

Example: `javdb rankings actors --period month`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--period` | `string` | No | `day` | day\|week\|month |

### javdb rankings playback

Playback rankings

```text
javdb rankings playback
```

Example: `javdb rankings playback --period day`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--filter-by` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--period` | `string` | No | `day` | day\|week\|month |

### javdb top250

TOP250 list (requires sign-in)

```text
javdb top250
```

Example: `javdb top250 --from 1` · Sign-in

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--from` | `int` | No | `1` | Start from this rank |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--ignore-watched` | `bool` | No | `false` | Skip already watched titles |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--page` | `int` | No | `1` | Page number |
| `--year` | `string` | No | — | Filter by year e.g. 2023 |
| `--zone` | `string` | No | — | censored\|uncensored\|western\|fc2 (omit for all zones) |

## Entities

### javdb actor

List movies for an actor (id or name)

```text
javdb actor REF
```

Example: `javdb actor ACTOR_ID --limit 5`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | No | `false` | Fetch all pages (capped) |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--main` | `stringArray` | No | `[]` | Main category filter: p\|m\|c\|s\|i\|v (repeatable) |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--order` | `string` | No | `desc` | asc\|desc |
| `--page` | `int` | No | `1` | Page number |
| `--sort` | `string` | No | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | No | `[]` | Content tag id/English/Chinese name (repeatable) |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

### javdb director

List movies for a director (id or name)

```text
javdb director REF
```

Example: `javdb director DIRECTOR_ID --limit 5`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | No | `false` | Fetch all pages (capped) |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--main` | `stringArray` | No | `[]` | Main category filter: p\|m\|c\|s\|i\|v (repeatable) |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--order` | `string` | No | `desc` | asc\|desc |
| `--page` | `int` | No | `1` | Page number |
| `--sort` | `string` | No | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | No | `[]` | Content tag id/English/Chinese name (repeatable) |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

### javdb maker

List movies for a maker/studio (id or name)

```text
javdb maker REF
```

Example: `javdb maker MAKER_ID --limit 5`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | No | `false` | Fetch all pages (capped) |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--main` | `stringArray` | No | `[]` | Main category filter: p\|m\|c\|s\|i\|v (repeatable) |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--order` | `string` | No | `desc` | asc\|desc |
| `--page` | `int` | No | `1` | Page number |
| `--sort` | `string` | No | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | No | `[]` | Content tag id/English/Chinese name (repeatable) |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

### javdb series

List movies for a series (id or name)

```text
javdb series REF
```

Example: `javdb series SERIES_ID --limit 5`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | No | `false` | Fetch all pages (capped) |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--main` | `stringArray` | No | `[]` | Main category filter: p\|m\|c\|s\|i\|v (repeatable) |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--order` | `string` | No | `desc` | asc\|desc |
| `--page` | `int` | No | `1` | Page number |
| `--sort` | `string` | No | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | No | `[]` | Content tag id/English/Chinese name (repeatable) |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

### javdb code

List movies for a code/prefix e.g. SSIS

```text
javdb code REF
```

Example: `javdb code ABC`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | No | `false` | Fetch all pages (capped) |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--main` | `stringArray` | No | `[]` | Main category filter: p\|m\|c\|s\|i\|v (repeatable) |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--order` | `string` | No | `desc` | asc\|desc |
| `--page` | `int` | No | `1` | Page number |
| `--sort` | `string` | No | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | No | `[]` | Content tag id/English/Chinese name (repeatable) |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

### javdb list

List movies inside a user playlist

```text
javdb list REF
```

Example: `javdb list LIST_ID --limit 5` · Movies in a list

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | No | `false` | Fetch all pages (capped) |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--main` | `stringArray` | No | `[]` | Main category filter: p\|m\|c\|s\|i\|v (repeatable) |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--order` | `string` | No | `desc` | asc\|desc |
| `--page` | `int` | No | `1` | Page number |
| `--sort` | `string` | No | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | No | `[]` | Content tag id/English/Chinese name (repeatable) |
| `--zone` | `string` | No | `censored` | censored\|uncensored\|western\|fc2 |

## Library

### javdb collections

List a collection: actors|series|codes|makers|directors

```text
javdb collections KIND
```

Example: `javdb collections actors` · Sign-in

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb recent

List recently viewed movies

```text
javdb recent
```

Example: `javdb recent` · Sign-in

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb want

List want-to-watch movies

```text
javdb want
```

Example: `javdb want` · Sign-in

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb watched

List watched movies

```text
javdb watched
```

Example: `javdb watched` · Sign-in

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | No | `false` | Only keep movies that have magnets |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb mark

Mark a movie as watched (--watched) or want-to-watch (--want)

```text
javdb mark NUMBER
```

Example: `javdb mark ABC-123 --want` · Sign-in · remote write

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--content` | `string` | No | — | Optional review text |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--score` | `int` | No | `0` | Optional score |
| `--want` | `bool` | Pick one | `false` | Mark as want-to-watch |
| `--watched` | `bool` | Pick one | `false` | Mark as watched |

### javdb unmark

Remove watched/want mark for a movie

```text
javdb unmark NUMBER
```

Example: `javdb unmark ABC-123` · Sign-in · remote write

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb lists

My playlists; subcommands: show/search/related/simple/add/remove

```text
javdb lists
```

Example: `javdb lists --page 1` · Sign-in

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--page` | `int` | No | `1` | Page number |
| `--sort-by` | `string` | No | `created` | created\|name\|movies_count\|views_count\|updated\|default |

### javdb lists show

Show playlist metadata (movies: use `javdb list LIST_ID`)

```text
javdb lists show REF
```

Example: `javdb lists show LIST_ID`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb lists search

Search public playlists

```text
javdb lists search KEYWORD
```

Example: `javdb lists search ABC --zone all`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `0` | Page size |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--page` | `int` | No | `1` | Page number |
| `--zone` | `string` | No | `all` | censored\|uncensored\|western\|fc2\|all |

### javdb lists related

Public playlists related to a movie

```text
javdb lists related NUMBER
```

Example: `javdb lists related ABC-123`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--limit` | `int` | No | `20` | Page size |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |
| `--page` | `int` | No | `1` | Page number |

### javdb lists simple

Show your playlists and whether a movie is in each

```text
javdb lists simple NUMBER
```

Example: `javdb lists simple ABC-123` · Sign-in

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb lists add

Add a movie to one of your playlists

```text
javdb lists add NUMBER
```

Example: `javdb lists add ABC-123 --list LIST_ID` · Sign-in · remote write

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--list` / `-l` | `string` | Yes | — | Target playlist id or name |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb lists remove

Remove a movie from one of your playlists

```text
javdb lists remove NUMBER
```

Example: `javdb lists remove ABC-123 --list LIST_ID` · Sign-in · remote write

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | No | `false` | Treat argument as internal movie id |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--list` / `-l` | `string` | Yes | — | Target playlist id or name |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

## Media and cache

### javdb assets

Discover and download movie media assets

```text
javdb assets COMMAND
```

Example: `javdb assets --help`

### javdb assets list

List media assets attached to a movie

```text
javdb assets list NUMBER [SELECTOR...]
```

Example: `javdb assets list ABC-123 --type image 1-4` · Pipes type and URL

Use a 1-based index or range, e.g. `1-4`.

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON array |
| `--ndjson` | `bool` | No | `false` | One JSON object per line |
| `--type` | `string` | No | — | Filter by asset type: image or video |

### javdb assets download

Download assets from `assets list` pipe input

```text
javdb assets download
```

Example: `javdb assets list ABC-123 --type image 1-4 | javdb assets download -d ./images` · Writes files

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--dir` / `-d` | `string` | No | `.` | Directory for auto-named output files |
| `--out` / `-o` | `string` | No | — | Exact output path for exactly one asset |

### javdb cache

Inspect or clear the local reverse-search cache

```text
javdb cache COMMAND
```

Example: `javdb cache --help`

### javdb cache reverse-search

Show or clear the reverse-search response cache

```text
javdb cache reverse-search
```

Example: `javdb cache reverse-search --source builtin` · `--clear` deletes entries

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--clear` | `bool` | No | `false` | Clear cached entries instead of showing stats |
| `--source` | `string` | No | — | Limit to one reverse-search source |

## Accounts

### javdb auth

Account sign-in and multi-account management

```text
javdb auth COMMAND
```

Example: `javdb auth --help`

### javdb auth list

List saved accounts

```text
javdb auth list
```

Example: `javdb auth list`

### javdb auth check

Check default account token (does not print token)

```text
javdb auth check
```

Example: `javdb auth check --json`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |

### javdb auth login

Sign in with username/password and an App captcha

```text
javdb auth login
```

Example: `javdb auth login --manual-captcha` · Changes local state

For a two-step login use `--json`, then supply `--challenge` and `--captcha` together.

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--captcha` | `string` | No | — | User-provided captcha answer for --challenge |
| `--challenge` | `string` | No | — | Challenge ID returned by auth login --json |
| `--credentials-file` | `string` | No | — | Private JSON file containing username (or account) and password |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--manual-captcha` | `bool` | No | `false` | Enter the captcha manually |
| `--ocr` | `bool` | No | `false` | Recognize the captcha automatically; combine with --json for one-step login |
| `--password` / `-p` | `string` | No | — | Password; prefer `--credentials-file` to avoid shell history |
| `--use` | `bool` | No | `true` | Set as default account after sign-in |
| `--username` / `-u` | `string` | No | — | Username / email |

### javdb auth use

Set the default account

```text
javdb auth use USER_ID
```

Example: `javdb auth use USER_ID` · Changes local state

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb auth remove

Remove a saved account

```text
javdb auth remove USER_ID
```

Example: `javdb auth remove USER_ID` · Changes local state

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

## Settings and models

### javdb config

Show or edit config.toml

```text
javdb config COMMAND
```

Example: `javdb config --help`

### javdb config path

Print config file path

```text
javdb config path
```

Example: `javdb config path` · Creates a missing file

### javdb config get

Print config (or one key)

```text
javdb config get [KEY]
```

Example: `javdb config get host`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb config set

Set a config key

```text
javdb config set KEY VALUE
```

Example: `javdb config set host auto` · Changes local state

### javdb config unset

Clear a config key to default

```text
javdb config unset KEY
```

Example: `javdb config unset host` · Changes local state

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON |
| `--ndjson` | `bool` | No | `false` | Output pipeline NDJSON records (javdb.pipeline/v1) |

### javdb model

Manage trusted local models

```text
javdb model COMMAND
```

Example: `javdb model --help`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | No | `false` | Machine-readable JSON for all model subcommands |

### javdb model list

List available models, selection, and installed resources

```text
javdb model list
```

Example: `javdb model list --json`

### javdb model install

Install a model revision and its runtime

```text
javdb model install MODEL@REVISION
```

Example: `javdb model install ddddocr/common-old@r1` · Writes files

### javdb model use

Select a model revision for a purpose

```text
javdb model use PURPOSE MODEL@REVISION
```

Example: `javdb model use captcha ddddocr/common-old@r1` · Changes local state

### javdb model remove

Remove model files and retain the selection and shared runtime

```text
javdb model remove MODEL@REVISION
```

Example: `javdb model remove ddddocr/common-old@r1` · Changes local state

## Tools

### javdb update

Check for or install updates

```text
javdb update
```

Example: `javdb update --check --json` · Omit `--check` to install

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--check` | `bool` | No | `false` | Check for an update without installing it |
| `--json` | `bool` | No | `false` | Print update check status as JSON (requires --check) |
| `--prerelease` | `bool` | No | `false` | Include prerelease updates |

### javdb help

Help about any command

```text
javdb help [COMMAND]
```

Example: `javdb help search`

### javdb completion

Generate the autocompletion script for the specified shell

```text
javdb completion COMMAND
```

Example: `javdb completion --help`

### javdb completion bash

Generate the autocompletion script for bash

```text
javdb completion bash
```

Example: `javdb completion bash`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--no-descriptions` | `bool` | No | `false` | Disable completion descriptions |

### javdb completion fish

Generate the autocompletion script for fish

```text
javdb completion fish
```

Example: `javdb completion fish`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--no-descriptions` | `bool` | No | `false` | Disable completion descriptions |

### javdb completion powershell

Generate the autocompletion script for powershell

```text
javdb completion powershell
```

Example: `javdb completion powershell`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--no-descriptions` | `bool` | No | `false` | Disable completion descriptions |

### javdb completion zsh

Generate the autocompletion script for zsh

```text
javdb completion zsh
```

Example: `javdb completion zsh`

| Flag | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--no-descriptions` | `bool` | No | `false` | Disable completion descriptions |
