//ff:func feature=parse type=util control=sequence
//ff:what Q2·Q3 한 함수의 이름, 길이, 백틱 유무와 선언된 control을 맥락에 담는다
package source

func functionContext(name string, lines int, backtick bool, control string) map[string]any {
	ctx := map[string]any{}
	ctx["name"] = name
	ctx["lines"] = lines
	ctx["backtick"] = backtick
	ctx["control"] = control
	return ctx
}
