// Package routing defines explicit selection of a verified JavDB API host.
package routing

import (
	"context"
	"time"
)

// AutoHostOptions configures the startup probes used to select an API host.
// The selector tries PreferredHost first if set. All probes share the proxy,
// device UUID, and language settings.
type AutoHostOptions struct {
	PreferredHost string
	Proxy         string
	DeviceUUID    string
	Timeout       time.Duration // Timeout applies per probe; zero uses the transport default.
	Lang          string
}

// AutoHostResult reports the selected API host and the duration of its
// successful startup request. ReusedPreferred indicates that the preferred host
// passed verification and was selected.
type AutoHostResult struct {
	Host            string
	Latency         time.Duration
	ReusedPreferred bool
}

// Service explicitly selects a verified host without persistence.
type Service interface {
	Select(context.Context, AutoHostOptions) (AutoHostResult, error)
}
