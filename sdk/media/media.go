// Package media defines operations for listing, probing, and downloading movie assets.
package media

import "context"

// Metadata reports image dimensions and rounded preview duration in seconds.
type Metadata struct {
	Width           int `json:"width,omitempty"`
	Height          int `json:"height,omitempty"`
	DurationSeconds int `json:"duration,omitempty"`
}

// AssetWithMetadata pairs asset identity with best-effort probe metadata.
type AssetWithMetadata struct {
	Asset    Asset    `json:"asset"`
	Metadata Metadata `json:"metadata"`
}

// ProbeOptions controls bounded streaming metadata probes.
type ProbeOptions struct {
	// Concurrency uses the default of four workers when zero; negative values are invalid.
	Concurrency int
}

// Asset identifies a downloadable image or preview video.
type Asset struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

// Service lists, probes and publishes validated movie assets.
type Service interface {
	List(ctx context.Context, movieID string) ([]Asset, error)
	Download(ctx context.Context, asset Asset, target string) (int64, error)
	Probe(ctx context.Context, assets []Asset, options ProbeOptions) ([]AssetWithMetadata, error)
}
