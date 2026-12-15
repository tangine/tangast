//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 코드북 값의 이름과 필수 항목의 설명을 추출한다
package source

import (
	"maps"
	"slices"
)

func bookValues(out map[string][]map[string]any, key string, values map[string]string, required bool) {
	for _, name := range slices.Sorted(maps.Keys(values)) {
		out["values"] = append(out["values"], map[string]any{"key": key, "value": name})
		out["descriptions"] = append(out["descriptions"], map[string]any{"required": required, "key": key, "name": name, "description": values[name]})
	}
}
