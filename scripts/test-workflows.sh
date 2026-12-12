#!/bin/sh
# Verify stable CI/release trust boundaries without snapshot-testing YAML layout.
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
workflows="$repo_root/.github/workflows"
quality="$workflows/ci.yml"
platform="$workflows/platform-smoke.yml"
container="$workflows/container-smoke.yml"
release="$workflows/release.yml"
verification="$workflows/pr-verification.yml"
metadata="$workflows/pr-metadata.yml"
smoke_gates="$workflows/pr-smoke-gates.yml"
clawhub="$workflows/publish-clawhub.yml"
scope_rules="$repo_root/.github/ci-change-scope.gitignore"

# Optional Quality work uses a job-level condition so GitHub renders the
# required Quality gate as skipped instead of a successful shell job.
grep -F 'needs: scope' "$quality" >/dev/null
grep -F "if: \${{ always() && (needs.scope.result != 'success' || needs.scope.outputs.quality_required == 'true') }}" "$quality" >/dev/null
grep -F 'name: Require successful scope classification' "$quality" >/dev/null
# Retargeting to main is edited; literal names keep docs-only skips required.
if ! grep -F 'types: [opened, synchronize, reopened, edited]' "$quality" >/dev/null; then
	echo 'Quality must handle pull request base edits' >&2
	exit 1
fi
grep -F '    name: Quality gate' "$quality" >/dev/null
# Classify with current protected-base policy, never the captured PR base SHA.
if grep -F 'github.event.pull_request.base.sha' "$quality" >/dev/null; then
	echo 'Quality classification must resolve the current protected base tip' >&2
	exit 1
fi
grep -F 'name: Resolve the protected base branch tip' "$quality" >/dev/null
grep -F 'repos/$REPO/branches/$base_ref_encoded' "$quality" >/dev/null
grep -F "ref: \${{ github.event_name == 'pull_request' && steps.base.outputs.sha || github.sha }}" "$quality" >/dev/null
grep -F 'BASE_SHA: ${{ steps.base.outputs.sha }}' "$quality" >/dev/null
grep -F 'git fetch --no-tags origin "+refs/pull/$PR/head:refs/remotes/pull/$PR/head"' "$quality" >/dev/null
grep -F 'test "$(git rev-parse "refs/remotes/pull/$PR/head")" = "$HEAD_SHA"' "$quality" >/dev/null
if grep -F '  push:' "$quality" >/dev/null; then
	echo 'Quality gate must not run again for release tag pushes' >&2
	exit 1
fi
if grep -F 'steps.scope.outputs.docs_only' "$quality" >/dev/null; then
	echo 'Quality gate must use a real job-level skip' >&2
	exit 1
fi
grep -F "if: \${{ needs.dispatch.result == 'success' && needs.dispatch.outputs.execute == 'true' }}" "$verification" >/dev/null
for forbidden in 'display:"not required"' 'Mark verification as not required' 'matrix.required'; do
	if grep -F "$forbidden" "$verification" >/dev/null; then
		echo "verification workflow retains fake-skip compatibility path: $forbidden" >&2
		exit 1
	fi
done

# PR comments require pull-requests write even though the REST path uses issues.
metadata_permissions=$(sed -n '/^  validate:/,/^    steps:/p' "$metadata")
if ! printf '%s\n' "$metadata_permissions" | grep -F '      pull-requests: write' >/dev/null; then
	echo 'PR metadata must have pull-requests write permission for policy-state comments' >&2
	exit 1
fi
if printf '%s\n' "$metadata_permissions" | grep -F '      issues: write' >/dev/null; then
	echo 'PR metadata must not request unrelated issue write permission' >&2
	exit 1
fi

