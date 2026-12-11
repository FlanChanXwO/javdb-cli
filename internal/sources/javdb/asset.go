package javdb

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/sdk/media"
)

// 资产类型常量。资产领域只有这两种媒体类型。
const (
	assetTypeImage = "image"
	assetTypeVideo = "video"
)

// List 按固定顺序返回影片详情中的资产序列:
// thumbnail → cover(若详情提供)→ preview_images[](large_url 优先,回退 thumb_url)→ preview video。
// 详情中缺失的项直接跳过,因此序列长度随影片而变。
func (d mediaDomain) List(ctx context.Context, movieID string) ([]media.MovieAsset, error) {
	movie, err := d.c.Movies().Get(ctx, movieID)
	if err != nil {
		return nil, fmt.Errorf("fetch movie detail: %w", err)
	}
	return media.AssetsFromMovie(movie), nil
}

// Download 下载单个影片资产到 target 路径,返回写入字节数。
// image:下载 → 必要时 XOR 解包 → 图片魔数校验 → 原子写入,不做任何格式转换。
// video:输出格式由 target 后缀决定——.ts 保留解密校验后的 MPEG-TS,
// .mp4 输出 Fast Start MP4(纯 remux,不转码);其余后缀明确拒绝。
// ctx 贯穿全部阶段，取消时立即停止网络与媒体处理，不留输出文件。
func (d mediaDomain) Download(ctx context.Context, asset media.MovieAsset, target string) (int64, error) {
	switch asset.Type {
	case assetTypeImage:
		written, err := d.c.api.Media.DownloadImage(ctx, asset.URL, target)
		if err != nil {
			return 0, fmt.Errorf("download image asset: %w", err)
		}
		return written, nil
	case assetTypeVideo:
		switch strings.ToLower(filepath.Ext(target)) {
		case ".ts", ".mp4":
			written, err := d.c.api.Media.DownloadHLS(ctx, asset.URL, target)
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
