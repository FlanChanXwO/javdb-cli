# Contributing to javdb-cli

English | [简体中文](CONTRIBUTING.zh-CN.md)

Thanks for helping improve `javdb-cli`. Focused bug reports, documentation fixes, tests, and well-scoped features are welcome.

## Before you start

- Search existing issues and pull requests before opening a duplicate.
- Discuss large features, public API changes, new dependencies, or authentication changes before implementation.
- Never include passwords, JWTs, `~/.javdb-cli/auth.json` contents, tag caches, machine-specific configuration, or private API responses in an issue, fixture, commit, or CI log.
- Keep changes focused. Unrelated cleanup is easier to review as a separate pull request.

## Development environment

The supported source build uses Go `1.27.3` with `CGO_ENABLED=0`. Linux builds require glibc to start. Captcha OCR loads ONNX Runtime from the CLI-managed resource directory; production use requires no Python environment.

Build and test from the repository root:

```bash
go test ./...
sh scripts/build.sh
./build/javdb --version
```

See the [development guide](docs/en/development.md) for local builds and checks. Detailed real API verification, release gates, and platform procedures are in the [maintenance guide (Simplified Chinese)](docs/maintainers/development.md).

## Architecture guardrails

- `cmd/javdb` delegates to `internal/cli`; keep the binary thin and put Cobra, input, and output handling in `internal/cli`.
- Remote JavDB operations are exposed only through the top-level public `sdk/` SDK (`package javdb`); protocol code lives in `internal/sources/javdb/appapi` and `internal/sources/javdb/protocol/*`.
- `internal/config` manages local configuration; `internal/storage/auth` and `internal/storage/tags` manage local state; `internal/update` owns explicit update checks, source identification, and verified replacement.
- Keep files focused on one responsibility or a few tightly related responsibilities.

Read [the architecture guide (Simplified Chinese)](docs/maintainers/architecture.md) and the repository [AGENTS.md](AGENTS.md) before changing these boundaries.

## Develop with tests

New committed tests follow the [test policy](docs/agent/standards/tests.md): main-path integration tests and SDK Examples. Keep unit and regression checks in ignored `*_local_test.go` files and temporary scripts under `tmp/test/`. Existing committed tests remain.

Use a red-green-refactor loop for features and behavior fixes:

1. Inspect existing assertions; reuse a failing test or extend the smallest relevant case to expose the intended behavioral failure. Add a new test only for a coverage gap, not for each function or file.
2. Implement the smallest coherent change that makes it pass.
3. Refactor without changing the verified public behavior.
4. Run the focused tests, then the relevant regression suite.

