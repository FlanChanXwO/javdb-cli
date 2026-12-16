---
slug: javdb-cli
version: 0.9.1
displayName: JavDB CLI
summary: Safely operate JavDB through the javdb-cli binary for discovery, authenticated lists, and explicit state changes.
license: MIT
homepage: https://github.com/FlanChanXwO/javdb-cli
tags: [javdb, cli, agent]
name: javdb-cli
description: Operate the installed javdb CLI to search the JavDB App API, inspect movie and entity references, read lists, and perform explicitly authorized account, configuration, mark, or preview-asset actions. Use only for an explicit JavDB or javdb-cli task, a javdb command, or a clear JavDB reference with an operation request. Do not trigger for generic search, adult-content discovery, or downloading. Verify syntax with javdb COMMAND --help.
---

# JavDB CLI Operator

Run `javdb --version` and consult `javdb COMMAND --help` for the installed syntax. Use only the relevant bundled notes below. No checkout, web search or remote manual is needed. If the executable is missing, report it; install only on request.

| Task | Local reference |
| --- | --- |
| Search, image upload, details, entities, lists, rankings, tags or magnets | [Discovery](references/discover.md) |
| Chain commands, choose JSON or handle partial failures | [Pipelines](references/pipeline.md) |
| Sign in, check identity or handle a challenge | [Accounts](references/auth.md) |
| Change a list, mark, account, model, setting or cache | [State changes](references/state.md) |
| Select and save previews or thumbnails | [Media](references/media.md) |
| Inspect routing, proxy or command failures | [Troubleshooting](references/troubleshooting.md) |
| Install, repair or update the CLI | [Installation](references/install.md) |

## Before acting

- Expect sign-in for search, browsing, movie details, magnets and rankings. Comments and related playlists may work anonymously with an internal movie ID (`--id`); number lookup may require sign-in. Personal lists (`lists`, `lists simple`, `top250`, `watched`, `want`, `recent`, `collections`) and remote writes require an account. A saved token may be used automatically. List accounts only for account selection or on request; `auth check --json` contacts the service.
- Never read or expose `~/.javdb-cli/auth.json`, passwords, tokens or private URLs. For an authorized login, use saved credentials or pass the user-approved private file path directly to the CLI. Never ask for a password in chat.
- Require the current action and target for writes, downloads, cache changes, updates and login. Reuse explicit authorization for that scope only. Image search uploads the image to AVScan or the configured provider; disclose the destination and confirm authorization first.
- Honor the requested scope, filters and page count. Keep internal IDs distinct from display numbers. Use the CLI’s API path and configured authentication policy; avoid browser cookies, scraping and unsolicited retries or host changes.

## Report the result

Keep stdout separate from diagnostics. Use `--json` for aggregate output or `--ndjson` for typed records where supported. Check exit status even when records were returned. Report successes and failures together; redact sensitive details. Never repeat an uncertain write just to obtain a cleaner response.
