//ff:func feature=parse type=util control=iteration dimension=1
//ff:what AST에서 첫 번째 non-init FuncDecl를 반환
package source

import "go/ast"

// firstFunc returns the declaration of the first non-init FuncDecl.
func firstFunc(f *ast.File) *ast.FuncDecl {
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil || fd.Name.Name == "init" {
			continue
		}
		return fd
	}
	return nil
}
