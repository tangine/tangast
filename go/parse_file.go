//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Go 소스 파일을 파싱하여 File 구조체로 변환
package tangoast

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

// ParseFile parses a Go source snapshot. If src is nil it reads path once.
// The caller must treat the shared source bytes and AST as immutable.
func ParseFile(path string, src []byte) (*File, error) {
	if src == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		src = data
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}

	gf := &File{Syntax: f, Positions: fset, Source: src,
		Path:    path,
		Package: f.Name.Name,
		IsTest:  strings.HasSuffix(path, "_test.go"),
	}

	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			collectFuncDecl(gf, d)
		case *ast.GenDecl:
			collectGenDecl(gf, d)
		}
	}

	tokFile := fset.File(f.Pos())
	if tokFile != nil {
		gf.Lines = tokFile.LineCount()
	}

	gf.MaxDepth = calcMaxDepth(f)

	return gf, nil
}
