package model

import (
	"encoding/json"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
)

// PagePayload 保留搜索、浏览、排行和片单响应的全部 data 维度与分页字段。
// 对象数组按 movies、codes、series、actors、makers、directors、lists 等键读取。
type PagePayload map[string]json.RawMessage

// Movies 解码 movies 数组；字段缺失、null 或非法数组返回 nil。
func (r PagePayload) Movies() []map[string]any {
	return jsonx.ObjectArray(r["movies"])
}

// Named 解码指定的命名维度数组（codes、series、actors 等）。
func (r PagePayload) Named(key string) []map[string]any {
	return jsonx.ObjectArray(r[key])
}
