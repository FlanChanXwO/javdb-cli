package detail

import (
	"fmt"
	"io"

	"github.com/FlanChanXwO/javdb-cli/internal/display"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
)

// renderDetail 写出 graph-oriented 详情行（保持 Python parity 的既有文本）。
func renderDetail(w io.Writer, movie map[string]any) {
	fmt.Fprintf(w, i18n.T("detail.number"), display.Value(movie["number"]))
	fmt.Fprintf(w, "id\t%s\n", display.Value(movie["id"]))
	fmt.Fprintf(w, i18n.T("detail.title"), display.Value(movie["title"]))
	fmt.Fprintf(w, i18n.T("detail.score"), display.Value(movie["score"]))
	fmt.Fprintf(w, i18n.T("detail.release_date"), display.Value(movie["release_date"]))
	if minutes, ok := display.MovieDurationMinutes(movie); ok {
		fmt.Fprintf(w, i18n.T("detail.duration"), minutes)
	}
	fmt.Fprintf(w, i18n.T("detail.magnets"), display.Value(movie["magnets_count"]))
	if display.Value(movie["series_id"]) != "" || display.Value(movie["series_name"]) != "" {
		fmt.Fprintf(w, i18n.T("detail.series"), display.Value(movie["series_id"]), display.Value(movie["series_name"]))
	}
	if display.Value(movie["maker_id"]) != "" || display.Value(movie["maker_name"]) != "" {
		fmt.Fprintf(w, i18n.T("detail.maker"), display.Value(movie["maker_id"]), display.Value(movie["maker_name"]))
	}
	if display.Value(movie["director_id"]) != "" || display.Value(movie["director_name"]) != "" {
		fmt.Fprintf(w, i18n.T("detail.director"), display.Value(movie["director_id"]), display.Value(movie["director_name"]))
	}
	for _, a := range asSlice(movie["actors"]) {
		if m, ok := a.(map[string]any); ok {
			fmt.Fprintf(w, i18n.T("detail.actor"), display.Value(m["id"]), display.Value(m["name"]))
		} else {
			fmt.Fprintf(w, i18n.T("detail.actor_value"), a)
		}
	}
	for _, t := range asSlice(movie["tags"]) {
		if m, ok := t.(map[string]any); ok {
			fmt.Fprintf(w, i18n.T("detail.tag"), display.Value(m["id"]), display.Value(m["name"]))
		} else {
			fmt.Fprintf(w, i18n.T("detail.tag_value"), t)
		}
	}
}

// renderMagnets 用 magnet 投影写出磁力行文本；空列表输出 (无磁力链)。
func renderMagnets(w, errW io.Writer, items []map[string]any) {
	if len(items) == 0 {
		fmt.Fprintln(errW, i18n.T("result.no_magnets"))
		return
	}
	for _, row := range display.ProjectMagnets(items) {
		fmt.Fprintln(w, row.Line())
		fmt.Fprintln(w, row.HashLine())
	}
}

func asSlice(v any) []any {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case []any:
		return t
	case []map[string]any:
		out := make([]any, len(t))
		for i := range t {
			out[i] = t[i]
		}
		return out
	default:
		return nil
	}
}
