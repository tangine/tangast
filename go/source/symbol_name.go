//ff:func feature=parse type=util control=sequence
//ff:what SourceFile에서 대표 함수명/타입명을 추출
package source

// funcName returns the primary func, method, or type name from a SourceFile.
func symbolName(sf *snapshot) string {
	if len(sf.Funcs) > 0 {
		return sf.Funcs[0]
	}
	if len(sf.Methods) > 0 {
		return sf.Methods[0]
	}
	if len(sf.Types) > 0 {
		return sf.Types[0]
	}
	return sf.Path
}
