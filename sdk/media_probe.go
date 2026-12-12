package javdb

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/sdk/media"
)

type assetProbeKey struct {
	Type string
	URL  string
}

type assetProbeJob struct {
	asset   media.Asset
	indexes []int
}

// ProbeAssets probes each unique type and URL once, preserving input order.
// Individual failures leave metadata empty. Parent cancellation stops the batch.
func (c *Client) ProbeAssets(ctx context.Context, assets []media.Asset, options media.ProbeOptions) ([]media.AssetWithMetadata, error) {
	concurrency := options.Concurrency
	if concurrency < 0 {
		return nil, fmt.Errorf("asset probe concurrency must be non-negative, got %d", concurrency)
	}
	if concurrency == 0 {
		concurrency = settings.DefaultAssetProbeConcurrency
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	results := make([]media.AssetWithMetadata, len(assets))
	jobs := make([]assetProbeJob, 0, len(assets))
	jobIndexes := make(map[assetProbeKey]int, len(assets))
	for index, asset := range assets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		results[index].Asset = asset
		if asset.Type != media.TypeImage && asset.Type != media.TypeVideo {
			continue
		}
		key := assetProbeKey{Type: asset.Type, URL: asset.URL}
		if jobIndex, ok := jobIndexes[key]; ok {
			jobs[jobIndex].indexes = append(jobs[jobIndex].indexes, index)
			continue
		}
		jobIndexes[key] = len(jobs)
		jobs = append(jobs, assetProbeJob{asset: asset, indexes: []int{index}})
	}
	if len(jobs) == 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return results, nil
	}

	var workers sync.WaitGroup
	workerCount := min(concurrency, len(jobs))
	jobQueue := make(chan assetProbeJob, workerCount)
	workers.Add(workerCount)
	for range workerCount {
		go func() {
			defer workers.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobQueue:
					if !ok {
						return
					}
					metadata, err := c.probeAsset(ctx, job.asset)
					if err != nil {
						// A transport timeout affects one asset; only parent cancellation stops the batch.
						continue
					}
					for _, index := range job.indexes {
						results[index].Metadata = metadata
					}
				}
			}
		}()
	}
	var feedErr error
	for _, job := range jobs {
		if err := ctx.Err(); err != nil {
			feedErr = err
			break
		}
		select {
		case <-ctx.Done():
			feedErr = ctx.Err()
		case jobQueue <- job:
		}
		if feedErr != nil {
			break
		}
	}
	close(jobQueue)
	workers.Wait()
	if feedErr != nil {
		return nil, feedErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// normalizeProbeDuration rounds to the nearest second, with a minimum of one for positive durations.
func normalizeProbeDuration(seconds float64) int {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds <= 0 {
		return 0
	}
	rounded := math.Round(seconds)
	// float64 rounds MaxInt up on 64-bit systems; reject the boundary before conversion.
	if rounded >= float64(math.MaxInt) {
		return 0
	}
	duration := int(rounded)
	if duration < 1 {
		return 1
	}
	return duration
}

// probeAsset reads image dimensions or preview video duration.
func (c *Client) probeAsset(ctx context.Context, asset media.Asset) (media.Metadata, error) {
	var (
		width       int
		height      int
		durationRaw float64
	)
	switch asset.Type {
	case media.TypeImage:
		metadata, err := c.api.Media.ProbeImageMetadata(ctx, asset.URL)
		if err != nil {
			return media.Metadata{}, err
		}
		width, height = metadata.Width, metadata.Height
	case media.TypeVideo:
		metadata, err := c.api.Media.ProbeHLSMetadata(ctx, asset.URL)
		if err != nil {
			return media.Metadata{}, err
		}
		width, height, durationRaw = metadata.Width, metadata.Height, metadata.DurationSeconds
	default:
		return media.Metadata{}, nil
	}
	return media.Metadata{Width: width, Height: height, DurationSeconds: normalizeProbeDuration(durationRaw)}, nil
}