# Untrusted pull_request code stays read-only. Metadata edits stay isolated
# from the trusted head-change workflow that owns the two required smoke jobs.
grep -F '  pull_request:' "$quality" >/dev/null
grep -F '  pull_request_target:' "$metadata" >/dev/null
grep -F 'types: [opened, edited, reopened, ready_for_review, synchronize]' "$metadata" >/dev/null
if grep -F 'platform-smoke.yml' "$metadata" >/dev/null ||
	grep -F 'container-smoke.yml' "$metadata" >/dev/null ||
	grep -F 'actions: write' "$metadata" >/dev/null; then
	echo 'PR metadata must not own trusted smoke dispatch' >&2
	exit 1
fi
grep -F '  pull_request_target:' "$smoke_gates" >/dev/null
if ! grep -F 'types: [opened, edited, reopened, ready_for_review, synchronize]' "$smoke_gates" >/dev/null; then
	echo 'Smoke gates must handle pull request base edits' >&2
	exit 1
fi
grep -F '!/.github/workflows/pr-smoke-gates.yml' "$scope_rules" >/dev/null
grep -F '    name: Platform smoke gate' "$smoke_gates" >/dev/null
grep -F '    name: Container smoke gate' "$smoke_gates" >/dev/null
grep -F "needs.classify.outputs.platform_required == 'true'" "$smoke_gates" >/dev/null
grep -F "needs.classify.outputs.container_required == 'true'" "$smoke_gates" >/dev/null
test "$(grep -Fc 'gh run watch "$RUN_ID" --repo "$REPO" --exit-status' "$smoke_gates")" -eq 2
# Edited events reclassify and run the required scope, including body/title edits.
# A skipped job must have a literal name so GitHub retains the required context.
if grep -F 'return_run_details' "$smoke_gates" >/dev/null; then
	echo '2026-03-10 workflow dispatch must not send removed return_run_details' >&2
	exit 1
fi
grep -F 'git fetch --no-tags origin "+refs/pull/$PR/head:refs/remotes/pull/$PR/head"' "$smoke_gates" >/dev/null
grep -F 'test "$(git rev-parse "refs/remotes/pull/$PR/head")" = "$HEAD_SHA"' "$smoke_gates" >/dev/null
# 每次状态发布都先核对最新元数据，状态数量随实际门禁变化。
test "$(grep -Fc 'metadata_is_current || exit 0' "$metadata")" -eq "$(grep -Fc 'gh api --method POST "repos/$REPO/statuses/' "$metadata")"
grep -F 'if ! cmp -s "$RUNNER_TEMP/event-pr-body-state.md" "$RUNNER_TEMP/current-pr-body-state.md" || [ "$PR_TITLE" != "$current_title" ]; then' "$metadata" >/dev/null
if grep -F 'check-runs' "$smoke_gates" >/dev/null || grep -F 'checks: write' "$smoke_gates" >/dev/null; then
	echo 'required smoke gates must be real Actions jobs, not manually published Check Runs' >&2
	exit 1
fi

if grep -F 'actions: write' "$quality" >/dev/null ||
	grep -F '/dispatches' "$quality" >/dev/null; then
	echo 'untrusted pull_request workflow must not dispatch smoke workers' >&2
	exit 1
fi

# Native/container matrices run through workflow_dispatch so their worker jobs
# execute untrusted PR code with read-only tokens. Aggregate publication stays
# in the trusted pull_request_target gate jobs, not in worker compatibility jobs.
grep -F '  workflow_dispatch:' "$platform" >/dev/null
grep -F '  workflow_dispatch:' "$container" >/dev/null
test "$(grep -Fc 'ref: ${{ inputs.pr_number' "$platform")" -eq 1
test "$(grep -Fc 'ref: ${{ inputs.pr_number' "$container")" -eq 1
for worker in "$platform" "$container"; do
	# 受信 base dispatch 执行 PR 源码时，Go 缓存写入仍落在 base scope。
	if grep -F 'cache: true' "$worker" >/dev/null ||
		[ "$(grep -Fc '          cache: false' "$worker")" -ne "$(grep -Fc 'uses: actions/setup-go@' "$worker")" ]; then
		echo "base-ref smoke workers must explicitly disable Go caching: $worker" >&2
		exit 1
	fi
	grep -F 'name: Require the requested source' "$worker" >/dev/null
	grep -F 'test "$(git rev-parse HEAD)" = "$HEAD_SHA"' "$worker" >/dev/null
	if grep -F 'check_run_id' "$worker" >/dev/null ||
		grep -F 'checks: write' "$worker" >/dev/null ||
		grep -F 'check-runs/' "$worker" >/dev/null ||
		grep -F 'statuses: write' "$worker" >/dev/null ||
		grep -F 'statuses/$HEAD_SHA' "$worker" >/dev/null; then
		echo "smoke worker must not publish PR gate compatibility state: $worker" >&2
		exit 1
	fi
