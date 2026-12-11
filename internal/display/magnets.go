package display

import (
	"encoding/json"
	"sort"

	"github.com/FlanChanXwO/javdb-cli/internal/common/scalar"
)

// FilterMagnets applies client-side cnsub/hd/min_size filters.
func FilterMagnets(magnets []map[string]any, cnsub, hd bool, minSize int) []map[string]any {
	out := make([]map[string]any, 0, len(magnets))
	for _, m := range magnets {
		if cnsub && !truthy(m["cnsub"]) {
			continue
		}
		if hd && !truthy(m["hd"]) {
			continue
		}
		if minSize > 0 && anyInt(m["size"]) < minSize {
			continue
		}
		out = append(out, m)
	}
	return out
}

// PickBestMagnet prefers cnsub, then hd, then larger size, then files_count.
func PickBestMagnet(magnets []map[string]any) map[string]any {
	if len(magnets) == 0 {
		return nil
	}
	best := magnets[0]
	for _, m := range magnets[1:] {
		if MagnetBetter(m, best) {
			best = m
		}
	}
	return best
}

func MagnetBetter(a, b map[string]any) bool {
	ac, bc := boolScore(a["cnsub"]), boolScore(b["cnsub"])
	if ac != bc {
		return ac > bc
	}
	ah, bh := boolScore(a["hd"]), boolScore(b["hd"])
	if ah != bh {
		return ah > bh
	}
	as, bs := anyInt(a["size"]), anyInt(b["size"])
	if as != bs {
		return as > bs
	}
	return anyInt(a["files_count"]) > anyInt(b["files_count"])
}

func boolScore(v any) int {
	if truthy(v) {
		return 1
	}
	return 0
}

func anyInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case int64:
		return int(t)
	case json.Number:
		return IntValue(t)
	case string:
		n := 0
		for _, c := range t {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		return n
	default:
		return 0
	}
}

// anyStr 保留磁力领域原有的宽松字符串展示语义。
func anyStr(v any) string { return scalar.String(v) }

// MagnetURI builds magnet:?xt=urn:btih:… from a row.
func MagnetURI(m map[string]any) string {
	if m == nil {
		return ""
	}
	h := anyStr(m["hash"])
	if h == "" {
		return ""
	}
	return "magnet:?xt=urn:btih:" + h
}

// RankMagnets 按优先规则（cnsub > hd > size > files_count）稳定排序磁力列表
// 并按 count 截取。count <= 0 返回全部排序结果；count > 0 返回前 count 项。
// 不修改输入切片。
func RankMagnets(magnets []map[string]any, count int) []map[string]any {
	if len(magnets) == 0 {
		return magnets
	}
	ranked := make([]map[string]any, len(magnets))
	copy(ranked, magnets)
	sort.SliceStable(ranked, func(i, j int) bool {
		return MagnetBetter(ranked[i], ranked[j])
	})
	if count > 0 && count < len(ranked) {
		ranked = ranked[:count]
	}
	return ranked
}
