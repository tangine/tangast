//ff:func feature=parse type=parser control=selection
//ff:what if문의 else 분기를 포함한 최대 nesting depth 계산
package tangoast

import "go/ast"

// ifElseDepth calculates the maximum nesting depth for an if statement,
// including its else branch.
func ifElseDepth(s *ast.IfStmt, current int) int {
	d := stmtDepth(s.Body.List, current+1)
	if s.Else == nil {
		return d
	}
	var ed int
	switch e := s.Else.(type) {
	case *ast.IfStmt:
		ed = ifElseDepth(e, current)
	case *ast.BlockStmt:
		ed = stmtDepth(e.List, current+1)
	default:
		ed = nodeDepth(s.Else, current)
	}
	if ed > d {
		return ed
	}
	return d
}
