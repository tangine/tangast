//ff:func feature=parse type=util control=iteration dimension=1
//ff:what 동일한 AST와 소스 바이트에서 첫 일반 함수의 서명과 본문 해시를 구한다
package source

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
)

func bodyHash(path string, fset *token.FileSet, f *ast.File, src []byte) (string, error) {
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Name.Name == "init" {
			continue
		}
		start := fset.Position(fd.Pos()).Offset
		end := fset.Position(fd.End()).Offset
		h := sha256.Sum256(src[start:end])
		return fmt.Sprintf("%x", h[:4]), nil
	}

	return "", fmt.Errorf("no func found in %s", path)
}