done
if grep -F '  pull_request:' "$platform" >/dev/null ||
	grep -F '  pull_request:' "$container" >/dev/null; then
	echo 'smoke worker workflows must not emit pull-request checks' >&2
	exit 1
fi

# Shared platform registry remains the single source of platform sets.
grep -F './tools/platformmatrix --capability smoke' "$platform" >/dev/null
grep -F './tools/platformmatrix --capability container' "$container" >/dev/null
grep -F './tools/platformmatrix --capability verification' "$verification" >/dev/null
grep -F './tools/platformmatrix --capability release' "$release" >/dev/null

# Release artifacts are built once, bound to an immutable handoff, then reused.
test "$(grep -Fc 'sh scripts/build-platform.sh' "$release")" -eq 1
test "$(grep -Fc 'docker build' "$release")" -eq 1
release_dir_line=$(grep -nF 'mkdir -p release' "$release" | head -1 | cut -d: -f1)
handoff_line=$(grep -nF 'go run ./tools/release write-handoff' "$release" | head -1 | cut -d: -f1)
test -n "$release_dir_line" && test -n "$handoff_line" && test "$release_dir_line" -lt "$handoff_line"
grep -F 'write-handoff' "$release" >/dev/null
grep -F -- '--output release/release-handoff.json' "$release" >/dev/null
grep -F 'verify-handoff-set' "$release" >/dev/null

# 发行关键路径：验证与生产构建并行，所有 gate 汇合后才固化 handoff。
# release_job 提取单个发行 job，供依赖与信任门禁检查。
release_job() {
	sed -n "/^  $1:$/,/^  [a-z_]*:$/p" "$release" | sed '$d'
}
validate_job=$(release_job validate)
verify_release_job=$(release_job build)
production_job=$(release_job build_production)
container_job=$(release_job build_container)
prepare_job=$(release_job prepare_release)
printf '%s\n' "$validate_job" | grep -F 'release: ${{ steps.release_platforms.outputs.matrix }}' >/dev/null
printf '%s\n' "$validate_job" | grep -F 'container: ${{ steps.container.outputs.matrix }}' >/dev/null
printf '%s\n' "$verify_release_job" | grep -Fx '    needs: validate' >/dev/null
printf '%s\n' "$production_job" | grep -Fx '    needs: validate' >/dev/null
printf '%s\n' "$verify_release_job" | grep -F 'cache: true' >/dev/null
printf '%s\n' "$verify_release_job" | grep -F 'cache-dependency-path: go.sum' >/dev/null
printf '%s\n' "$production_job" | grep -F 'cache: false' >/dev/null
printf '%s\n' "$production_job" | grep -F 'clean: true' >/dev/null
printf '%s\n' "$production_job" | grep -F 'test -z "$(git status --porcelain=v1 --untracked-files=all)"' >/dev/null
printf '%s\n' "$verify_release_job" | grep -F 'go test ./... -count=1' >/dev/null
printf '%s\n' "$verify_release_job" | grep -F "if: contains(matrix.capabilities, 'race')" >/dev/null
printf '%s\n' "$verify_release_job" | grep -F 'go test -race ./... -count=1' >/dev/null
printf '%s\n' "$verify_release_job" | grep -F 'go vet ./...' >/dev/null
if printf '%s\n' "$production_job" | grep -F 'cache: true' >/dev/null; then
	echo 'production runner must not restore verification caches' >&2
	exit 1
