//ff:func feature=parse type=util control=iteration dimension=1
//ff:what Go AST로 파일의 첫 번째 func(init 제외)의 signature+body를 소스 텍스트로 추출하여 반환
package source

import (
	"go/ast"

	"github.com/toulminhq/tangoast/go"
)

// ExtractFuncSource extracts the source text of the main func (excluding init)
// from a Go source file. Returns empty string if no func found.
func ExtractFuncSource(path string, src []byte) string {
	file, err := tangoast.ParseFile(path, src)
	if err != nil {
		return ""
	}

	for _, decl := range file.Syntax.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Name.Name == "init" {
			continue
		}
		start := file.Positions.Position(fd.Pos()).Offset
		end := file.Positions.Position(fd.End()).Offset
		return string(file.Source[start:end])
	}
	return ""
}
