//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractFuncSource
package source

import (
	"github.com/tangine/tangast/go/pkg/tangast"
	"strings"
	"testing"
)

func TestExtractFuncSource(t *testing.T) {
	source := func(src []byte) string { f, _ := tangast.ParseFile("x.go", src); return string(extractFuncSource(f)) }
	src := []byte("package x\n\nvar Y = 1\n\nfunc init() {}\n\nfunc Foo() int {\n\treturn 1\n}\n")
	got := source(src)
	if !strings.HasPrefix(got, "func Foo()") || !strings.Contains(got, "return 1") {
		t.Errorf("extractFuncSource = %q, want func Foo body", got)
	}

	noFunc := []byte("package x\n\nvar Y = 1\n")
	if got := source(noFunc); got != "" {
		t.Errorf("extractFuncSource(no func) = %q, want empty", got)
	}

	bad := []byte("package x\n\nfunc Foo( {\n")
	if got := source(bad); got != "" {
		t.Errorf("extractFuncSource(parse error) = %q, want empty", got)
	}
}