fi
printf '%s\n' "$container_job" | grep -F 'needs: [validate, build_production]' >/dev/null
printf '%s\n' "$container_job" | grep -F 'name: verified-release-${{ matrix.artifact }}' >/dev/null
printf '%s\n' "$container_job" | grep -F 'tar -xzf "$archive" -C dist javdb' >/dev/null
if printf '%s\n' "$container_job" | grep -E 'build-release.sh|build-platform.sh|go build|run-id:|github-token:' >/dev/null; then
	echo 'release containers must consume same-run production archives without rebuilding' >&2
	exit 1
fi
printf '%s\n' "$prepare_job" | grep -F 'needs: [validate, build, build_production, release_notes_audit, build_container]' >/dev/null
printf '%s\n' "$prepare_job" | grep -F 'go run ./tools/release verify-source' >/dev/null
printf '%s\n' "$prepare_job" | grep -F 'test "$(git rev-parse HEAD)" = "$EXPECTED_COMMIT"' >/dev/null
printf '%s\n' "$prepare_job" | grep -F 'TAG_COMMIT: ${{ steps.trust.outputs.commit }}' >/dev/null
trust_line=$(printf '%s\n' "$prepare_job" | grep -nF 'go run ./tools/release verify-source' | cut -d: -f1)
handoff_line=$(printf '%s\n' "$prepare_job" | grep -nF 'go run ./tools/release write-handoff' | cut -d: -f1)
test "$trust_line" -lt "$handoff_line"

for publisher in "$workflows"/publish-*.yml; do
	grep -F 'workflow_run:' "$publisher" >/dev/null
	grep -F 'release_run_id:' "$publisher" >/dev/null
	grep -F 'release_run_id must be a positive decimal number' "$publisher" >/dev/null
	if grep -nE '(^|[^a-z-])(go build|docker build|build-platform\.sh|build-release\.sh|package-release)' "$publisher" >/dev/null; then
		echo "publisher must not rebuild release artifacts: $publisher" >&2
		exit 1
	fi
	if grep -nE 'latest successful run|latest release|inputs\.tag|latest_release' "$publisher" >/dev/null; then
		echo "publisher must not use fuzzy recovery inputs: $publisher" >&2
		exit 1
	fi
	if grep -nE '^[[:space:]]*(required_reviewers|reviewers):' "$publisher" >/dev/null; then
		echo "publisher must not add another approval boundary: $publisher" >&2
		exit 1
	fi
done

# The release pipeline has one human approval after preparation.
test "$(grep -Fc 'environment: release-approval' "$release")" -eq 1
approval_job=$(sed -n '/^  approve_release:$/,/^  publish:$/p' "$release")
printf '%s\n' "$approval_job" | grep -F 'needs: [prepare_release]' >/dev/null

# Publication lives in independent publishers, never in release.yml.
for forbidden in 'docker push' 'docker manifest create' 'docker manifest push' 'docker tag'; do
	if grep -F "$forbidden" "$release" >/dev/null; then
		echo "release.yml must not publish images inline: $forbidden" >&2
		exit 1
	fi
done
grep -F 'render-homebrew-formula.sh' "$workflows/publish-homebrew.yml" >/dev/null
if grep -F 'render-homebrew-formula.sh' "$release" >/dev/null; then
	echo 'Homebrew rendering must live in the dedicated publisher' >&2
	exit 1
fi

