//ff:func feature=parse type=util control=sequence
//ff:what test: TestFirstFuncBodyStmts
package source

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestFirstFuncBodyStmts(t *testing.T) {
	src := "package x\n\nvar Y = 1\n\nfunc init() { _ = 1 }\n\nfunc Foo() {\n\t_ = 1\n\t_ = 2\n}\n"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if stmts := firstFunc(f).Body.List; len(stmts) != 2 {
		t.Errorf("firstFunc = %d stmts, want 2", len(stmts))
	}

	noFunc, err := parser.ParseFile(fset, "y.go", "package x\n\nvar Y = 1\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	if stmts := firstFunc(noFunc); stmts != nil {
		t.Errorf("firstFunc(no func) = %v, want nil", stmts)
	}
}
