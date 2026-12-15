//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 프로젝트 전체 SourceFile에서 func/type 이름을 수집하여 심볼 맵 반환
package source

// CollectProjectSymbols collects all func and type names from parsed SourceFiles.
// Returns two maps: funcs[name]=pkg, types[name]=true.
func CollectProjectSymbols(files []*snapshot) (funcs map[string]string, types map[string]bool) {
	funcs = make(map[string]string)
	types = make(map[string]bool)
	for _, sf := range files {
		for _, name := range sf.Funcs {
			funcs[name] = sf.Package
		}
		for _, name := range sf.Methods {
			funcs[name] = sf.Package
		}
		for _, name := range sf.Types {
			types[name] = true
		}
	}
	return funcs, types
}
