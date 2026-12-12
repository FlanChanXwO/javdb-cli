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

// SearchByImage returns cached candidates or uploads a validated image to the selected provider.
func (c *Client) SearchByImage(ctx context.Context, request imagesearch.Request) (imagesearch.Response, error) {
	if err := validateSearchImage(request.Image); err != nil {
		return imagesearch.Response{}, err
	}
	cacheKey := imageSearchCacheKey(request, request.Image)
	if c.imageSearch.Cache != nil && !request.BypassCache {
		cached, hit, err := c.imageSearch.Cache.Get(ctx, cacheKey)
		if err != nil {
			return imagesearch.Response{}, err
		}
		if hit {
			return cached, nil
		}
	}

	httpClient, err := c.imageSearchHTTPClient()
	if err != nil {
		return imagesearch.Response{}, err
	}
	providerOptions := provider.Options{
		HTTPClient:     httpClient,
		RequestTimeout: c.imageSearch.RequestTimeout,
		MaxAttempts:    c.imageSearch.MaxAttempts,
		RetryWait:      c.imageSearch.RetryWait,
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
	if c.imageSearch.Cache != nil && !request.BypassCache {
		if err := c.imageSearch.Cache.Put(ctx, cacheKey, normalized); err != nil {
			return normalized, err
		}
	}
	return normalized, nil
}

// SearchAndLinkImage resolves exact movie numbers in provider order.
// Each match retains its own error. SkipMovieDetail requests IDs only.
func (c *Client) SearchAndLinkImage(ctx context.Context, request imagesearch.Request, opts imagesearch.LinkOptions) (imagesearch.LinkResult, error) {
	response, err := c.SearchByImage(ctx, request)
	if err != nil {
		return imagesearch.LinkResult{Response: response}, err
	}
	return imagesearch.LinkCandidates(ctx, c, response, opts)
}

// imageCacheKey preserves the existing image identity used by the cache.
func imageCacheKey(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// imageSearchCacheKey isolates cached results by provider and image content.
func imageSearchCacheKey(request imagesearch.Request, raw []byte) string {
	sourceName := request.Source.Name
	if sourceName == "" {
		sourceName = "builtin"
	}
	return sourceName + ":" + imageCacheKey(raw)
}

// validateSearchImage checks image size and format before cache access or upload.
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

// projectImageSearchResponse converts provider results in their original order.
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
