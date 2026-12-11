// Package auth 负责登录、启动信息和用户身份解析 endpoint。
package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/codec"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
)

// AuthEndpoint 提供登录、启动信息和用户身份解析 capability。
type AuthEndpoint struct {
	c *client.Client
}

// NewAuth 用共享 transport 构造 auth capability。
func NewAuth(c *client.Client) *AuthEndpoint {
	return &AuthEndpoint{c: c}
}

// Login 提交用户名密码并把返回 token 写入 client。
func (e *AuthEndpoint) Login(username, password string) (string, error) {
	return e.LoginContext(context.Background(), username, password)
}

// LoginContext 保留密码登录协议，并将取消信号传递给请求。
func (e *AuthEndpoint) LoginContext(ctx context.Context, username, password string) (string, error) {
	var data map[string]json.RawMessage
	if err := e.c.PostFormJSONContext(ctx, "/api/v1/sessions", map[string]string{
		"username": username,
		"password": password,
	}, &data); err != nil {
		return "", err
	}
	return e.saveLoginToken(data)
}

// FetchLoginCaptcha 获取 App 登录图形验证码，复用当前线路及设备。
func (e *AuthEndpoint) FetchLoginCaptcha(ctx context.Context) (model.LoginCaptcha, error) {
	var data struct {
		Type      string `json:"captcha_type"`
		Key       string `json:"captcha_key"`
		Image     string `json:"image"`
		ExpiresIn int64  `json:"expires_in"`
	}
	if err := e.c.PostFormJSONContext(ctx, "/api/v1/auth/captcha", nil, &data); err != nil {
		return model.LoginCaptcha{}, err
	}
	if data.Type != "image" || data.Key == "" || data.Image == "" {
		return model.LoginCaptcha{}, fmt.Errorf("invalid login captcha response (type=%q)", data.Type)
	}
	image, err := base64.StdEncoding.DecodeString(data.Image)
	if err != nil {
		return model.LoginCaptcha{}, fmt.Errorf("decode login captcha image: %w", err)
	}
	return model.LoginCaptcha{Type: data.Type, Key: data.Key, Image: image, ExpiresIn: time.Duration(data.ExpiresIn) * time.Second}, nil
}

// LoginWithCaptcha 使用同次挑战的 key 和用户输入验证码完成 App 登录。
func (e *AuthEndpoint) LoginWithCaptcha(ctx context.Context, username, password, captchaKey, captcha string) (string, error) {
	var data map[string]json.RawMessage
	if err := e.c.PostMultipartJSONContext(ctx, "/api/v1/sessions", map[string]string{
		"username": username, "password": password,
		"captcha_key": captchaKey, "captcha": captcha,
		// 新登录协议的字段含义与旧公共版本字段不同，覆盖范围仅限本次请求。
		"app_version": "official", "app_version_number": "1.9.43",
	}, &data); err != nil {
		return "", err
	}
	return e.saveLoginToken(data)
}

// saveLoginToken 在响应含有效 token 时更新 client，失败时保留现有 token。
func (e *AuthEndpoint) saveLoginToken(data map[string]json.RawMessage) (string, error) {
	token := codec.RawString(data, "token")
	if token == "" {
		token = codec.RawString(data, "access_token")
	}
	if token == "" {
		return "", &model.Error{Action: "NoToken", Message: "login response had no token"}
	}
	e.c.SetToken(token)
	return token, nil
}

// Startup 返回 GET /api/v1/startup 的 data。
func (e *AuthEndpoint) Startup() (map[string]json.RawMessage, error) {
	return StartupContext(e, context.Background())
}

// StartupContext 返回 GET /api/v1/startup 的 data，并传播取消信号。
func StartupContext(e *AuthEndpoint, ctx context.Context) (map[string]json.RawMessage, error) {
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/startup", nil, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// Users 返回 GET /api/v1/users 的 profile data。
func (e *AuthEndpoint) Users() (map[string]json.RawMessage, error) {
	return UsersContext(e, context.Background())
}

// UsersContext 返回 GET /api/v1/users 的 profile data，并传播取消信号。
func UsersContext(e *AuthEndpoint, ctx context.Context) (map[string]json.RawMessage, error) {
	var data map[string]json.RawMessage
	if err := e.c.GetJSONContext(ctx, "/api/v1/users", nil, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// ResolveUserID 依次尝试 JWT claims、/users 和 /startup.user。
func (e *AuthEndpoint) ResolveUserID(token string) (int64, string, error) {
	return ResolveUserIDContext(e, context.Background(), token)
}

// ResolveUserIDContext 依次尝试 JWT claims、/users 和 /startup.user，并传播取消信号。
func ResolveUserIDContext(e *AuthEndpoint, ctx context.Context, token string) (int64, string, error) {
	if token == "" {
		token = e.c.Token()
	}
	if id, name, ok := codec.UserIDFromJWT(token); ok {
		return id, name, nil
	}
	if data, err := UsersContext(e, ctx); err == nil {
		if id, name, ok := codec.UserIDFromMap(data); ok {
			return id, name, nil
		}
		if raw, ok := data["user"]; ok {
			var nested map[string]json.RawMessage
			if json.Unmarshal(raw, &nested) == nil {
				if id, name, ok := codec.UserIDFromMap(nested); ok {
					return id, name, nil
				}
			}
		}
	}
	if ctx != nil && ctx.Err() != nil {
		return 0, "", ctx.Err()
	}
	if data, err := StartupContext(e, ctx); err == nil {
		if raw, ok := data["user"]; ok {
			var nested map[string]json.RawMessage
			if json.Unmarshal(raw, &nested) == nil {
				if id, name, ok := codec.UserIDFromMap(nested); ok {
					return id, name, nil
				}
			}
		}
	}
	if ctx != nil && ctx.Err() != nil {
		return 0, "", ctx.Err()
	}
	return 0, "", &model.Error{Action: "NoUserID", Message: "could not resolve numeric user id from token/users/startup"}
}

// CheckAuthContext verifies the token using the authenticated profile endpoint.
func (e *AuthEndpoint) CheckAuthContext(ctx context.Context) error {
	return e.c.GetJSONContext(ctx, "/api/v1/users", nil, nil)
}
