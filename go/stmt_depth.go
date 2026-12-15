//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what 문장 목록의 최대 nesting depth 계산
package tangoast

import "go/ast"

// stmtDepth calculates the maximum nesting depth in a list of statements.
func stmtDepth(stmts []ast.Stmt, current int) int {
	maxDepth := current
	for _, stmt := range stmts {
		d := nodeDepth(stmt, current)
		if d > maxDepth {
			maxDepth = d
		}
	}
	return maxDepth
}
