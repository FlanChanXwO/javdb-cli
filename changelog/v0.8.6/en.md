# v0.8.6 — 2026-12-10

## Added

- AI integrations can sign in through two separate JSON calls: `javdb auth login --json` returns a captcha image path, challenge ID, and expiry; `javdb auth login --challenge ID --captcha CODE --json` completes sign-in after the user supplies the answer. The second call reuses the challenge's host, proxy, and device, and reads saved credentials or an authorized private credentials file. ([#115](https://github.com/FlanChanXwO/javdb-cli/pull/115))
- The Go SDK exposes `FetchLoginCaptcha` and `LoginWithCaptcha` for applications that present captcha images and collect answers. Existing password-only `Login` calls remain available. ([#115](https://github.com/FlanChanXwO/javdb-cli/pull/115))

## Fixed

- Restore interactive sign-in when the App API requires a graphical captcha. With explicit `auto_relogin=true`, interactive commands can complete captcha verification and resume the rejected query; non-interactive calls return guidance for completing sign-in. Failed verification preserves the saved account. ([#115](https://github.com/FlanChanXwO/javdb-cli/pull/115))
- Cancelling a captcha prompt now returns promptly. Pasted credentials retain buffered password input, and empty input keeps the required-field guidance. ([#115](https://github.com/FlanChanXwO/javdb-cli/pull/115))

**Full Changelog**: [v0.8.5...v0.8.6](https://github.com/FlanChanXwO/javdb-cli/compare/v0.8.5...v0.8.6)

<!-- internal: https://github.com/FlanChanXwO/javdb-cli/pull/116 https://github.com/FlanChanXwO/javdb-cli/pull/118 -->
