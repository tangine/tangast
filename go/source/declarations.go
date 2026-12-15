//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 함수와 타입 목록을 대응하는 어노테이션과 짝지어 같은 질문에 전달한다
package source

import ()

func Declarations(sf *snapshot) []map[string]any {
	ann := sf.Annotation
	if ann == nil {
		ann = &Annotation{}
	}
	var out []map[string]any
	for _, d := range []struct {
		kind  string
		items []string
		meta  map[string]string
	}{
		{"func", sf.Funcs, ann.Func}, {"type", sf.Types, ann.Type},
	} {
		c := map[string]any{}
		c["kind"] = d.kind
		c["items"] = d.items
		c["annotation"] = d.meta
		c["lang"] = "go"
		out = append(out, c)
	}
	return out
}
