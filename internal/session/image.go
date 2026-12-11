package session

import (
	"context"

	sdkimagesearch "github.com/FlanChanXwO/javdb-cli/sdk/imagesearch"
)

// SearchByImage 只为签名的 JavDB 查询注入认证恢复，provider 上传沿用原有路径。
func (c *Client) SearchByImage(ctx context.Context, request sdkimagesearch.ReverseSearchRequest, opts sdkimagesearch.ImageSearchOptions) (sdkimagesearch.ImageSearchResult, error) {
	return c.Client.ImageSearch().SearchAndLink(c.requestContext(ctx), request, opts)
}
