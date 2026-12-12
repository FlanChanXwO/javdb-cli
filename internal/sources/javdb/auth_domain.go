package javdb

import (
	"context"

	authendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/auth"
	"github.com/FlanChanXwO/javdb-cli/sdk/auth"
)

// authDomain 通过共享源客户端提供远程登录与共享认证状态。
type authDomain struct {
	auth.Service
	c *Client
}

// Auth 返回共享源客户端的 Auth 领域能力。
func (c *Client) Auth() auth.Service { return authDomain{c: c} }

// FetchCaptcha 获取与当前设备绑定的登录挑战。
func (d authDomain) FetchCaptcha(ctx context.Context) (auth.LoginCaptcha, error) {
	return d.c.api.Auth.FetchLoginCaptcha(ctx)
}

// LoginWithCaptcha 提交验证码并在成功后更新共享 token。
func (d authDomain) LoginWithCaptcha(ctx context.Context, u, p, key, answer string) (string, error) {
	return d.c.api.Auth.LoginWithCaptcha(ctx, u, p, key, answer)
}

// Login 执行密码登录并在成功后更新共享 token。
func (d authDomain) Login(ctx context.Context, u, p string) (string, error) {
	return d.c.api.Auth.LoginContext(ctx, u, p)
}

// Check 向服务端检查当前 token。
func (d authDomain) Check(ctx context.Context) error { return d.c.api.Auth.CheckAuthContext(ctx) }

// ResolveUserID 解析当前账号的数字 ID 和可用名称。
func (d authDomain) ResolveUserID(ctx context.Context) (int64, string, error) {
	return authendpoint.ResolveUserIDContext(d.c.api.Auth, ctx, "")
}

// Token 读取当前签名请求使用的 bearer token。
func (d authDomain) Token() string { return d.c.api.Transport.Token() }

// SetToken 替换后续签名请求使用的 bearer token。
func (d authDomain) SetToken(token string) { d.c.api.Transport.SetToken(token) }

// DeviceUUID 返回挑战与认证请求共享的设备标识。
func (d authDomain) DeviceUUID() string { return d.c.api.Transport.DeviceUUID() }
