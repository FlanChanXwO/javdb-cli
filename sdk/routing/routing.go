// Package routing defines explicit selection of a verified JavDB API host.
package routing

import (
	"context"
	"time"
)

// SelectOptions configures the startup probes used to select an API host.
// The selector tries PreferredHost first if set. All probes share the proxy,
// device UUID, and language settings.
type SelectOptions struct {
	PreferredHost string
	Proxy         string
	DeviceUUID    string
	Timeout       time.Duration // Timeout applies per probe; zero uses the transport default.
	Language      string
}

// Selection reports the selected API host and the duration of its
// successful startup request. PreferredHostReused is true only when the initial
// preferred-host verification succeeds and returns immediately, skipping discovery
// and full probing. A host winning a later full probe leaves this flag false.
type Selection struct {
	Host                string
	Latency             time.Duration
	PreferredHostReused bool
}

// Selector explicitly selects a verified host without persistence.
type Selector interface {
	Select(ctx context.Context, options SelectOptions) (Selection, error)
}
