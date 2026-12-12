// Package auth defines login challenges and operations for managing the client's bearer token.
package auth

import (
	"time"
)

// LoginCaptcha contains decoded GIF bytes and the server-reported challenge lifetime.
type LoginCaptcha struct {
	Type      string
	Key       string
	Image     []byte
	ExpiresIn time.Duration
}
