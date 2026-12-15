//ff:func feature=parse type=parser control=selection
//ff:what 제네릭 호출과 메서드 수신 타입에서 타입 인수와 괄호를 벗긴다
package tangoast

import "go/ast"

func unindexed(expr ast.Expr) ast.Expr {
	switch x := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		return ast.Unparen(x.X)
	case *ast.IndexListExpr:
		return ast.Unparen(x.X)
	default:
		return x
	}
}
