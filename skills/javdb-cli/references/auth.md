# 认证与账号

`~/.javdb-cli/auth.json` 保存密码和 JWT；支持 POSIX 权限的平台使用 `0600`。凭据留在进程和私有存储中，禁止读取、展示、上传或加入诊断。

## 自动识别登录

先用 `javdb model list --json` 确认验证码模型及安装状态。资源缺失时，向用户说明将安装的
受信修订与共享运行库；已有授权覆盖该安装时直接执行。授权仅覆盖人工登录时，使用下面的
两阶段流程。用户已授权自动识别及所需资源准备时，运行：

```fish
javdb auth login --ocr --json
```

CLI 使用已保存的默认账号与密码；首次登录或替换凭据时附加 `--credentials-file PATH`。文件必须由用户授权，内容包含 `username`（也接受 `account`）及 `password`。直接传路径，由 CLI 读取；密码保持在私有文件中。

生产运行由 Go CLI 直接加载 ONNX Runtime；Linux CLI 启动需要 glibc。验证码按固定五位小写字母识别，识别失败、验证码过期或明确被拒时换题重试。`[captcha.retry]` 下的 `max_retries` 为非负整数，默认 5（首次另计，共 6 次），`javdb config set captcha.retry.max_retries 0` 仅尝试一次。资源缺失时，非 TTY 自动安装，TTY 询问是否安装；`--ocr --json` 拒绝安装后退出并提供人工入口。成功返回 `status: "signed_in"`、`user_id`、`username`，并保存账号。

默认 `strategy = "random"`，每次重试前在 `interval = "500ms"` 与 `random_max = "1s"` 间随机等待。`fixed` 使用固定间隔，允许 `0s`；`linear` 逐次增加一个基础间隔，`exponential` 逐次翻倍，两者上限均为 `max_interval = "30s"`。用 `javdb config get captcha.retry.strategy` 查看策略。等待时长和重试序号写入 stderr，可随时取消等待。

先检查退出码。自动阶段最终识别失败且挑战尚未提交、仍有效时，非零退出同时返回 `status: "captcha_required"`、`challenge_id`、`image_path`、`expires_at`，可继续下面的人工流程。原调用使用凭据文件时，恢复提交须附加同一个 `--credentials-file PATH`。

`--ocr --json` 提交最终被拒绝后返回原始错误，调用方再次执行 `javdb auth login --json` 获取新挑战。
交互终端在自动尝试用尽后询问是否转人工；拒绝时返回原始错误。`--manual-captcha` 直接人工输入。取消、账号密码错误和限流立即终止。人工恢复再次失败时，诊断同时保留原始错误。

## 两阶段人工登录

```fish
javdb auth login --json
javdb auth login --challenge CHALLENGE_ID --captcha USER_CODE --json
```

第一次调用只获取验证码，返回 `captcha_required`、挑战 ID、本地图片路径及有效期，然后结束。通过客户端的本地图片查看器展示图片；查看器不可用时为用户打开该图片。等待用户在聊天中提供答案，再用原挑战 ID 提交。用户全程留在聊天中。

准备阶段配置 host/proxy。挑战固定对应的线路、代理和设备，保存协议上下文。提交使用默认账号，或附加用户授权的 `--credentials-file PATH`。成功后清理挑战；过期或被拒绝后重新获取。普通终端登录默认 OCR，`--manual-captcha` 提供直接人工输入。

## 模型与自动补登

```fish
javdb model list --json
javdb model install ddddocr/common-old@r1
javdb model use captcha ddddocr/common-old@r1
```

资源来自随 CLI 发布的静态可信清单，新增可用模型通过升级 CLI 获取。安装与用途选择独立。模型放在 `~/.javdb-cli/models/`，共享运行库放在 `runtimes/`，临时下载放在 `cache/model-downloads/`。`model remove MODEL@REVISION` 删除模型文件，保留选择与共享运行库，下次需要时再次安装。

`auth list` 只在需要选择账号或用户明确要求时使用，输出省略 token。`auth use USER_ID` 与 `auth remove USER_ID` 按用户明确的动作和账号 ID 执行。

`auto_relogin=true` 在 JWT 过期时使用默认账号已保存的密码重登一次，遇验证码时共享同一轮 OCR 重试。仅在说明已保存密码的用途并取得授权后开启此设置。并发操作共享恢复结果，token 持久化后再重放失败操作。非 TTY 失败返回非零和人工入口；TTY 提供人工恢复选择。周期执行交给用户的 cronjob 或外部程序。

认证成功后的挑战清理错误会明确报告，新 token 仍已保存。已提交失败或持久化失败的挑战会清理，未提交的有效挑战保留用于人工恢复。

`auth check --json` 会真实请求服务端，检查当前 token；`ok=false` 同样退出 1。检查失败后，后续登录、账号和线路变更按用户授权执行。结果和诊断只提供公开身份与脱敏原因。
