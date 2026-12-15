//ff:func feature=parse type=util control=sequence
//ff:what SourceFile에서 대표 func/method 이름을 추출
package source

func funcName(sf *snapshot) string {
	if len(sf.Funcs) > 0 {
		return sf.Funcs[0]
	}
	if len(sf.Methods) > 0 {
		return sf.Methods[0]
	}
	return ""
}
