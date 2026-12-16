# v0.9.1 — 2026-12-16

## 修复

- 服务端停止接受旧请求签名后，App API 命令恢复可用。搜索、浏览、影片详情、磁力链接、评论、排行榜和登录此前会返回 `UpgradeRequired`；现在所有请求按新的 X-JD 方案签名。首次请求会匿名登记一台设备，把凭据保存到 `~/.javdb-cli/device.json`（权限 `0600`）后复用，文件被删除时会重新登记。SDK 默认在内存中保留凭据，可用 `WithDeviceStore` 持久化，或用 `WithDeviceCredentials` 直接传入已登记设备。 ([#134](https://github.com/FlanChanXwO/javdb-cli/pull/134))
- 验证码登录恢复可用：登录表单改为 urlencoded 提交而非 multipart，交互式登录与两阶段 `javdb auth login --json --challenge ... --captcha ...` 流程都能正常完成。 ([#134](https://github.com/FlanChanXwO/javdb-cli/pull/134))
- 自动选线按文档对整个探测过程生效 `Timeout`（含设备登记），并在设备失效时重新登记后重放一次 `/startup`。首次设备登记连接失败时，也会使用常规的传输重试预算。 ([#134](https://github.com/FlanChanXwO/javdb-cli/pull/134))

**完整变更**：[v0.9.0...v0.9.1](https://github.com/FlanChanXwO/javdb-cli/compare/v0.9.0...v0.9.1)

<!-- internal: https://github.com/FlanChanXwO/javdb-cli/pull/133 -->
