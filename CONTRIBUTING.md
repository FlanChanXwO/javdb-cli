# Contributing to javdb-cli

[简体中文](CONTRIBUTING.zh-CN.md)

Thanks for helping improve `javdb-cli`. Focused bug reports, documentation fixes, tests, and well-scoped features are welcome.

## Work with a coding agent

Start your agent in the repository. Describe what you saw, the result you want and which actions you authorize. For example:

> Read AGENTS.md and use the relevant skills in .agents/skills. In a separate worktree, inspect `javdb search --help` and add an example showing how to pipe `--ndjson` output to `detail`. Keep the output format unchanged. Run offline tests and show me the diff and results before committing.

Review the changes and test results yourself. Use synthetic data to reproduce issues. Keep account files, tokens and private URLs out of prompts and PRs.

## Work manually

Use the Go version in `go.mod`, follow Google Go Style, run `gofmt` and run `go test` on affected packages. Reuse existing dependencies and preserve CLI, SDK and local data compatibility. Commit only main-path integration tests and SDK Examples as new tests.

## Commits and PRs

Open one focused PR against `main`. Use `type(scope): Simplified Chinese summary` for commits, PR titles and squash messages, for example `docs(cli): 补充批量查询示例`. Describe changes, verification and risks in the template. For breaking changes, add `!` before the colon and a separate `BREAKING CHANGE:` paragraph covering impact and migration.

[MIT](LICENSE)
