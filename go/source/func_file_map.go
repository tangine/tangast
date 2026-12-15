//ff:func feature=parse type=util control=iteration dimension=1
//ff:what SourceFile 목록에서 함수명/메서드명/타입명 → SourceFile 매핑을 구축
package source

// BuildFuncFileMap creates a mapping from qualified names (pkg.Name) to their SourceFile.
func BuildFuncFileMap(files []*snapshot) map[string]*snapshot {
	m := make(map[string]*snapshot, len(files))
	for _, sf := range files {
		for _, name := range sf.Funcs {
			m[qualifiedName(sf.Package, name)] = sf
		}
		for _, name := range sf.Methods {
			m[qualifiedName(sf.Package, name)] = sf
		}
		for _, name := range sf.Types {
			m[qualifiedName(sf.Package, name)] = sf
		}
	}
	return m
}
