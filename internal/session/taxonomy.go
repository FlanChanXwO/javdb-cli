package session

import (
	"context"

	"github.com/FlanChanXwO/javdb-cli/internal/storage/tags"
	contracttag "github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// fetchAndSaveTaxonomy 获取远程目录后由 session 持久化。
func (c *Client) fetchAndSaveTaxonomy(ctx context.Context, zone string) (*contracttag.Doc, error) {
	doc, err := c.Client.Tags().Fetch(ctx, zone)
	if err != nil {
		return doc, err
	}
	path, err := tags.Path(zone)
	if err != nil {
		return doc, err
	}
	return doc, tags.Save(path, doc)
}

// loadTaxonomy 沿用缺失或显式刷新时获取的缓存策略。
func (c *Client) loadTaxonomy(ctx context.Context, zone string, force bool) (*contracttag.Doc, string, error) {
	path, err := tags.Path(zone)
	if err != nil {
		return nil, "", err
	}
	if !force {
		doc, err := tags.Load(path)
		if err != nil {
			return nil, path, err
		}
		if doc != nil {
			return doc, path, nil
		}
	}
	doc, err := c.fetchAndSaveTaxonomy(ctx, zone)
	return doc, path, err
}

// resolveTags 使用 session 所有的目录缓存解析标签引用。
func (c *Client) resolveTags(ctx context.Context, refs []string, zone string) ([]string, error) {
	doc, _, err := c.loadTaxonomy(ctx, zone, false)
	if err != nil {
		return nil, err
	}
	return tags.ResolveRefs(refs, tags.AliasMap(doc))
}
