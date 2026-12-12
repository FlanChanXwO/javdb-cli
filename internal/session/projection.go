package session

import (
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/list"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// movieFields 在展示边界恢复完整源字段。
func movieFields(v movie.Movie, err error) (map[string]any, error) { return v.Fields, err }

// reviewFields 保留合并提交后的完整响应。
func reviewFields(v movie.Review, err error) (map[string]any, error) { return v.Fields, err }

// movieMaps 保留结果顺序与 nil 语义。
func movieMaps(v []movie.Movie, err error) ([]map[string]any, error) {
	if v == nil {
		return nil, err
	}
	out := make([]map[string]any, len(v))
	for i, m := range v {
		out[i] = m.Fields
	}
	return out, err
}

// entityMaps 保留实体列表原字段。
func entityMaps(v []entity.Entity, err error) ([]map[string]any, error) {
	if v == nil {
		return nil, err
	}
	out := make([]map[string]any, len(v))
	for i, m := range v {
		out[i] = m.Fields
	}
	return out, err
}

// magnetMaps 保留磁力筛选与展示的完整数据。
func magnetMaps(v []movie.Magnet, err error) ([]map[string]any, error) {
	if v == nil {
		return nil, err
	}
	out := make([]map[string]any, len(v))
	for i, m := range v {
		out[i] = m.Fields
	}
	return out, err
}

// reviewMaps 保留评论原字段与顺序。
func reviewMaps(v []movie.Review, err error) ([]map[string]any, error) {
	if v == nil {
		return nil, err
	}
	out := make([]map[string]any, len(v))
	for i, m := range v {
		out[i] = m.Fields
	}
	return out, err
}

// listFields 保留完整片单详情响应。
func listFields(v list.List, err error) (map[string]any, error) { return v.Fields, err }
