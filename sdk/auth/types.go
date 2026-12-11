// Package auth defines login challenges and operations for managing the client's bearer token.
package auth

import (
	"context"
	"time"
)

// LoginCaptcha contains decoded GIF bytes and the server-reported challenge lifetime.
type LoginCaptcha struct {
	Type      string
	Key       string
	Image     []byte
	ExpiresIn time.Duration
}

// CaptchaLogin fetches and submits a challenge through the same client.
type CaptchaLogin interface {
	FetchCaptcha(context.Context) (LoginCaptcha, error)
	LoginWithCaptcha(ctx context.Context, username, password, key, answer string) (string, error)
}

// Service shares the client's authentication state.
type Service interface {
	CaptchaLogin
	// DeviceUUID returns the client identity used to issue and submit login challenges.
	DeviceUUID() string
	Login(ctx context.Context, username, password string) (string, error)
	Check(context.Context) error
	ResolveUserID(context.Context) (int64, string, error)
	Token() string
	SetToken(string)
}
