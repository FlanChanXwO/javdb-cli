// Package routing defines public routing contracts.
package routing

import (
	"context"
	"time"
)

// AutoHostOptions describes AutoHostOptions values.
type AutoHostOptions struct {
	PreferredHost string
	Proxy         string
	DeviceUUID    string
	Timeout       time.Duration // Timeout applies per probe; zero uses the transport default.
	Lang          string
}

// AutoHostResult describes AutoHostResult values.
type AutoHostResult struct {
	Host            string
	Latency         time.Duration
	ReusedPreferred bool
}

// Service explicitly selects a verified host without persistence.
type Service interface {
	Select(context.Context, AutoHostOptions) (AutoHostResult, error)
}
