package javdb

import (
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	"github.com/FlanChanXwO/javdb-cli/sdk/entity"
	"github.com/FlanChanXwO/javdb-cli/sdk/list"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// projectMovie extracts stable movie fields and keeps the full object.
func projectMovie(fields map[string]any) movie.Movie {
	result := movie.Movie{ID: sourceID(fields["id"]), Number: scalar.String(fields["number"]), Title: scalar.String(fields["title"]), ReleaseDate: scalar.String(fields["release_date"]), ThumbnailURL: scalar.String(fields["thumb_url"]), PreviewVideoURL: scalar.String(fields["preview_video_url"]), Fields: fields}
	if minutes, ok := scalar.Int64(fields["duration"]); ok && minutes > 0 {
		result.DurationMinutes = &minutes
	}
	return result
}

// projectMovies preserves movie order and distinguishes missing and empty arrays.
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

// projectEntity extracts the entity ID and name without dropping source fields.
func projectEntity(fields map[string]any) entity.Entity {
	return entity.Entity{ID: sourceID(fields["id"]), Name: scalar.String(fields["name"]), Fields: fields}
}

// projectEntities preserves entity order and source fields.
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

// projectMoviePage projects movies while retaining every response dimension.
func projectMoviePage(data model.PagePayload) movie.Page {
	return movie.Page{Items: projectMovies(data.Movies()), Data: data}
}

// projectList reads nested list identity while keeping the entire object.
func projectList(fields map[string]any) list.List {
	values := fields
	if nested, ok := fields["list"].(map[string]any); ok {
		values = nested
	}
	return list.List{ID: sourceID(values["id"]), Name: scalar.String(values["name"]), Fields: fields}
}

// projectListPage projects lists and preserves pagination metadata.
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

// magnetURI constructs a magnet URI from the source hash.
func magnetURI(fields map[string]any) string {
	hash := scalar.String(fields["hash"])
	if hash == "" {
		return ""
	}
	return "magnet:?xt=urn:btih:" + hash
}

// sourceID formats numeric identifiers without scientific notation.
func sourceID(value any) string {
	if number, ok := value.(float64); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return scalar.String(value)
}
