package javdb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/FlanChanXwO/javdb-cli/internal/reversesearch/image"
	"github.com/FlanChanXwO/javdb-cli/internal/reversesearch/provider"
	"github.com/FlanChanXwO/javdb-cli/sdk/imagesearch"
)

// imageSearchClient 通过共享源客户端提供图片反搜与番号关联能力。
type imageSearchClient struct {
	imagesearch.Service
	client *Client
}

// ImageSearch 返回共享源客户端的 ImageSearch 领域能力。
func (c *Client) ImageSearch() imagesearch.Service { return imageSearchClient{client: c} }

// Search 上传原始图片并返回规范化候选。Source 为空时使用内置
// AVScan provider。provider 顶层失败返回 error；缓存命中时跳过 provider。
func (d imageSearchClient) Search(ctx context.Context, request imagesearch.Request) (imagesearch.Response, error) {
	if err := validateSearchImage(request.Image); err != nil {
		return imagesearch.Response{}, err
	}
	cacheKey := imageSearchCacheKey(request, request.Image)
	if d.client.imageSearch.Cache != nil && !request.BypassCache {
		cached, hit, err := d.client.imageSearch.Cache.Get(ctx, cacheKey)
		if err != nil {
			return imagesearch.Response{}, err
		}
		if hit {
			return cached, nil
		}
	}

	httpClient, err := d.client.imageSearchHTTPClient()
	if err != nil {
		return imagesearch.Response{}, err
	}
	providerOptions := provider.Options{
		HTTPClient:     httpClient,
		RequestTimeout: d.client.imageSearch.RequestTimeout,
		MaxAttempts:    d.client.imageSearch.MaxAttempts,
		RetryWait:      d.client.imageSearch.RetryWait,
	}
	var selected provider.Provider
	if request.Source.Name == "" || request.Source.Name == provider.BuiltinName {
		selected = provider.NewBuiltin(providerOptions)
	} else {
		selected, err = provider.New(provider.Source{
			Name:    request.Source.Name,
			URL:     request.Source.URL,
			Headers: request.Source.Headers,
		}, providerOptions)
		if err != nil {
			return imagesearch.Response{}, err
		}
	}
	response, err := selected.Search(ctx, provider.Request{Image: request.Image, Filename: request.Filename})
	if err != nil {
		return imagesearch.Response{}, err
	}
	normalized := projectImageSearchResponse(response)
	if d.client.imageSearch.Cache != nil && !request.BypassCache {
		if err := d.client.imageSearch.Cache.Put(ctx, cacheKey, normalized); err != nil {
			return normalized, err
		}
	}
	return normalized, nil
}

// SearchAndLink 反搜并对全部候选并发执行严格番号解析与（可选）完整详情；
// 结果按 provider 原始顺序恢复。候选级失败写入 imagesearch.Match.Error 并继续，
// provider 顶层失败直接返回 error。opts.SkipMovieDetail 为 true 时跳过完整详情
// 请求，仅保留 movie ID（用于纯 ref/磁力路径）。
func (d imageSearchClient) SearchAndLink(ctx context.Context, request imagesearch.Request, opts imagesearch.LinkOptions) (imagesearch.LinkResult, error) {
	response, err := d.Search(ctx, request)
	if err != nil {
		return imagesearch.LinkResult{Response: response}, err
	}
	return imagesearch.LinkCandidates(ctx, d.client.Movies(), response, opts)
}

// imageCacheKey 保留现有反搜缓存的图像身份规则。
func imageCacheKey(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// imageSearchCacheKey 返回缓存键：source 名称 + 原图 SHA-256。
// source 隔离是硬性要求：不同 provider 对同一图片不得共享缓存。
func imageSearchCacheKey(request imagesearch.Request, raw []byte) string {
	sourceName := request.Source.Name
	if sourceName == "" {
		sourceName = "builtin"
	}
	return sourceName + ":" + imageCacheKey(raw)
}

// validateSearchImage 执行公开契约规定的图片校验：JPEG/PNG/WEBP
// magic 且不超过 8 MiB，与 CLI 共用同一判定逻辑；在进入缓存与上传前执行。
func validateSearchImage(raw []byte) error {
	if len(raw) == 0 {
		return errors.New("reverse search image bytes are empty")
	}
	if len(raw) > image.MaxSize {
		return fmt.Errorf("reverse search image exceeds the 8 MiB limit")
	}
	if image.DetectFormat(raw) == image.Unknown {
		return errors.New("reverse search image is not JPEG, PNG or WEBP")
	}
	return nil
}

// projectImageSearchResponse 将 provider 响应转换为公开候选模型，保留原顺序。
func projectImageSearchResponse(response *provider.Response) imagesearch.Response {
	normalized := imagesearch.Response{Source: response.Source}
	for _, candidate := range response.Candidates {
		mapped := imagesearch.Candidate{Number: candidate.VideoCode, Similarity: candidate.Similarity}
		for _, frame := range candidate.Frames {
			mapped.Frames = append(mapped.Frames, imagesearch.Frame{
				ImageName:    frame.ImageName,
				Similarity:   frame.Similarity,
				Timestamp:    frame.Timestamp,
				ThumbnailURL: frame.ThumbnailURL,
			})
		}
		normalized.Candidates = append(normalized.Candidates, mapped)
	}
	return normalized
}
