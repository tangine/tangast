//ff:func feature=parse type=parser control=selection
//ff:what 단일 AST 문장 노드의 nesting depth 계산
package tangoast

import "go/ast"

// nodeDepth calculates the nesting depth of a single statement node.
func nodeDepth(stmt ast.Stmt, current int) int {
	switch s := stmt.(type) {
	case *ast.IfStmt:
		return ifElseDepth(s, current)
	case *ast.ForStmt:
		return stmtDepth(s.Body.List, current+1)
	case *ast.RangeStmt:
		return stmtDepth(s.Body.List, current+1)
	case *ast.SwitchStmt:
		return stmtDepth(s.Body.List, current+1)
	case *ast.TypeSwitchStmt:
		return stmtDepth(s.Body.List, current+1)
	case *ast.SelectStmt:
		return stmtDepth(s.Body.List, current+1)
	case *ast.BlockStmt:
		return stmtDepth(s.List, current)
	case *ast.CaseClause:
		return stmtDepth(s.Body, current)
	case *ast.CommClause:
		return stmtDepth(s.Body, current)
	}
	return current
}
