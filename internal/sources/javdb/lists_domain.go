package javdb

import (
	"context"

	listsendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/lists"
	"github.com/FlanChanXwO/javdb-cli/sdk/list"
)

// listsDomain 通过共享源客户端提供片单查询与影片归属写入能力。
type listsDomain struct {
	list.Service
	c *Client
}

// Lists 返回共享源客户端的 Lists 领域能力。
func (c *Client) Lists() list.Service { return listsDomain{c: c} }

// ListMemberships 读取影片在当前账号片单中的归属。
func (d listsDomain) ListMemberships(ctx context.Context, id string) ([]list.Membership, error) {
	return listsendpoint.SimpleListsContext(d.c.api.Transport, ctx, id)
}

// AddMovie 向指定片单发送一次添加影片请求。
func (d listsDomain) AddMovie(ctx context.Context, id, movieID string) error {
	return listsendpoint.AddToListContext(d.c.api.Transport, ctx, id, movieID)
}

// RemoveMovie 向指定片单发送一次移除影片请求。
func (d listsDomain) RemoveMovie(ctx context.Context, id, movieID string) error {
	return listsendpoint.RemoveFromListContext(d.c.api.Transport, ctx, id, movieID)
}

// Mine 读取一页当前账号的片单。
func (d listsDomain) Mine(ctx context.Context, page, limit int, sort string) (list.Page, error) {
	v, err := listsendpoint.MyListsContext(d.c.api.Lists, ctx, page, limit, sort)
	return projectListPage(v), err
}

// Related 读取一页和指定影片相关的片单。
func (d listsDomain) Related(ctx context.Context, id string, page, limit int) (list.Page, error) {
	v, err := listsendpoint.RelatedListsContext(d.c.api.Lists, ctx, id, page, limit)
	return projectListPage(v), err
}

// Get 读取片单详情及账号归属信息。
func (d listsDomain) Get(ctx context.Context, id string) (list.List, error) {
	v, err := listsendpoint.ListInfoContext(d.c.api.Lists, ctx, id)
	return projectList(v), err
}
