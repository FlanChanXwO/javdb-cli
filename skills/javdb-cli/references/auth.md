# Authentication and Accounts

The local `~/.javdb-cli/auth.json` contains passwords and JWTs; supported POSIX systems use `0600`. Never read, display, upload, or include it in diagnostics.

For an authorized agent-run login, use two independent calls:

```bash
javdb auth login --json
javdb auth login --challenge CHALLENGE_ID --captcha USER_CODE --json
```

The first call returns `status: "captcha_required"`, `challenge_id`, `image_path` and `expires_at`, then exits. Show the image using the client's local-image viewer; if unavailable, open the local image for the user. Wait for the user to read and provide the answer. Submit that answer with the exact challenge ID in the second call. The user stays in chat throughout, and neither call needs a waiting terminal process.

Completion uses the saved default account and password. For a first login or replacement credentials, append `--credentials-file PATH` to the second call. Use only a user-authorized private JSON file containing `username` (or `account`) and `password`; pass its path directly without reading the contents into model/tool output. Never put passwords in command arguments, chat, logs, or results. Do not inspect `~/.javdb-cli/auth.json` to recover the password.

Configure host/proxy when preparing the challenge. The saved challenge pins its route and device; it contains no account password or bearer token. Successful completion returns `status: "signed_in"`, `user_id` and `username`, persists the account and removes the challenge. On expiry or captcha rejection, request a fresh challenge and ask the user for the new answer. Respect nonzero exit status and retain the upstream error.

Direct terminal users can still run `javdb auth login` with hidden password input and an interactive captcha prompt.

`javdb auth list` omits tokens and is appropriate only for an account decision or explicit request. `javdb auth check --json` makes a real API request. It checks the current token on the server without refreshing it; `ok=false` exits 1 in JSON mode too. A failed check does not authorize login or account/host changes.

`auth use USER_ID` and `auth remove USER_ID` change local account state; require the current explicit target/action. `auto_relogin=true` uses the saved password to relogin once when the selected account JWT expires. Enable it through `javdb config set auto_relogin true` only after explaining that stored-password use and receiving authorization.

When password re-login encounters the server's captcha requirement, terminal input permits one shared captcha prompt. Non-interactive commands exit nonzero with manual-login guidance and preserve the saved account. The user supplies recurring scheduling through cronjobs or external programs.

Inspect command status before parsing successful JSON. Report redacted causes, not credential values or raw account-store contents.
