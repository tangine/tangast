//ff:func feature=parse type=util control=iteration dimension=1
//ff:what switch와 type switch의 각 case, default 절마다 한 건의 측정값을 생성
package source

import (
	"go/ast"
	"go/token"
)

func appendGoCases(out []map[string]any, fset *token.FileSet, name string, body *ast.BlockStmt) []map[string]any {
	for _, stmt := range body.List {
		cc, ok := stmt.(*ast.CaseClause)
		if !ok {
			continue
		}
		total := q4CaseBodyLines(fset, cc)
		inner := q4InnerControlLines(fset, cc.Body)
		out = append(out, blockContext(name, "case", fset.Position(cc.Pos()).Line, total, inner, true))
	}
	return out
}
