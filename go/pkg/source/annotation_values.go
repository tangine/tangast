//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 어노테이션별 키·값과 코드북 허용 목록을 빈 목록까지 추출한다
package source

import (
	"maps"
	"slices"
)

func annotationValues(meta map[string]string, cb *codebook) []map[string]any {
	var out []map[string]any
	for _, key := range slices.Sorted(maps.Keys(meta)) {
		allowed := allowedValues(cb, key)
		slices.Sort(allowed)
		ctx := map[string]any{}
		ctx["key"] = key
		ctx["value"] = meta[key]
		ctx["list"] = allowed
		out = append(out, ctx)
	}
	return out
}
