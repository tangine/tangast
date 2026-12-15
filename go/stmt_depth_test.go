//ff:func feature=parse type=util control=sequence
//ff:what test: TestStmtDepth
package tangoast

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestStmtDepth(t *testing.T) {
	src := `package p
func f() {
	for {
		if true {
			_ = 1
		}
	}
}`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fn := file.Decls[0].(*ast.FuncDecl)
	got := stmtDepth(fn.Body.List, 0)
	if got != 2 {
		t.Errorf("stmtDepth = %d, want 2", got)
	}
	if stmtDepth(nil, 3) != 3 {
		t.Errorf("stmtDepth(nil,3) = %d, want 3", stmtDepth(nil, 3))
	}
}
