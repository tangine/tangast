//ff:func feature=parse type=util control=iteration dimension=2
//ff:what 각 함수 및 메서드 선언에서 직접 호출하는 대상만 연결한다
package source

import (
	"github.com/tangine/tangast/go/pkg/tangast"
	"go/ast"
)

func extractCallsForFile(g *callGraph, sf *snapshot, modulePath string, functions map[string]string) {
	imports := tangast.BuildImportMap(sf.Syntax, modulePath)
	methods := sf.Methods
	for _, decl := range sf.Syntax.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name, rest := funcName(fd, methods)
		methods = rest
		if name == "" {
			continue
		}
		caller := qualifiedName(sf.Package, name)
		seen := make(map[string]bool)
		tangast.CollectCallsFromFunc(fd, imports, functions, sf.Package, seen)
		g.Children[caller] = sortedKeys(seen)
		for _, callee := range g.Children[caller] {
			g.Parents[callee] = append(g.Parents[callee], caller)
		}
	}
}
