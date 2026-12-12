package media

import (
	"fmt"
	"os"
	"strings"

	sourcemedia "github.com/FlanChanXwO/javdb-cli/internal/media"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

const (
	// TypeImage identifies a still image asset.
	TypeImage = "image"
	// TypeVideo identifies a preview video asset.
	TypeVideo = "video"
)

// AssetsFromMovie extracts thumbnail, cover, preview images and video in display order. Missing assets are skipped.
func AssetsFromMovie(detail movie.Movie) []Asset {
	assets, _ := movieAssetsWithDescriptions(detail.Fields)
	return assets
}

// AssetDescriptions returns TTY-only labels in the same order as AssetsFromMovie.
func AssetDescriptions(detail movie.Movie) []string {
	_, descs := movieAssetsWithDescriptions(detail.Fields)
	return descs
}

// DetectImageFormat identifies a local validated image as jpg, png, gif, webp, avif or heic.
func DetectImageFormat(path string) (string, bool) {
	file, err := os.Open(path)
	if err != nil {
		return "", false
	}
	head := make([]byte, 64)
	n, err := file.Read(head)
	closeErr := file.Close()
	if closeErr != nil {
		return "", false
	}
	if err != nil && n == 0 {
		return "", false
	}
	return sourcemedia.ImagePayloadFormat(head[:n])
}

// movieAssetsWithDescriptions extracts assets and labels in one traversal.
func movieAssetsWithDescriptions(movie map[string]any) ([]Asset, []string) {
	assets := make([]Asset, 0)
	descs := make([]string, 0)
	add := func(assetType, url, desc string) {
		assets = append(assets, Asset{Type: assetType, URL: url})
		descs = append(descs, desc)
	}
	if url := movieString(movie["thumb_url"]); url != "" {
		add(TypeImage, url, "thumbnail")
	}
	if url := movieString(movie["cover_url"]); url != "" {
		add(TypeImage, url, "cover")
	}
	// large_url and thumb_url identify the same preview; select one URL.
	preview := 0
	for _, url := range moviePreviewImageURLs(movie) {
		preview++
		add(TypeImage, url, fmt.Sprintf("preview %d", preview))
	}
	if url := movieString(movie["preview_video_url"]); url != "" {
		add(TypeVideo, url, "preview")
	}
	return assets, descs
}

// movieString accepts non-empty trimmed strings as URLs.
func movieString(value any) string {
	text, ok := value.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(text)
}

// moviePreviewImageURLs selects large_url or thumb_url for each preview image.
func moviePreviewImageURLs(movie map[string]any) []string {
	items, ok := movie["preview_images"].([]any)
	if !ok {
		return nil
	}
	urls := make([]string, 0, len(items))
	for _, item := range items {
		preview, ok := item.(map[string]any)
		if !ok {
			continue
		}
		url := movieString(preview["large_url"])
		if url == "" {
			url = movieString(preview["thumb_url"])
		}
		if url == "" {
			continue
		}
		urls = append(urls, url)
	}
	return urls
}
