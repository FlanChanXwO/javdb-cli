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

// imageSearchDomain 通过共享源客户端提供图片反搜与番号关联能力。
type imageSearchDomain struct {
	imagesearch.Service
	c *Client
}

// ImageSearch 返回共享源客户端的 ImageSearch 领域能力。
func (c *Client) ImageSearch() imagesearch.Service { return imageSearchDomain{c: c} }

// Search 上传原始图片并返回规范化候选。Source 为空时使用内置
// AVScan provider。provider 顶层失败返回 error；缓存命中时跳过 provider。
func (d imageSearchDomain) Search(ctx context.Context, request imagesearch.ReverseSearchRequest) (imagesearch.ReverseSearchResponse, error) {
	if err := validateReverseSearchImage(request.Image); err != nil {
		return imagesearch.ReverseSearchResponse{}, err
	}
	cacheKey := reverseSearchCacheKey(request, request.Image)
	if d.c.reverseSearch.Cache != nil && !request.BypassCache {
		cached, hit, err := d.c.reverseSearch.Cache.Get(ctx, cacheKey)
		if err != nil {
			return imagesearch.ReverseSearchResponse{}, err
		}
		if hit {
			return cached, nil
		}
	}

	httpClient, err := d.c.reverseHTTPClient()
	if err != nil {
		return imagesearch.ReverseSearchResponse{}, err
	}
	providerOptions := provider.Options{
		HTTPClient:     httpClient,
		RequestTimeout: d.c.reverseSearch.RequestTimeout,
		Retries:        d.c.reverseSearch.Retries,
		RetryWait:      d.c.reverseSearch.RetryWait,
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
			return imagesearch.ReverseSearchResponse{}, err
		}
	}
	response, err := selected.Search(ctx, provider.Request{Image: request.Image, Filename: request.Filename})
	if err != nil {
		return imagesearch.ReverseSearchResponse{}, err
	}
	normalized := mapReverseSearchResponse(response)
	if d.c.reverseSearch.Cache != nil && !request.BypassCache {
		if err := d.c.reverseSearch.Cache.Put(ctx, cacheKey, normalized); err != nil {
			return normalized, err
		}
	}
	return normalized, nil
}

// SearchAndLink 反搜并对全部候选并发执行严格番号解析与（可选）完整详情；
// 结果按 provider 原始顺序恢复。候选级失败写入 imagesearch.ImageSearchMatch.Error 并继续，
// provider 顶层失败直接返回 error。opts.SkipMovieDetail 为 true 时跳过完整详情
// 请求，仅保留 movie ID（用于纯 ref/磁力路径）。
func (d imageSearchDomain) SearchAndLink(ctx context.Context, request imagesearch.ReverseSearchRequest, opts imagesearch.ImageSearchOptions) (imagesearch.ImageSearchResult, error) {
	response, err := d.Search(ctx, request)
	if err != nil {
		return imagesearch.ImageSearchResult{ReverseSearch: response}, err
	}
	return imagesearch.LinkCandidates(ctx, d.c.Movies(), response, opts)
}

// imageCacheKey 保留现有反搜缓存的图像身份规则。
func imageCacheKey(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// reverseSearchCacheKey 返回缓存键：source 名称 + 原图 SHA-256。
// source 隔离是硬性要求：不同 provider 对同一图片不得共享缓存。
func reverseSearchCacheKey(request imagesearch.ReverseSearchRequest, raw []byte) string {
	sourceName := request.Source.Name
	if sourceName == "" {
		sourceName = "builtin"
	}
	return sourceName + ":" + imageCacheKey(raw)
}

// validateReverseSearchImage 执行公开契约规定的图片校验：JPEG/PNG/WEBP
// magic 且不超过 8 MiB，与 CLI 共用同一判定逻辑；在进入缓存与上传前执行。
func validateReverseSearchImage(raw []byte) error {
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

func mapReverseSearchResponse(response *provider.Response) imagesearch.ReverseSearchResponse {
	normalized := imagesearch.ReverseSearchResponse{Source: response.Source}
	for _, candidate := range response.Candidates {
		mapped := imagesearch.ReverseSearchCandidate{VideoCode: candidate.VideoCode, Similarity: candidate.Similarity}
		for _, frame := range candidate.Frames {
			mapped.Frames = append(mapped.Frames, imagesearch.ReverseSearchFrame{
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