# ClawHub consumes the common handoff and exposes its token only at publish time.
grep -F 'verify-handoff-identity' "$clawhub" >/dev/null
grep -F 'path: ${{ runner.temp }}/prepared' "$clawhub" >/dev/null
grep -F "jq -r '.tag' \"\$RUNNER_TEMP/prepared/release/release-handoff.json\"" "$clawhub" >/dev/null
grep -F -- '--handoff "$RUNNER_TEMP/prepared/release/release-handoff.json"' "$clawhub" >/dev/null
clawhub_checkout_line=$(grep -nF 'uses: actions/checkout@' "$clawhub" | head -1 | cut -d: -f1)
clawhub_setup_go_line=$(grep -nF 'uses: actions/setup-go@' "$clawhub" | head -1 | cut -d: -f1)
clawhub_identity_line=$(grep -nF 'go run ./tools/release verify-handoff-identity' "$clawhub" | head -1 | cut -d: -f1)
test -n "$clawhub_checkout_line" && test -n "$clawhub_setup_go_line" && test -n "$clawhub_identity_line"
test "$clawhub_checkout_line" -lt "$clawhub_identity_line"
test "$clawhub_setup_go_line" -lt "$clawhub_identity_line"
grep -F 'clawhub@0.23.1' "$clawhub" >/dev/null
grep -F -- '--dry-run' "$clawhub" >/dev/null
grep -F 'Version not found (reset in ' "$clawhub" >/dev/null
grep -F 'sleep "$((reset_seconds + 1))"' "$clawhub" >/dev/null
test "$(grep -Fc 'CLAWHUB_TOKEN: ${{ secrets.CLAWHUB_TOKEN }}' "$clawhub")" -eq 1
if grep -F 'clawhub-release-tag' "$release" >/dev/null; then
	echo 'release.yml must not stage a ClawHub-specific handoff' >&2
	exit 1
fi

# Homebrew recovery is idempotent and cannot roll the tap back to an older tag.
homebrew="$workflows/publish-homebrew.yml"
grep -F 'id: formula' "$homebrew" >/dev/null
grep -F 'git -C "$tap_dir" diff --cached --quiet -- Formula/javdb-cli.rb' "$homebrew" >/dev/null
grep -F "if: steps.formula.outputs.publish == 'true'" "$homebrew" >/dev/null
test "$(grep -Fc 'latest_stable_tag=' "$homebrew")" -ge 2
grep -F 'Skipping Homebrew publication: %s is not the newest stable tag (%s).' "$homebrew" >/dev/null

# Untrusted PR code cannot write reactions/comments; trusted policy owns dispatch.
verify_job=$(sed -n '/^  verify:$/,/^  aggregate:$/p' "$verification")
if printf '%s\n' "$verify_job" | grep -F 'issues: write' >/dev/null; then
	echo 'untrusted verification job must not have issue write permission' >&2
	exit 1
fi
printf '%s\n' "$verify_job" | grep -F 'contents: read' >/dev/null
grep -F '<!-- pr-test-result -->' "$verification" >/dev/null
grep -F -- '--check-trigger --comment-file' "$verification" >/dev/null
grep -F -- '--resolve' "$verification" >/dev/null
grep -F 'COMMANDS_JSON:' "$verification" >/dev/null
grep -F "if: github.event_name == 'workflow_dispatch' || (github.event.issue.pull_request && contains(github.event.comment.body, '/test'))" "$verification" >/dev/null
if grep -F "jq -r '.base.sha'" "$verification" >/dev/null; then
	echo 'PR verification must execute trusted code from the current base branch' >&2
	exit 1
fi
grep -F "jq -r '.base.ref'" "$verification" >/dev/null

# GitHub-owned actions remain pinned to immutable SHAs.
if grep -R -F 'actions/checkout@34e114876b0b11c390a56381ad16ebd13914f8d5' "$workflows" >/dev/null ||
	grep -R -F 'actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff' "$workflows" >/dev/null; then
	echo 'checkout/setup-go must not retain the Node.js 20 action versions' >&2
	exit 1
fi
grep -R -F 'actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1' "$workflows" >/dev/null
grep -R -F 'actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e' "$workflows" >/dev/null
if grep -RhnE '^[[:space:]]*-[[:space:]]+uses:[[:space:]]+actions/[^@]+@' "$workflows" |
	grep -Ev '@[0-9a-f]{40}([[:space:]]|$)' >/dev/null; then
	echo 'GitHub-owned actions must be pinned to full commit SHAs' >&2
	exit 1
fi
