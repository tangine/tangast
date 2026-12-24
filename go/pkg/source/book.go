//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 코드북의 필수 항목과 값, 설명, 원문 키 출현을 규칙별 입력으로 구성한다
package source

import (
	"maps"
	"slices"
)

// bookFacts measures the parsed codebook and the original YAML independently.
// Raw key occurrences survive even when there is no parsed codebook.
func bookFacts(cb *codebook, source string) map[string][]map[string]any {
	out := map[string][]map[string]any{"required": nil, "occurrences": bookKeys(source), "values": nil, "descriptions": nil}
	if cb == nil {
		return out
	}
	out["required"] = append(out["required"], map[string]any{"section": true, "value": cb.Required})
	for _, key := range slices.Sorted(maps.Keys(cb.Required)) {
		ctx := map[string]any{}
		ctx["section"] = false
		ctx["key"] = key
		ctx["value"] = cb.Required[key]
		out["required"] = append(out["required"], ctx)
		bookValues(out, key, cb.Required[key], true)
	}
	for _, key := range slices.Sorted(maps.Keys(cb.Optional)) {
		bookValues(out, key, cb.Optional[key], false)
	}
	return out
}
