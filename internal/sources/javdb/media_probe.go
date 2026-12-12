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

// Probe 以固定 worker pool 探测媒体元数据，保持输入顺序并按 Type+URL 去重。
// 单项媒体错误保留零值并继续；父 context 取消或截止时间会终止整个调用。
func (d mediaClient) Probe(ctx context.Context, assets []media.Asset, options media.ProbeOptions) ([]media.AssetWithMetadata, error) {
	concurrency := options.Concurrency
	if concurrency < 0 {
		return nil, fmt.Errorf("asset probe concurrency must be non-negative, got %d", concurrency)
	}
	if concurrency == 0 {
		concurrency = settings.DefaultAssetProbeConcurrency
	}
	// 已取消的调用无需先构建完整 job/index 结构。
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
					metadata, err := d.probeAsset(ctx, job.asset)
					if err != nil {
						// 单项失败始终 best-effort：媒体 transport 自身超时也会返回
						// context.DeadlineExceeded，此时父 ctx 仍有效。
						// 父 context 失败已由下面的 ctx.Err() 统一返回。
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

// normalizeProbeDuration 把 probe 得到的浮点秒数转换成公开的整数秒。
// NaN/Inf、≤ 0、以及超出 int 可表示范围的数值一律视为 duration unknown，
// 避免 float→int 的未定义降级产生虚假时长；>0 但不足 1 秒的片段向上取整为 1。
func normalizeProbeDuration(seconds float64) int {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds <= 0 {
		return 0
	}
	rounded := math.Round(seconds)
	// float64(math.MaxInt) 会向上舍入到 MaxInt+1，所以用 >= 把整个边界带
	// 都归入 unknown，避免 int(rounded) 在边界上溢出成负值。
	if rounded >= float64(math.MaxInt) {
		return 0
	}
	duration := int(rounded)
	if duration < 1 {
		return 1
	}
	return duration
}

// probeAsset 读取单个资源的尺寸与预览视频秒数。
func (d mediaClient) probeAsset(ctx context.Context, asset media.Asset) (media.Metadata, error) {
	var (
		width       int
		height      int
		durationRaw float64
	)
	switch asset.Type {
	case media.TypeImage:
		metadata, err := d.client.api.Media.ProbeImageMetadata(ctx, asset.URL)
		if err != nil {
			return media.Metadata{}, err
		}
		width, height = metadata.Width, metadata.Height
	case media.TypeVideo:
		metadata, err := d.client.api.Media.ProbeHLSMetadata(ctx, asset.URL)
		if err != nil {
			return media.Metadata{}, err
		}
		width, height, durationRaw = metadata.Width, metadata.Height, metadata.DurationSeconds
	default:
		return media.Metadata{}, nil
	}
	return media.Metadata{Width: width, Height: height, DurationSeconds: normalizeProbeDuration(durationRaw)}, nil
}
