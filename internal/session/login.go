package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/config/paths"
	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
	"github.com/FlanChanXwO/javdb-cli/internal/storage/auth"
	sdkauth "github.com/FlanChanXwO/javdb-cli/sdk/auth"
)

const captchaRequiredStatus = "captcha_required"

// PreparedLogin 返回 AI 可展示的挑战信息，上游验证码 key 仅保存在私有文件中。
type PreparedLogin struct {
	Status      string    `json:"status"`
	ChallengeID string    `json:"challenge_id"`
	ImagePath   string    `json:"image_path"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// LoginIdentity 返回账号持久化成功后的公开身份。
type LoginIdentity struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
}

// LoginAttempt 持有尚待提交或持久化的登录；协议 key 始终留在进程和私有挑战文件中。
type LoginAttempt struct {
	Prepared  PreparedLogin
	Client    *Client
	challenge sdkauth.LoginCaptcha
	submitted bool
}

// LoginCleanupError 表示远端认证已成功，挑战清理仍有错误；有效 token 可继续持久化。
type LoginCleanupError struct {
	Cause error
}

// Error 保留清理失败的完整原因。
func (e *LoginCleanupError) Error() string {
	return i18n.T(e.MessageKey()) + ": " + e.Cause.Error()
}

// MessageKey 提供认证成功但清理失败的用户提示。
func (e *LoginCleanupError) MessageKey() string { return "auth.cleanup_failed" }

// Unwrap 保留文件系统错误链。
func (e *LoginCleanupError) Unwrap() error { return e.Cause }

// Image 返回识别或人工展示所需的原始图片。
func (a *LoginAttempt) Image() []byte { return a.challenge.Image }

// CanResume 表示尚未提交且仍在有效期内的挑战，可交给两阶段流程恢复。
func (a *LoginAttempt) CanResume() bool {
	return !a.submitted && time.Now().Before(a.Prepared.ExpiresAt)
}

// Submit 沿用获取挑战的客户端提交答案，只尝试一次，不持久化账号。
func (a *LoginAttempt) Submit(ctx context.Context, username, password, answer string) (string, error) {
	if !time.Now().Before(a.Prepared.ExpiresAt) {
		return "", &LoginError{Key: "auth.challenge_expired", Cause: a.Remove()}
	}
	a.submitted = true
	token, err := a.Client.Auth().LoginWithCaptcha(ctx, username, password, a.challenge.Key, answer)
	if err != nil {
		return "", &LoginError{Key: "auth.login_failed", Cause: errors.Join(err, a.Remove())}
	}
	return token, nil
}

// Remove 清理当前挑战，保留账号持久化职责在原有认证所有者中。
func (a *LoginAttempt) Remove() error {
	dir, err := paths.LoginChallengeDir()
	if err != nil {
		return err
	}
	return auth.RemoveLoginChallenge(dir, a.Prepared.ChallengeID)
}

// Finish 将成功登录的身份持久化，再清理已经完成的挑战。
func (a *LoginAttempt) Finish(ctx context.Context, username, password string, use bool) (LoginIdentity, error) {
	identity, err := PersistLogin(ctx, a.Client, username, password, use)
	if err != nil {
		return LoginIdentity{}, errors.Join(err, a.Remove())
	}
	if err := a.Remove(); err != nil {
		return identity, &LoginCleanupError{Cause: err}
	}
	return identity, nil
}

// PrepareLogin 获取并私有保存验证码，准备阶段不读取账号密码。
func PrepareLogin(ctx context.Context, options *Options) (PreparedLogin, error) {
	attempt, err := BeginLogin(ctx, options)
	if err != nil {
		return PreparedLogin{}, err
	}
	return attempt.Prepared, nil
}

// BeginLogin 固定线路上下文并私有保存挑战，供人工和 OCR 登录共用。
func BeginLogin(ctx context.Context, options *Options) (*LoginAttempt, error) {
	// 1. 固定本次验证码使用的线路、代理与设备。
	runtime, host, err := resolveClient(options)
	if err != nil {
		return nil, err
	}
	client, err := buildClient(runtime, host, "")
	if err != nil {
		return nil, err
	}

	// 2. 记录请求开始时间，避免把网络耗时计入验证码剩余有效期。
	started := time.Now()
	challenge, err := client.Auth().FetchCaptcha(ctx)
	if err != nil {
		return nil, err
	}

	// 3. 私有保存协议上下文，返回可展示的图片路径与挑战 ID。
	pending := auth.LoginChallenge{Host: host, Proxy: runtime.Proxy, DeviceUUID: runtime.DeviceUUID, Lang: runtime.Lang, CaptchaKey: challenge.Key, ExpiresAt: started.Add(challenge.ExpiresIn)}
	dir, err := paths.LoginChallengeDir()
	if err != nil {
		return nil, err
	}
	id, imagePath, err := auth.SaveLoginChallenge(dir, pending, challenge.Image)
	if err != nil {
		return nil, err
	}
	return &LoginAttempt{Prepared: PreparedLogin{Status: captchaRequiredStatus, ChallengeID: id, ImagePath: imagePath, ExpiresAt: pending.ExpiresAt}, Client: client, challenge: challenge}, nil
}

// CompleteLogin 沿用挑战记录的线路和设备登录，成功后保存账号并删除挑战。
func CompleteLogin(ctx context.Context, id, answer, username, password string, use bool) (LoginIdentity, error) {
	// 1. 读取挑战并在过期时清理，避免提交已失效的验证码。
	dir, err := paths.LoginChallengeDir()
	if err != nil {
		return LoginIdentity{}, err
	}
	pending, err := auth.LoadLoginChallenge(dir, id)
	if err != nil {
		return LoginIdentity{}, err
	}
	if !time.Now().Before(pending.ExpiresAt) {
		return LoginIdentity{}, &LoginError{Key: "auth.challenge_expired", Cause: auth.RemoveLoginChallenge(dir, id)}
	}

	// 2. 沿用获取挑战时的协议上下文提交用户答案。
	client, err := buildClient(settings.Runtime{Proxy: pending.Proxy, DeviceUUID: pending.DeviceUUID, Lang: pending.Lang}, pending.Host, "")
	if err != nil {
		return LoginIdentity{}, err
	}
	if _, err := client.Auth().LoginWithCaptcha(ctx, username, password, pending.CaptchaKey, answer); err != nil {
		return LoginIdentity{}, &LoginError{Key: "auth.login_failed", Cause: errors.Join(err, auth.RemoveLoginChallenge(dir, id))}
	}

	// 3. 先持久化账号，再清理已完成挑战；清理失败明确报告已登录状态。
	identity, err := PersistLogin(ctx, client, username, password, use)
	if err != nil {
		return LoginIdentity{}, errors.Join(err, auth.RemoveLoginChallenge(dir, id))
	}
	if err := auth.RemoveLoginChallenge(dir, id); err != nil {
		return identity, &LoginCleanupError{Cause: err}
	}
	return identity, nil
}

// PersistLogin 解析已登录身份并保存账号，仅返回公开身份；保存失败保留原账号文件。
func PersistLogin(ctx context.Context, client *Client, username, password string, use bool) (LoginIdentity, error) {
	userID, resolvedName, err := client.Auth().ResolveUserID(ctx)
	if err != nil {
		return LoginIdentity{}, fmt.Errorf(i18n.T("auth.missing_user_id"), err)
	}
	if resolvedName == "" {
		resolvedName = username
	}
	file, store, err := authstore.Open()
	if err != nil {
		return LoginIdentity{}, err
	}
	store.Upsert(auth.Account{UserID: userID, Username: resolvedName, Password: password, Token: client.Auth().Token()}, use)
	if err := file.Commit(store); err != nil {
		return LoginIdentity{}, err
	}
	return LoginIdentity{UserID: userID, Username: resolvedName}, nil
}
