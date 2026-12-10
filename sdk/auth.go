package javdb

import (
	"context"
	"time"
)

// LoginCaptcha is an App login challenge. Image contains decoded GIF bytes;
// ExpiresIn is the validity duration reported by the server.
type LoginCaptcha struct {
	Type      string
	Key       string
	Image     []byte
	ExpiresIn time.Duration
}

// FetchLoginCaptcha fetches a challenge using this client's host and device.
// The caller presents Image to the user and collects the answer.
//
//	challenge, err := client.FetchLoginCaptcha(ctx)
//	if err != nil { return err }
//	// Display challenge.Image, then submit the user's answer with challenge.Key.
//
// Cancellation and upstream failures are returned without changing the token.
// See the authentication section of the SDK guide:
// https://github.com/FlanChanXwO/javdb-cli/blob/main/docs/en/sdk.md#authentication
func (c *Client) FetchLoginCaptcha(ctx context.Context) (LoginCaptcha, error) {
	challenge, err := c.api.FetchLoginCaptcha(ctx)
	return LoginCaptcha(challenge), err
}

// LoginWithCaptcha submits the user's answer with the issued challenge key.
// On success the client stores the token; persistence belongs to the caller.
//
//	token, err := client.LoginWithCaptcha(ctx, username, password, challenge.Key, answer)
//	if err != nil { return err }
//	_ = token // Store it privately if the application needs persistence.
//
// Use the same host and device that issued the challenge. A rejected or cancelled
// login returns the original error and leaves the existing token unchanged.
// See https://github.com/FlanChanXwO/javdb-cli/blob/main/docs/en/sdk.md#authentication
func (c *Client) LoginWithCaptcha(ctx context.Context, username, password, captchaKey, captcha string) (string, error) {
	return c.api.LoginWithCaptcha(ctx, username, password, captchaKey, captcha)
}
