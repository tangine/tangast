//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIfElseDepth
package tangoast

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestIfElseDepth(t *testing.T) {
	firstIf := func(src string) *ast.IfStmt {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package x\nfunc f(x int) {\n"+src+"\n}\n", 0)
		if err != nil {
			t.Fatalf("parse %q: %v", src, err)
		}
		return f.Decls[0].(*ast.FuncDecl).Body.List[0].(*ast.IfStmt)
	}

	cases := map[string]int{
		"if x > 0 { _ = x }":                             1,
		"if x > 0 { _ = x } else { _ = x }":              1,
		"if x > 0 { _ = x } else if x < 0 { _ = x }":     1,
		"if x > 0 { _ = x } else { if x < 0 { _ = x } }": 2,
	}
	for src, want := range cases {
		if got := ifElseDepth(firstIf(src), 0); got != want {
			t.Errorf("ifElseDepth(%q) = %d, want %d", src, got, want)
		}
	}

	synthetic := &ast.IfStmt{
		Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ExprStmt{X: &ast.Ident{Name: "x"}}}},
		Else: &ast.ExprStmt{X: &ast.Ident{Name: "x"}},
	}
	if got := ifElseDepth(synthetic, 0); got != 1 {
		t.Errorf("ifElseDepth(synthetic default else) = %d, want 1", got)
	}
}
