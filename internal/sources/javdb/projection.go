package javdb

import (
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/list"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// projectMovie 保留源字段及稳定身份，供所有领域共用。
func projectMovie(fields map[string]any) movie.Movie {
	result := movie.Movie{ID: sourceID(fields["id"]), Number: scalar.String(fields["number"]), Title: scalar.String(fields["title"]), ReleaseDate: scalar.String(fields["release_date"]), ThumbnailURL: scalar.String(fields["thumb_url"]), PreviewVideoURL: scalar.String(fields["preview_video_url"]), Fields: fields}
	if minutes, ok := scalar.Int64(fields["duration"]); ok && minutes > 0 {
		result.DurationMinutes = &minutes
	}
	return result
}

// projectMovies 保留影片顺序与原始字段。
func projectMovies(items []map[string]any) []movie.Movie {
	if items == nil {
		return nil
	}
	out := make([]movie.Movie, len(items))
	for i, v := range items {
		out[i] = projectMovie(v)
	}
	return out
}

// projectEntity 保留实体源 ID 和完整字段。
func projectEntity(fields map[string]any) entity.Entity {
	return entity.Entity{ID: sourceID(fields["id"]), Name: scalar.String(fields["name"]), Fields: fields}
}

// projectEntities 保留实体列表顺序与字段。
func projectEntities(items []map[string]any) []entity.Entity {
	if items == nil {
		return nil
	}
	out := make([]entity.Entity, len(items))
	for i, v := range items {
		out[i] = projectEntity(v)
	}
	return out
}

// projectMoviePage 以同一响应建立具名影片和无损 data 投影。
func projectMoviePage(data model.PagePayload) movie.Page {
	return movie.Page{Items: projectMovies(data.Movies()), Data: data}
}

// projectList 提取嵌套列表身份，同时保留完整列表响应。
func projectList(fields map[string]any) list.List {
	values := fields
	if nested, ok := fields["list"].(map[string]any); ok {
		values = nested
	}
	return list.List{ID: sourceID(values["id"]), Name: scalar.String(values["name"]), Fields: fields}
}

// projectListPage 保留一页列表及响应元数据。
func projectListPage(data model.PagePayload) list.Page {
	items := data.Named("lists")
	var out []list.List
	if items != nil {
		out = make([]list.List, len(items))
		for i, v := range items {
			out[i] = projectList(v)
		}
	}
	return list.Page{Items: out, Data: data}
}

// magnetURI 用来源原始 hash 构造磁力 URI。
func magnetURI(fields map[string]any) string {
	hash := scalar.String(fields["hash"])
	if hash == "" {
		return ""
	}
	return "magnet:?xt=urn:btih:" + hash
}

// sourceID 将数字 ID 保持为十进制文本，避免科学计数法改变资源路径。
func sourceID(value any) string {
	if number, ok := value.(float64); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return scalar.String(value)
}
