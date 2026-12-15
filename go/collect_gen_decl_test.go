//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestCollectGenDecl
package tangoast

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestCollectGenDecl(t *testing.T) {
	src := `package x

type Foo struct{}

var A, B = 1, 2

const C = 3
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	gf := &File{}
	for _, d := range f.Decls {
		if gd, ok := d.(*ast.GenDecl); ok {
			collectGenDecl(gf, gd)
		}
	}
	if len(gf.Types) != 1 || gf.Types[0] != "Foo" {
		t.Errorf("Types = %v, want [Foo]", gf.Types)
	}
	if len(gf.Vars) != 2 || gf.Vars[0] != "A" || gf.Vars[1] != "B" {
		t.Errorf("Vars = %v, want [A B]", gf.Vars)
	}
}
