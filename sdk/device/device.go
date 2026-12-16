// Package device defines registered device credentials and the optional persistence seam for SDK users.
package device

import "context"

// Credentials are the server-issued identity and signing secret of one registered device.
type Credentials struct {
	DeviceID     string `json:"device_id"`
	DeviceSecret string `json:"device_secret"`
}

// Store persists registered device credentials across clients. Load returns the zero
// Credentials value when nothing is stored, and should return a non-nil error for corrupt data.
type Store interface {
	Load(ctx context.Context) (Credentials, error)
	Save(ctx context.Context, credentials Credentials) error
}
