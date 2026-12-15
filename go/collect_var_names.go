//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what ValueSpec에서 변수명 목록을 추출
package tangoast

import "go/ast"

// collectVarNames extracts variable names from a ValueSpec.
func collectVarNames(s *ast.ValueSpec) []string {
	var names []string
	for _, name := range s.Names {
		names = append(names, name.Name)
	}
	return names
}
