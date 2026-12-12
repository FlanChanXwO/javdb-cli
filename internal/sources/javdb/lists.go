package javdb

import (
	"context"

	listsendpoint "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/lists"
	"github.com/FlanChanXwO/javdb-cli/sdk/list"
)

// listClient 通过共享源客户端提供片单查询与影片归属写入能力。
type listClient struct {
	list.Service
	client *Client
}

// Lists 返回共享源客户端的 Lists 领域能力。
func (c *Client) Lists() list.Service { return listClient{client: c} }

// ListMemberships 读取影片在当前账号片单中的归属。
func (d listClient) ListMemberships(ctx context.Context, id string) ([]list.Membership, error) {
	return listsendpoint.SimpleListsContext(d.client.api.Transport, ctx, id)
}

// AddMovie 向指定片单发送一次添加影片请求。
func (d listClient) AddMovie(ctx context.Context, id, movieID string) error {
	return listsendpoint.AddToListContext(d.client.api.Transport, ctx, id, movieID)
}

// RemoveMovie 向指定片单发送一次移除影片请求。
func (d listClient) RemoveMovie(ctx context.Context, id, movieID string) error {
	return listsendpoint.RemoveFromListContext(d.client.api.Transport, ctx, id, movieID)
}

// ListMine 读取一页当前账号的片单。
func (d listClient) ListMine(ctx context.Context, page, limit int, sort string) (list.Page, error) {
	v, err := listsendpoint.MyListsContext(d.client.api.Lists, ctx, page, limit, sort)
	return projectListPage(v), err
}

// ListRelated 读取一页和指定影片相关的片单。
func (d listClient) ListRelated(ctx context.Context, id string, page, limit int) (list.Page, error) {
	v, err := listsendpoint.RelatedListsContext(d.client.api.Lists, ctx, id, page, limit)
	return projectListPage(v), err
}

// Get 读取片单详情及账号归属信息。
func (d listClient) Get(ctx context.Context, id string) (list.List, error) {
	v, err := listsendpoint.ListInfoContext(d.client.api.Lists, ctx, id)
	return projectList(v), err
}
