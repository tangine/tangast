//ff:func feature=parse type=util control=iteration dimension=1
//ff:what func body에서 프로젝트 내 호출 함수를 qualified name(pkg.FuncName)으로 AST 추출
package source

import (
	"go/ast"

	"github.com/toulminhq/tangoast/go"
)

// ExtractCalls extracts project-internal function calls as qualified names (pkg.FuncName).
func extractCallsForFile(sf *snapshot, modulePath string, projFuncs map[string]string) ([]string, error) {
	file := sf
	imports := tangoast.BuildImportMap(file.Syntax, modulePath)
	seen := make(map[string]bool)

	for _, decl := range file.Syntax.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Name.Name == "init" {
			continue
		}
		tangoast.CollectCallsFromFunc(fd, imports, projFuncs, sf.Package, seen)
	}

	return SortedKeys(seen), nil
}
