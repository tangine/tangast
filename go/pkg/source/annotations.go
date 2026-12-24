//ff:func feature=parse type=util control=iteration dimension=2
//ff:what A2는 함수·타입 양쪽의 값, A8은 양쪽 어노테이션과 필수 키를 추출한다
package source

import (
	"maps"
	"slices"
)

func annotations(sf *snapshot, cb *codebook) map[string][]map[string]any {
	out := map[string][]map[string]any{"annotation-values": nil, "required-keys": nil}
	if cb == nil || sf == nil || sf.Annotation == nil {
		return out
	}
	ann := sf.Annotation
	out["annotation-values"] = append(annotationValues(ann.Func, cb), annotationValues(ann.Type, cb)...)
	for _, meta := range []map[string]string{ann.Func, ann.Type} {
		if len(meta) == 0 {
			continue
		}
		keys := slices.Sorted(maps.Keys(meta))
		for _, key := range slices.Sorted(maps.Keys(cb.Required)) {
			ctx := map[string]any{}
			ctx["key"] = key
			ctx["value"] = meta
			ctx["keys"] = keys
			out["required-keys"] = append(out["required-keys"], ctx)
		}
	}
	return out
}
