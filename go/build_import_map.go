//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what AST의 import 목록에서 프로젝트 내부 패키지 alias → 패키지명 맵 생성
package tangoast

import (
	"go/ast"
	"path"
	"strconv"
	"strings"
)

// BuildImportMap builds a map of alias → package name for project-internal imports.
func BuildImportMap(f *ast.File, modulePath string) map[string]string {
	m := make(map[string]string)
	for _, imp := range f.Imports {
		impPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if modulePath != "" && impPath != modulePath && !strings.HasPrefix(impPath, modulePath+"/") {
			continue
		}
		pkgName := path.Base(impPath)
		alias := pkgName
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		if alias != "_" && alias != "." {
			m[alias] = pkgName
		}
	}
	return m
}
