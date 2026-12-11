// Package media defines operations for listing, probing, and downloading movie assets.
package media

import "context"

// MovieAssetMetadata reports image dimensions and rounded preview duration in seconds.
type MovieAssetMetadata struct {
	Width    int `json:"width,omitempty"`
	Height   int `json:"height,omitempty"`
	Duration int `json:"duration,omitempty"`
}

// MovieAssetInfo pairs asset identity with best-effort probe metadata.
type MovieAssetInfo struct {
	Asset    MovieAsset         `json:"asset"`
	Metadata MovieAssetMetadata `json:"metadata"`
}

// MovieAssetProbeOptions controls bounded streaming metadata probes.
type MovieAssetProbeOptions struct {
	// Concurrency uses the default of four workers when zero; negative values are invalid.
	Concurrency int
}

// MovieAsset identifies a downloadable image or preview video.
type MovieAsset struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

// Service lists, probes and publishes validated movie assets.
type Service interface {
	List(context.Context, string) ([]MovieAsset, error)
	Download(context.Context, MovieAsset, string) (int64, error)
	Probe(context.Context, []MovieAsset, MovieAssetProbeOptions) ([]MovieAssetInfo, error)
}