Pure restructuring reuses characterization before and after; ordinary comment-only edits use document/tool checks. See [test selection](.agents/skills/javdb-cli-test/SKILL.md#决定测试提交范围) for coverage gaps, duplication, and applicable Red exceptions. A required regression or security check is not optional merely because its implementation is short.

Test public behavior through the public boundary whenever practical. Do not hide real authentication, network, JavDB API, filesystem, or encoding failures behind empty success results or silent fallback. Do not add arbitrary timeouts, truncation, pagination caps, retry limits, or hidden downgrade paths.

Real JavDB App API canaries are opt-in. Never run them with a user's local account unless that user has explicitly authorized it; never put a real token on a command line that may be stored in shell history.

## Agent-assisted development

Start with [AGENTS.md](AGENTS.md). The checked-in `javdb-cli-*` skills define Go design, focused testing, media integrity, review, PR, CI, and release workflows without personal global instructions or CCS. Clients without skill discovery can open their `SKILL.md` files directly. Maintainer documents, agent entry points, maintenance skills and their metadata use a single Simplified Chinese version. Product operator instructions and references also keep one copy each; public user documentation remains bilingual.

## Documentation

Follow the [coding standards](docs/agent/standards/README.md). Comments under `sdk/` use English; other source comments use Simplified Chinese. New files and touched declarations follow the [documentation-comment rules](docs/agent/standards/comments.md).

Update documentation in the same pull request when changing a command, flag, SDK API, configuration key, environment variable, output contract, authentication flow, proxy behavior, or known limitation.

- Keep `README.md` and `README.zh-CN.md` behaviorally aligned.
- Keep both locale versions under `docs/en/` and `docs/zh-CN/` behaviorally aligned; never use untranslated placeholder content.
- Update `docs/en/sdk.md` / `docs/zh-CN/sdk.md`, `docs/maintainers/architecture.md`, or `docs/maintainers/development.md` according to their documented responsibility.
- Release notes are maintained directly in the release-prep PR under `changelog/vX.Y.Z/{en.md,zh-CN.md}`. Keep English and Simplified Chinese entries aligned, include a PR or direct-commit source in every entry, and update both changelog indexes. See the [development guide](docs/maintainers/development.md) for the exact process.
- Check `skills/javdb-cli/` when CLI commands, flags, or safety semantics change.

Keep stable rules in one authoritative document and link to them elsewhere instead of copying large sections.

## Branches, commits and pull requests

Start a focused branch from main, such as `fix/topic`, `feat/capability`, or `docs/topic`. Keep one coherent purpose per PR, including its callers and documentation.

Commit messages, PR titles, and squash messages use the same Conventional Commits policy:

- Use `type(scope): 中文摘要`, for example `fix(auth): 支持分阶段验证码登录`. The summary must contain Chinese characters and describe the actual change; omit task numbers and model/tool signatures.
- Types are `feat`, `fix`, `docs`, `refactor`, `test`, `ci`, `build`, `chore`, `perf`, `revert`, and `style`.
- Scope names the actual module using nonempty lowercase letters or digits, optionally joined by hyphens.
- Breaking changes use `type(scope)!: 中文摘要` and a separate nonempty `BREAKING CHANGE: impact and migration` line in the commit body, PR compatibility section, and squash body.
- Target main and use its actual PR template: changes and reasons, verification, compatibility and risks, and checklist. Link an issue with `Closes #NUMBER`. The new parser accepts legacy section headings during migration.
- State actual commands, platforms and results, added committed-test lines, and local tests run without committing them. Identify the files and important contracts covered by standards review.

Validate message files with `go run ./tools/commitcheck MESSAGE_PATH`, or new commits with `go run ./tools/commitcheck --range BASE_SHA HEAD_SHA`. Put the single-line PR title and body in separate files:

```sh
go run ./tools/prmeta --title-file TITLE_PATH --body-file BODY_PATH --cli javdb
```

The `commands` fence still declares on-demand verification; use ordinary fences for completed command evidence. Live `/test` runs require an authorized target and scope.

After installing Go and pre-commit, contributors can enable the repository hooks manually:

```sh
git config --local core.hooksPath scripts/hooks
```

This setting applies to the repository and its linked worktrees. Inspect the current hooksPath first so existing personal hooks can be preserved or restored. To validate an edited message directly, use `pre-commit run commitcheck --hook-stage commit-msg --commit-msg-filename MESSAGE_PATH`.

The hook interprets drafts using the repository's `commit.cleanup` setting and ordinary editor flows. Configure cleanup at repository level. For per-invocation `--cleanup` overrides, `GIT_EDITOR=:` combined with `--edit`, or editors rewriting automatic comment prefixes, validate the stored messages after committing with `--range`. CI also validates the stored commits.

PR metadata runs trusted base-branch validators against commit objects, title and body as data. Commit and template results are published on the current head. Wait for its checks and maintainer review; validate the final squash message before merging. Commits, pushes, merges and releases follow explicit authorization.

## Pull request checklist

Before requesting review:

- [ ] The change is focused and its user-visible behavior is explained.
- [ ] Behavior changes have observed Red/Green and relevant regression evidence, or an explicitly accepted blocker; document-only work has document/link/metadata validation.
- [ ] Applicable checks from [javdb-cli-test](.agents/skills/javdb-cli-test/SKILL.md) passed, including full/race/media/release checks when their scope applies; unrun checks are identified.
- [ ] Required CI is evaluated on the current head and actual path classifier, not a presumed documentation exemption.
- [ ] Existing pre-commit checks pass when installed and applicable; missing tooling is reported rather than installed silently.
- [ ] `git diff --check` passes.
- [ ] English and Simplified Chinese documentation are synchronized where required.
- [ ] No credential, local state, or machine-specific artifact is included.

Contributions retain the MIT terms; a CLA, DCO sign-off, or signed commit is not additionally required.

## License

By contributing, you agree that your contribution may be distributed under the repository's [MIT License](LICENSE).
