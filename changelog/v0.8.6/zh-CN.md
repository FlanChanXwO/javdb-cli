# v0.8.6 — 2026-12-10

## 新增

- AI 可通过两次独立的 JSON 调用登录：`javdb auth login --json` 返回验证码图片路径、挑战 ID 和有效期；用户提供答案后，再调用 `javdb auth login --challenge ID --captcha CODE --json` 完成登录。第二次调用沿用挑战的线路、代理和设备，读取已保存凭据或获授权的私有凭据文件。 ([#115](https://github.com/FlanChanXwO/javdb-cli/pull/115))
- Go SDK 新增 `FetchLoginCaptcha` 与 `LoginWithCaptcha`，供应用展示验证码图片、收集答案并提交登录；原有纯密码 `Login` 接口继续保留。 ([#115](https://github.com/FlanChanXwO/javdb-cli/pull/115))

## 修复

- 修复 App API 要求图形验证码时交互式登录失败的问题。显式开启 `auto_relogin=true` 后，交互命令可完成验证码验证并恢复被拒绝的查询；非交互调用会给出完成登录的操作指引。验证失败时保留已保存账号。 ([#115](https://github.com/FlanChanXwO/javdb-cli/pull/115))
- 取消验证码提示后及时返回；粘贴凭据时保留已预读的密码输入，空输入继续显示必填提示。 ([#115](https://github.com/FlanChanXwO/javdb-cli/pull/115))

**完整变更**：[v0.8.5...v0.8.6](https://github.com/FlanChanXwO/javdb-cli/compare/v0.8.5...v0.8.6)

<!-- internal: https://github.com/FlanChanXwO/javdb-cli/pull/116 https://github.com/FlanChanXwO/javdb-cli/pull/118 -->
