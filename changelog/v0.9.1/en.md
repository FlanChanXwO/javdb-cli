# v0.9.1 — 2026-12-16

## Fixed

- App API commands work again after the service stopped accepting the previous request signature. Search, browsing, movie details, magnets, comments, rankings and sign-in returned `UpgradeRequired`; the client now signs every request with the current X-JD scheme. The first request registers an anonymous device and saves its credentials to `~/.javdb-cli/device.json` (mode `0600`), then reuses them, and registers again if the file is deleted. SDK callers keep the credentials in memory by default, persist them with `WithDeviceStore`, or supply an already registered identity with `WithDeviceCredentials`. ([#134](https://github.com/FlanChanXwO/javdb-cli/pull/134))
- Captcha sign-in completes again: the sign-in form is submitted urlencoded instead of multipart, so interactive login and the two-step `javdb auth login --json --challenge ... --captcha ...` flow both finish normally. ([#134](https://github.com/FlanChanXwO/javdb-cli/pull/134))
- Automatic host selection honors its documented `Timeout` for the whole probe, device registration included, and recovers from an expired device by registering again and repeating `/startup` once. A failed first device registration now uses the normal transport retry budget. ([#134](https://github.com/FlanChanXwO/javdb-cli/pull/134))

**Full Changelog**: [v0.9.0...v0.9.1](https://github.com/FlanChanXwO/javdb-cli/compare/v0.9.0...v0.9.1)

<!-- internal: https://github.com/FlanChanXwO/javdb-cli/pull/133 -->
