//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestCollectFuncDecl
package tangoast

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestCollectFuncDecl(t *testing.T) {
	src := `package x

func init() {}

func Foo() {}

func (r *Bar) Baz() {}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	gf := &File{}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			collectFuncDecl(gf, fd)
		}
	}
	if !gf.HasInit {
		t.Errorf("HasInit = false, want true")
	}
	if len(gf.Funcs) != 1 || gf.Funcs[0] != "Foo" {
		t.Errorf("Funcs = %v, want [Foo]", gf.Funcs)
	}
	if len(gf.Methods) != 1 || gf.Methods[0] != "Bar.Baz" {
		t.Errorf("Methods = %v, want [Bar.Baz]", gf.Methods)
	}
}
