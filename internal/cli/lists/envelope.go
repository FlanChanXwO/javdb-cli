package lists

import (
	"fmt"

	"github.com/FlanChanXwO/javdb-cli/internal/record"
)

// listEnvelope 将 API 返回的合集原始项投影为统一的列表信封。
func listEnvelope(item map[string]any) (record.Envelope, error) {
	id := formatField(item["id"])
	if id == "" {
		return record.Envelope{}, fmt.Errorf("list has no id")
	}
	ref := formatField(item["name"])
	if ref == "" {
		ref = id
	}
	return record.New(record.KindList, ref, id).WithData(map[string]any{"list": item}), nil
}
