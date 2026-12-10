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

// PrepareLogin 获取并私有保存验证码，准备阶段不读取账号密码。
func PrepareLogin(ctx context.Context, options *Options) (PreparedLogin, error) {
	// 1. 固定本次验证码使用的线路、代理与设备。
	runtime, host, err := resolveClient(options)
	if err != nil {
		return PreparedLogin{}, err
	}
	client, err := buildClient(runtime, host, "")
	if err != nil {
		return PreparedLogin{}, err
	}

	// 2. 记录请求开始时间，避免把网络耗时计入验证码剩余有效期。
	started := time.Now()
	challenge, err := client.FetchLoginCaptcha(ctx)
	if err != nil {
		return PreparedLogin{}, err
	}

	// 3. 私有保存协议上下文，返回可展示的图片路径与挑战 ID。
	pending := auth.LoginChallenge{Host: host, Proxy: runtime.Proxy, DeviceUUID: runtime.DeviceUUID, Lang: runtime.Lang, CaptchaKey: challenge.Key, ExpiresAt: started.Add(challenge.ExpiresIn)}
	dir, err := paths.LoginChallengeDir()
	if err != nil {
		return PreparedLogin{}, err
	}
	id, imagePath, err := auth.SaveLoginChallenge(dir, pending, challenge.Image)
	if err != nil {
		return PreparedLogin{}, err
	}
	return PreparedLogin{Status: captchaRequiredStatus, ChallengeID: id, ImagePath: imagePath, ExpiresAt: pending.ExpiresAt}, nil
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
		return LoginIdentity{}, errors.Join(&LoginError{Key: "auth.challenge_expired"}, auth.RemoveLoginChallenge(dir, id))
	}

	// 2. 沿用获取挑战时的协议上下文提交用户答案。
	client, err := buildClient(settings.Runtime{Proxy: pending.Proxy, DeviceUUID: pending.DeviceUUID, Lang: pending.Lang}, pending.Host, "")
	if err != nil {
		return LoginIdentity{}, err
	}
	if _, err := client.LoginWithCaptcha(ctx, username, password, pending.CaptchaKey, answer); err != nil {
		return LoginIdentity{}, &LoginError{Key: "auth.login_failed", Cause: err}
	}

	// 3. 先持久化账号，再清理已完成挑战；清理失败明确报告已登录状态。
	identity, err := PersistLogin(ctx, client, username, password, use)
	if err != nil {
		return LoginIdentity{}, err
	}
	if err := auth.RemoveLoginChallenge(dir, id); err != nil {
		return identity, fmt.Errorf("signed in, but could not remove login challenge: %w", err)
	}
	return identity, nil
}

// PersistLogin 解析已登录身份并保存账号，仅返回公开身份；保存失败保留原账号文件。
func PersistLogin(ctx context.Context, client *Client, username, password string, use bool) (LoginIdentity, error) {
	userID, resolvedName, err := client.ResolveUserID(ctx)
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
	store.Upsert(auth.Account{UserID: userID, Username: resolvedName, Password: password, Token: client.Token()}, use)
	if err := file.Commit(store); err != nil {
		return LoginIdentity{}, err
	}
	return LoginIdentity{UserID: userID, Username: resolvedName}, nil
}
