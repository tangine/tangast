//ff:func feature=parse type=util control=selection
//ff:what Go depth-1의 일반 제어문과 switch의 각 case를 구분해 측정
package source

import (
	"go/ast"
	"go/token"
)

func appendGoBlocks(out []map[string]any, fset *token.FileSet, name string, stmt ast.Stmt) []map[string]any {
	var kind string
	var body *ast.BlockStmt
	switch s := stmt.(type) {
	case *ast.IfStmt:
		kind, body = "if", s.Body
	case *ast.ForStmt:
		kind, body = "for", s.Body
	case *ast.RangeStmt:
		kind, body = "range", s.Body
	case *ast.SwitchStmt:
		return appendGoCases(out, fset, name, s.Body)
	case *ast.TypeSwitchStmt:
		return appendGoCases(out, fset, name, s.Body)
	default:
		return out
	}
	total := q4BlockBodyLines(fset, body)
	inner := q4InnerControlLines(fset, body.List)
	return append(out, blockContext(name, kind, fset.Position(body.Pos()).Line, total, inner, true))
}
