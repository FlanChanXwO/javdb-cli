package javdb

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/sdk/media"
)

// ListMovieAssets returns available thumbnails, covers, previews and video in display order.
func (c *Client) ListMovieAssets(ctx context.Context, movieID string) ([]media.Asset, error) {
	movie, err := c.GetMovie(ctx, movieID)
	if err != nil {
		return nil, fmt.Errorf("fetch movie detail: %w", err)
	}
	return media.AssetsFromMovie(movie), nil
}

// DownloadAsset validates and publishes an image or video, returning bytes written.
// Video targets select decrypted MPEG-TS (.ts) or a Fast Start remux (.mp4).
func (c *Client) DownloadAsset(ctx context.Context, asset media.Asset, target string) (int64, error) {
	switch asset.Type {
	case media.TypeImage:
		written, err := c.api.Media.DownloadImage(ctx, asset.URL, target)
		if err != nil {
			return 0, fmt.Errorf("download image asset: %w", err)
		}
		return written, nil
	case media.TypeVideo:
		switch strings.ToLower(filepath.Ext(target)) {
		case ".ts", ".mp4":
			written, err := c.api.Media.DownloadHLS(ctx, asset.URL, target)
			if err != nil {
				return 0, fmt.Errorf("download video asset: %w", err)
			}
			return written, nil
		default:
			return 0, fmt.Errorf("unsupported video output format %q", filepath.Ext(target))
		}
	default:
		return 0, fmt.Errorf("unsupported asset type %q", asset.Type)
	}
}
