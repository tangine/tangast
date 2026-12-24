//ff:func feature=parse type=util control=sequence
//ff:what 관련도를 평가할 소스 본문 또는 요약을 추출한다
package source

import "fmt"

func rankText(sf *snapshot, body bool) string {
	if body {
		src := extractFuncSource(sf.File)
		if src == nil {
			return ""
		}
		return "\n" + string(src)
	}
	what := ""
	if sf.Annotation != nil {
		what = sf.Annotation.What
	}
	return fmt.Sprintf(" %s: \"%s\"", symbolName(sf), what)
}
