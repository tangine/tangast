//ff:func feature=parse type=util control=sequence
//ff:what Q4 한 제어문의 위치와 본문 전체, 제어문, 순수 줄 수를 맥락에 담는다
package source

func blockContext(name, kind string, line, total, inner int, isGo bool) map[string]any {
	ctx := map[string]any{}
	ctx["name"] = name
	ctx["kind"] = kind
	ctx["line"] = line
	ctx["total"] = total
	ctx["inner"] = inner
	ctx["pure"] = total - inner
	ctx["go"] = isGo
	return ctx
}
