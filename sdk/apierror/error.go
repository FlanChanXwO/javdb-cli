// Package apierror defines SDK business and authentication errors.
package apierror

import "fmt"

// Error is a server business-envelope failure.
type Error struct {
	Action  string
	Message string
}

// Error formats the server's action and message.
func (e *Error) Error() string {
	if e.Action == "" && e.Message == "" {
		return "api error"
	}
	return fmt.Sprintf("%s: %s", e.Action, e.Message)
}

// AuthRequired indicates rejected authentication.
type AuthRequired struct{ API Error }

// Error formats the underlying API error.
func (e *AuthRequired) Error() string { return e.API.Error() }

// Unwrap retains the underlying API error.
func (e *AuthRequired) Unwrap() error { return &e.API }
