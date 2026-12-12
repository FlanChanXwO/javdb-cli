package display

import (
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/list"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// MovieFields 提取影片源字段，区分空数组和 null。
func MovieFields(items []movie.Movie) []map[string]any {
	if items == nil {
		return nil
	}
	fields := make([]map[string]any, len(items))
	for i, item := range items {
		fields[i] = item.Fields
	}
	return fields
}

// EntityFields 提取实体源字段，区分空数组和 null。
func EntityFields(items []entity.Entity) []map[string]any {
	if items == nil {
		return nil
	}
	fields := make([]map[string]any, len(items))
	for i, item := range items {
		fields[i] = item.Fields
	}
	return fields
}

// ListFields 提取片单源字段，区分空数组和 null。
func ListFields(items []list.List) []map[string]any {
	if items == nil {
		return nil
	}
	fields := make([]map[string]any, len(items))
	for i, item := range items {
		fields[i] = item.Fields
	}
	return fields
}
