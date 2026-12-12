package javdb

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/sdk/auth"
)

// FetchCaptcha requests a login challenge bound to this device.
func (c *Client) FetchCaptcha(ctx context.Context) (auth.LoginCaptcha, error) {
	return c.api.Auth.FetchLoginCaptcha(ctx)
}

// LoginWithCaptcha submits a challenge answer and stores the token on success.
func (c *Client) LoginWithCaptcha(ctx context.Context, u, p, key, answer string) (string, error) {
	return c.api.Auth.LoginWithCaptcha(ctx, u, p, key, answer)
}

// Login signs in with a password and stores the token on success.
func (c *Client) Login(ctx context.Context, u, p string) (string, error) {
	return c.api.Auth.Login(ctx, u, p)
}

// CheckAuth verifies the current token with the server.
func (c *Client) CheckAuth(ctx context.Context) error { return c.api.Auth.CheckAuth(ctx) }

// ResolveUserID looks up the current account ID and username.
func (c *Client) ResolveUserID(ctx context.Context) (int64, string, error) {
	return c.api.Auth.ResolveUserID(ctx, "")
}

// Token returns the bearer token used for signed requests.
func (c *Client) Token() string { return c.api.Transport.Token() }

// SetToken sets the bearer token for subsequent requests.
func (c *Client) SetToken(token string) { c.api.Transport.SetToken(token) }

// DeviceUUID returns the device identifier shared by login and API requests.
func (c *Client) DeviceUUID() string { return c.api.Transport.DeviceUUID() }
