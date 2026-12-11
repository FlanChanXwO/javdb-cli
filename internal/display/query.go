package display

import (
	"encoding/json"

	"github.com/FlanChanXwO/javdb-cli/internal/common/jsonx"
)

// QueryResult 保存 CLI JSON 的完整源响应维度与页元数据。
type QueryResult map[string]json.RawMessage

// Movies 返回展示与管道需要的影片记录。
func (r QueryResult) Movies() []map[string]any { return jsonx.ObjectArray(r["movies"]) }

// Named 返回对应实体维度的完整记录。
func (r QueryResult) Named(key string) []map[string]any { return jsonx.ObjectArray(r[key]) }
