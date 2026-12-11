// Package display 提供 CLI 纯结果投影与过滤，按领域分文件（movie.go、magnet.go、named.go）。
//
// 类型与函数使用领域前缀避免含糊命名。包不接收 io.Writer、不含空列表文案、不编码 JSON、
// 不创建 Cobra command、不调用 SDK。
package display

import (
	"encoding/json"
	"math/big"
	"strconv"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
)

// MovieRow 是影片列表单行的结构化投影。
type MovieRow struct {
	Number      string
	ID          string
	Title       string
	ReleaseDate string
}

// Line 返回影片行文本 `number\tid\ttitle[\trelease_date]`（不含尾随换行）。
func (r MovieRow) Line() string {
	line := r.Number + "\t" + r.ID + "\t" + r.Title
	if r.ReleaseDate != "" {
		line += "\t" + r.ReleaseDate
	}
	return line
}

// ProjectMovie 将影片记录投影为 MovieRow，数值 ID 的文本沿用整数格式。
func ProjectMovie(item map[string]any) MovieRow {
	return MovieRow{
		Number:      Value(item["number"]),
		ID:          Value(item["id"]),
		Title:       Value(item["title"]),
		ReleaseDate: Value(item["release_date"]),
	}
}

// ProjectMovies 将影片记录列表投影为 MovieRow 列表，保持输入顺序。
func ProjectMovies(items []map[string]any) []MovieRow {
	out := make([]MovieRow, 0, len(items))
	for _, item := range items {
		out = append(out, ProjectMovie(item))
	}
	return out
}

// MovieDurationMinutes 返回上游影片正片时长；单位为分钟，非正或无效值视为缺失。
func MovieDurationMinutes(item map[string]any) (int64, bool) {
	minutes, ok := truncatedInt64(item["duration"])
	if !ok || minutes <= 0 {
		return 0, false
	}
	return minutes, true
}

// FilterMoviesWithMagnets 丢弃 magnets_count == 0 的行；缺失该字段的行保留。
func FilterMoviesWithMagnets(items []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if v, ok := item["magnets_count"]; ok {
			n := IntValue(v)
			if n == 0 {
				continue
			}
		}
		out = append(out, item)
	}
	return out
}

// Value 将浮点数和 JSON 数值截断为整数文本，保留精确的源内整数 ID。
func Value(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return strconv.FormatInt(n, 10)
		}
		if f, err := t.Float64(); err == nil {
			if f == 0 {
				return "0"
			}
			// 直接截断十进制数，避免浮点舍入把小数推到相邻整数。
			if n, ok := new(big.Rat).SetString(t.String()); ok {
				return new(big.Int).Quo(n.Num(), n.Denom()).String()
			}
		}
		return t.String()
	default:
		return scalar.String(t)
	}
}

// IntValue 将计数或大小截断为整数，缺失时返回零。
func IntValue(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case int64:
		return int(t)
	default:
		if n, ok := truncatedInt64(v); ok {
			return int(n)
		}
		return 0
	}
}

// truncatedInt64 从精确 JSON 数字截断得到整数，其余值沿用共享标量转换。
func truncatedInt64(v any) (int64, bool) {
	if number, ok := v.(json.Number); ok {
		return scalar.Int64(Value(number))
	}
	return scalar.Int64(v)
}
